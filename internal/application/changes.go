package application

import (
	"context"
	"fmt"
	"networkworkbench/internal/domain"
	"strings"
)

func (s *Service) run(ctx context.Context, l *live, driver executionDriver, p domain.Plan, j domain.Job, save bool) {
	// A panic cannot permit automatic retries; preserve the last durable checkpoint.
	defer func() {
		if recover() != nil {
			j.Applied = "unknown"
			s.finish(&j, "recovery_required", fmt.Errorf("内部错误；请核对设备现状"))
		}
	}()
	if err := s.checkpoint(&j, "preflight", -1, "重读身份、运行配置和主备启动状态", "none"); err != nil {
		s.finish(&j, "storage_failed", err)
		return
	}
	d, err := s.Device(p.DeviceID)
	if err != nil {
		s.finish(&j, "not_started", err)
		return
	}
	before, err := s.collectJobSnapshot(ctx, d, l, &j)
	if err != nil {
		s.finish(&j, "not_started", err)
		return
	}
	original, err := s.Snapshot(p.SnapshotID)
	if err != nil {
		s.finish(&j, "not_started", err)
		return
	}
	if !before.Complete || before.Fingerprint != original.Fingerprint || before.Identity != p.Identity {
		s.finish(&j, "stale", fmt.Errorf("身份、配置或启动状态已变化，旧计划失效"))
		return
	}
	caps := l.driver.Capabilities(before.Identity, l.endpoint.Kind)
	for _, required := range p.Required {
		if !hasCapability(caps, required) {
			s.finish(&j, "not_started", fmt.Errorf("执行前能力检查未通过"))
			return
		}
	}
	l.epoch++
	s.invalidateSnapshot(l)
	if p.Kind == "reset" {
		s.runReset(ctx, l, driver.reset, d, p, &j)
		return
	}
	for index, step := range p.Steps {
		if err = ctx.Err(); err != nil {
			s.finish(&j, "interrupted", err)
			return
		}
		if err = s.checkpoint(&j, "applying", index, "即将执行："+step.Purpose, "possible"); err != nil {
			s.finish(&j, "storage_failed", err)
			return
		}
		j.Applied = "unknown"
		resolved := step
		if step.SecretRef != "" {
			secret, e := s.secrets.Get(step.SecretRef)
			if e != nil {
				s.finish(&j, "interrupted", e)
				return
			}
			resolved.Command = strings.ReplaceAll(step.Command, "${secret}", secret.Password)
		}
		_, err = l.session.Execute(ctx, resolved)
		if err != nil {
			s.finish(&j, "interrupted", err)
			return
		}
		j.Applied = "partial"
		if err = s.checkpoint(&j, "applying", index, "已观察："+step.Purpose, "confirmed"); err != nil {
			s.finish(&j, "storage_failed", err)
			return
		}
	}
	j.Applied = "applied"
	if err = s.checkpoint(&j, "verifying", -1, "重新读取并比较配置意图", "confirmed"); err != nil {
		s.finish(&j, "storage_failed", err)
		return
	}
	after, err := s.collectJobSnapshot(ctx, d, l, &j)
	if err != nil {
		j.Verified = "incomplete"
		s.finish(&j, "verification_failed", err)
		return
	}
	j.AfterSnapshotID = after.ID
	if after.Identity != before.Identity || !after.Complete {
		j.Verified = "incomplete"
		s.finish(&j, "verification_failed", fmt.Errorf("验证采集不完整或硬件身份变化"))
		return
	}
	remaining, err := driver.planner.Plan(after, p.Intent)
	if err != nil || len(remaining.Diff) > 0 {
		j.Verified = "failed"
		if err == nil {
			err = fmt.Errorf("读回结果未满足配置意图")
		}
		s.finish(&j, "verification_failed", err)
		return
	}
	j.Verified = "configuration_passed"
	if p.Intent.SSH != nil {
		if err = s.checkpoint(&j, "management_verifying", -1, "建立新的 SSH 会话并核对同一设备身份", "confirmed"); err != nil {
			s.finish(&j, "storage_failed", err)
			return
		}
		if err = s.verifyManagement(ctx, d, l, p.Intent.SSH); err != nil {
			j.Verified = "management_failed"
			s.finish(&j, "verification_failed", err)
			return
		}
		j.Verified = "management_passed"
	}
	if !save {
		s.finish(&j, "applied_unsaved", nil)
		return
	}
	if err = s.checkpoint(&j, "persisting", -1, "保存整个运行配置并读回启动配置", "possible"); err != nil {
		s.finish(&j, "storage_failed", err)
		return
	}
	j.Persisted = "unknown"
	s.invalidateSnapshot(l)
	saved, err := driver.persister.Persist(ctx, l.session, after)
	if err != nil {
		s.finish(&j, "save_uncertain", err)
		return
	}
	j.Persisted = "confirmed"
	j.EvidenceSnapshotIDs = append(j.EvidenceSnapshotIDs, saved.ID)
	if _, err = s.storeSnapshot(d, l, saved); err != nil {
		s.finish(&j, "storage_failed", fmt.Errorf("设备保存已确认，但保存后快照未能归档: %w", err))
		return
	}
	j.AfterSnapshotID = saved.ID
	s.finish(&j, "persisted", nil)
}

func (s *Service) verifyManagement(ctx context.Context, d domain.Device, l *live, i *domain.SSHIntent) error {
	c, err := s.secrets.Get(i.SecretRef)
	if err != nil {
		return err
	}
	c.Username = i.Username
	e := domain.Endpoint{Kind: "ssh", Host: i.ManagementHost, Port: 22, Fingerprint: i.Fingerprint}
	if l.endpoint.Kind == "sim" {
		e.Kind = "sim"
	}
	session, err := s.connector.Open(ctx, d, e, c)
	if err != nil {
		return err
	}
	defer session.Close()
	snap, err := l.driver.Collect(ctx, session, d.ID)
	if err != nil {
		return err
	}
	if d.Identity == nil || snap.Identity != *d.Identity {
		return fmt.Errorf("新 SSH 会话的硬件/系统身份与 Console 不同")
	}
	return nil
}
