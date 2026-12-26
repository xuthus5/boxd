package mygo

import (
	"fmt"
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (c *Controller) card(key string, fn func()) ui.Element {
	p := c.colors()
	// TODO(mygo 1.0): .Background(p.Surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(p.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Key(key).Style(s.Width(s.Fill), s.MinWidth(0), s.Background(p.Surface), s.BorderWidth(1), s.BorderColor(p.Border), s.Radius(14), s.Padding(20), s.Gap(16)).Children(fn)
}

func (c *Controller) softCard(key string, fn func()) ui.Element {
	p := c.colors()
	// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(p.BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Key(key).Style(s.Width(s.Fill), s.MinWidth(0), s.Background(p.SurfaceAlt), s.BorderWidth(1), s.BorderColor(p.BorderSoft), s.Radius(12), s.Padding(16), s.Gap(10)).Children(fn)
}

func (c *Controller) sectionHeader(title, subtitle string, actions func()) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
			ui.Text(title).Style(s.FontSize(15), s.FontWeight(660), s.SingleLine(true))
			if subtitle != "" {
				// TODO(mygo 1.0): .TextColor(c.colors().TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(subtitle).Style(s.FontSize(11.5), s.TextColor(c.colors().TextMuted), s.SingleLine(true))
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if actions != nil {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(actions)
		}
	})
}

func (c *Controller) sectionDivider() {
	// TODO(mygo 1.0): .Background(c.colors().BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(c.colors().BorderSoft))
}

func (c *Controller) compactStat(label, value, hint string, tone s.Color) {
	p := c.colors()
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(7)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(7)).Children(func() {
			ui.Box().Style(s.Width(6), s.Height(6), s.Radius(6), s.Background(tone))
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(11), s.FontWeight(600), s.TextColor(p.TextMuted), s.SingleLine(true))
		})
		ui.Text(value).Style(s.FontSize(23), s.FontWeight(700), s.SingleLine(true)).Tooltip(value)
		if hint != "" {
			// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(hint).Style(s.FontSize(10.5), s.TextColor(p.TextFaint), s.SingleLine(true)).Tooltip(hint)
		}
	})
}

func (c *Controller) verticalRule() {
	// TODO(mygo 1.0): .Background(c.colors().BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Width(1), s.Height(54), s.Background(c.colors().BorderSoft))
}

func (c *Controller) iconAction(icon *ui.SVG, label string, danger bool) ui.Element {
	p := c.colors()
	button := ui.ButtonBase().Key("action-"+label).Label(label).Style(s.Width(32), s.Height(32), s.Radius(9), s.Padding(0))
	if danger {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		button.Tooltip(label).Style(s.TextColor(p.Danger), s.Background(p.DangerSoft))
	} else {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		button.Tooltip(label).Style(s.TextColor(p.TextMuted), s.Background(p.SurfaceAlt))
	}
	return button.Children(func() {
		// TODO(mygo 1.0): .TextColor(func() s.Color { if danger { return p.Danger } return p.TextMuted }()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Icon(icon).Style(s.FontSize(16), s.TextColor(func() s.Color {
			if danger {
				return p.Danger
			}
			return p.TextMuted
		}()))
	})
}

// tableActionColumnWidth returns the width an action column needs to show
// buttons icon actions without clipping. Each icon action is 32 DIPs wide,
// actions sit 4 DIPs apart, and a table cell pads 10 DIPs on each side at
// the default theme spacing. The extra 4 DIPs keep the last button clear
// of the cell's clip edge.
func tableActionColumnWidth(buttons int) float32 {
	if buttons <= 0 {
		return 0
	}
	return float32(buttons*32+(buttons-1)*4) + 24
}

func (c *Controller) labeledAction(icon *ui.SVG, label string, primary bool) ui.Element {
	return c.actionButton(icon, label, primary, false)
}

func (c *Controller) loadingAction(label string, primary bool) ui.Element {
	return c.actionButton(nil, label, primary, true)
}

