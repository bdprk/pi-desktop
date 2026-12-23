package ui

import (
	"fmt"

	mgui "github.com/egoist/mygo/ui"
)

func (a *App) renderSettingsModal(c *mgui.Context, tok Tokens) {
	if !a.settingsOpen {
		return
	}
	mgui.DialogBase(c, &a.settingsOpen, func(backdrop mgui.Element, panel mgui.Element) {
		backdrop.Background(mgui.RGBA(0, 0, 0, 72))
		panel.Background(tok.Surface).Radius(20).Border(1, tok.Hairline).Size(760, 520).Children(func() {
			mgui.Column(c).Fill().Children(func() {
				// Modal Header
				mgui.Row(c).FillWidth().Padding(14, 18).AlignItems(mgui.Center).Justify(mgui.SpaceBetween).Children(func() {
					mgui.Text(c, T(a.lang, "settings.title")).FontSize(15).Bold().TextColor(tok.Ink)
					if mgui.Button(c, "×").Clicked() {
						a.settingsOpen = false
					}
				})
				mgui.Divider(c)

				// Body: Left Nav + Right Content
				mgui.Row(c).Fill().Children(func() {
					mgui.Column(c).Width(168).FillHeight().Background(tok.SurfaceMuted).Padding(10, 10).Gap(4).Children(func() {
						tabs := [][2]string{
							{"models", "模型管理"},
							{"extensions", "扩展与 MCP"},
							{"advanced", "高级选项"},
							{"usage", "用量热力图"},
							{"archived", "已归档会话"},
							{"shortcuts", "快捷键"},
							{"appearance", "外观与语言"},
							{"updates", "版本与更新"},
						}
						if a.lang == "en" {
							tabs = [][2]string{
								{"models", "Models"},
								{"extensions", "Extensions & MCP"},
								{"advanced", "Advanced"},
								{"usage", "Usage Heatmap"},
								{"archived", "Archived"},
								{"shortcuts", "Shortcuts"},
								{"appearance", "Appearance"},
								{"updates", "Updates"},
							}
						}
						for _, tab := range tabs {
							btn := mgui.Button(c, tab[1]).FillWidth()
							if a.settingsTab == tab[0] {
								btn.Background(tok.Sunken)
							}
							if btn.Clicked() {
								a.settingsTab = tab[0]
							}
						}
					})

					mgui.Column(c).Grow(1).FillHeight().Padding(16, 20).Gap(12).Children(func() {
						switch a.settingsTab {
						case "models":
							a.renderModelsSettings(c, tok)
						case "extensions":
							a.renderExtensionsSettings(c, tok)
						case "advanced":
							a.renderAdvancedSettings(c, tok)
						case "usage":
							a.renderHeatmapSettings(c, tok)
						case "archived":
							a.renderArchivedSettings(c, tok)
						case "shortcuts":
							a.renderShortcutsSettings(c, tok)
						case "appearance":
							a.renderAppearanceSettings(c, tok)
						case "updates":
							mgui.Text(c, "Pi Desktop v0.1.0").FontSize(14).Bold().TextColor(tok.Ink)
							mgui.Text(c, "Standalone Windows Native Shell (MyGo)").FontSize(12).TextColor(tok.Muted)
						}
					})
				})
			})
		})
	})
}

func (a *App) renderModelsSettings(c *mgui.Context, tok Tokens) {
	mgui.Text(c, "添加模型").FontSize(14).Bold().TextColor(tok.Ink)
	mgui.Row(c).FillWidth().Gap(8).Children(func() {
		mgui.EditableText(c, &a.newModelProvider).Grow(1)
		mgui.EditableText(c, &a.newModelID).Grow(1)
	})
	mgui.Row(c).FillWidth().Gap(8).Children(func() {
		mgui.EditableText(c, &a.newModelBaseURL).Grow(1)
		mgui.Checkbox(c, &a.newModelNativeThink, "原生思考")
		if mgui.Button(c, "保存").Clicked() && a.newModelID != "" {
			a.models = append(a.models, modelEntry{
				ID:           a.newModelID,
				Provider:     a.newModelProvider,
				BaseURL:      a.newModelBaseURL,
				NativeThink:  a.newModelNativeThink,
				EffortIdx:    2,
			})
			a.newModelID = ""
		}
	})
	mgui.Divider(c)
	mgui.Text(c, fmt.Sprintf("已保存模型 (%d)", len(a.models))).FontSize(13).Bold().TextColor(tok.Ink)
	for i := range a.models {
		m := a.models[i]
		mgui.Row(c).FillWidth().Justify(mgui.SpaceBetween).AlignItems(mgui.Center).Children(func() {
			mgui.Text(c, fmt.Sprintf("%s · %s", m.ID, m.Provider)).FontSize(13).TextColor(tok.Ink)
			if mgui.Button(c, "删除").Clicked() && len(a.models) > 1 {
				a.models = append(a.models[:i], a.models[i+1:]...)
			}
		})
	}
}

