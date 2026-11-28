package application

import (
	"context"
	"fmt"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"slices"
	"strings"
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
	releaseSlot, err := s.reserveConnection()
	if err != nil {
		return domain.Snapshot{}, err
	}
	defer func() {
		if releaseSlot != nil {
			releaseSlot()
		}
	}()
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
	// Publish the live session and release the pending reservation atomically.
	s.connecting--
	s.mu.Unlock()
	releaseSlot = nil
	return snap, nil
}

// Count pending opens as well as live sessions; navigation never closes a lease.
func (s *Service) reserveConnection() (func(), error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id := range s.live {
		s.liveLocked(id)
	}
	if s.closing {
		return nil, fmt.Errorf("程序正在关闭")
	}
	if len(s.live)+s.connecting >= domain.MaxConnections {
		return nil, fmt.Errorf("最多同时保留 %d 个自动连接（含连接中），请先断开一个设备", domain.MaxConnections)
	}
	s.connecting++
	return func() {
		s.mu.Lock()
		s.connecting--
		s.mu.Unlock()
	}, nil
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
	type view struct {
		info      SessionInfo
		driver    ports.Driver
		identity  domain.Identity
		transport string
	}
	s.mu.Lock()
	ids := make([]string, 0, len(s.live)+len(s.manual))
	for id := range s.live {
		ids = append(ids, id)
	}
	for id := range s.manual {
		if s.live[id] == nil {
			ids = append(ids, id)
		}
	}
	views := make([]view, 0, len(ids))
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
		}
		if info.Connected || info.ManualID != "" {
			v := view{info: info}
			if l != nil {
				v.driver, v.identity, v.transport = l.driver, l.identity, l.endpoint.Kind
			}
			views = append(views, v)
		}
	}
	s.mu.Unlock()
	slices.SortFunc(views, func(a, b view) int { return strings.Compare(a.info.DeviceID, b.info.DeviceID) })
	out := make([]SessionInfo, 0, len(views))
	for _, v := range views {
		if v.driver != nil {
			v.info.Capabilities = v.driver.Capabilities(v.identity, v.transport)
		}
		out = append(out, v.info)
	}
	return out, nil
}
