package main

import (
	"context"
	"embed"
	"log"
	"os"
	"os/signal"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"mochiclip/internal/mcpserver"
	"mochiclip/internal/store"
)

//go:embed all:frontend/dist
var assets embed.FS

func isMCPMode(args []string) bool {
	for _, a := range args {
		if a == "--mcp" || a == "mcp" {
			return true
		}
	}
	return false
}

func runMCPStdio() {
	log.SetOutput(os.Stderr)
	app := NewApp()
	st, err := store.Open(app.dataDir)
	if err != nil {
		log.Fatalf("MochiClip MCP store open failed: %v", err)
	}
	defer func() { _ = st.Close() }()
	app.store = st

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	srv := mcpserver.New(app.MCPBackend(), mcpserver.ServerInfo{
		Name:    "MochiClip",
		Version: "1.0.0",
	})
	if err := srv.ServeStdio(ctx, os.Stdin, os.Stdout); err != nil && ctx.Err() == nil {
		log.Fatalf("MochiClip MCP stdio error: %v", err)
	}
}

func main() {
	if isMCPMode(os.Args[1:]) {
		runMCPStdio()
		return
	}

	// Avoid Windows 11 DWM Independent Flip / MPO VRR conflict on high-refresh 4K AMD GPUs.
	if os.Getenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS") == "" {
		_ = os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS", "--disable-direct-composition --disable-direct-composition-video-overlays --disable-features=DirectCompositionUseNV12DecodeSwapChain,DirectCompositionOverlays,CalculateNativeWinOcclusion")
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