func (a *App) renderExtensionsSettings(c *mgui.Context, tok Tokens) {
	mgui.Row(c).FillWidth().Gap(8).Children(func() {
		if mgui.Button(c, "MCP").Clicked() {
			a.extSubTab = "mcp"
		}
		if mgui.Button(c, "扩展").Clicked() {
			a.extSubTab = "extensions"
		}
		if mgui.Button(c, "技能").Clicked() {
			a.extSubTab = "skills"
		}
	})
	mgui.Divider(c)
	switch a.extSubTab {
	case "mcp":
		for i := range a.mcpList {
			m := &a.mcpList[i]
			mgui.Row(c).FillWidth().Justify(mgui.SpaceBetween).AlignItems(mgui.Center).Children(func() {
				mgui.Text(c, fmt.Sprintf("%s (%d tools)", m.Name, m.Tools)).FontSize(13).TextColor(tok.Ink)
				mgui.Row(c).Gap(8).AlignItems(mgui.Center).Children(func() {
					if mgui.Button(c, "测试连接").Clicked() {
						m.Status = "OK"
					}
					mgui.Checkbox(c, &m.Enabled, "")
				})
			})
		}
	case "extensions":
		for i := range a.extList {
			e := &a.extList[i]
			mgui.Row(c).FillWidth().Justify(mgui.SpaceBetween).AlignItems(mgui.Center).Children(func() {
				mgui.Text(c, e.Name).FontSize(13).TextColor(tok.Ink)
				mgui.Checkbox(c, &e.Enabled, "")
			})
		}
	default:
		for i := range a.skillList {
			sk := &a.skillList[i]
			mgui.Row(c).FillWidth().Justify(mgui.SpaceBetween).AlignItems(mgui.Center).Children(func() {
				mgui.Text(c, sk.Name).FontSize(13).TextColor(tok.Ink)
				mgui.Checkbox(c, &sk.Selected, "")
			})
		}
	}
}

func (a *App) renderAdvancedSettings(c *mgui.Context, tok Tokens) {
	mgui.Text(c, "默认最优配置").FontSize(14).Bold().TextColor(tok.Ink)
	mgui.Checkbox(c, &a.privacyRedact, "本地隐私脱敏（默认开启）")
	mgui.Checkbox(c, &a.codemode, "Code Mode（默认开启）")
	mgui.Checkbox(c, &a.memlogEnabled, "memlog 长期记忆（默认开启）")
	mgui.Row(c).FillWidth().Gap(8).AlignItems(mgui.Center).Children(func() {
		mgui.Text(c, "内置工具预设:").FontSize(13).TextColor(tok.Muted)
		for _, p := range []string{"none", "default", "full"} {
			if mgui.Button(c, p).Clicked() {
				a.toolPreset = p
			}
		}
	})
	mgui.Row(c).FillWidth().Gap(8).AlignItems(mgui.Center).Children(func() {
		mgui.Text(c, "MCP 统一暴露:").FontSize(13).TextColor(tok.Muted)
		for _, ex := range []string{"codemode", "deferred", "direct", "hidden"} {
			if mgui.Button(c, ex).Clicked() {
				a.mcpExposure = ex
			}
		}
	})
}

func (a *App) renderHeatmapSettings(c *mgui.Context, tok Tokens) {
	mgui.Row(c).FillWidth().Justify(mgui.SpaceBetween).AlignItems(mgui.Center).Children(func() {
		mgui.Text(c, "Token 活动").FontSize(14).Bold().TextColor(tok.Ink)
		mgui.Row(c).Gap(6).Children(func() {
			for _, r := range []string{"7", "30", "90", "total"} {
				if mgui.Button(c, r).Clicked() {
					a.heatmapRange = r
				}
			}
		})
	})
	mgui.Text(c, fmt.Sprintf("范围: %s · 累计 Token: %s", a.heatmapRange, a.totalTokensLabel)).FontSize(12).TextColor(tok.Muted)
	mgui.Row(c).Gap(4).Children(func() {
		heatColors := []mgui.Color{tok.Sunken, tok.AccentSoft, tok.Accent, tok.AccentAction, tok.Ink}
		for _, col := range heatColors {
			mgui.Box(c).Size(14, 14).Radius(4).Background(col)
		}
	})
}

func (a *App) renderArchivedSettings(c *mgui.Context, tok Tokens) {
	mgui.Text(c, "已归档会话（保留原始 .jsonl 文件）").FontSize(13).Bold().TextColor(tok.Ink)
	count := 0
	for i := range a.convs {
		if !a.convs[i].Archived {
			continue
		}
		count++
		mgui.Row(c).FillWidth().Justify(mgui.SpaceBetween).AlignItems(mgui.Center).Children(func() {
			mgui.Text(c, a.convs[i].Title).FontSize(13).TextColor(tok.Ink)
			if mgui.Button(c, "恢复").Clicked() {
				a.convs[i].Archived = false
			}
		})
	}
	if count == 0 {
		mgui.Text(c, "暂无已归档会话").FontSize(12.5).TextColor(tok.Muted)
	}
}

func (a *App) renderShortcutsSettings(c *mgui.Context, tok Tokens) {
	mgui.Text(c, "快捷键映射（与按钮 Tooltip 实时联动）").FontSize(13).Bold().TextColor(tok.Ink)
	for _, k := range []string{"newChat", "toggleLeft", "toggleRight", "search", "steer", "archive", "settings"} {
		mgui.Row(c).FillWidth().Justify(mgui.SpaceBetween).AlignItems(mgui.Center).Children(func() {
			mgui.Text(c, k).FontSize(13).TextColor(tok.Ink)
			mgui.Badge(c, a.shortcuts[k])
		})
	}
}

func (a *App) renderAppearanceSettings(c *mgui.Context, tok Tokens) {
	mgui.Checkbox(c, &a.darkMode, "深色模式 (Dark)")
	mgui.Row(c).Gap(8).AlignItems(mgui.Center).Children(func() {
		mgui.Text(c, "语言:").FontSize(13).TextColor(tok.Muted)
		if mgui.Button(c, "简体中文").Clicked() {
			a.lang = "zh-CN"
		}
		if mgui.Button(c, "English").Clicked() {
			a.lang = "en"
		}
	})
}
