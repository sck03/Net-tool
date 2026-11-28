package application

import (
	"encoding/json"
	"errors"
	"fmt"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
)

func (s *Service) Devices() ([]domain.Device, error) {
	out := []domain.Device{}
	for b, err := range s.repo.Records("device") {
		if err != nil {
			return nil, err
		}
		var d domain.Device
		if err = json.Unmarshal(b, &d); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func (s *Service) Device(id string) (domain.Device, error) {
	var d domain.Device
	err := s.repo.Get("device", id, &d)
	return d, err
}

// LookupDevice distinguishes absence from an unsuccessful read for UI reconciliation.
func (s *Service) LookupDevice(id string) (*domain.Device, error) {
	d, err := s.Device(id)
	if errors.Is(err, ports.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *Service) SaveDevice(d domain.Device, requestID string) (domain.Device, error) {
	creating := d.ID == ""
	if creating && !domain.ValidID(requestID) {
		return d, fmt.Errorf("新建档案需要有效且稳定的请求标识")
	}
	if !creating && requestID != "" {
		return d, fmt.Errorf("编辑档案不接受新建请求标识")
	}
	unlock, err := s.gate("inventory")
	if err != nil {
		return d, err
	}
	defer unlock()
	if creating {
		d.ID = requestID
		accepted, err := s.Device(d.ID)
		if err == nil {
			return accepted, nil
		}
		if !errors.Is(err, ports.ErrNotFound) {
			return d, err
		}
	}

	if s.drivers[d.Platform] == nil && !(d.Platform == domain.AutoPlatform && s.detector != nil) {
		return d, fmt.Errorf("系统分支尚未注册")
	}
	d.Endpoints = append([]domain.Endpoint(nil), d.Endpoints...)
	for i := range d.Endpoints {
		if d.Endpoints[i].Kind == "ssh" {
			d.Endpoints[i].Host = domain.NormalizeHost(d.Endpoints[i].Host)
		}
		if d.Endpoints[i].ID == "" {
			d.Endpoints[i].ID = domain.ID()
		}
	}
	if err := domain.ValidateDevice(d); err != nil {
		return d, err
	}
	if creating {
		d.CreatedAt = domain.Now()
		d.Identity = nil
	} else {
		old, e := s.Device(d.ID)
		if e != nil {
			return d, e
		}
		d.CreatedAt = old.CreatedAt
		d.Identity = old.Identity
		if (old.Endpoints[0].Kind == "sim") != (d.Endpoints[0].Kind == "sim") || (old.Endpoints[0].Kind == "sim" && d.Platform != old.Platform) {
			return d, fmt.Errorf("已有模拟设备的系统分支和接入类型不可修改，请新建模拟设备")
		}
	}
	release, err := s.gate(d.ID)
	if err != nil {
		return d, err
	}
	defer release()
	if _, e := s.liveFor(d.ID); e == nil {
		return d, fmt.Errorf("修改档案前请先断开连接")
	}
	if creating {
		return s.repo.CreateDevice(d)
	}

	return d, s.repo.Put("device", d.ID, d)
}

func (s *Service) DeleteDevice(id string) error {
	unlock, err := s.gate("inventory")
	if err != nil {
		return err
	}
	defer unlock()
	release, err := s.gate(id)
	if err != nil {
		return err
	}
	defer release()
	if _, e := s.liveFor(id); e == nil {
		return fmt.Errorf("删除档案前请断开连接")
	}
	if err := s.repo.DeleteDevice(id); err != nil {
		return err
	}
	if cache, ok := s.connector.(ports.DeviceForgetter); ok {
		cache.Forget(id)
	}
	return nil
}

func (s *Service) StoreCredentials(c domain.Credentials) (string, error) {
	release, err := s.gate("credentials")
	if err != nil {
		return "", err
	}
	defer release()
	if err := domain.ValidateCredentials(c); err != nil {
		return "", err
	}
	id := domain.ID()
	return id, s.secrets.Put(id, c)
}

// A nil credential explicitly reuses the existing secret reference.
func (s *Service) SaveConnection(id, endpointID, fingerprint string, legacy bool, credential *domain.Credentials) (domain.Device, error) {
	return s.updateSSHConnection(id, endpointID, sshSettings(fingerprint, legacy, credential))
}

func sshSettings(fingerprint string, legacy bool, credential *domain.Credentials) func(*domain.Endpoint) (*domain.Credentials, error) {
	return func(e *domain.Endpoint) (*domain.Credentials, error) {
		e.Fingerprint, e.LegacySSH = fingerprint, legacy
		if credential != nil {
			if err := domain.ValidateCredentials(*credential); err != nil {
				return nil, err
			}
			e.CredentialRef = domain.ID()
		}
		return credential, nil
	}
}

// ForgetCredentials removes only this endpoint's reference. Historical plans may
// still need the secret; reference-aware maintenance reclaims it once unreferenced.
func (s *Service) ForgetCredentials(id, endpointID string) (domain.Device, error) {
	return s.updateSSHConnection(id, endpointID, func(e *domain.Endpoint) (*domain.Credentials, error) {
		e.CredentialRef = ""
		return nil, nil
	})
}

func (s *Service) updateSSHConnection(id, endpointID string, update func(*domain.Endpoint) (*domain.Credentials, error)) (domain.Device, error) {
	unlock, err := s.gate("inventory")
	if err != nil {
		return domain.Device{}, err
	}
	defer unlock()
	release, err := s.gate(id)
	if err != nil {
		return domain.Device{}, err
	}
	defer release()
	d, err := s.Device(id)
	if err != nil {
		return d, err
	}
	if _, err := s.liveFor(id); err == nil {
		return d, fmt.Errorf("修改连接设置前请先断开连接")
	}
	return s.storeSSHConnection(d, endpointID, update)
}

// Caller owns the inventory and device gates. Terminal takeover may persist
// validated settings while the old lease is still available on failure.
func (s *Service) storeSSHConnection(d domain.Device, endpointID string, update func(*domain.Endpoint) (*domain.Credentials, error)) (domain.Device, error) {
	for i := range d.Endpoints {
		e := &d.Endpoints[i]
		if e.ID != endpointID {
			continue
		}
		if e.Kind != "ssh" {
			return d, fmt.Errorf("仅 SSH 端点支持凭据和指纹设置")
		}
		credential, err := update(e)
		if err != nil {
			return d, err
		}
		if err := domain.ValidateDevice(d); err != nil {
			return d, err
		}
		if credential == nil {
			return d, s.repo.Put("device", d.ID, d)
		}
		repo, ok := s.repo.(ports.CredentialRepository)
		if !ok {
			return d, fmt.Errorf("存储不支持原子凭据更新")
		}
		return d, repo.SaveDeviceCredentials(d, e.CredentialRef, *credential)
	}
	return d, fmt.Errorf("端点不存在")
}