func (c *Controller) actionButton(icon *ui.SVG, label string, primary, loading bool) ui.Element {
	p := c.colors()
	button := ui.ButtonBase().Key("action-"+label).Label(label).Style(s.Height(34), s.Padding(0, 13), s.Radius(9), s.Gap(7), s.Align(s.Center))
	if primary {
		// TODO(mygo 1.0): .TextColor(p.AccentText) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		c.brandGradient(button).Style(s.TextColor(p.AccentText))
	} else {
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		button.Style(s.Background(p.SurfaceAlt), s.BorderWidth(1), s.BorderColor(p.Border), s.TextColor(p.Text))
	}
	if loading {
		button.Disabled(true).DimDisabled(false)
	}
	return button.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if loading {
			ui.Spinner().Label(label).Style(s.Width(16), s.Height(16), s.TextColor(func() s.Color {
				if primary {
					return p.AccentText
				}
				return p.TextMuted
			}()))
		} else if icon != nil {
			// TODO(mygo 1.0): .TextColor(func() s.Color { if primary { return p.AccentText } return p.TextMuted }()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Icon(icon).Style(s.FontSize(15), s.TextColor(func() s.Color {
				if primary {
					return p.AccentText
				}
				return p.TextMuted
			}()))
		}
		ui.Text(label).Style(s.FontSize(12.5), s.FontWeight(600), s.SingleLine(true))
	})
}

func (c *Controller) tonedAction(icon *ui.SVG, label string, tone, fill s.Color) ui.Element {
	// TODO(mygo 1.0): .Border(tone.Alpha(0.22)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	button := ui.ButtonBase().Key("action-"+label).Label(label).Style(s.Height(34), s.Padding(0, 13), s.Radius(9), s.Gap(7), s.Align(s.Center), s.Background(fill), s.BorderWidth(1), s.BorderColor(tone.Alpha(0.22)), s.TextColor(tone))
	return button.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if icon != nil {
			ui.Icon(icon).Style(s.FontSize(15), s.TextColor(tone))
		}
		ui.Text(label).Style(s.FontSize(12.5), s.FontWeight(600), s.SingleLine(true), s.TextColor(tone))
	})
}

func (c *Controller) dangerAction(label string) ui.Element {
	p := c.colors()
	// TODO(mygo 1.0): .Background(p.DangerSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(p.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.ButtonBase().Key("danger-"+label).Label(label).Style(s.Height(34), s.Padding(0, 13), s.Radius(9), s.Background(p.DangerSoft), s.TextColor(p.Danger)).Children(func() {
		// TODO(mygo 1.0): .TextColor(p.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(12.5), s.FontWeight(600), s.SingleLine(true), s.TextColor(p.Danger))
	})
}

func (c *Controller) smallPill(text string, tone s.Color, fill s.Color) {
	ui.Row().Style(s.Height(24), s.Padding(0, 8), s.Radius(7), s.Background(fill), s.Align(s.Center)).Children(func() {
		ui.Text(text).Style(s.FontSize(10.5), s.FontWeight(650), s.TextColor(tone), s.SingleLine(true))
	})
}

func (c *Controller) emptyState(title, hint string, action func()) {
	p := c.colors()
	ui.Column().Style(s.Width(s.Fill), s.Padding(34, 18), s.Gap(8), s.Align(s.Center)).Children(func() {
		// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(p.BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(40), s.Height(40), s.Radius(12), s.Background(p.SurfaceAlt), s.BorderWidth(1), s.BorderColor(p.BorderSoft), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Icon(navIcon(c.page)).Style(s.FontSize(18), s.TextColor(p.TextFaint))
		})
		// TODO(mygo 1.0): .TextColor(p.Text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(s.FontSize(13), s.FontWeight(650), s.TextColor(p.Text))
		// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(hint).Style(s.FontSize(12), s.TextColor(p.TextMuted), s.TextAlign(s.Center))
		if action != nil {
			action()
		}
	})
}

func tableCell(text string, color s.Color) {
	ui.Text(text).Style(s.FontSize(12.5), s.SingleLine(true), s.TextColor(color)).Tooltip(text)
}

func tableMonoCell(text string, color s.Color) {
	ui.Text(text).Style(s.FontSize(11.5), s.Font("monospace"), s.SingleLine(true), s.TextColor(color)).Tooltip(text)
}

func (c *Controller) tableHeight() float32 {
	ctx := ui.Current()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	h := ctx.Size().Get().Height
	return max(300, h-300)
}

func (c *Controller) tableHeightForRows(rows int) float32 {
	const rowHeight = 42
	contentHeight := float32(max(rows, 1)*rowHeight + 54)
	return min(c.tableHeight(), max(110, contentHeight))
}

const (
	spaciousTableRowHeight = 46
	spaciousTableRowGap    = 8
	spaciousTableChrome    = 34
)

