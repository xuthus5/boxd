package mygo

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type palette struct {
	Background   s.Color
	Surface      s.Color
	SurfaceAlt   s.Color
	SurfaceHover s.Color
	Border       s.Color
	BorderSoft   s.Color
	Text         s.Color
	TextMuted    s.Color
	TextFaint    s.Color
	Accent       s.Color
	AccentSoft   s.Color
	AccentText   s.Color
	Indigo       s.Color
	Violet       s.Color
	VioletText   s.Color
	VioletSoft   s.Color
	Sky          s.Color
	SkyText      s.Color
	SkySoft      s.Color
	Success      s.Color
	SuccessSoft  s.Color
	Warning      s.Color
	WarningSoft  s.Color
	Danger       s.Color
	DangerSoft   s.Color
	Shadow       s.Color
	HeroFrom     s.Color
	HeroTo       s.Color
	Sidebar      s.Color
}

const (
	lightWindowBackground = "#f6f7fb"
	darkWindowBackground  = "#0b0f19"
)

func lightPalette() palette {
	return palette{
		Background:   s.Hex(lightWindowBackground),
		Surface:      s.Hex("#ffffff"),
		SurfaceAlt:   s.Hex("#f8f9fd"),
		SurfaceHover: s.Hex("#eef1f8"),
		Border:       s.Hex("#e3e7f0"),
		BorderSoft:   s.Hex("#edf0f6"),
		Text:         s.Hex("#141827"),
		TextMuted:    s.Hex("#667085"),
		TextFaint:    s.Hex("#737f93"),
		Accent:       s.Hex("#4f46e5"),
		AccentSoft:   s.Hex("#eef0ff"),
		AccentText:   s.Hex("#ffffff"),
		Indigo:       s.Hex("#6366f1"),
		Violet:       s.Hex("#8b5cf6"),
		VioletText:   s.Hex("#6d28d9"),
		VioletSoft:   s.Hex("#f2edff"),
		Sky:          s.Hex("#0ea5e9"),
		SkyText:      s.Hex("#0369a1"),
		SkySoft:      s.Hex("#e8f5fd"),
		Success:      s.Hex("#047857"),
		SuccessSoft:  s.Hex("#e9f9f2"),
		Warning:      s.Hex("#b45309"),
		WarningSoft:  s.Hex("#fff7e8"),
		Danger:       s.Hex("#c53040"),
		DangerSoft:   s.Hex("#fff0f1"),
		Shadow:       s.RGBA(31, 41, 55, 0.06),
		HeroFrom:     s.Hex("#eef0ff"),
		HeroTo:       s.Hex("#f2f8ff"),
		Sidebar:      s.Hex("#fbfcff"),
	}
}

func darkPalette() palette {
	return palette{
		Background:   s.Hex(darkWindowBackground),
		Surface:      s.Hex("#121827"),
		SurfaceAlt:   s.Hex("#172033"),
		SurfaceHover: s.Hex("#1d2940"),
		Border:       s.Hex("#263149"),
		BorderSoft:   s.Hex("#1e283c"),
		Text:         s.Hex("#f3f5fb"),
		TextMuted:    s.Hex("#9aa6bd"),
		TextFaint:    s.Hex("#748199"),
		Accent:       s.Hex("#818cf8"),
		AccentSoft:   s.Hex("#20264a"),
		AccentText:   s.Hex("#0b0f19"),
		Indigo:       s.Hex("#818cf8"),
		Violet:       s.Hex("#a78bfa"),
		VioletText:   s.Hex("#c4b5fd"),
		VioletSoft:   s.Hex("#2a2144"),
		Sky:          s.Hex("#38bdf8"),
		SkyText:      s.Hex("#7dd3fc"),
		SkySoft:      s.Hex("#102b3e"),
		Success:      s.Hex("#34d399"),
		SuccessSoft:  s.Hex("#123629"),
		Warning:      s.Hex("#fbbf24"),
		WarningSoft:  s.Hex("#3b2a0c"),
		Danger:       s.Hex("#fb7185"),
		DangerSoft:   s.Hex("#3a1722"),
		Shadow:       s.RGBA(0, 0, 0, 0.24),
		HeroFrom:     s.Hex("#18203d"),
		HeroTo:       s.Hex("#102a3b"),
		Sidebar:      s.Hex("#0f1421"),
	}
}

func windowBackgroundColor(dark bool) string {
	if dark {
		return darkWindowBackground
	}
	return lightWindowBackground
}

func (c *Controller) colors() palette {
	if c.dark {
		return darkPalette()
	}
	return lightPalette()
}

func (c *Controller) applyTheme() palette {
	ctx := ui.Current()
	p := c.colors()
	theme := ui.LightTheme()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if c.dark {
		theme = ui.DarkTheme()
	}
	theme.Background = p.Background
	theme.Surface = p.Surface
	theme.SurfaceHover = p.SurfaceHover
	theme.SurfacePressed = p.SurfaceHover.Mix(p.Border, 0.35)
	theme.Border = p.Border
	theme.Text = p.Text
	theme.TextMuted = p.TextMuted
	theme.Accent = p.Accent
	theme.AccentHover = p.Indigo.Mix(p.Violet, 0.35)
	theme.AccentPressed = p.Accent.Mix(s.Hex("#000000"), 0.16)
	theme.AccentText = p.AccentText
	theme.InactiveAccent = p.Accent
	theme.Danger = p.Danger
	theme.Warning = p.Warning
	theme.Success = p.Success
	theme.Selection = p.Accent.Alpha(0.22)
	theme.Focus = p.Accent.Alpha(0.6)
	theme.Inverse = p.Text
	theme.InverseText = p.Background
	theme.Scrollbar = p.TextMuted.Alpha(0.32)
	theme.ScrollbarWidth = 5
	theme.Radius = 10
	theme.Spacing = 4
	theme.FontSize = 14
	ctx.SetTheme(theme)
	return p
}

func (c *Controller) brandGradient(e ui.Element) ui.Element {
	p := c.colors()
	return e.Style(ui.GradientFill(ui.LinearGradient{
		Angle: 120,
		Stops: []ui.GradientStop{
			{Color: p.Indigo, At: 0},
			{Color: p.Violet, At: 0.55},
			{Color: p.Sky, At: 1},
		},
		Oklab: true,
	}))
}

func (c *Controller) heroGradient(e ui.Element) ui.Element {
	p := c.colors()
	return e.Style(ui.GradientFill(ui.LinearGradient{
		Angle: 115,
		Stops: []ui.GradientStop{
			{Color: p.HeroFrom, At: 0},
			{Color: p.HeroTo, At: 1},
		},
		Oklab: true,
	}))
}
