package application

import (
	"networkworkbench/internal/domain"
	"time"
)

// Keep the original result separate from the transient storage failure so a
// successful retry does not permanently turn a successful device job into an error.
type pendingJobResult struct {
	job     domain.Job
	failure string
}

func (p pendingJobResult) view() domain.Job {
	j := p.job
	j.RecordPending = true
	if j.Error != "" {
		j.Error += "；"
	}
	j.Error += "最终记录写入失败：" + p.failure
	j.Recovery = "当前结果仅在内存中。最后持久检查点保留，重启后必须核对设备，禁止自动重放。"
	return j
}

// A single worker wakes only for failed final writes. No idle polling or
// goroutine per job, and shutdown interrupts the backoff before its final flush.
func (s *Service) retryJobResultLoop() {
	defer s.workers.Done()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-s.resultWake:
		}
		for delay := 2 * time.Second; ; delay = min(delay*2, 30*time.Second) {
			s.mu.Lock()
			pending := len(s.volatile) != 0
			s.mu.Unlock()
			if !pending {
				break
			}
			timer := time.NewTimer(delay)
			select {
			case <-s.ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			s.retryJobResults(false)
		}
	}
}

// Background/maintenance requests retry a bounded batch, at most once per two seconds.
// The gate keeps maintenance/import from reclaiming evidence during the commit.
func (s *Service) retryJobResults(force bool) {
	s.mu.Lock()
	_, maintenance := s.gates["maintenance"]
	_, retrying := s.gates["job-results"]
	if s.closing || s.backupBusy || maintenance || retrying || len(s.volatile) == 0 || !force && time.Now().Before(s.nextResultRetry) {
		s.mu.Unlock()
		return
	}
	s.nextResultRetry = time.Now().Add(2 * time.Second)
	s.gates["job-results"] = struct{}{}
	s.workers.Add(1)
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.gates, "job-results")
		s.mu.Unlock()
		s.workers.Done()
	}()
	s.flushJobResults(16)
}

// Shutdown calls this after workers drain. Never drop the only copy on failure.
func (s *Service) flushJobResults(limit int) {
	s.mu.Lock()
	capacity := len(s.volatile)
	if limit > 0 {
		capacity = min(capacity, limit)
	}
	batch := make([]pendingJobResult, 0, capacity)
	for _, pending := range s.volatile {
		batch = append(batch, pending)
		if limit > 0 && len(batch) == limit {
			break
		}
	}
	s.mu.Unlock()
	for _, pending := range batch {
		s.resultsMu.Lock()
		err := s.repo.SaveJob(pending.job)
		s.mu.Lock()
		if err == nil {
			delete(s.volatile, pending.job.ID)
		} else {
			pending.failure = err.Error()
			s.volatile[pending.job.ID] = pending
		}
		s.mu.Unlock()
		s.resultsMu.Unlock()
	}
}
