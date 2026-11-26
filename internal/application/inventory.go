package application

import (
	"encoding/json"
	"fmt"
	"networkworkbench/internal/domain"
	"strings"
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

func (s *Service) SaveDevice(d domain.Device) (domain.Device, error) {
	if s.drivers[d.Platform] == nil && !(d.Platform == domain.AutoPlatform && s.detector != nil) {
		return d, fmt.Errorf("系统分支尚未注册")
	}
	if err := domain.ValidateDevice(d); err != nil {
		return d, err
	}
	unlock, err := s.gate("inventory")
	if err != nil {
		return d, err
	}
	defer unlock()
	if d.ID == "" {
		d.ID = domain.ID()
		d.CreatedAt = domain.Now()
		d.Identity = nil
	} else {
		old, e := s.Device(d.ID)
		if e != nil {
			return d, e
		}
		d.CreatedAt = old.CreatedAt
		d.Identity = old.Identity
	}
	release, err := s.gate(d.ID)
	if err != nil {
		return d, err
	}
	defer release()
	if _, e := s.liveFor(d.ID); e == nil {
		return d, fmt.Errorf("修改档案前请先断开连接")
	}
	sim := d.Endpoints[0].Kind == "sim"
	if sim && d.Platform == domain.AutoPlatform {
		return d, fmt.Errorf("模拟设备需要选择用于生成场景的系统分支")
	}
	devices, err := s.Devices()
	if err != nil {
		return d, err
	}
	keys := map[string]bool{}
	for i := range d.Endpoints {
		e := &d.Endpoints[i]
		if (e.Kind == "sim") != sim {
			return d, fmt.Errorf("模拟和真实设备不能共用档案")
		}
		if e.ID == "" {
			e.ID = domain.ID()
		}
		key := endpointKey(*e)
		if keys[key] {
			return d, fmt.Errorf("接入端点重复")
		}
		keys[key] = true
		for _, other := range devices {
			if other.ID == d.ID {
				continue
			}
			for _, oe := range other.Endpoints {
				if e.Kind != "sim" && key == endpointKey(oe) {
					return d, fmt.Errorf("端点已属于 %s，请在同一档案中管理", other.Name)
				}
			}
		}
	}
	return d, s.repo.Put("device", d.ID, d)
}

func endpointKey(e domain.Endpoint) string {
	if e.Kind == "ssh" {
		return fmt.Sprintf("ssh/%s/%d", strings.ToLower(e.Host), e.Port)
	}
	if e.Kind == "serial" {
		return "serial/" + strings.ToLower(e.SerialPort)
	}
	return "sim"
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
	return s.repo.Delete("device", id)
}

func (s *Service) StoreCredentials(c domain.Credentials) (string, error) {
	if len(c.Username) > 128 || len(c.Password) > 1024 || len(c.PrivateKey) > 65536 || len(c.Passphrase) > 1024 {
		return "", fmt.Errorf("凭据过长")
	}
	id := domain.ID()
	return id, s.secrets.Put(id, c)
}
