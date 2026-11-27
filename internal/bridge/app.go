// Package bridge exposes validated use cases and redacted DTOs to the local UI.
package bridge

import (
	"context"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"networkworkbench/internal/adapters/commands"
	"networkworkbench/internal/application"
	"networkworkbench/internal/audit"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/session/cli"
	"networkworkbench/internal/transport"
)

type Options struct {
	Directory string
	Review    bool
	Fault     func(string, string) error
}
type App struct {
	service *application.Service
	ctx     context.Context
	options Options
}

func New(service *application.Service, options Options) (*App, func(context.Context)) {
	a := &App{service: service, ctx: context.Background(), options: options}
	return a, func(ctx context.Context) { a.ctx = ctx }
}
func (a *App) Devices() ([]domain.Device, error)                 { return a.service.Devices() }
func (a *App) Platforms() []commands.Family                      { return commands.Families() }
func (a *App) CommandReference(platform string) []commands.Entry { return commands.Reference(platform) }
func (a *App) ReviewConfigs(input audit.AuditInput) (audit.AuditReport, error) {
	ctx, cancel := context.WithTimeout(a.ctx, 10*time.Second)
	defer cancel()
	return audit.ReviewConfigs(ctx, input)
}
func (a *App) ReadCommands(id string) ([]string, error)     { return a.service.ReadCommands(id) }
func (a *App) Sessions() ([]application.SessionInfo, error) { return a.service.Sessions() }
func (a *App) SaveDevice(d domain.Device) (domain.Device, error) {
	if a.options.Review {
		for _, e := range d.Endpoints {
			if e.Kind != "sim" {
				return d, fmt.Errorf("浏览器审阅服务只允许模拟设备；真实设备请使用桌面程序")
			}
		}
	}
	return a.service.SaveDevice(d)
}
func (a *App) DeleteDevice(id string) error                       { return a.service.DeleteDevice(id) }
func (a *App) StorageStats() (domain.StorageStats, error)         { return a.service.StorageStats() }
func (a *App) MaintainStorage() (domain.MaintenanceResult, error) { return a.service.MaintainStorage() }
func (a *App) SaveConnection(id, endpoint, fingerprint string, legacy bool, c *domain.Credentials) (domain.Device, error) {
	if a.options.Review {
		return domain.Device{}, fmt.Errorf("浏览器审阅服务不保存真实 SSH 连接设置")
	}
	return a.service.SaveConnection(id, endpoint, fingerprint, legacy, c)
}
func (a *App) StoreCredentials(c domain.Credentials) (string, error) {
	return a.service.StoreCredentials(c)
}
func (a *App) Connect(id, endpoint string, c domain.Credentials) (domain.Snapshot, error) {
	ctx, cancel := context.WithTimeout(a.ctx, 2*time.Minute)
	defer cancel()
	snap, err := a.service.Connect(ctx, id, endpoint, c)
	return snapshotView(snap), err
}
func (a *App) Disconnect(id string) error { return a.service.Disconnect(id) }
func (a *App) Collect(id string) (domain.Snapshot, error) {
	ctx, cancel := context.WithTimeout(a.ctx, 2*time.Minute)
	defer cancel()
	snap, err := a.service.Collect(ctx, id)
	return snapshotView(snap), err
}
func (a *App) Snapshot(id string) (domain.Snapshot, error) {
	snap, err := a.service.Snapshot(id)
	return snapshotView(snap), err
}
func (a *App) SnapshotSource(id, source string) (string, error) {
	snap, err := a.service.Snapshot(id)
	if err != nil {
		return "", err
	}
	switch source {
	case "running":
		return cli.Redact(snap.Raw), nil
	case "startup":
		return cli.Redact(snap.StartupRaw), nil
	case "main":
		return cli.Redact(snap.Main.Raw), nil
	case "backup":
		return cli.Redact(snap.Backup.Raw), nil
	default:
		return "", fmt.Errorf("未知配置来源")
	}
}
func (a *App) Snapshots(id, cursor string) (domain.Page[domain.SnapshotSummary], error) {
	return a.service.Snapshots(id, cursor)
}
func (a *App) CreatePlan(id, snapshot string, intent domain.Intent, kind string) (domain.Plan, error) {
	p, err := a.service.CreatePlan(id, snapshot, intent, kind)
	return redactPlan(p), err
}
func (a *App) Plan(id string) (domain.Plan, error) {
	p, err := a.service.Plan(id)
	return redactPlan(p), err
}
func (a *App) Execute(id, digest, request string, save bool) (domain.Job, error) {
	j, err := a.service.Execute(id, digest, request, save)
	return redactJob(j), err
}
func (a *App) Jobs(id, cursor string) (domain.Page[domain.Job], error) {
	page, err := a.service.Jobs(id, cursor)
	for i := range page.Items {
		page.Items[i] = redactJob(page.Items[i])
	}
	return page, err
}
func (a *App) Job(id string) (domain.Job, error) {
	j, err := a.service.Job(id)
	return redactJob(j), err
}
func (a *App) JobStatus(id string) (domain.Job, error) {
	j, err := a.service.JobStatus(id)
	return redactJob(j), err
}
func (a *App) Cancel(id string) error { return a.service.Cancel(id) }
func (a *App) RunQuery(id, q string) (string, error) {
	ctx, cancel := context.WithTimeout(a.ctx, time.Minute)
	defer cancel()
	out, err := a.service.RunQuery(ctx, id, q)
	return cli.Redact(out), err
}
func (a *App) OpenTerminal(id, endpoint string, credentials domain.Credentials, cols, rows int) (domain.TerminalInfo, error) {
	return a.service.OpenTerminal(a.ctx, id, endpoint, credentials, cols, rows)
}
func (a *App) ReadTerminal(id string, cursor uint64) (domain.TerminalOutput, error) {
	return a.service.ReadTerminal(id, cursor)
}
func (a *App) WriteTerminal(id string, sequence uint64, data []byte) error {
	return a.service.WriteTerminal(a.ctx, id, sequence, data)
}
func (a *App) ResizeTerminal(id string, cols, rows int) error {
	return a.service.ResizeTerminal(a.ctx, id, cols, rows)
}
func (a *App) CloseTerminal(id string) error { return a.service.CloseTerminal(id) }
func (a *App) ProbeWithOptions(host string, port int, legacy bool) (string, error) {
	if a.options.Review {
		return "", fmt.Errorf("浏览器审阅服务不访问真实网络")
	}
	ctx, cancel := context.WithTimeout(a.ctx, 15*time.Second)
	defer cancel()
	return transport.ProbeWithOptions(ctx, host, port, legacy)
}
func (a *App) SerialPorts() ([]transport.SerialPort, error) {
	if a.options.Review {
		return []transport.SerialPort{}, nil
	}
	return transport.Ports()
}
func (a *App) SimulationFault(id, value string) error {
	d, err := a.service.Device(id)
	if err != nil {
		return err
	}
	if len(d.Endpoints) == 0 || d.Endpoints[0].Kind != "sim" {
		return fmt.Errorf("只有模拟设备可注入故障")
	}
	return a.options.Fault(id, value)
}

