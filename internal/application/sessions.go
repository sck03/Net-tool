package application

import (
	"context"
	"fmt"
	"networkworkbench/internal/domain"
	"slices"
)

type SessionInfo struct {
	DeviceID         string              `json:"deviceId"`
	Connected        bool                `json:"connected"`
	ManualID         string              `json:"manualId,omitempty"`
	ManualClosed     bool                `json:"manualClosed"`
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
	endpoint, c, err := s.resolveConnection(d, endpointID, c)
	if err != nil {
		return domain.Snapshot{}, err
	}
	if _, e := s.liveFor(id); e == nil {
		return domain.Snapshot{}, fmt.Errorf("设备已有连接，请先断开")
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
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := make([]string, 0, len(s.live)+len(s.manual))
	for id := range s.live {
		ids = append(ids, id)
	}
	for id := range s.manual {
		if s.live[id] == nil {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	out := []SessionInfo{}
	for _, id := range ids {
		l := s.liveLocked(id)
		info := SessionInfo{DeviceID: id, Capabilities: []domain.Capability{}}
		if m := s.manual[id]; m != nil {
			info.ManualID = m.info.ID
			info.EndpointID = m.info.EndpointID
			select {
			case <-m.session.Done():
				info.ManualClosed = true
			default:
			}
		}
		if l != nil {
			info.Connected = true
			info.EndpointID = l.endpoint.ID
			info.LatestSnapshotID = l.latest
			info.Capabilities = l.driver.Capabilities(l.identity, l.endpoint.Kind)
		}
		if info.Connected || info.ManualID != "" {
			out = append(out, info)
		}
	}
	return out, nil
}
