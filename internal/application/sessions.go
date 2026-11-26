package application

import (
	"context"
	"fmt"
	"networkworkbench/internal/domain"
)

type SessionInfo struct {
	DeviceID         string              `json:"deviceId"`
	Connected        bool                `json:"connected"`
	ManualID         string              `json:"manualId,omitempty"`
	EndpointID       string              `json:"endpointId"`
	LatestSnapshotID string              `json:"latestSnapshotId"`
	Capabilities     []domain.Capability `json:"capabilities"`
}

func (s *Service) Connect(ctx context.Context, id, endpointID string, c domain.Credentials) (domain.Snapshot, error) {
	release, err := s.gate(id)
	if err != nil {
		return domain.Snapshot{}, err
	}
	defer release()
	ctx, cancel := s.operationContext(ctx)
	defer cancel()
	d, err := s.Device(id)
	if err != nil {
		return domain.Snapshot{}, err
	}
	driver := s.drivers[d.Platform]
	if driver == nil && !(d.Platform == domain.AutoPlatform && s.detector != nil) {
		return domain.Snapshot{}, fmt.Errorf("平台未实现")
	}
	var endpoint domain.Endpoint
	for _, e := range d.Endpoints {
		if e.ID == endpointID {
			endpoint = e
		}
	}
	if endpoint.ID == "" {
		return domain.Snapshot{}, fmt.Errorf("端点不存在")
	}
	if _, e := s.liveFor(id); e == nil {
		return domain.Snapshot{}, fmt.Errorf("设备已有连接，请先断开")
	}
	if endpoint.CredentialRef != "" && c.Username == "" {
		c, err = s.secrets.Get(endpoint.CredentialRef)
		if err != nil {
			return domain.Snapshot{}, err
		}
	}
	session, err := s.connector.Open(ctx, d, endpoint, c)
	if err != nil {
		return domain.Snapshot{}, err
	}
	if d.Platform == domain.AutoPlatform {
		platform, err := s.detector.Detect(ctx, session)
		if err != nil {
			session.Close()
			return domain.Snapshot{}, err
		}
		driver = s.drivers[platform]
		if driver == nil {
			session.Close()
			return domain.Snapshot{}, fmt.Errorf("识别出的系统分支尚未注册")
		}
	}
	l := &live{session: session, endpoint: endpoint, driver: driver, epoch: 1, id: domain.ID()}
	snap, err := s.collect(ctx, d, l)
	if err != nil {
		session.Close()
		return snap, err
	}
	s.mu.Lock()
	if s.closing || ctx.Err() != nil {
		s.mu.Unlock()
		session.Close()
		return domain.Snapshot{}, fmt.Errorf("连接已取消或程序正在关闭")
	}
	s.live[id] = l
	s.mu.Unlock()
	return snap, nil
}

func (s *Service) Disconnect(id string) error {
	release, err := s.gate(id)
	if err != nil {
		return err
	}
	defer release()
	s.mu.Lock()
	l := s.live[id]
	delete(s.live, id)
	s.mu.Unlock()
	if l != nil {
		return l.session.Close()
	}
	return nil
}

func (s *Service) Sessions() ([]SessionInfo, error) {
	devices, err := s.Devices()
	if err != nil {
		return nil, err
	}
	out := []SessionInfo{}
	for _, d := range devices {
		s.mu.Lock()
		l := s.live[d.ID]
		info := SessionInfo{DeviceID: d.ID, Capabilities: []domain.Capability{}}
		if m := s.manual[d.ID]; m != nil {
			info.ManualID = m.info.ID
			info.EndpointID = m.info.EndpointID
		}
		if l != nil {
			info.Connected = true
			info.EndpointID = l.endpoint.ID
			info.LatestSnapshotID = l.latest
			info.Capabilities = l.driver.Capabilities(l.identity, l.endpoint.Kind)
		}
		s.mu.Unlock()
		out = append(out, info)
	}
	return out, nil
}
