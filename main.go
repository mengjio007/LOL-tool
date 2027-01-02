package main

import (
	"embed"
	"os"
	"strings"

	"lol/internal/sysmon"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// 允许 WebView2 加载外部网页 (如抖音推荐流 iframe)，禁用同源安全限制与 CSP 拦截
	_ = os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS", "--disable-web-security --disable-features=IsolateOrigins,site-per-process --allow-running-insecure-content")

	startMinimized := false
	for _, arg := range os.Args[1:] {
		if strings.EqualFold(arg, "--minimized") || strings.EqualFold(arg, "--autostart") {
			startMinimized = true
			break
		}
	}
	go sysmon.SyncAutoStartPath()

	app := NewApp()

	err := wails.Run(&options.App{
		Title:       "LOL 智能助手 v2.3.2",
		Width:       880,
		Height:      700,
		MinWidth:    380,
		MinHeight:   52,
		StartHidden: startMinimized,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 1, G: 10, B: 19, A: 255},
		OnStartup:        app.startup,
		OnBeforeClose:    app.beforeClose,
		OnShutdown:       app.shutdown,
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "com.lolhelper.desktop.v2",
			OnSecondInstanceLaunch: func(data options.SecondInstanceData) {
				app.ShowMainWindow()
			},
		},
		Bind: []interface{}{
			app,
		},
		Frameless: true,
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			DisableWindowIcon:    false,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
