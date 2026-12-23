package main

import (
	"context"
	"embed"
	"io/fs"
	"log/slog"
	"os"
	"time"

	"github.com/egoist/mygo"
	"github.com/bdprk/pi-desktop/internal/bridge"
)

// previewAssets embeds the designed Nova-style frontend so the shipped binary
// does not depend on a preview/ directory next to the executable.
//
//go:embed preview
var previewAssets embed.FS

func main() {
	assets, err := fs.Sub(previewAssets, "preview")
	if err != nil {
		slog.Error("open embedded preview assets", "error", err)
		os.Exit(1)
	}

	server, err := bridge.New(bridge.Options{
		Assets:  assets,
		Version: "0.1.0",
	})
	if err != nil {
		slog.Error("start pi bridge", "error", err)
		os.Exit(1)
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err := server.Shutdown(closeCtx); err != nil {
			slog.Warn("close pi bridge", "error", err)
		}
	}()

	url, err := server.Start()
	if err != nil {
		slog.Error("listen pi bridge", "error", err)
		os.Exit(1)
	}

	mygo.App.WhenReady(func() {
		// A regular WebView window with no native title bar: the page owns the
		// whole surface, and bridge.Server receives the window-control calls.
		window := mygo.NewWindow(mygo.WindowOptions{
			Title:           "Pi Desktop",
			URL:             url,
			Width:           1280,
			Height:          820,
			MinWidth:        860,
			MinHeight:       560,
			Frameless:       true,
			BackgroundColor: "#fcfcfc",
			AutoHideMenuBar: true,
			StateKey:        "main",
			Page: mygo.PageOptions{
				TrustedOrigins: []string{trimTrailingSlash(url)},
			},
		})
		server.SetWindowActions(bridge.WindowActions{
			Minimize: window.Minimize,
			Maximize: window.ToggleMaximize,
			Close:    window.Close,
		})
	})

	mygo.App.OnWindowAllClosed(func() { mygo.App.Quit() })
	if err := mygo.App.Run(); err != nil {
		slog.Error("pi-desktop exited with error", "error", err)
		os.Exit(1)
	}
}

func trimTrailingSlash(value string) string {
	for len(value) > 0 && value[len(value)-1] == '/' {
		value = value[:len(value)-1]
	}
	return value
}
