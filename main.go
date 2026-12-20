package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:            "MochiClip",
		Width:            1320,
		Height:           860,
		MinWidth:         1080,
		MinHeight:        700,
		Frameless:        true,
		BackgroundColour: &options.RGBA{R: 245, G: 245, B: 247, A: 255},
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: app.MediaHandler(),
		},
		Windows: &windows.Options{
			DisableWindowIcon: true,
			Theme:             windows.SystemDefault,
		},
		OnStartup:  app.startup,
		OnShutdown: app.shutdown,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
