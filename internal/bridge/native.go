package bridge

import (
	"context"
	"fmt"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"networkworkbench/internal/transport"
	"os"
	"time"
)

// NativeHost isolates dialogs and host I/O from the exposed business bridge.
// Review mode rejects native actions before reaching this interface.
type NativeHost interface {
	Probe(context.Context, string, int, bool) (string, error)
	Ports() ([]transport.SerialPort, error)
	SaveBackupPath(context.Context) (string, error)
	OpenBackupPath(context.Context) (string, error)
}
type desktopHost struct{}

func (desktopHost) Probe(ctx context.Context, host string, port int, legacy bool) (string, error) {
	return transport.ProbeWithOptions(ctx, host, port, legacy)
}
func (desktopHost) Ports() ([]transport.SerialPort, error) { return transport.Ports() }
func (desktopHost) SaveBackupPath(ctx context.Context) (string, error) {
	return runtime.SaveFileDialog(ctx, runtime.SaveDialogOptions{Title: "导出加密恢复包（含凭据和历史配置）", DefaultFilename: "NetWorkbench-backup.nwbk", Filters: []runtime.FileFilter{{DisplayName: "NetWorkbench 加密备份", Pattern: "*.nwbk"}}})
}
func (desktopHost) OpenBackupPath(ctx context.Context) (string, error) {
	return runtime.OpenFileDialog(ctx, runtime.OpenDialogOptions{Title: "恢复加密备份到空数据目录", Filters: []runtime.FileFilter{{DisplayName: "NetWorkbench 加密备份", Pattern: "*.nwbk"}}})
}

func (a *App) ProbeWithOptions(host string, port int, legacy bool) (string, error) {
	if a.options.Review {
		return "", fmt.Errorf("浏览器审阅服务不访问真实网络")
	}
	ctx, cancel := context.WithTimeout(a.ctx, 15*time.Second)
	defer cancel()
	return a.options.Host.Probe(ctx, host, port, legacy)
}
func (a *App) SerialPorts() ([]transport.SerialPort, error) {
	if a.options.Review {
		return []transport.SerialPort{}, nil
	}
	return a.options.Host.Ports()
}
func (a *App) ExportBackup(password string) (string, error) {
	if a.options.Review {
		return "", fmt.Errorf("加密备份导出请在桌面程序中操作")
	}
	path, err := a.options.Host.SaveBackupPath(a.ctx)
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
	path, err := a.options.Host.OpenBackupPath(a.ctx)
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
	a.configSource.clear()
	return "恢复完成；历史作业不会自动继续", nil
}
