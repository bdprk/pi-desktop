package ui

import (
	"time"

	mgui "github.com/egoist/mygo/ui"
)

// FontStack is the Nova UI typeface stack. MyGo accepts a comma separated
// family list and falls back through it as the browser would.
const FontStack = `"Geist", "PingFang SC", "Microsoft YaHei", "Segoe UI", sans-serif`

// MonoStack is the Nova code, path and metric typeface stack.
const MonoStack = `"Geist Mono", "Cascadia Code", Consolas, monospace`

// EaseContinuity is the single motion curve used by the interface. It keeps
// drawers, popovers and hover states feeling like one physical surface.
const EaseContinuity = "cubic-bezier(0.32, 0.72, 0, 1)"

// Tokens is the complete Nova design-token set. Colors are the tokens named
// by UI_SPEC.md and preview/styles.css; the remaining fields provide the
// radii, type scale, spacing scale, layout metrics and heatmap palette the
// native widgets need so that no view hard-codes a visual value.
type Tokens struct {
	Name string
	Dark bool

	// Color tokens.
	Canvas         mgui.Color
	Surface        mgui.Color
	SurfaceMuted   mgui.Color
	Sunken         mgui.Color
	Bubble         mgui.Color
	Ink            mgui.Color
	Muted          mgui.Color
	MutedDim       mgui.Color
	Hairline       mgui.Color
	HairlineStrong mgui.Color
	Accent         mgui.Color
	AccentAction   mgui.Color
	AccentSoft     mgui.Color
	AccentText     mgui.Color
	Success        mgui.Color
	SuccessSoft    mgui.Color
	Warning        mgui.Color
	WarningSoft    mgui.Color
	Danger         mgui.Color
	DangerSoft     mgui.Color
	Selection      mgui.Color
	Focus          mgui.Color
	Inverse        mgui.Color
	InverseText    mgui.Color
	InactiveAccent mgui.Color
	Scrollbar      mgui.Color

	// Typography tokens.
	Font            string
	Mono            string
	FontSize        float32
	FontSizeMicro   float32
	FontSizeCaption float32
	FontSizeSmall   float32
	FontSizeBody    float32
	FontSizeTitle   float32
	FontSizeHeading float32
	LineHeightTight float32
	LineHeightBody  float32
	LineHeightLoose float32

	// Corner-radius tokens.
	RadiusControl  float32
	RadiusRow      float32
	RadiusPanel    float32
	RadiusSheet    float32
	RadiusComposer float32
	RadiusBubble   float32
	RadiusIcon     float32
	RadiusPill     float32

	// Spacing tokens, in DIPs. Spacing is the 4 DIP base unit.
	Spacing float32
	Space1  float32
	Space2  float32
	Space3  float32
	Space4  float32
	Space5  float32
	Space6  float32
	Space7  float32
	Space8  float32
	Space10 float32

	// Layout metrics from UI_SPEC.md.
	TopBarHeight      float32
	SidebarWidth      float32
	RightPanelWidth   float32
	ContentMaxWidth   float32
	ComposerMinHeight float32
	ComposerMaxHeight float32
	IconSize          float32
	IconStrokeWidth   float32

	// Motion tokens.
	Ease         string
	DurationFast time.Duration
	DurationBase time.Duration
	DurationSlow time.Duration

	// Heat is the five-step blue heatmap scale: 0 is no activity and 4 is
	// the highest activity level.
	Heat [5]mgui.Color
}

// DesignTokens is an alias kept for callers that prefer the full name.
type DesignTokens = Tokens

