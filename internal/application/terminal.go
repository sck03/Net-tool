package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
)

type manualLive struct {
	info        domain.TerminalInfo
	session     ports.InteractiveSession
	release     func()
	releaseSlot func()
	once        sync.Once
	releaseOnce sync.Once
	client      sync.RWMutex
	epoch       uint64
	clientID    string
	done        chan struct{}
}

func (s *Service) OpenTerminal(ctx context.Context, id, endpointID string, credentials domain.Credentials, cols, rows int, settings *domain.SSHConnectionSettings) (domain.TerminalInfo, error) {
	if !domain.ValidTerminalSize(cols, rows) {
		return domain.TerminalInfo{}, fmt.Errorf("终端尺寸超出范围")
	}
	connector, ok := s.connector.(ports.TerminalConnector)
	if !ok {
		return domain.TerminalInfo{}, fmt.Errorf("此连接器未实现手工终端")
	}
	// Match the inventory -> device lock order used by connection settings.
	var unlockInventory func()
	if settings != nil {
		var err error
		unlockInventory, err = s.gate("inventory")
		if err != nil {
			return domain.TerminalInfo{}, err
		}
		defer func() {
			if unlockInventory != nil {
				unlockInventory()
			}
		}()
	}
	release, err := s.gate(id)
	if err != nil {
		return domain.TerminalInfo{}, err
	}
	// The device gate can only be reacquired after an old stream ended. Reclaim
	// that transcript before replacing it so capacity always has a visible owner.
	s.mu.Lock()
	ended := s.manual[id]
	s.mu.Unlock()
	if ended != nil {
		s.closeTerminal(ended)
	}
	transferred := false
	s.mu.Lock()
	if s.terminalSlots >= domain.MaxTerminalSessions {
		s.mu.Unlock()
		release()
		return domain.TerminalInfo{}, fmt.Errorf("最多同时保留 %d 个手工终端（含连接中和待关闭会话），请先关闭一个终端", domain.MaxTerminalSessions)
	}
	s.terminalSlots++
	s.mu.Unlock()
	releaseSlot := func() {
		s.mu.Lock()
		s.terminalSlots--
		s.mu.Unlock()
	}
	defer func() {
		if !transferred {
			releaseSlot()
			release()
		}
	}()
	ctx, cancel := s.operationContext(ctx)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return domain.TerminalInfo{}, err
	}
	d, err := s.Device(id)
	if err != nil {
		return domain.TerminalInfo{}, err
	}
	endpoint, credentials, err := s.resolveConnection(d, endpointID, credentials)
	if err != nil {
		return domain.TerminalInfo{}, err
	}
	if settings != nil {
		if endpoint.Kind != "ssh" {
			return domain.TerminalInfo{}, fmt.Errorf("仅 SSH 端点支持连接设置")
		}
		endpoint.Fingerprint, endpoint.LegacySSH = settings.Fingerprint, settings.LegacySSH
	}
	if endpoint.Kind == "ssh" && endpoint.Fingerprint == "" {
		return domain.TerminalInfo{}, fmt.Errorf("请先获取并核对 SSH 主机指纹")
	}
	if validator, ok := s.connector.(ports.ConnectionValidator); ok {
		if err := validator.ValidateConnection(endpoint, credentials); err != nil {
			return domain.TerminalInfo{}, err
		}
	}
	if settings != nil {
		var saved *domain.Credentials
		if settings.SaveCredentials {
			saved = &credentials
		}
		d, err = s.storeSSHConnection(d, endpointID, sshSettings(settings.Fingerprint, settings.LegacySSH, saved))
		if err != nil {
			return domain.TerminalInfo{}, err
		}
		endpoint, _, err = s.resolveConnection(d, endpointID, credentials)
		if err != nil {
			return domain.TerminalInfo{}, err
		}
		unlockInventory()
		unlockInventory = nil
	}
	if err := ctx.Err(); err != nil {
		return domain.TerminalInfo{}, err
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
	m := &manualLive{info: info, session: session, release: release, releaseSlot: releaseSlot, done: make(chan struct{})}
	s.manual[id] = m
	transferred = true
	s.workers.Add(1)
	s.mu.Unlock()
	go s.watchTerminal(m)
	return info, nil
}

