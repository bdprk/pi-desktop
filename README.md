# Pi Desktop

Pi Desktop is a standalone Windows desktop shell for the local `pi` CLI, built with Go and [MyGo](https://github.com/egoist/mygo). It renders a native window through WebView2 and exposes a Nova-style, fully self-drawn UI (see `UI_SPEC.md`).

## Features

- **Standalone Windows shell** — a native, frameless window driven by MyGo + WebView2, with the page owning the entire surface and window controls.
- **Shares configuration with the local `pi` CLI** — reads and writes `~/.pi/agent/*` (`models.json`, `mcp.json`, `extensions`, `skills`, `ProjectTrustStore`) and desktop-only settings in `desktop-settings.json`.
- **Session management** — incremental scanning of `~/.pi/agent/sessions/*.jsonl`, pin/unread/archive/rename/fork, project list, and per-worktree isolation with file-change diff summaries.
- **Live RPC bridge** — spawns `pi --mode rpc` as a child process with NDJSON bidirectional streaming, including TTFT / token/s / cache-hit metrics and an extension UI bridge (confirm/select/input/editor/notify).
- **memlog integration** — long-term memory with historical text retrieval and sleep consolidation.
- **Nova-style UI** — light/dark themes, full Chinese/English i18n, tooltips with keyboard shortcuts, and a three-column layout.

## Project layout

- `main.go` — MyGo window entry point, menu and global shortcut registration.
- `internal/bridge` — local HTTP/WebSocket bridge and workspace helpers.
- `internal/config` — shared config reading/writing and memlog integration.
- `internal/pi` — `pi --mode rpc` lifecycle, NDJSON streaming, and extension UI bridge.
- `internal/session` — session metadata index and project scanning.
- `internal/ui` — legacy Nova-style native UI prototype (MyGo-drawn controls, i18n, settings). Not wired into the shipped app: the production UI is the embedded `preview/` frontend rendered by WebView2.
- `preview/` — embedded frontend assets shipped inside the binary.

## Prerequisites

- Go 1.27+ (see `go.mod`).
- Windows with WebView2 runtime.
- A local `pi` CLI on `PATH`.

## Build

```powershell
.\build.ps1 -Version 0.1.0
```

`build.ps1` compiles with the Windows GUI subsystem (`-H=windowsgui`), so launching the app never allocates a console window and closing a terminal cannot terminate it. The script also verifies the resulting PE subsystem and fails the build if it is not `WINDOWS_GUI`.

Run `go test ./...` to run the test suite, or `go build ./...` to build all packages without producing the executable. Tests that need a real local `pi` CLI or real session data are opt-in: set `PI_DESKTOP_REAL_PI=1` before running them.

## CI

Continuous integration runs on `windows-latest` and validates the build with `go test ./...` plus a `build.ps1` GUI-subsystem build (see `.github/workflows/ci.yml`).

## Releases and updates

Push a version tag such as `v0.2.0` to trigger `.github/workflows/release.yml`. The workflow builds the GUI-subsystem `pi-desktop.exe` and publishes it as a GitHub Release asset.

The desktop app checks `https://api.github.com/repos/bdprk/pi-desktop/releases/latest` at launch (when “Automatically check for updates” is enabled) and from **Settings → Updates**. When a newer release is found, the same panel can download and install `pi-desktop.exe`; the updater waits for the running app to exit, replaces the executable, and relaunches it. Set `PI_DESKTOP_UPDATE_REPO=owner/repo` to point a fork at its own release feed. An authenticated `gh` CLI session (`gh auth token`), `PI_DESKTOP_GITHUB_TOKEN`, `GITHUB_TOKEN` or `GH_TOKEN` is used automatically when available.