// NovaLight returns the default, complete light token set.
func NovaLight() Tokens {
	return Tokens{
		Name: "nova-light",
		Dark: false,

		Canvas:         mgui.Hex("#fcfcfc"),
		Surface:        mgui.Hex("#ffffff"),
		SurfaceMuted:   mgui.Hex("#f7f7f7"),
		Sunken:         mgui.Hex("#f0f0f0"),
		Bubble:         mgui.Hex("#f0f0f0"),
		Ink:            mgui.Hex("#141414"),
		Muted:          mgui.Hex("#6b6b6b"),
		MutedDim:       mgui.Hex("#8a8a8a"),
		Hairline:       mgui.Hex("#e8e8e8"),
		HairlineStrong: mgui.Hex("#d8d8d8"),
		Accent:         mgui.Hex("#1084fe"),
		AccentAction:   mgui.Hex("#0c64c1"),
		AccentSoft:     mgui.Hex("#e8f3ff"),
		AccentText:     mgui.Hex("#ffffff"),
		Success:        mgui.Hex("#009957"),
		SuccessSoft:    mgui.Hex("#e6f6ef"),
		Warning:        mgui.Hex("#b45309"),
		WarningSoft:    mgui.Hex("#fdf1e3"),
		Danger:         mgui.Hex("#c21d2e"),
		DangerSoft:     mgui.Hex("#fcecee"),
		Selection:      mgui.RGBA(16, 132, 254, 0.22),
		Focus:          mgui.RGBA(16, 132, 254, 0.50),
		Inverse:        mgui.Hex("#141414"),
		InverseText:    mgui.Hex("#fcfcfc"),
		InactiveAccent: mgui.Hex("#8a8a8a"),
		Scrollbar:      mgui.RGBA(20, 20, 20, 0.24),

		Font:            FontStack,
		Mono:            MonoStack,
		FontSize:        14,
		FontSizeMicro:   10.5,
		FontSizeCaption: 11.5,
		FontSizeSmall:   12.5,
		FontSizeBody:    14,
		FontSizeTitle:   15,
		FontSizeHeading: 17,
		LineHeightTight: 1.35,
		LineHeightBody:  1.55,
		LineHeightLoose: 1.65,

		RadiusControl:  10,
		RadiusRow:      12,
		RadiusPanel:    20,
		RadiusSheet:    24,
		RadiusComposer: 24,
		RadiusBubble:   16,
		RadiusIcon:     8,
		RadiusPill:     999,

		Spacing: 4,
		Space1:  4,
		Space2:  8,
		Space3:  12,
		Space4:  16,
		Space5:  20,
		Space6:  24,
		Space7:  28,
		Space8:  32,
		Space10: 40,

		TopBarHeight:      48,
		SidebarWidth:      268,
		RightPanelWidth:   340,
		ContentMaxWidth:   780,
		ComposerMinHeight: 52,
		ComposerMaxHeight: 180,
		IconSize:          17,
		IconStrokeWidth:   1.5,

		Ease:         EaseContinuity,
		DurationFast: 140 * time.Millisecond,
		DurationBase: 180 * time.Millisecond,
		DurationSlow: 260 * time.Millisecond,

		Heat: [5]mgui.Color{
			mgui.Hex("#efefef"),
			mgui.Hex("#cde5ff"),
			mgui.Hex("#6eb3ff"),
			mgui.Hex("#1084fe"),
			mgui.Hex("#064a96"),
		},
	}
}

// NovaDark returns the complete dark token set.
func NovaDark() Tokens {
	return Tokens{
		Name: "nova-dark",
		Dark: true,

		Canvas:         mgui.Hex("#111113"),
		Surface:        mgui.Hex("#18181b"),
		SurfaceMuted:   mgui.Hex("#151518"),
		Sunken:         mgui.Hex("#222226"),
		Bubble:         mgui.Hex("#222226"),
		Ink:            mgui.Hex("#f4f4f5"),
		Muted:          mgui.Hex("#a1a1aa"),
		MutedDim:       mgui.Hex("#71717a"),
		Hairline:       mgui.Hex("#27272a"),
		HairlineStrong: mgui.Hex("#3f3f46"),
		Accent:         mgui.Hex("#3b9eff"),
		AccentAction:   mgui.Hex("#60b0ff"),
		AccentSoft:     mgui.RGBA(59, 158, 255, 0.16),
		AccentText:     mgui.Hex("#0b1220"),
		Success:        mgui.Hex("#22c55e"),
		SuccessSoft:    mgui.RGBA(34, 197, 94, 0.14),
		Warning:        mgui.Hex("#fbbf24"),
		WarningSoft:    mgui.RGBA(251, 191, 36, 0.14),
		Danger:         mgui.Hex("#f87171"),
		DangerSoft:     mgui.RGBA(248, 113, 113, 0.14),
		Selection:      mgui.RGBA(59, 158, 255, 0.28),
		Focus:          mgui.RGBA(59, 158, 255, 0.60),
		Inverse:        mgui.Hex("#f4f4f5"),
		InverseText:    mgui.Hex("#111113"),
		InactiveAccent: mgui.Hex("#52525b"),
		Scrollbar:      mgui.RGBA(244, 244, 245, 0.24),

		Font:            FontStack,
		Mono:            MonoStack,
		FontSize:        14,
		FontSizeMicro:   10.5,
		FontSizeCaption: 11.5,
		FontSizeSmall:   12.5,
		FontSizeBody:    14,
		FontSizeTitle:   15,
		FontSizeHeading: 17,
		LineHeightTight: 1.35,
		LineHeightBody:  1.55,
		LineHeightLoose: 1.65,

		RadiusControl:  10,
		RadiusRow:      12,
		RadiusPanel:    20,
		RadiusSheet:    24,
		RadiusComposer: 24,
		RadiusBubble:   16,
		RadiusIcon:     8,
		RadiusPill:     999,

		Spacing: 4,
		Space1:  4,
		Space2:  8,
		Space3:  12,
		Space4:  16,
		Space5:  20,
		Space6:  24,
		Space7:  28,
		Space8:  32,
		Space10: 40,

		TopBarHeight:      48,
		SidebarWidth:      268,
		RightPanelWidth:   340,
		ContentMaxWidth:   780,
		ComposerMinHeight: 52,
		ComposerMaxHeight: 180,
		IconSize:          17,
		IconStrokeWidth:   1.5,

		Ease:         EaseContinuity,
		DurationFast: 140 * time.Millisecond,
		DurationBase: 180 * time.Millisecond,
		DurationSlow: 260 * time.Millisecond,

		Heat: [5]mgui.Color{
			mgui.Hex("#222226"),
			mgui.Hex("#163354"),
			mgui.Hex("#1d5594"),
			mgui.Hex("#2b82e6"),
			mgui.Hex("#6cb4ff"),
		},
	}
}

