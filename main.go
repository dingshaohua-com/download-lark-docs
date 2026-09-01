package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() { application.RegisterEvent[Progress]("download:progress") }

func main() {
	app := application.New(application.Options{
		Name:        "飞书文档下载器",
		Description: "并发下载飞书 Wiki 目录并保留文档层级与资源",
		Services:    []application.Service{application.NewService(&AppService{})},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Mac:         application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "飞书文档下载器", Width: 1000, Height: 550, MinWidth: 920, MinHeight: 540,
		Mac:              application.MacWindow{InvisibleTitleBarHeight: 50, Backdrop: application.MacBackdropTranslucent, TitleBar: application.MacTitleBarHiddenInset},
		BackgroundColour: application.NewRGB(245, 247, 250), URL: "/",
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
