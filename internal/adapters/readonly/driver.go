// Package readonly collects unparsed evidence for platforms without a resource planner.
package readonly

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"networkworkbench/internal/adapters/commands"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
)

type Driver struct{ Platform string }

var _ ports.Driver = Driver{}

func (d Driver) Version() string        { return d.Platform + "/0.3.0-readonly" }
func (d Driver) ReadCommands() []string { return commands.Queries(d.Platform) }
func (d Driver) Capabilities(domain.Identity, string) []domain.Capability {
	return []domain.Capability{
		{ID: "facts.read", Implemented: true, Status: "experimental", Enabled: true, Reason: "版本与原文采集；型号、序列号和运行模式尚未解析认证"},
		{ID: "config.running.read", Implemented: true, Status: "experimental", Enabled: true, Reason: "仅保存原文，未实现资源解析与恢复验证"},
		{ID: "config.startup.read", Implemented: true, Status: "experimental", Enabled: true, Reason: "采集启动查询原文；尚未验证主备文件内容与可恢复性"},
		{ID: "config.apply", Status: "not_implemented", Reason: "此系统分支仅支持只读查询"},
		{ID: "config.persist", Status: "not_implemented", Reason: "未实现保存与读回验证"},
		{ID: "reset.startup", Status: "not_implemented", Reason: "未实现清空与默认状态验证"},
	}
}

func (d Driver) Collect(ctx context.Context, s ports.Session, device string) (domain.Snapshot, error) {
	snap := domain.Snapshot{ID: domain.ID(), DeviceID: device, At: domain.Now(), RestoreScope: "unparsed_configuration_text",
		Main: domain.ConfigFile{Status: "unknown"}, Backup: domain.ConfigFile{Status: "unknown"},
		State:    domain.State{Interfaces: map[string]domain.Interface{}, VLANs: map[int]string{}, Routes: []domain.Route{}, SSHUsers: []string{}, Unknown: []string{}},
		Problems: []string{"只读试验适配：资源、硬件身份、运行模式和启动文件完整性尚未验证"}}
	f, ok := commands.Lookup(d.Platform)
	if !ok || !f.ReadOnly {
		return snap, fmt.Errorf("未知只读系统分支")
	}
	version, running, startup := "display version", "display current-configuration", "display startup"
	if f.Vendor == "ruijie" {
		version, running, startup = "show version", "show running-config", "show startup-config"
	}
	read := func(cmd string) (string, error) {
		return s.Execute(ctx, domain.Step{Command: cmd, Purpose: "只读证据采集", Effect: "none"})
	}
	v, err := read(version)
	if err != nil {
		return snap, err
	}
	os := commands.IdentifyVersion(v)
	if os != d.Platform {
		return snap, fmt.Errorf("版本输出不能证实所选系统 %s，停止采集", d.Platform)
	}
	snap.Identity = domain.Identity{Vendor: f.Vendor, OS: os, Software: strings.TrimSpace(v), Mode: "unknown"}
	snap.Raw, err = read(running)
	if err != nil {
		return snap, err
	}
	if strings.TrimSpace(snap.Raw) == "" {
		return snap, fmt.Errorf("运行配置为空，无法建立快照")
	}
	// Raw owns the complete evidence. Do not serialize a second copy as resources;
	// the marker explicitly distinguishes unparsed resources from an empty device.
	snap.State.Unknown = []string{"资源尚未解析；完整配置见运行原文"}
	snap.StartupRaw, err = read(startup)
	if err != nil {
		if !errors.Is(err, domain.ErrCommandRejected) {
			return snap, err
		}
		snap.Problems = append(snap.Problems, "启动信息读取失败，未形成完整备份")
	}
	snap.Fingerprint = domain.Hash(struct {
		Identity     domain.Identity
		Raw, Startup string
	}{snap.Identity, snap.Raw, snap.StartupRaw})
	return snap, nil
}
