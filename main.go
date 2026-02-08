package main

import (
	"embed"
	_ "embed"
	"log"
	"os"
	"path/filepath"

	"aicon/internal/database"
	"aicon/internal/preset"
	"aicon/service"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// 数据目录: ~/.aicon
	homeDir, _ := os.UserHomeDir()
	dataDir := filepath.Join(homeDir, ".aicon")

	// 初始化数据库
	if err := database.Init(dataDir); err != nil {
		log.Fatal("init database:", err)
	}
	defer database.Close()

	// 初始化内置预设
	if err := preset.InitBuiltinPresets(); err != nil {
		log.Println("init presets:", err)
	}

	app := application.New(application.Options{
		Name:        "AIcon",
		Description: "App Icon Generator",
		Services: []application.Service{
			application.NewService(&service.GenerateService{}),
			application.NewService(&service.ExportService{}),
			application.NewService(&service.PresetService{}),
			application.NewService(&service.ConfigService{}),
			application.NewService(&service.HistoryService{}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "AIcon - App Icon Generator",
		Width:  1100,
		Height: 750,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(27, 38, 54),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