// NovaTokens returns the Nova token set for the requested appearance.
func NovaTokens(dark bool) Tokens {
	if dark {
		return NovaDark()
	}
	return NovaLight()
}

// LightTokens is a convenience alias for NovaLight.
func LightTokens() Tokens { return NovaLight() }

// DarkTokens is a convenience alias for NovaDark.
func DarkTokens() Tokens { return NovaDark() }

// Space returns n units of the spacing scale, like MyGo's Theme.Space.
func (t Tokens) Space(n float32) float32 {
	unit := t.Spacing
	if unit <= 0 {
		unit = 4
	}
	return n * unit
}

// HeatLevel returns a heatmap color, clamping levels outside 0–4.
func (t Tokens) HeatLevel(level int) mgui.Color {
	if level < 0 {
		level = 0
	}
	if level > 4 {
		level = 4
	}
	return t.Heat[level]
}

// MyGoTheme maps the Nova tokens onto MyGo's widget theme. Every color and
// metric a built-in widget can use is filled in, so switching between light
// and dark never leaves a default MyGo color showing through.
func (t Tokens) MyGoTheme() *mgui.Theme {
	theme := mgui.LightTheme()
	if t.Dark {
		theme = mgui.DarkTheme()
	}
	theme.Dark = t.Dark
	theme.Background = t.Canvas
	theme.Surface = t.Surface
	theme.SurfaceHover = t.Sunken
	theme.SurfacePressed = t.Sunken.Mix(t.HairlineStrong, 0.55)
	theme.Border = t.HairlineStrong
	theme.Text = t.Ink
	theme.TextMuted = t.Muted
	theme.Accent = t.Accent
	theme.AccentHover = t.AccentAction
	theme.AccentPressed = t.AccentAction.Mix(t.Ink, 0.18)
	theme.AccentText = t.AccentText
	theme.InactiveAccent = t.InactiveAccent
	theme.Danger = t.Danger
	theme.Warning = t.Warning
	theme.Success = t.Success
	theme.Selection = t.Selection
	theme.Focus = t.Focus
	theme.FocusRingWidth = 2
	theme.FocusRingOffset = 1
	theme.Inverse = t.Inverse
	theme.InverseText = t.InverseText
	theme.Scrollbar = t.Scrollbar
	theme.ScrollbarWidth = 6
	theme.Radius = t.RadiusControl
	theme.Spacing = t.Spacing
	theme.FontSize = t.FontSize
	theme.Font = t.Font
	return theme
}

// NovaTheme returns the MyGo theme for the Nova light or dark token set.
func NovaTheme(dark bool) *mgui.Theme { return NovaTokens(dark).MyGoTheme() }

// LightTheme returns the MyGo theme built from the Nova light tokens.
func LightTheme() *mgui.Theme { return NovaTheme(false) }

// DarkTheme returns the MyGo theme built from the Nova dark tokens.
func DarkTheme() *mgui.Theme { return NovaTheme(true) }
