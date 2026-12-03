package application

import (
	"fmt"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
)

func (s *Service) CreatePlan(device, snapshot string, intent domain.Intent, kind string, credential *domain.Credentials) (domain.Plan, error) {
	if kind != "change" && kind != "reset" {
		return domain.Plan{}, fmt.Errorf("未知计划类型")
	}
	if kind == "reset" && (!intent.Empty() || credential != nil) {
		return domain.Plan{}, fmt.Errorf("清空计划不能包含配置变更或凭据；请在清空后单独创建新开局计划")
	}
	if intent.SSH != nil {
		if credential == nil || intent.SSH.SecretRef != "" {
			return domain.Plan{}, fmt.Errorf("开局需随计划提交新凭据，不能复用秘密引用")
		}
		if err := domain.ValidateBootstrapCredentials(*credential, intent.SSH.Username); err != nil {
			return domain.Plan{}, err
		}
		ssh := *intent.SSH
		ssh.SecretRef = domain.ID()
		intent.SSH = &ssh
	} else if credential != nil {
		return domain.Plan{}, fmt.Errorf("只有 SSH 开局计划可以包含凭据")
	}
	release, err := s.gate(device)
	if err != nil {
		return domain.Plan{}, err
	}
	defer release()
	l, err := s.liveFor(device)
	if err != nil {
		return domain.Plan{}, err
	}
	snap, err := s.repo.SnapshotView(snapshot)
	if err != nil {
		return domain.Plan{}, err
	}
	if snap.DeviceID != device || l.latest != snapshot {
		return domain.Plan{}, fmt.Errorf("请使用当前连接的最新快照")
	}
	var p domain.Plan
	switch kind {
	case "change":
		planner, ok := l.driver.(ports.ChangePlanner)
		if !ok {
			return p, fmt.Errorf("此系统分支仅提供只读采集，尚未实现配置规划")
		}
		p, err = planner.Plan(snap, intent)
	case "reset":
		reset, ok := l.driver.(ports.ResetDriver)
		if !ok {
			return p, fmt.Errorf("此系统分支尚未实现清空与默认状态验证")
		}
		if l.endpoint.Kind != "serial" && l.endpoint.Kind != "sim" {
			return p, fmt.Errorf("自动清空需要现场 Console 接入")
		}
		p, err = reset.Reset(snap)
		if err == nil {
			p.Steps = append(p.Steps, reset.Reboot())
		}
	default:
		return p, fmt.Errorf("未知计划类型")
	}
	if err != nil {
		return p, err
	}
	p.ID = domain.ID()
	p.DeviceID = device
	p.SnapshotID = snapshot
	p.Identity = snap.Identity
	p.ProfileVersion = l.driver.Version()
	p.Epoch = l.epoch
	p.SessionID = l.id
	p.At = domain.Now()
	p.Executable = true
	caps := l.driver.Capabilities(snap.Identity, l.endpoint.Kind)
	for _, required := range p.Required {
		if !hasCapability(caps, required) {
			p.Executable = false
			p.BlockReason = "此型号/完整固件/接入通道尚未实机认证，允许审阅但禁止自动写入"
		}
	}
	p.Seal()
	return p, s.repo.SavePlan(p, credential)
}

func (s *Service) Plan(id string) (domain.Plan, error) {
	var p domain.Plan
	err := s.repo.Get("plan", id, &p)
	return p, err
}

func hasCapability(caps []domain.Capability, id string) bool {
	for _, c := range caps {
		if c.ID == domain.CapabilityID(id) && c.Enabled {
			return true
		}
	}
	return false
}
