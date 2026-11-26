package application

import (
	"context"
	"fmt"
	"sync"

	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
)

type manualLive struct {
	info    domain.TerminalInfo
	session ports.InteractiveSession
	release func()
	once    sync.Once
}

func (s *Service) OpenTerminal(ctx context.Context, id, endpointID string, credentials domain.Credentials, cols, rows int) (domain.TerminalInfo, error) {
	if !domain.ValidTerminalSize(cols, rows) {
		return domain.TerminalInfo{}, fmt.Errorf("终端尺寸超出范围")
	}
	connector, ok := s.connector.(ports.TerminalConnector)
	if !ok {
		return domain.TerminalInfo{}, fmt.Errorf("此连接器未实现手工终端")
	}
	release, err := s.gate(id)
	if err != nil {
		return domain.TerminalInfo{}, err
	}
	transferred := false
	defer func() {
		if !transferred {
			release()
		}
	}()
	ctx, cancel := s.operationContext(ctx)
	defer cancel()
	d, err := s.Device(id)
	if err != nil {
		return domain.TerminalInfo{}, err
	}
	var endpoint domain.Endpoint
	for _, e := range d.Endpoints {
		if e.ID == endpointID {
			endpoint = e
			break
		}
	}
	if endpoint.ID == "" {
		return domain.TerminalInfo{}, fmt.Errorf("端点不存在")
	}
	if endpoint.CredentialRef != "" && credentials.Username == "" {
		credentials, err = s.secrets.Get(endpoint.CredentialRef)
		if err != nil {
			return domain.TerminalInfo{}, err
		}
	}
	// Taking over is an explicit user action. Never share a stream/read loop.
	s.mu.Lock()
	previous := s.live[id]
	delete(s.live, id)
	s.mu.Unlock()
	if previous != nil {
		previous.session.Close()
	}
	session, err := connector.OpenTerminal(ctx, d, endpoint, credentials, cols, rows)
	if err != nil {
		return domain.TerminalInfo{}, err
	}
	info := domain.TerminalInfo{ID: domain.ID(), DeviceID: id, EndpointID: endpointID}
	s.mu.Lock()
	if s.closing || ctx.Err() != nil {
		s.mu.Unlock()
		session.Close()
		return domain.TerminalInfo{}, fmt.Errorf("终端连接已取消或程序正在关闭")
	}
	s.manual[id] = &manualLive{info: info, session: session, release: release}
	transferred = true
	s.mu.Unlock()
	return info, nil
}

func (s *Service) terminal(id string) (*manualLive, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range s.manual {
		if m.info.ID == id {
			return m, nil
		}
	}
	return nil, fmt.Errorf("手工会话已关闭或标识已过期")
}

func (s *Service) ReadTerminal(id string, cursor uint64) (domain.TerminalOutput, error) {
	m, err := s.terminal(id)
	if err != nil {
		return domain.TerminalOutput{}, err
	}
	return m.session.Read(cursor)
}

func (s *Service) WriteTerminal(ctx context.Context, id string, sequence uint64, data []byte) error {
	m, err := s.terminal(id)
	if err != nil {
		return err
	}
	return m.session.Write(ctx, sequence, data)
}

func (s *Service) ResizeTerminal(ctx context.Context, id string, cols, rows int) error {
	m, err := s.terminal(id)
	if err != nil {
		return err
	}
	return m.session.Resize(ctx, cols, rows)
}

func (s *Service) CloseTerminal(id string) error {
	m, err := s.terminal(id)
	if err != nil {
		return nil
	} // Closing an old ID must never close its replacement.
	m.once.Do(func() {
		m.session.Close()
		s.mu.Lock()
		delete(s.manual, m.info.DeviceID)
		s.mu.Unlock()
		m.release()
	})
	return nil
}
