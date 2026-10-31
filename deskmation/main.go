package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Khởi tạo app struct cùng engine và storage
	app := NewApp()

	// Cấu hình ứng dụng Wails tối ưu cho desktop
	err := wails.Run(&options.App{
		Title:             "Deskmation - Workflow Automation",
		Width:             1366,
		Height:            860,
		MinWidth:          1024,
		MinHeight:         700,
		HideWindowOnClose: true, // Khi đóng cửa sổ, ẩn xuống nền để tiếp tục chạy Webhook & Cron
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "deskmation-automation-single-instance-lock",
			OnSecondInstanceLaunch: func(secondInstanceData options.SecondInstanceData) {
				app.ShowWindow()
			},
		},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 2, G: 6, B: 23, A: 255}, // Dark Slate-950 tránh chớp trắng khi khởi động
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			DisableWindowIcon:    false,
			Theme:                windows.Dark,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
