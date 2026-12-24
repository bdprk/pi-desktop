package main

import (
	"context"
	"embed"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/bdprk/pi-desktop/internal/bridge"
	"github.com/egoist/mygo"
)

// previewAssets embeds the designed Nova-style frontend so the shipped binary
// does not depend on a preview/ directory next to the executable.
//
//go:embed preview
var previewAssets embed.FS

// appVersion is overridden at build time with:
//
//	-ldflags "-X main.appVersion=v1.2.3"
var appVersion = "0.1.0"

func main() {
	if logFile, err := setupLogging(); err == nil && logFile != nil {
		defer logFile.Close()
	} else if err != nil {
		slog.Error("setup logging", "error", err)
	}

	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	var (
		mainWindow *mygo.Window
		windowMu   sync.Mutex
	)
	mygo.App.OnSecondInstance(func(args []string, workingDir string) {
		windowMu.Lock()
		window := mainWindow
		windowMu.Unlock()
		if window != nil {
			window.Show()
			window.Focus()
		}
	})

	assets, err := fs.Sub(previewAssets, "preview")
	if err != nil {
		slog.Error("open embedded preview assets", "error", err)
		os.Exit(1)
	}

	server, err := bridge.New(bridge.Options{
		Assets:  assets,
		Version: strings.TrimPrefix(strings.TrimPrefix(appVersion, "v"), "V"),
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
			Restore:  func() { restoreWindow(window) },
			Close:    window.Close,
		})
		windowMu.Lock()
		mainWindow = window
		windowMu.Unlock()

		// A killed WebView2 renderer leaves a Chromium error page behind.
		// Reload a bounded number of times instead of letting the app die.
		var (
			crashMu    sync.Mutex
			crashTimes []time.Time
		)
		window.Page().OnRenderProcessGone(func(reason string) {
			now := time.Now()
			crashMu.Lock()
			recent := crashTimes[:0]
			for _, happenedAt := range crashTimes {
				if now.Sub(happenedAt) < time.Minute {
					recent = append(recent, happenedAt)
				}
			}
			recent = append(recent, now)
			crashTimes = recent
			count := len(recent)
			crashMu.Unlock()
			slog.Warn("webview renderer process gone", "reason", reason, "reloadsLastMinute", count)
			if count > 3 {
				slog.Error("webview renderer crashed repeatedly; leaving window for manual reload", "reason", reason)
				return
			}
			go func() {
				time.Sleep(350 * time.Millisecond)
				window.Page().Reload()
			}()
		})
	})

	mygo.App.OnWindowAllClosed(func() { mygo.App.Quit() })
	if err := mygo.App.Run(); err != nil {
		slog.Error("pi-desktop exited with error", "error", err)
		os.Exit(1)
	}
}

type windowRestoreTarget interface {
	IsMinimized() bool
	Restore()
	Unmaximize()
}

// restoreWindow restores a minimized window through the native restore
// operation, while keeping the existing unmaximize behavior for a maximized
// (or normal) window.
func restoreWindow(target windowRestoreTarget) {
	if target.IsMinimized() {
		target.Restore()
		return
	}
	target.Unmaximize()
}

func setupLogging() (*os.File, error) {
	base := strings.TrimSpace(os.Getenv("LOCALAPPDATA"))
	if base == "" {
		cache, err := os.UserCacheDir()
		if err != nil {
			return nil, err
		}
		base = cache
	}
	dir := filepath.Join(base, "pi-desktop")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	logPath := filepath.Join(dir, "desktop.log")
	if info, err := os.Stat(logPath); err == nil && info.Size() > 5<<20 {
		_ = os.Rename(logPath, logPath+".1")
	}
	file, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	// A windowsgui build has no valid standard streams. Keep stderr support for
	// terminal launches, but never let an invalid handle break logging.
	writers := []io.Writer{file}
	if info, statErr := os.Stderr.Stat(); statErr == nil && info.Mode()&os.ModeCharDevice != 0 {
		writers = append(writers, os.Stderr)
	}
	handler := slog.NewTextHandler(io.MultiWriter(writers...), &slog.HandlerOptions{Level: slog.LevelInfo})
	slog.SetDefault(slog.New(handler))
	return file, nil
}

func trimTrailingSlash(value string) string {
	for len(value) > 0 && value[len(value)-1] == '/' {
		value = value[:len(value)-1]
	}
	return value
}
