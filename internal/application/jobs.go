package application

import (
	"context"
	"errors"
	"fmt"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"time"
)

func (s *Service) Execute(planID, digest, requestID string, save bool) (domain.Job, error) {
	if requestID == "" || len(requestID) > 128 {
		return domain.Job{}, fmt.Errorf("请求编号无效")
	}
	p, err := s.Plan(planID)
	if err != nil {
		return domain.Job{}, err
	}
	if !p.ValidDigest(digest) {
		return domain.Job{}, fmt.Errorf("计划摘要不一致，请重新审阅")
	}
	if !p.Executable {
		return domain.Job{}, fmt.Errorf("%s", p.BlockReason)
	}
	if p.Kind == "reset" && save {
		return domain.Job{}, fmt.Errorf("重置不能进入普通保存路径")
	}
	// Idempotent retrieval works while a job owns the device lock.
	id, err := s.repo.ClaimedJob(requestID)
	if err == nil {
		j, err := s.JobStatus(id)
		if err != nil {
			return domain.Job{}, err
		}
		if j.PlanID != planID || j.SaveRequested != save {
			return domain.Job{}, fmt.Errorf("请求编号已用于另一计划或保存选项")
		}
		return j, nil
	}
	if !errors.Is(err, ports.ErrNotFound) {
		return domain.Job{}, err
	}
	release, err := s.gate(p.DeviceID)
	if err != nil {
		return domain.Job{}, err
	}
	l, err := s.liveFor(p.DeviceID)
	if err != nil {
		release()
		return domain.Job{}, err
	}
	if l.epoch != p.Epoch || l.id != p.SessionID || l.driver.Version() != p.ProfileVersion {
		release()
		return domain.Job{}, fmt.Errorf("连接或适配版本已变化，请重新规划")
	}
	driver, err := executionSupport(l.driver, p.Kind, save)
	if err != nil {
		release()
		return domain.Job{}, err
	}
	if save {
		if !hasCapability(l.driver.Capabilities(p.Identity, l.endpoint.Kind), "config.persist") {
			release()
			return domain.Job{}, fmt.Errorf("保存能力未认证")
		}
	}
	j := domain.Job{ID: domain.ID(), PlanID: p.ID, DeviceID: p.DeviceID, RequestID: requestID, Kind: p.Kind, At: domain.Now(), Status: "queued", Applied: "not_started", Verified: "not_checked", Persisted: "not_requested", Events: []domain.Event{}}
	j.SaveRequested = save
	if save {
		j.Persisted = "not_attempted"
	}
	id, err = s.repo.Claim(j)
	if err != nil {
		release()
		return j, err
	}
	if id != j.ID {
		release()
		claimed, err := s.JobStatus(id)
		if err == nil && claimed.SaveRequested != save {
			return domain.Job{}, fmt.Errorf("请求编号已用于另一保存选项")
		}
		return claimed, err
	}
	ctx, cancel := context.WithTimeout(s.ctx, 10*time.Minute)
	s.mu.Lock()
	if s.closing {
		s.mu.Unlock()
		cancel()
		s.finish(&j, "not_started", fmt.Errorf("程序正在关闭"))
		release()
		return j, nil
	}
	s.cancels[j.ID] = cancel
	s.mu.Unlock()
	go func() {
		defer cancel()
		defer release()
		defer func() { s.mu.Lock(); delete(s.cancels, j.ID); s.mu.Unlock() }()
		s.run(ctx, l, driver, p, j, save)
	}()
	return j, nil
}

func (s *Service) checkpoint(j *domain.Job, stage domain.JobStatus, step int, message, effect string) error {
	j.Event(stage, step, message, effect)
	err := s.repo.SaveJob(*j)
	if err == nil {
		j.Events = nil
	}
	return err
}

func (s *Service) finish(j *domain.Job, status domain.JobStatus, err error) {
	s.resultsMu.Lock()
	defer s.resultsMu.Unlock()
	j.Status = status
	j.FinishedAt = domain.Now()
	if err != nil {
		j.Error = err.Error()
		j.Recovery = "重新连接并读取实际配置，按已完成步骤核对差异；不要直接重试写入。配置备份不等于整机恢复包。"
	}
	if e := s.repo.SaveJob(*j); e != nil {
		// Surface the failure immediately without pretending this final state is durable.
		pending := pendingJobResult{job: *j, failure: e.Error()}
		s.mu.Lock()
		s.volatile[j.ID] = pending
		s.mu.Unlock()
		select {
		case s.resultWake <- struct{}{}:
		default:
		}
		*j = pending.view()
	}
}

func (s *Service) Jobs(device, cursor string) (domain.Page[domain.Job], error) {
	s.resultsMu.RLock()
	defer s.resultsMu.RUnlock()
	page, err := historyPage[domain.Job](s.repo, "job", device, cursor)
	if err != nil {
		return page, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, j := range page.Items {
		if live, ok := s.volatile[j.ID]; ok {
			page.Items[i] = live.view()
			page.Items[i].Events = nil
		}
	}
	return page, nil
}

// Status polls and history never load the event stream.
func (s *Service) JobStatus(id string) (domain.Job, error) {
	s.resultsMu.RLock()
	defer s.resultsMu.RUnlock()
	s.mu.Lock()
	live, ok := s.volatile[id]
	s.mu.Unlock()
	if ok {
		job := live.view()
		job.Events = nil
		return job, nil
	}
	return s.repo.JobStatus(id)
}

func (s *Service) Cancel(id string) error {
	s.mu.Lock()
	cancel := s.cancels[id]
	s.mu.Unlock()
	if cancel == nil {
		return fmt.Errorf("作业已结束或不存在")
	}
	cancel()
	return nil
}

func (s *Service) JobEvents(id string, after int) (domain.EventPage, error) {
	s.resultsMu.RLock()
	defer s.resultsMu.RUnlock()
	const limit = 50
	page, err := s.repo.JobEvents(id, after, limit)
	if err != nil {
		return page, err
	}
	s.mu.Lock()
	live, ok := s.volatile[id]
	s.mu.Unlock()
	if !ok {
		return page, nil
	}
	page.Total = live.job.EventCount
	for _, event := range live.job.Events {
		if event.Sequence <= page.Next {
			continue
		}
		if len(page.Items) == limit {
			break
		}
		if event.Sequence != page.Next+1 {
			return page, fmt.Errorf("作业事件不完整")
		}
		page.Items = append(page.Items, event)
		page.Next = event.Sequence
	}
	return page, nil
}