func (c *Controller) spaciousTableHeightForRows(rows int) float32 {
	contentHeight := float32(max(rows, 1)*spaciousTableRowHeight+max(rows-1, 0)*spaciousTableRowGap) + spaciousTableChrome
	return min(c.tableHeight(), max(110, contentHeight))
}

func (c *Controller) styleSpaciousTable(tb *ui.TableElement[rowKey, int], rows int) *ui.TableElement[rowKey, int] {
	p := c.colors()
	tb.RowHeight(spaciousTableRowHeight)
	tb.RoundRows()
	tb.Rows.RowStyle(s.Of(
		s.Background(p.SurfaceAlt),
		s.Hover(s.Background(p.SurfaceHover)),
	))
	tb.Rows.Style(s.Gap(spaciousTableRowGap))
	return tb.Style(s.Height(c.spaciousTableHeightForRows(rows)))
}

func (c *Controller) stripedRowBackground(index int) s.Color {
	p := c.colors()
	if index%2 == 1 {
		return p.SurfaceAlt
	}
	return p.Surface
}

func humanBytes(value int64) string {
	if value < 1024 {
		return fmt.Sprintf("%d B", value)
	}
	units := []string{"KB", "MB", "GB", "TB"}
	number := float64(value)
	unit := "B"
	for _, next := range units {
		number /= 1024
		unit = next
		if number < 1024 {
			break
		}
	}
	if number >= 100 {
		return fmt.Sprintf("%.0f %s", number, unit)
	}
	return fmt.Sprintf("%.1f %s", number, unit)
}

func humanRate(value int64) string {
	if value <= 0 {
		return "—"
	}
	return humanBytes(value) + "/s"
}

func percent(value, total int) string {
	if total <= 0 {
		return "0%"
	}
	return fmt.Sprintf("%d%%", int(math.Round(float64(value)*100/float64(total))))
}

func shortTime(value time.Time) string {
	if value.IsZero() {
		return "—"
	}
	return value.Local().Format("01-02 15:04")
}

func fullTime(value time.Time) string {
	if value.IsZero() {
		return "—"
	}
	return value.Local().Format("2006-01-02 15:04:05")
}

func relativeTime(value time.Time) string {
	if value.IsZero() {
		return "从未"
	}
	delta := time.Since(value)
	if delta < 0 {
		delta = 0
	}
	switch {
	case delta < time.Minute:
		return "刚刚"
	case delta < time.Hour:
		return fmt.Sprintf("%d 分钟前", int(delta.Minutes()))
	case delta < 24*time.Hour:
		return fmt.Sprintf("%d 小时前", int(delta.Hours()))
	default:
		return fmt.Sprintf("%d 天前", int(delta.Hours()/24))
	}
}

func duration(value time.Duration) string {
	if value <= 0 {
		return "—"
	}
	if value < time.Millisecond {
		return fmt.Sprintf("%.0f µs", float64(value.Microseconds()))
	}
	if value < time.Second {
		return fmt.Sprintf("%.0f ms", float64(value.Milliseconds()))
	}
	return fmt.Sprintf("%.2f s", value.Seconds())
}

func oneLine(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func logLevelColor(p palette, level string) s.Color {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "trace":
		return p.TextFaint
	case "debug":
		return p.Violet
	case "info":
		return p.Sky
	case "warn", "warning":
		return p.Warning
	case "error", "fatal", "panic":
		return p.Danger
	default:
		return p.TextMuted
	}
}

func protocolLabel(protocol string) string {
	switch protocol {
	case "shadowsocks", "ss":
		return "Shadowsocks"
	case "vmess":
		return "VMess"
	case "vless":
		return "VLESS"
	case "trojan":
		return "Trojan"
	case "hysteria2", "hy2":
		return "Hysteria2"
	case "hysteria":
		return "Hysteria"
	case "tuic":
		return "TUIC"
	case "anytls":
		return "AnyTLS"
	case "wireguard":
		return "WireGuard"
	default:
		return protocol
	}
}

func groupKindLabel(kind string) string {
	switch kind {
	case "urltest":
		return "自动测速"
	case "selector":
		return "手动选择"
	default:
		return kind
	}
}

func routeModeLabel(mode string) string {
	switch mode {
	case "global":
		return "全局代理"
	case "direct":
		return "全局直连"
	case "rules":
		return "规则分流"
	default:
		return mode
	}
}

func routeActionLabel(action string) string {
	switch action {
	case "direct":
		return "直连"
	case "reject":
		return "拒绝"
	case "egress":
		return "指定出口"
	default:
		return action
	}
}
