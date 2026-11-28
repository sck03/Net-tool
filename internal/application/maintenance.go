package application

import (
	"context"
	"fmt"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"time"
)

func (s *Service) StorageStats(parent context.Context) (domain.StorageStats, error) {
	repo, ok := s.repo.(ports.MaintenanceRepository)
	if !ok {
		return domain.StorageStats{}, fmt.Errorf("存储不支持空间统计")
	}
	ctx, cancel := s.operationContext(parent)
	defer cancel()
	query, stop := context.WithTimeout(ctx, 15*time.Second)
	defer stop()
	return repo.StorageStats(query)
}

func (s *Service) MaintainStorage() (result domain.MaintenanceResult, err error) {
	s.retryJobResults(true)
	err = s.withMaintenance(func(ctx context.Context, repo ports.MaintenanceRepository, snapshots, sessions []string) error {
		var err error
		result, err = repo.Maintain(ctx, snapshots, sessions)
		return err
	})
	return
}

func (s *Service) PreviewMaintenance() (result domain.MaintenancePreview, err error) {
	err = s.withMaintenance(func(ctx context.Context, repo ports.MaintenanceRepository, snapshots, sessions []string) error {
		var err error
		result, err = repo.PreviewMaintenance(ctx, snapshots, sessions)
		return err
	})
	return
}

func (s *Service) withMaintenance(action func(context.Context, ports.MaintenanceRepository, []string, []string) error) error {
	repo, ok := s.repo.(ports.MaintenanceRepository)
	if !ok {
		return fmt.Errorf("存储不支持数据维护")
	}
	s.mu.Lock()
	if s.closing || s.backupBusy || len(s.gates) != 0 {
		s.mu.Unlock()
		return fmt.Errorf("请等待当前操作结束并关闭手工终端后再清理")
	}
	s.gates["maintenance"] = struct{}{}
	s.workers.Add(1)
	var snapshots, sessions []string
	for id := range s.live {
		if l := s.liveLocked(id); l != nil {
			snapshots = append(snapshots, l.latest)
			sessions = append(sessions, l.id)
		}
	}
	for _, job := range s.volatile {
		snapshots = append(snapshots, job.job.AfterSnapshotID)
		snapshots = append(snapshots, job.job.EvidenceSnapshotIDs...)
	}
	s.mu.Unlock()
	defer func() { s.mu.Lock(); delete(s.gates, "maintenance"); s.mu.Unlock(); s.workers.Done() }()
	ctx, cancel := s.operationContext(s.ctx)
	defer cancel()
	return action(ctx, repo, snapshots, sessions)
}
