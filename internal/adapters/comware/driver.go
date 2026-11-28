package comware

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"networkworkbench/internal/adapters/commands"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
)

type Driver struct{ Platform string }

var (
	_ ports.Driver          = Driver{}
	_ ports.ChangePlanner   = Driver{}
	_ ports.ConfigPersister = Driver{}
	_ ports.ResetDriver     = Driver{}
)

func (d Driver) Version() string { return d.Platform + "/0.4.0" }
func (d Driver) ReadCommands() []string {
	if d.Platform != "comware5" && d.Platform != "comware7" {
		return []string{}
	}
	return commands.Queries(d.Platform)
}

var capabilities = []domain.CapabilityID{"facts.read", "config.running.read", "config.startup.read", "system.name", "interface.description", "interface.admin_state", "interface.ipv4", "vlan.ensure", "vlan.delete", "switchport.access", "switchport.trunk", "route.static.ipv4", "bootstrap.ssh", "config.apply", "config.persist", "reset.startup", "system.reboot"}

func (d Driver) Capabilities(id domain.Identity, transport string) []domain.Capability {
	out := []domain.Capability{}
	sim := transport == "sim" && strings.HasPrefix(id.Serial, "SIM-") && strings.HasPrefix(id.Software, "SIM ")
	for _, c := range capabilities {
		status := domain.CapabilityStatusImplemented
		enabled := strings.HasSuffix(string(c), ".read")
		reason := "缺少精确固件和通道的实机认证，仅允许预览"
		if enabled {
			reason = "只读采集，完整性以实际结果为准"
		}
		if sim {
			enabled = true
			status = "simulation_verified"
			reason = "仅模拟设备；不代表实机认证"
		}
		capability := domain.Capability{ID: c, Implemented: true, Status: status, Enabled: enabled, Reason: reason}
		if c == domain.CapabilityIDInterfaceIpv4 {
			constraints := interfaceIPv4Constraints(d.Platform)
			capability.IPv4 = &constraints
		}
		out = append(out, capability)
	}
	return out
}
func read(ctx context.Context, s ports.Session, cmd string) (string, error) {
	return s.Execute(ctx, domain.Step{Command: cmd, Purpose: "读取", Effect: "none"})
}
func (d Driver) Collect(ctx context.Context, s ports.Session, device string) (domain.Snapshot, error) {
	snap := domain.Snapshot{ID: domain.ID(), DeviceID: device, At: domain.Now(), Problems: []string{}, RestoreScope: "configuration_text_only"}
	if d.Platform != "comware5" && d.Platform != "comware7" {
		return snap, fmt.Errorf("未指定受支持的 Comware 系统分支")
	}
	version, err := read(ctx, s, "display version")
	if err != nil {
		return snap, err
	}
	if ParseIdentity(version, "", "").OS != d.Platform {
		return snap, fmt.Errorf("版本输出与所选 Comware 系统分支不一致")
	}
	hardware, e := read(ctx, s, "display device manuinfo")
	if e != nil {
		if !errors.Is(e, domain.ErrCommandRejected) {
			return snap, e
		}
		snap.Problems = append(snap.Problems, "硬件身份未完整读取")
	}
	mode, e := read(ctx, s, "display irf")
	if e != nil {
		if !errors.Is(e, domain.ErrCommandRejected) {
			return snap, e
		}
		snap.Problems = append(snap.Problems, "运行模式未确认")
	}
	snap.Identity = ParseIdentity(version, hardware, mode)
	if strings.HasPrefix(version, "SIM ") {
		snap.Identity.Software = "SIM " + strings.TrimPrefix(snap.Identity.Software, "SIM ")
	}
	snap.Raw, err = read(ctx, s, "display current-configuration")
	if err != nil {
		return snap, err
	}
	snap.State, err = ParseConfig(snap.Raw)
	if err != nil {
		snap.Problems = append(snap.Problems, err.Error())
	}
	snap.StartupRaw, e = read(ctx, s, "display startup")
	if e != nil {
		if !errors.Is(e, domain.ErrCommandRejected) {
			return snap, e
		}
		snap.Problems = append(snap.Problems, "启动配置指针读取失败")
	}
	files := make(map[string]domain.ConfigFile, 2)
	snap.Main, err = d.startupFile(ctx, s, snap.StartupRaw, "main", files)
	if err != nil {
		return snap, err
	}
	snap.Backup, err = d.startupFile(ctx, s, snap.StartupRaw, "backup", files)
	if err != nil {
		return snap, err
	}
	for _, f := range []domain.ConfigFile{snap.Main, snap.Backup} {
		if f.Status != "complete" && f.Status != "absent" {
			snap.Problems = append(snap.Problems, "启动文件不完整: "+f.Status)
		}
	}
	if snap.Identity.Model == "" || snap.Identity.OS == "" || snap.Identity.Software == "" || snap.Identity.Serial == "" || snap.Identity.Mode == "unknown" {
		snap.Problems = append(snap.Problems, "型号、系统版本、序列号或运行模式证据不足")
	}
	snap.Complete = len(snap.Problems) == 0
	snap.Fingerprint = domain.Hash(struct {
		Identity                   domain.Identity
		Raw, Startup, Main, Backup string
	}{snap.Identity, snap.Raw, snap.StartupRaw, snap.Main.Raw, snap.Backup.Raw})
	return snap, nil
}

