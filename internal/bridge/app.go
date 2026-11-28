// Package bridge exposes validated use cases and redacted DTOs to the local UI.
package bridge

import (
	"context"
	"fmt"
	"time"

	"networkworkbench/internal/adapters/commands"
	"networkworkbench/internal/application"
	"networkworkbench/internal/audit"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/session/cli"
)

type Options struct {
	Host      NativeHost
	Directory string
	Review    bool
	Fault     func(string, string) error
}
type App struct {
	service      *application.Service
	ctx          context.Context
	options      Options
	configSource configSourceCache
	queryResult  queryResultCache
}

func New(service *application.Service, options Options) (*App, func(context.Context)) {
	if options.Host == nil {
		options.Host = desktopHost{}
	}
	a := &App{service: service, ctx: context.Background(), options: options}
	return a, func(ctx context.Context) { a.ctx = ctx }
}
func (a *App) Device(id string) (*domain.Device, error)          { return a.service.LookupDevice(id) }
func (a *App) Devices() ([]domain.Device, error)                 { return a.service.Devices() }
func (a *App) CommandReference(platform string) []commands.Entry { return commands.Reference(platform) }
func (a *App) ReviewConfigs(input audit.AuditInput) (audit.AuditReport, error) {
	ctx, cancel := context.WithTimeout(a.ctx, 10*time.Second)
	defer cancel()
	return audit.ReviewConfigs(ctx, input)
}
func (a *App) ReadCommands(id string) ([]string, error)     { return a.service.ReadCommands(id) }
func (a *App) Sessions() ([]application.SessionInfo, error) { return a.service.Sessions() }
func (a *App) SaveDevice(d domain.Device, requestID string) (domain.Device, error) {
	if a.options.Review {
		for _, e := range d.Endpoints {
			if e.Kind != "sim" {
				return d, fmt.Errorf("浏览器审阅服务只允许模拟设备；真实设备请使用桌面程序")
			}
		}
	}
	return a.service.SaveDevice(d, requestID)
}
func (a *App) DeleteDevice(id string) error               { return a.service.DeleteDevice(id) }
func (a *App) StorageStats() (domain.StorageStats, error) { return a.service.StorageStats(a.ctx) }
func (a *App) PreviewMaintenance() (domain.MaintenancePreview, error) {
	return a.service.PreviewMaintenance()
}
func (a *App) MaintainStorage() (domain.MaintenanceResult, error) {
	result, err := a.service.MaintainStorage()
	a.configSource.clear()
	a.queryResult.clear()
	return result, err
}
func (a *App) SaveConnection(id, endpoint, fingerprint string, legacy bool, c *domain.Credentials) (domain.Device, error) {
	if a.options.Review {
		return domain.Device{}, fmt.Errorf("浏览器审阅服务不保存真实 SSH 连接设置")
	}
	return a.service.SaveConnection(id, endpoint, fingerprint, legacy, c)
}
func (a *App) StoreCredentials(c domain.Credentials) (string, error) {
	return a.service.StoreCredentials(c)
}
func (a *App) ForgetCredentials(id, endpoint string) (domain.Device, error) {
	if a.options.Review {
		return domain.Device{}, fmt.Errorf("浏览器审阅服务不修改真实 SSH 连接设置")
	}
	return a.service.ForgetCredentials(id, endpoint)
}
func (a *App) Connect(id, endpoint string, c domain.Credentials) (domain.SnapshotView, error) {
	ctx, cancel := context.WithTimeout(a.ctx, 2*time.Minute)
	defer cancel()
	snap, err := a.service.Connect(ctx, id, endpoint, c)
	return redactSnapshot(snap.View()), err
}
func (a *App) Disconnect(id string) error { return a.service.Disconnect(id) }
func (a *App) Collect(id string) (domain.SnapshotView, error) {
	ctx, cancel := context.WithTimeout(a.ctx, 2*time.Minute)
	defer cancel()
	snap, err := a.service.Collect(ctx, id)
	return redactSnapshot(snap.View()), err
}
func (a *App) Snapshot(id string) (domain.SnapshotView, error) {
	snap, err := a.service.SnapshotView(id)
	return redactSnapshot(snap), err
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
func (a *App) Execute(id, digest, request string, save bool) (domain.JobSummary, error) {
	j, err := a.service.Execute(id, digest, request, save)
	return redactJob(j.Summary()), err
}
func (a *App) Jobs(id, cursor string) (domain.Page[domain.JobSummary], error) {
	page, err := a.service.Jobs(id, cursor)
	view := domain.Page[domain.JobSummary]{Items: make([]domain.JobSummary, len(page.Items)), Next: page.Next}
	for i := range page.Items {
		view.Items[i] = redactJob(page.Items[i].Summary())
	}
	return view, err
}
func (a *App) JobEvents(id string, after int) (domain.EventPage, error) {
	page, err := a.service.JobEvents(id, after)
	for i := range page.Items {
		page.Items[i].Message = cli.Redact(page.Items[i].Message)
	}
	return page, err
}
func (a *App) JobStatus(id string) (domain.JobSummary, error) {
	j, err := a.service.JobStatus(id)
	return redactJob(j.Summary()), err
}
func (a *App) Cancel(id string) error { return a.service.Cancel(id) }
func (a *App) OpenTerminal(id, endpoint string, credentials domain.Credentials, cols, rows int, settings *domain.SSHConnectionSettings) (domain.TerminalInfo, error) {
	return a.service.OpenTerminal(a.ctx, id, endpoint, credentials, cols, rows, settings)
}
func (a *App) AttachTerminal(id, clientID string, recoverOnly bool) (domain.TerminalAttachment, error) {
	return a.service.AttachTerminal(id, clientID, recoverOnly)
}
func (a *App) ReadTerminal(id string, epoch, cursor uint64) (domain.TerminalOutput, error) {
	return a.service.ReadTerminal(id, epoch, cursor)
}
func (a *App) WriteTerminal(id string, epoch, sequence uint64, data []byte) error {
	return a.service.WriteTerminal(a.ctx, id, epoch, sequence, data)
}
func (a *App) ResizeTerminal(id string, epoch uint64, cols, rows int) error {
	return a.service.ResizeTerminal(a.ctx, id, epoch, cols, rows)
}
func (a *App) CloseTerminal(id string, epoch uint64) error {
	return a.service.CloseAttachedTerminal(id, epoch)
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
	Version             string `json:"version"`
	Mode                string `json:"mode"`
	DataDirectory       string `json:"dataDirectory"`
	MaxTerminalSessions int    `json:"maxTerminalSessions"`
	MaxConnections      int    `json:"maxConnections"`
}

func (a *App) Info() AppInfo {
	mode := "desktop"
	if a.options.Review {
		mode = "review"
	}
	return AppInfo{Version: domain.Version, Mode: mode, DataDirectory: a.options.Directory, MaxTerminalSessions: domain.MaxTerminalSessions, MaxConnections: domain.MaxConnections}
}