type AppInfo struct {
	Version       string `json:"version"`
	Mode          string `json:"mode"`
	DataDirectory string `json:"dataDirectory"`
}

func (a *App) Info() AppInfo {
	mode := "desktop"
	if a.options.Review {
		mode = "review"
	}
	return AppInfo{domain.Version, mode, a.options.Directory}
}
func (a *App) ExportBackup(password string) (string, error) {
	if a.options.Review {
		return "", fmt.Errorf("加密备份导出请在桌面程序中操作")
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{Title: "导出加密恢复包（含凭据和历史配置）", DefaultFilename: "NetWorkbench-backup.nwbk", Filters: []runtime.FileFilter{{DisplayName: "NetWorkbench 加密备份", Pattern: "*.nwbk"}}})
	if err != nil || path == "" {
		return "", err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", fmt.Errorf("请使用新文件名，避免覆盖现有备份: %w", err)
	}
	complete := false
	defer func() {
		file.Close()
		if !complete {
			os.Remove(path)
		}
	}()
	err = a.service.ExportBackup(a.ctx, file, password)
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	complete = true
	return "已导出加密恢复包", nil
}
func (a *App) ImportBackup(password string) (string, error) {
	if a.options.Review {
		return "", fmt.Errorf("备份恢复请在桌面程序的空数据目录中操作")
	}
	sessions, err := a.service.Sessions()
	if err != nil {
		return "", err
	}
	for _, s := range sessions {
		if s.Connected || s.ManualID != "" {
			return "", fmt.Errorf("恢复前请断开所有连接")
		}
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "恢复加密备份到空数据目录", Filters: []runtime.FileFilter{{DisplayName: "NetWorkbench 加密备份", Pattern: "*.nwbk"}}})
	if err != nil || path == "" {
		return "", err
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	if err = a.service.ImportBackup(a.ctx, file, password); err != nil {
		return "", err
	}
	return "恢复完成；历史作业不会自动继续", nil
}
func redactSnapshot(s domain.Snapshot) domain.Snapshot {
	clone := s
	clone.State.Interfaces = maps.Clone(s.State.Interfaces)
	clone.State.VLANs = maps.Clone(s.State.VLANs)
	clone.State.Routes = slices.Clone(s.State.Routes)
	clone.State.Unknown = slices.Clone(s.State.Unknown)
	clone.State.SSHUsers = slices.Clone(s.State.SSHUsers)
	clone.Problems = slices.Clone(s.Problems)
	// Running/main/backup often share identical text. Cache only within this
	// response; immutable strings can share storage and the cache never escapes.
	redacted := make(map[string]string, 4)
	for _, raw := range []*string{&clone.Raw, &clone.Main.Raw, &clone.Backup.Raw, &clone.StartupRaw} {
		value, ok := redacted[*raw]
		if !ok {
			value = cli.Redact(*raw)
			redacted[*raw] = value
		}
		*raw = value
	}
	for i, v := range clone.State.Unknown {
		clone.State.Unknown[i] = cli.Redact(v)
	}
	for key, p := range clone.State.Interfaces {
		p.Unknown = slices.Clone(p.Unknown)
		p.Allowed = slices.Clone(p.Allowed)
		p.Description = cli.Redact(p.Description)
		for i, v := range p.Unknown {
			p.Unknown[i] = cli.Redact(v)
		}
		clone.State.Interfaces[key] = p
	}
	for i, v := range clone.Problems {
		clone.Problems[i] = strings.TrimSpace(cli.Redact(v))
	}
	return clone
}
