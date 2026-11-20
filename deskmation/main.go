package main

import (
	"context"
	"deskmation/internal/nodes/extractpdf"
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if extractpdf.RunWorker() {
		return
	}
	// Khởi tạo app struct cùng engine và storage
	app := NewApp()

	// Cấu hình ứng dụng Wails tối ưu cho desktop
	err := wails.Run(&options.App{
		Title:             "Deskmation - Workflow Automation",
		Width:             1200,
		Height:            760,
		MinWidth:          960,
		MinHeight:         600,
		Fullscreen:        false,
		WindowStartState:  options.Normal,
		HideWindowOnClose: false, // Bấm nút X trên thanh tiêu đề sẽ đóng và thoát app bình thường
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
		OnStartup: func(ctx context.Context) {
			app.startup(ctx)
			runtime.WindowCenter(ctx)
		},
		OnShutdown: app.shutdown,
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
