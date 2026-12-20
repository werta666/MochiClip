package main

import (
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Avoid buggy Windows MPO video overlay promotion on high-refresh 4K AMD GPUs.
	if os.Getenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS") == "" {
		_ = os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS", "--disable-direct-composition-video-overlays")
	}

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
			DisableWindowIcon:                 true,
			DisableFramelessWindowDecorations: true,
			ResizeDebounceMS:                  16,
			Theme:                             windows.SystemDefault,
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