// Release device ownership as soon as the stream ends. Retain its bounded tail
// briefly for the renderer, then reclaim it even if the frontend disappeared.
func (s *Service) watchTerminal(m *manualLive) {
	defer s.workers.Done()
	<-m.session.Done()
	m.session.Close() // Wait for transport teardown before releasing ownership.
	m.releaseOnce.Do(m.release)
	timer := time.NewTimer(30 * time.Second)
	defer timer.Stop()
	select {
	case <-s.ctx.Done():
	case <-m.done:
		return
	case <-timer.C:
	}
	s.closeTerminal(m)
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

func (s *Service) AttachTerminal(id, clientID string, recoverOnly bool) (domain.TerminalAttachment, error) {
	if clientID == "" || len(clientID) > 128 {
		return domain.TerminalAttachment{}, fmt.Errorf("终端界面标识无效")
	}
	m, err := s.terminal(id)
	if err != nil {
		return domain.TerminalAttachment{}, err
	}
	m.client.Lock() // Existing writes/resize finish or hit the transport deadline.
	defer m.client.Unlock()
	// Recovering a lost reply must never take ownership from a newer screen.
	if recoverOnly && m.epoch != 0 && m.clientID != clientID {
		return domain.TerminalAttachment{}, fmt.Errorf("终端已由新界面接管，无法恢复旧界面的挂接")
	}
	if m.clientID != clientID {
		m.epoch++
		m.clientID = clientID
	}
	cursor, sequence := m.session.Position()
	return domain.TerminalAttachment{Epoch: m.epoch, Cursor: cursor, Sequence: sequence}, nil
}

func (m *manualLive) checkClient(epoch uint64) error {
	if epoch == 0 || epoch != m.epoch {
		return fmt.Errorf("终端已由新界面接管，旧界面不能继续读写")
	}
	return nil
}

func (s *Service) ReadTerminal(id string, epoch, cursor uint64) (domain.TerminalOutput, error) {
	m, err := s.terminal(id)
	if err != nil {
		return domain.TerminalOutput{}, err
	}
	m.client.RLock()
	defer m.client.RUnlock()
	if err := m.checkClient(epoch); err != nil {
		return domain.TerminalOutput{}, err
	}
	return m.session.Read(cursor)
}

func (s *Service) WriteTerminal(ctx context.Context, id string, epoch, sequence uint64, data []byte) error {
	m, err := s.terminal(id)
	if err != nil {
		return err
	}
	m.client.RLock()
	defer m.client.RUnlock()
	if err := m.checkClient(epoch); err != nil {
		return err
	}
	return m.session.Write(ctx, sequence, data)
}

func (s *Service) ResizeTerminal(ctx context.Context, id string, epoch uint64, cols, rows int) error {
	m, err := s.terminal(id)
	if err != nil {
		return err
	}
	m.client.RLock()
	defer m.client.RUnlock()
	if err := m.checkClient(epoch); err != nil {
		return err
	}
	return m.session.Resize(ctx, cols, rows)
}

func (s *Service) CloseAttachedTerminal(id string, epoch uint64) error {
	m, err := s.terminal(id)
	if err != nil {
		return nil
	}
	m.client.RLock()
	defer m.client.RUnlock()
	if err := m.checkClient(epoch); err != nil {
		return err
	}
	s.closeTerminal(m)
	return nil
}

func (s *Service) CloseTerminal(id string) error {
	m, err := s.terminal(id)
	if err != nil {
		return nil
	} // Closing an old ID must never close its replacement.
	s.closeTerminal(m)
	return nil
}

func (s *Service) closeTerminal(m *manualLive) {
	m.once.Do(func() {
		m.session.Close()
		s.mu.Lock()
		if s.manual[m.info.DeviceID] == m {
			delete(s.manual, m.info.DeviceID)
		}
		s.mu.Unlock()
		m.releaseOnce.Do(m.release)
		m.releaseSlot()
		close(m.done)
	})
}
