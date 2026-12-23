package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	mgui "github.com/egoist/mygo/ui"
	"github.com/bdprk/pi-desktop/internal/pi"
	"github.com/bdprk/pi-desktop/internal/session"
)

type modelEntry struct {
	ID          string
	Provider    string
	BaseURL     string
	NativeThink bool
	EffortIdx   int
}

type toggleItem struct {
	Name    string
	Tools   int
	Enabled bool
	Status  string
}

type skillItem struct {
	Name     string
	Selected bool
}

type turnItem struct {
	ID       string
	User     string
	Duration string
	Thinking string
	Reply    string
	Expanded bool
	Files    []string
}

type convItem struct {
	ID        string
	Title     string
	Project   string
	Pinned    bool
	Unread    bool
	Archived  bool
	Turns     []turnItem
}

type projectItem struct {
	Name string
	Path string
}

// App is the root MyGo native UI controller for Pi Desktop.
type App struct {
	mu sync.Mutex

	lang           string
	darkMode       bool
	leftCollapsed  bool
	rightCollapsed bool
	settingsOpen   bool
	settingsTab    string
	extSubTab      string

	// Default optimal advanced settings.
	privacyRedact bool
	codemode      bool
	memlogEnabled bool
	toolPreset    string
	mcpExposure   string
	worktreeOn    bool
	authModeIdx   int

	// Composer & Queue.
	inputText string
	isRunning bool
	queue     []string

	// Models form & list.
	models              []modelEntry
	activeModelIdx      int
	newModelProvider    string
	newModelID          string
	newModelBaseURL     string
	newModelNativeThink bool

	// Extensions, MCP, Skills.
	mcpList   []toggleItem
	extList   []toggleItem
	skillList []skillItem

	// Projects & Conversations.
	projects     []projectItem
	convs        []convItem
	activeConvID string

	// Metrics & Heatmap.
	ttftLabel        string
	tpsLabel         string
	totalTokensLabel string
	cacheHitLabel    string
	heatmapRange     string
	shortcuts        map[string]string

	// Active pi RPC client (standalone shell, decoupled from pi binary).
	piClient *pi.Client
	piFound  bool
}

// NewApp constructs the native UI state and kicks off non-blocking background discovery.
func NewApp(locale string) *App {
	lang := NormalizeLang(locale)
	_, err := pi.ResolveExecutable()

	a := &App{
		lang:             lang,
		settingsTab:      "models",
		extSubTab:        "mcp",
		privacyRedact:    true,
		codemode:         true,
		memlogEnabled:    true,
		toolPreset:       "default",
		mcpExposure:      "codemode",
		ttftLabel:        "1.4s",
		tpsLabel:         "195 token/s",
		totalTokensLabel: "4.3M tok",
		cacheHitLabel:    "93%",
		heatmapRange:     "total",
		piFound:          err == nil,
		newModelNativeThink: true,
		shortcuts: map[string]string{
			"newChat":     "Ctrl+N",
			"toggleLeft":  "Ctrl+B",
			"toggleRight": "Ctrl+Alt+B",
			"search":      "Ctrl+K",
			"steer":       "Ctrl+Enter",
			"archive":     "Ctrl+Alt+A",
			"settings":    "Ctrl+,",
		},
		models: []modelEntry{
			{ID: "group/ds", Provider: "custom", BaseURL: "http://127.0.0.1:3425/v1", NativeThink: true, EffortIdx: 3},
			{ID: "claude-sonnet-4.6", Provider: "anthropic", BaseURL: "https://api.anthropic.com", NativeThink: true, EffortIdx: 2},
			{ID: "gpt-4o-mini", Provider: "openai", BaseURL: "https://api.openai.com/v1", NativeThink: false, EffortIdx: 0},
		},
		mcpList: []toggleItem{
			{Name: "memlog", Tools: 5, Enabled: true},
			{Name: "github", Tools: 42, Enabled: true},
		},
		extList: []toggleItem{
			{Name: "magpie-mcp-resilience", Enabled: true},
			{Name: "never-stop", Enabled: true},
		},
		skillList: []skillItem{
			{Name: "project-guide", Selected: false},
			{Name: "workers-best-practices", Selected: false},
		},
		projects: []projectItem{
			{Name: "memlog", Path: `D:\用户\trevv\桌面\memlog`},
			{Name: "pi-desktop", Path: `D:\用户\trevv\桌面\pi-desktop`},
		},
		convs: []convItem{
			{
				ID:      "welcome",
				Title:   "Pi Desktop Native Shell",
				Project: "pi-desktop",
				Pinned:  true,
				Turns: []turnItem{
					{
						ID:       "t1",
						User:     "检查本机 pi CLI 连接与 memlog 集成状态",
						Duration: "共执行 1 秒",
						Thinking: "独立外壳启动完成，不阻塞主线程，后台异步扫描 ~/.pi/agent/sessions。",
						Reply:    "Pi Desktop 原生壳已就绪。点击左下角「设置」可配置模型、扩展与 MCP、用量热力图及快捷键。",
						Files:    []string{"main.go", "internal/pi/rpc.go", "internal/ui/app.go"},
					},
				},
			},
		},
		activeConvID: "welcome",
	}

	go a.loadLocalSessionsAsync()
	return a
}

