package application

import (
	"context"
	"fmt"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
)

func (s *Service) runReset(ctx context.Context, l *live, reset ports.ResetDriver, d domain.Device, p domain.Plan, j *domain.Job) {
	if l.endpoint.Kind != "serial" && l.endpoint.Kind != "sim" {
		s.finish(j, "not_started", fmt.Errorf("清空仅允许 Console"))
		return
	}
	steps := p.Steps
	if len(steps) == 0 {
		s.finish(j, "not_started", fmt.Errorf("重置计划无重启步骤"))
		return
	}
	for index, step := range steps[:len(steps)-1] {
		if err := ctx.Err(); err != nil {
			s.finish(j, "recovery_required", err)
			return
		}
		if err := s.checkpoint(j, "clearing_startup", index, step.Purpose, "possible"); err != nil {
			s.finish(j, "storage_failed", err)
			return
		}
		j.Applied = "unknown"
		if _, err := l.session.Execute(ctx, step); err != nil {
			s.finish(j, "recovery_required", err)
			return
		}
		j.Applied = "partial"
		if err := s.checkpoint(j, "clearing_startup", index, "已观察："+step.Purpose, "confirmed"); err != nil {
			s.finish(j, "storage_failed", err)
			return
		}
	}
	cleared, err := s.collectJobSnapshot(ctx, d, l, j)
	if err != nil {
		s.finish(j, "recovery_required", err)
		return
	}
	if !cleared.Complete || cleared.Main.Status != "absent" || cleared.Backup.Status != "absent" {
		s.finish(j, "recovery_required", fmt.Errorf("主备启动配置未确认清空；不执行重启"))
		return
	}
	if err = ctx.Err(); err != nil {
		s.finish(j, "startup_cleared", err)
		return
	}
	if err = s.checkpoint(j, "rebooting", len(steps)-1, "拒绝保存旧配置并重启", "possible"); err != nil {
		s.finish(j, "storage_failed", err)
		return
	}
	j.Applied = "unknown"
	s.invalidateSnapshot(l)
	if _, err = l.session.Execute(ctx, steps[len(steps)-1]); err != nil {
		s.finish(j, "recovery_required", fmt.Errorf("重启结果未知，请重新连接 Console 验证默认状态"))
		return
	}
	if err = s.checkpoint(j, "reidentifying", -1, "核对硬件身份与默认配置", "possible"); err != nil {
		s.finish(j, "storage_failed", err)
		return
	}
	after, err := s.collectJobSnapshot(ctx, d, l, j)
	if err != nil {
		s.finish(j, "recovery_required", err)
		return
	}
	j.AfterSnapshotID = after.ID
	if after.Identity != p.Identity {
		s.finish(j, "recovery_required", fmt.Errorf("重启后硬件/固件身份变化"))
		return
	}
	if err = reset.CheckDefault(after); err != nil {
		s.finish(j, "recovery_required", err)
		return
	}
	j.Applied = "startup_cleared_and_rebooted"
	j.Verified = "default_verified"
	j.Recovery = "默认状态已核对。使用此新快照填写开局表单，审阅新计划，验证 SSH 后保存。"
	s.finish(j, "awaiting_bootstrap", nil)
}
