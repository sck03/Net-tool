package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"unsafe"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	winapi "golang.org/x/sys/windows"
	"networkworkbench/frontend"
	"networkworkbench/internal/bootstrap"
)

func main() {
	directory := flag.String("data-dir", "", "独立数据目录（默认当前用户 LocalAppData）")
	flag.Parse()
	executable, err := os.Executable()
	if err != nil {
		showError(err)
		return
	}
	resolved, err := bootstrap.DesktopDirectory(*directory, executable)
	if err != nil {
		showError(err)
		return
	}
	r, err := bootstrap.Open(resolved, false)
	if err != nil {
		showError(err)
		return
	}
	defer r.Close()
	err = wails.Run(&options.App{Title: "NetWorkbench · 网络配置工作台", Width: 1360, Height: 900, MinWidth: 1024, MinHeight: 720, BackgroundColour: options.NewRGB(246, 248, 251), AssetServer: &assetserver.Options{Assets: frontend.Assets}, OnStartup: r.Startup, Bind: []interface{}{r.App}, Windows: &windows.Options{WebviewIsTransparent: false, WindowIsTranslucent: false, DisableWindowIcon: false, WebviewUserDataPath: filepath.Join(resolved, "webview2")}})
	if err != nil {
		showError(err)
	}
}

func showError(err error) {
	fmt.Fprintln(os.Stderr, err)
	title, _ := winapi.UTF16PtrFromString("NetWorkbench 无法启动")
	body, _ := winapi.UTF16PtrFromString(err.Error())
	winapi.NewLazySystemDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x10)
}