var configPath = regexp.MustCompile(`^(?:flash|cf|usb)[0-9]?:/[A-Za-z0-9_./-]+\.cfg$`)
var startupPointers = map[string]*regexp.Regexp{
	"main":   regexp.MustCompile(`(?im)^\s*Next\s+main\s+startup saved-configuration file:\s*(\S+)\s*$`),
	"backup": regexp.MustCompile(`(?im)^\s*Next\s+backup\s+startup saved-configuration file:\s*(\S+)\s*$`),
}

var saveSuccess = regexp.MustCompile(`(?i)\b(?:successfully|succeeded|success)\b`)
var saveFailure = regexp.MustCompile(`(?i)\b(?:unsuccessful|failed|failure|error|not)\b`)

func (Driver) startupFile(ctx context.Context, s ports.Session, output, kind string, files map[string]domain.ConfigFile) (domain.ConfigFile, error) {
	m := startupPointers[kind].FindStringSubmatch(output)
	if len(m) < 2 {
		return domain.ConfigFile{Status: "unknown"}, nil
	}
	path := m[1]
	if strings.EqualFold(path, "NULL") || strings.EqualFold(path, "None") {
		return domain.ConfigFile{Status: "absent"}, nil
	}
	f := domain.ConfigFile{Path: path, Status: "error"}
	if !configPath.MatchString(path) || strings.Contains(path, "..") {
		return f, nil
	}
	if cached, ok := files[path]; ok {
		return cached, nil
	}
	raw, err := read(ctx, s, "more "+path)
	if err != nil {
		if errors.Is(err, domain.ErrCommandRejected) {
			files[path] = f
			return f, nil
		}
		return f, err
	}
	f.Raw = raw
	f.Status = "complete"
	if !hasConfigTerminator(raw) {
		f.Status = "incomplete"
	}
	files[path] = f
	return f, nil
}
func (d Driver) Persist(ctx context.Context, s ports.Session, before domain.Snapshot) (domain.Snapshot, error) {
	output, err := s.Execute(ctx, domain.Step{Command: "save force", Purpose: "保存运行配置为启动配置", Effect: "possible"})
	if err != nil {
		return domain.Snapshot{}, err
	}
	if !saveSuccess.MatchString(output) || saveFailure.MatchString(output) {
		return domain.Snapshot{}, fmt.Errorf("保存应答未证实成功")
	}
	after, err := d.Collect(ctx, s, before.DeviceID)
	if err != nil {
		return after, err
	}
	if !after.Complete || after.Main.Status != "complete" {
		return after, fmt.Errorf("保存后的启动文件无法完整核对")
	}
	if after.Identity != before.Identity {
		return after, fmt.Errorf("保存后的设备身份与验证基线不同")
	}
	expected := stateFingerprint(before.State)
	if stateFingerprint(after.State) != expected {
		return after, fmt.Errorf("保存期间运行配置的受支持资源发生变化，请重新采集核对")
	}
	a, err := ParseConfig(after.Main.Raw)
	if err != nil {
		return after, err
	}
	if stateFingerprint(a) != expected {
		return after, fmt.Errorf("启动配置的受支持资源与验证后的运行配置不一致")
	}
	return after, nil
}

