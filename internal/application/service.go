// Package application orchestrates use cases through ports. It has no vendor or UI imports.
package application

import (
	"context"
	"fmt"
	"maps"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"sync"
	"time"
)

type live struct {
	session  ports.Session
	endpoint domain.Endpoint
	driver   ports.Driver
	epoch    int
	latest   string
	id       string
	identity domain.Identity
}
type Service struct {
	repo            ports.Repository
	secrets         ports.Secrets
	connector       ports.Connector
	drivers         map[string]ports.Driver
	detector        ports.PlatformDetector
	mu              sync.Mutex
	resultsMu       sync.RWMutex // Final persistence and volatile overlays form one read view.
	volatile        map[string]pendingJobResult
	nextResultRetry time.Time
	resultWake      chan struct{}
	live            map[string]*live
	connecting      int
	manual          map[string]*manualLive
	terminalSlots   int
	gates           map[string]struct{}
	cancels         map[string]context.CancelFunc
	ctx             context.Context
	cancel          context.CancelFunc
	workers         sync.WaitGroup
	closing         bool
	backupBusy      bool
	closeOnce       sync.Once
}

type Option func(*Service)

func WithPlatformDetector(detector ports.PlatformDetector) Option {
	return func(s *Service) { s.detector = detector }
}

func New(repo ports.Repository, secrets ports.Secrets, connector ports.Connector, drivers map[string]ports.Driver, options ...Option) *Service {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Service{
		repo: repo, secrets: secrets, connector: connector,
		drivers: maps.Clone(drivers),
		live:    map[string]*live{}, gates: map[string]struct{}{},
		manual:  map[string]*manualLive{},
		cancels: map[string]context.CancelFunc{}, volatile: map[string]pendingJobResult{},
		ctx: ctx, cancel: cancel,
		resultWake: make(chan struct{}, 1),
	}
	for _, option := range options {
		option(s)
	}
	s.workers.Add(1)
	go s.retryJobResultLoop()
	return s
}

func (s *Service) gate(id string) (func(), error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closing {
		return nil, fmt.Errorf("程序正在关闭")
	}
	if _, busy := s.gates["maintenance"]; busy {
		return nil, fmt.Errorf("正在整理本地数据，请稍后重试")
	}
	if _, busy := s.gates[id]; busy {
		return nil, fmt.Errorf("设备正在执行另一项操作，请等待完成或取消作业")
	}
	s.gates[id] = struct{}{}
	s.workers.Add(1)
	return func() {
		s.mu.Lock()
		delete(s.gates, id)
		s.mu.Unlock()
		s.workers.Done()
	}, nil
}

func (s *Service) liveFor(id string) (*live, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.liveLocked(id)
	if l == nil {
		return nil, fmt.Errorf("请先连接设备")
	}
	return l, nil
}

// Caller holds mu. A dead lease cannot authorize a snapshot or plan.
func (s *Service) liveLocked(id string) *live {
	l := s.live[id]
	if l != nil {
		if state, ok := l.session.(ports.SessionState); ok && state.Closed() {
			delete(s.live, id)
			return nil
		}
	}
	return l
}

func (s *Service) Close() {
	s.closeOnce.Do(func() {
		s.mu.Lock()
		s.closing = true
		s.cancel()
		manualIDs := make([]string, 0, len(s.manual))
		for _, m := range s.manual {
			manualIDs = append(manualIDs, m.info.ID)
		}
		s.mu.Unlock()
		// Long-lived terminal leases must close before waiting for all gates.
		for _, id := range manualIDs {
			s.CloseTerminal(id)
		}
		// Gates account for foreground operations and transfer ownership to jobs.
		s.workers.Wait()
		s.flushJobResults(0)
		s.mu.Lock()
		sessions := s.live
		s.live = map[string]*live{}
		s.mu.Unlock()
		for _, l := range sessions {
			l.session.Close()
		}
	})
}

func (s *Service) operationContext(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(parent, 2*time.Minute)
	stop := context.AfterFunc(s.ctx, cancel)
	return ctx, func() { stop(); cancel() }
}
