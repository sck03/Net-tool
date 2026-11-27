package application

import (
	"context"
	"fmt"
	"networkworkbench/internal/domain"
)

func (s *Service) collect(ctx context.Context, d domain.Device, l *live) (domain.Snapshot, error) {
	s.invalidateSnapshot(l)
	snap, err := l.driver.Collect(ctx, l.session, d.ID)
	if err != nil {
		return snap, err
	}
	return s.storeSnapshot(d, l, snap)
}

// Keep every intermediate observation referenced by its job, including preflight
// and cleared-before-reboot evidence, rather than only the final snapshot.
func (s *Service) collectJobSnapshot(ctx context.Context, d domain.Device, l *live, j *domain.Job) (domain.Snapshot, error) {
	snap, err := s.collect(ctx, d, l)
	if snap.ID != "" {
		j.EvidenceSnapshotIDs = append(j.EvidenceSnapshotIDs, snap.ID)
	}
	return snap, err
}

// Historical evidence remains readable, but cannot authorize a new plan while
// collection or a possibly mutating operation has an uncertain result.
func (s *Service) invalidateSnapshot(l *live) {
	s.mu.Lock()
	l.latest = ""
	s.mu.Unlock()
}

// Used by both collection and verified persistence; only this path publishes a
// planning baseline, after identity checks and durable readback succeed.
func (s *Service) storeSnapshot(d domain.Device, l *live, snap domain.Snapshot) (domain.Snapshot, error) {
	s.identityMu.Lock()
	defer s.identityMu.Unlock()
	if snap.Identity.OS != "" && d.Platform != domain.AutoPlatform && snap.Identity.OS != d.Platform {
		return snap, fmt.Errorf("选择的系统与设备识别结果不一致")
	}
	if d.Identity != nil && d.Identity.Serial != "" {
		if snap.Identity.Serial != d.Identity.Serial || snap.Identity.Model != d.Identity.Model {
			return snap, fmt.Errorf("设备硬件身份与档案不一致，停止自动关联")
		}
	}
	devices, err := s.Devices()
	if err != nil {
		return snap, err
	}
	if snap.Identity.Serial != "" {
		for _, other := range devices {
			if other.ID != d.ID && other.Identity != nil && other.Identity.Serial == snap.Identity.Serial {
				return snap, fmt.Errorf("同一硬件已属于档案 %s，请将 SSH/Console 添加到该档案", other.Name)
			}
		}
	}
	for _, name := range d.ProtectedInterfaces {
		if p, ok := snap.State.Interfaces[name]; ok {
			p.Protected = true
			snap.State.Interfaces[name] = p
		}
	}
	if err = s.repo.Put("snapshot", snap.ID, snap); err != nil {
		return snap, err
	}
	var check domain.Snapshot
	if err = s.repo.Get("snapshot", snap.ID, &check); err != nil {
		return snap, err
	}
	if check.Fingerprint != snap.Fingerprint {
		return snap, fmt.Errorf("快照读回校验失败")
	}
	if snap.Identity.OS != "" {
		d.Identity = &snap.Identity
		if err = s.repo.Put("device", d.ID, d); err != nil {
			return snap, err
		}
	}
	// Publish only after every required write succeeds. A failed collection
	// must never become a planning baseline via Sessions or historical lookup.
	s.mu.Lock()
	l.latest = snap.ID
	l.identity = snap.Identity
	s.mu.Unlock()
	return snap, nil
}

func (s *Service) Collect(ctx context.Context, id string) (domain.Snapshot, error) {
	release, err := s.gate(id)
	if err != nil {
		return domain.Snapshot{}, err
	}
	defer release()
	ctx, cancel := s.operationContext(ctx)
	defer cancel()
	l, err := s.liveFor(id)
	if err != nil {
		return domain.Snapshot{}, err
	}
	d, err := s.Device(id)
	if err != nil {
		return domain.Snapshot{}, err
	}
	if err := ctx.Err(); err != nil {
		return domain.Snapshot{}, err
	}
	l.epoch++
	return s.collect(ctx, d, l)
}

func (s *Service) Snapshot(id string) (domain.Snapshot, error) {
	var snap domain.Snapshot
	err := s.repo.Get("snapshot", id, &snap)
	return snap, err
}

func (s *Service) Snapshots(device, cursor string) (domain.Page[domain.SnapshotSummary], error) {
	return historyPage[domain.SnapshotSummary](s.repo, "snapshot", device, cursor)
}