func (a *App) loadLocalSessionsAsync() {
	store, err := session.OpenDefaultStore()
	if err != nil {
		return
	}
	defer store.Close()
	recent := store.RecentSessions(30)
	if len(recent) == 0 {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, s := range recent {
		a.convs = append(a.convs, convItem{
			ID:      s.ID,
			Title:   s.Title,
			Project: filepath.Base(s.ProjectPath),
		})
	}
}

func (a *App) activeConv() *convItem {
	for i := range a.convs {
		if a.convs[i].ID == a.activeConvID {
			return &a.convs[i]
		}
	}
	return &a.convs[0]
}

// View renders one frame of the Nova-styled three-column MyGo native interface.
func (a *App) View(c *mgui.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()

	tok := NovaTokens(a.darkMode)
	conv := a.activeConv()

	mgui.Column(c).Fill().Background(tok.Canvas).Children(func() {
		// Top Integrated Bar (No app name/logo; left collapse + search | fixed title | right actions)
		mgui.Row(c).FillWidth().Height(46).Padding(0, 12).AlignItems(mgui.Center).Justify(mgui.SpaceBetween).Background(tok.Canvas).Children(func() {
			mgui.Row(c).Gap(6).AlignItems(mgui.Center).Children(func() {
				if mgui.Button(c, "☰").Clicked() {
					a.leftCollapsed = !a.leftCollapsed
				}
				if mgui.Button(c, "⌕").Clicked() {
					a.settingsOpen = true
				}
			})

			mgui.Row(c).Gap(8).AlignItems(mgui.Center).Children(func() {
				mgui.Text(c, conv.Title).FontSize(13.5).Bold().TextColor(tok.Ink)
				if conv.Project != "" {
					mgui.Badge(c, conv.Project)
				}
			})

			mgui.Row(c).Gap(6).AlignItems(mgui.Center).Children(func() {
				if mgui.Button(c, "⋮").Clicked() {
					conv.Pinned = !conv.Pinned
				}
				if mgui.Button(c, "▤").Clicked() {
					a.rightCollapsed = !a.rightCollapsed
				}
			})
		})
		mgui.Divider(c)

		// Three-Column Body
		mgui.Row(c).Grow(1).FillWidth().Children(func() {
			// Left Sidebar
			if !a.leftCollapsed {
				mgui.Column(c).Width(264).FillHeight().Background(tok.SurfaceMuted).Padding(12, 10).Gap(6).Children(func() {
					if mgui.Button(c, "+ "+T(a.lang, "sidebar.newChat")).FillWidth().Clicked() {
						id := fmt.Sprintf("c_%d", len(a.convs)+1)
						a.convs = append([]convItem{{ID: id, Title: T(a.lang, "sidebar.newChat"), Project: "pi-desktop"}}, a.convs...)
						a.activeConvID = id
					}

					mgui.Text(c, T(a.lang, "sidebar.pinned")).FontSize(11.5).TextColor(tok.MutedDim)
					for i := range a.convs {
						if a.convs[i].Archived || !a.convs[i].Pinned {
							continue
						}
						if mgui.Button(c, a.convs[i].Title).FillWidth().Clicked() {
							a.activeConvID = a.convs[i].ID
							a.convs[i].Unread = false
						}
					}

					mgui.Text(c, T(a.lang, "sidebar.projects")).FontSize(11.5).TextColor(tok.MutedDim)
					for _, p := range a.projects {
						mgui.Row(c).FillWidth().Gap(6).AlignItems(mgui.Center).Children(func() {
							mgui.Text(c, p.Name).FontSize(13).Bold().TextColor(tok.Ink)
							mgui.Text(c, p.Path).FontSize(11).TextColor(tok.MutedDim)
						})
					}

					mgui.Text(c, T(a.lang, "sidebar.recent")).FontSize(11.5).TextColor(tok.MutedDim)
					for i := range a.convs {
						if a.convs[i].Archived || a.convs[i].Pinned {
							continue
						}
						if mgui.Button(c, a.convs[i].Title).FillWidth().Clicked() {
							a.activeConvID = a.convs[i].ID
							a.convs[i].Unread = false
						}
					}

					mgui.Box(c).Grow(1)
					mgui.Divider(c)
					if mgui.Button(c, "⚙ "+T(a.lang, "sidebar.settings")).FillWidth().Clicked() {
						a.settingsOpen = true
					}
				})
			}

			// Center Chat Column
			mgui.Column(c).Grow(1).FillHeight().Padding(20, 28).Gap(14).Children(func() {
				if !a.piFound {
					mgui.Box(c).FillWidth().Padding(10, 14).Radius(12).Background(tok.WarningSoft).Children(func() {
						mgui.Text(c, "未检测到本机 pi CLI，请先安装 @earendil-works/pi-coding-agent").FontSize(12.5).TextColor(tok.Ink)
					})
				}

				// Messages
				mgui.Column(c).Grow(1).FillWidth().Gap(16).Children(func() {
					for i := range conv.Turns {
						turn := &conv.Turns[i]
						mgui.Column(c).FillWidth().Gap(6).Children(func() {
							mgui.Box(c).Padding(8, 14).Radius(14).Background(tok.Sunken).Children(func() {
								mgui.Text(c, turn.User).FontSize(14).TextColor(tok.Ink)
							})
							if mgui.Button(c, turn.Duration+" ›").Clicked() {
								turn.Expanded = !turn.Expanded
							}
							if turn.Expanded {
								mgui.Text(c, turn.Thinking).FontSize(12.5).TextColor(tok.Muted)
							}
							mgui.Text(c, turn.Reply).FontSize(14.5).TextColor(tok.Ink)
							if len(turn.Files) > 0 {
								mgui.Row(c).FillWidth().Padding(6, 10).Radius(10).Border(1, tok.Hairline).Justify(mgui.SpaceBetween).AlignItems(mgui.Center).Children(func() {
									mgui.Text(c, fmt.Sprintf("%d files changed", len(turn.Files))).FontSize(12).TextColor(tok.Muted)
									if mgui.Button(c, "Review").Clicked() {
										a.rightCollapsed = false
									}
								})
							}
							mgui.Row(c).Gap(6).Children(func() {
								if mgui.Button(c, "复制").Clicked() {
									// Clipboard hook
								}
								if mgui.Button(c, "引用").Clicked() {
									a.inputText = "> " + turn.Reply + "\n\n" + a.inputText
								}
								if mgui.Button(c, "Fork").Clicked() {
									if a.piClient != nil {
										_ = a.piClient.Fork(turn.ID)
									}
								}
							})
						})
					}
				})

				// Follow-up Queue
				for qi := range a.queue {
					qText := a.queue[qi]
					mgui.Row(c).FillWidth().Padding(6, 10).Radius(10).Background(tok.SurfaceMuted).Justify(mgui.SpaceBetween).AlignItems(mgui.Center).Children(func() {
						mgui.Text(c, fmt.Sprintf("排队 #%d: %s", qi+1, qText)).FontSize(12).TextColor(tok.Ink)
						mgui.Row(c).Gap(6).Children(func() {
							if mgui.Button(c, "编辑").Clicked() {
								a.inputText = qText
								a.queue = append(a.queue[:qi], a.queue[qi+1:]...)
							}
							if mgui.Button(c, "删除").Clicked() {
								a.queue = append(a.queue[:qi], a.queue[qi+1:]...)
							}
						})
					})
				}

				// Composer Box
				mgui.Column(c).FillWidth().Padding(10, 14).Radius(20).Background(tok.Surface).Border(1, tok.HairlineStrong).Gap(8).Children(func() {
					mgui.EditableText(c, &a.inputText).FillWidth()
					mgui.Row(c).FillWidth().Justify(mgui.SpaceBetween).AlignItems(mgui.Center).Children(func() {
						mgui.Row(c).Gap(6).AlignItems(mgui.Center).Children(func() {
							authLabels := AuthModes(a.lang)
							if mgui.Button(c, authLabels[a.authModeIdx%len(authLabels)]).Clicked() {
								a.authModeIdx = (a.authModeIdx + 1) % len(authLabels)
							}
							if mgui.Button(c, "✦ Skills").Clicked() {
								a.settingsOpen = true
								a.settingsTab = "extensions"
								a.extSubTab = "skills"
							}
							wtLabel := "⎇"
							if a.worktreeOn {
								wtLabel = "⎇ Worktree"
							}
							if mgui.Button(c, wtLabel).Clicked() {
								a.worktreeOn = !a.worktreeOn
							}
						})
						mgui.Row(c).Gap(6).AlignItems(mgui.Center).Children(func() {
							curM := a.models[a.activeModelIdx%len(a.models)]
							if mgui.Button(c, curM.ID).Clicked() {
								a.activeModelIdx = (a.activeModelIdx + 1) % len(a.models)
							}
							if a.isRunning {
								if mgui.Button(c, "■").Background(tok.DangerSoft).Clicked() {
									a.isRunning = false
									if a.piClient != nil {
										_ = a.piClient.Abort()
									}
								}
							} else {
								if mgui.Button(c, "↑").Clicked() {
									a.submitPrompt()
								}
							}
						})
					})
				})

				// Bottom Metrics Bar (No AI disclaimer, no "pi running" text)
				mgui.Row(c).FillWidth().Gap(12).Children(func() {
					mgui.Text(c, fmt.Sprintf("TTFT %s · %s", a.ttftLabel, a.tpsLabel)).FontSize(11.5).TextColor(tok.MutedDim)
					mgui.Text(c, fmt.Sprintf("%s · 缓存命中 %s", a.totalTokensLabel, a.cacheHitLabel)).FontSize(11.5).TextColor(tok.MutedDim)
				})
			})

			// Right Panel (Files / Diff)
			if !a.rightCollapsed {
				mgui.Column(c).Width(320).FillHeight().Background(tok.SurfaceMuted).Padding(12, 14).Gap(8).Children(func() {
					mgui.Text(c, T(a.lang, "right.filesDiff")).FontSize(13).Bold().TextColor(tok.Ink)
					mgui.Divider(c)
					for _, t := range conv.Turns {
						for _, f := range t.Files {
							mgui.Text(c, f).FontSize(12).TextColor(tok.Ink)
						}
					}
				})
			}
		})
	})

	a.renderSettingsModal(c, tok)
}

func (a *App) submitPrompt() {
	text := strings.TrimSpace(a.inputText)
	if text == "" {
		return
	}
	a.inputText = ""
	if a.isRunning {
		a.queue = append(a.queue, text)
		return
	}
	conv := a.activeConv()
	conv.Turns = append(conv.Turns, turnItem{
		ID:       fmt.Sprintf("t_%d", len(conv.Turns)+1),
		User:     text,
		Duration: "共执行 1 秒",
		Thinking: "已通过 pi --mode rpc 路由处理。",
		Reply:    "已发送指令：" + text,
	})
	if a.piClient != nil {
		a.isRunning = true
		_ = a.piClient.Prompt(text)
	}
}
