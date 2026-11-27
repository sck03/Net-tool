package application

import (
	"context"
	"fmt"
	"io"
	"networkworkbench/internal/ports"
)

func (s *Service) backupOperation(parent context.Context, importing bool, operation func(context.Context, ports.BackupRepository) error) error {
	repo, ok := s.repo.(ports.BackupRepository)
	if !ok {
		return fmt.Errorf("存储不支持流式备份")
	}
	s.mu.Lock()
	_, maintenance := s.gates["maintenance"]
	if s.closing || s.backupBusy || maintenance || importing && (len(s.gates) != 0 || len(s.live) != 0 || len(s.manual) != 0) {
		s.mu.Unlock()
		return fmt.Errorf("备份操作冲突；恢复前请断开全部连接并等待其他操作结束")
	}
	s.backupBusy = true
	if importing {
		s.gates["maintenance"] = struct{}{}
	}
	s.workers.Add(1)
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.backupBusy = false
		if importing {
			delete(s.gates, "maintenance")
		}
		s.mu.Unlock()
		s.workers.Done()
	}()
	ctx, cancel := context.WithCancel(parent)
	stop := context.AfterFunc(s.ctx, cancel)
	defer func() { stop(); cancel() }()
	return operation(ctx, repo)
}

func (s *Service) ExportBackup(ctx context.Context, writer io.Writer, password string) error {
	return s.backupOperation(ctx, false, func(ctx context.Context, repo ports.BackupRepository) error {
		return repo.ExportTo(ctx, writer, password)
	})
}
func (s *Service) ImportBackup(ctx context.Context, reader io.Reader, password string) error {
	return s.backupOperation(ctx, true, func(ctx context.Context, repo ports.BackupRepository) error {
		return repo.ImportFrom(ctx, reader, password)
	})
}
