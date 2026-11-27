package application

import (
	"fmt"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
)

func (s *Service) StorageStats() (domain.StorageStats, error) {
	repo, ok := s.repo.(ports.MaintenanceRepository)
	if !ok {
		return domain.StorageStats{}, fmt.Errorf("存储不支持空间统计")
	}
	return repo.StorageStats()
}

func (s *Service) MaintainStorage() (domain.MaintenanceResult, error) {
	repo, ok := s.repo.(ports.MaintenanceRepository)
	if !ok {
		return domain.MaintenanceResult{}, fmt.Errorf("存储不支持数据维护")
	}
	s.mu.Lock()
	if s.closing || s.backupBusy || len(s.gates) != 0 {
		s.mu.Unlock()
		return domain.MaintenanceResult{}, fmt.Errorf("请等待当前操作结束并关闭手工终端后再清理")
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
		snapshots = append(snapshots, job.AfterSnapshotID)
		snapshots = append(snapshots, job.EvidenceSnapshotIDs...)
	}
	s.mu.Unlock()
	defer func() { s.mu.Lock(); delete(s.gates, "maintenance"); s.mu.Unlock(); s.workers.Done() }()
	ctx, cancel := s.operationContext(s.ctx)
	defer cancel()
	return repo.Maintain(ctx, snapshots, sessions)
}