// Local protection policy is not a device configuration field.
func stateFingerprint(state domain.State) string {
	copyState := state
	copyState.Routes = slices.Clone(state.Routes)
	slices.SortFunc(copyState.Routes, compareRoute)
	copyState.Interfaces = map[string]domain.Interface{}
	for name, p := range state.Interfaces {
		p.Protected = false
		copyState.Interfaces[name] = p
	}
	return domain.Hash(copyState)
}

func compareRoute(a, b domain.Route) int {
	if n := cmp.Compare(a.Prefix, b.Prefix); n != 0 {
		return n
	}
	return cmp.Compare(a.NextHop, b.NextHop)
}
func (d Driver) Reset(s domain.SnapshotView) (domain.Plan, error) {
	if !s.Complete || s.Identity.Mode != "standalone" {
		return domain.Plan{}, fmt.Errorf("清空需要完整备份和已确认的独立运行模式")
	}
	p := domain.Plan{Kind: "reset", Diff: []domain.Diff{}, Steps: []domain.Step{}, Required: []string{"reset.startup", "system.reboot"}, Warnings: []string{"业务将中断；仅清除 main/backup 启动配置，不擦除固件、License、私钥或历史文件。", "重启时明确拒绝保存旧运行配置；默认状态验证后必须另行生成新开局计划。", "配置文本备份不包含设备不可导出的秘密和证书。"}}
	for _, item := range []struct {
		name string
		file domain.ConfigFileInfo
	}{{"main", s.Main}, {"backup", s.Backup}} {
		if item.file.Status == "absent" {
			continue
		}
		p.Diff = append(p.Diff, domain.Diff{Resource: "startup." + item.name, Before: item.file.Path, After: "absent"})
		p.Steps = append(p.Steps, domain.Step{Command: "reset saved-configuration " + item.name, Purpose: "清除 " + item.name + " 启动配置", Effect: "possible", Replies: []domain.Reply{{Pattern: `(?i)(?:Are you sure|continue).*\[Y/N\]`, Answer: "y"}}})
	}
	return p, nil
}
func (Driver) Reboot() domain.Step {
	return domain.Step{Command: "reboot", RestartPrompt: "H3C", Purpose: "不保存旧配置并重启", Effect: "possible", Replies: []domain.Reply{{Pattern: `(?i)(?:save the current configuration|save.*configuration).*\[Y/N\]`, Answer: "n"}, {Pattern: `(?i)(?:reboot|continue).*\[Y/N\]`, Answer: "y"}}}
}
func (Driver) CheckDefault(s domain.Snapshot) error {
	name, hasDefaultVLAN := s.State.VLANs[1]
	if !s.Complete || s.Main.Status != "absent" || s.Backup.Status != "absent" || s.State.Sysname != "H3C" || len(s.State.Routes) > 0 || len(s.State.SSHUsers) > 0 || s.State.SSHEnabled || len(s.State.VLANs) != 1 || !hasDefaultVLAN || name != "" || len(s.State.Unknown) > 0 {
		return fmt.Errorf("未能证实默认配置；检查旧配置、自动配置或未识别资源")
	}
	for _, p := range s.State.Interfaces {
		if p.Description != "" || !p.Enabled || p.IPv4 != "" || p.AccessVLAN != 1 || p.PVID != 1 || (p.Mode != "access" && p.Mode != "route") || len(p.Allowed) != 1 || p.Allowed[0] != 1 || len(p.Unknown) > 0 {
			return fmt.Errorf("接口仍含非默认或未知配置")
		}
	}
	return nil
}
