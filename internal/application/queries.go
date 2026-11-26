package application

import (
	"context"
	"fmt"
	"slices"

	"networkworkbench/internal/domain"
)

// RunQuery executes one bounded, allowlisted query.
// Interactive byte-stream sessions must use a separate contract.
func (s *Service) RunQuery(ctx context.Context, id, command string) (string, error) {
	release, err := s.gate(id)
	if err != nil {
		return "", err
	}
	defer release()
	ctx, cancel := s.operationContext(ctx)
	defer cancel()
	l, err := s.liveFor(id)
	if err != nil {
		return "", err
	}
	if !slices.Contains(l.driver.ReadCommands(), command) {
		return "", fmt.Errorf("查询面板只提供已列出的只读命令，不支持自由输入")
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	// Once execution starts, even an error cannot prove the baseline is current.
	l.epoch++
	s.invalidateSnapshot(l)
	return l.session.Execute(ctx, domain.Step{Command: command, Effect: "none", Purpose: "设备只读查询"})
}

func (s *Service) ReadCommands(id string) ([]string, error) {
	d, err := s.Device(id)
	if err != nil {
		return nil, err
	}
	platform := d.Platform
	if platform == domain.AutoPlatform {
		if d.Identity == nil {
			return []string{}, nil
		}
		platform = d.Identity.OS
	}
	driver := s.drivers[platform]
	if driver == nil {
		return nil, fmt.Errorf("系统分支尚未注册")
	}
	return slices.Clone(driver.ReadCommands()), nil
}
