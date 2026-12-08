package mygo

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/xuthus5/boxd/control"
)

func (c *Controller) terminalPage() {
	p := c.colors()
	c.pageScroll(func() {
		access := c.snapshot.Terminal
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if !access.Configured {
			c.card("terminal-empty", func() {
				c.sectionHeader("终端代理", "把当前 Mixed 入口转换成可复制的 HTTP / HTTPS 代理命令", nil)
				c.emptyState("还没有可用的 Mixed 入口", "启用 Mixed 入口并配置监听地址后，这里会生成终端代理命令。", func() {
					c.labeledAction(iconSettings, "前往入口设置", true).OnClick(func() {
						c.show(pageSettings)
					})
				})
				if access.Error != "" {
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(access.Error).Style(s.FontSize(11.5), s.TextColor(p.TextMuted))
				}
			})
			return
		}

		c.card("terminal-workspace", func() {
			c.sectionHeader("终端代理命令", "命令只写入剪贴板，不会执行任何 Shell 或系统命令", func() {
				if access.Source != nil {
					c.smallPill(access.Source.Name, p.Accent, p.AccentSoft)
				}
			})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if access.Error != "" {
				// TODO(mygo 1.0): .Background(p.DangerSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Border(p.Danger.Alpha(0.18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Padding(11, 12), s.Radius(10), s.Background(p.DangerSoft), s.BorderWidth(1), s.BorderColor(p.Danger.Alpha(0.18)), s.Align(s.Center), s.Gap(9)).Children(func() {
					// TODO(mygo 1.0): .TextColor(p.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Icon(iconAlert).Style(s.FontSize(15), s.TextColor(p.Danger))
					// TODO(mygo 1.0): .TextColor(p.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(access.Error).Style(s.FontSize(11.5), s.TextColor(p.Danger), s.Grow(1))
				})
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if access.Source != nil {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
					ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
						// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text("监听地址").Style(s.FontSize(10.5), s.FontWeight(600), s.TextColor(p.TextFaint), s.SingleLine(true))
						// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(listenAddressLabel(access.Source.Listen)).Style(s.FontSize(12), s.Font("monospace"), s.TextColor(p.TextMuted), s.SingleLine(true))
					})
					ui.Column().Style(s.Gap(3), s.Align(s.End)).Children(func() {
						// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text("检测时间").Style(s.FontSize(10.5), s.FontWeight(600), s.TextColor(p.TextFaint), s.SingleLine(true))
						// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(terminalTimeLabel(access.CheckedAt)).Style(s.FontSize(11.5), s.TextColor(p.TextMuted), s.SingleLine(true))
					})
				})
			}
			if len(access.Endpoints) > 0 {
				endpoint, ok := c.selectedTerminalEndpoint(access)
				c.terminalFamilyTabs(access)
				if !ok {
					c.emptyState("没有可用的代理地址", "检查 Mixed 监听地址与本机默认路由后重新检测。", nil)
					return
				}
				c.terminalEndpointCard(endpoint)
			}
			c.sectionDivider()
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(8)).Children(func() {
				// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Icon(iconAlert).Style(s.FontSize(13), s.TextColor(p.TextFaint))
				// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(terminalFamilyHint(access)).Style(s.FontSize(10.5), s.TextColor(p.TextFaint), s.Grow(1), s.LineHeight(1.5))
			})
		})
	})
}

func (c *Controller) terminalFamilyTabs(access control.TerminalAccess) {
	p := c.colors()
	ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		for _, endpoint := range access.Endpoints {
			endpoint := endpoint
			selected := endpoint.Family == c.terminalFamily
			button := ui.ButtonBase().Key("terminal-family-"+string(endpoint.Family)).
				Label(terminalFamilyName(endpoint.Family)).Style(s.Height(38), s.Padding(0, 12), s.Radius(9), s.Gap(8), s.Align(s.Center))
			if selected {
				button.Style(s.Background(p.AccentSoft), s.BorderWidth(1), s.BorderColor(p.Accent.Alpha(0.2)), s.TextColor(p.Accent))
			} else {
				button.Style(s.Background(p.SurfaceAlt), s.BorderWidth(1), s.BorderColor(p.BorderSoft), s.TextColor(p.TextMuted))
			}
			button.Children(func() {
				tone := p.TextFaint
				if endpoint.Available {
					tone = p.Success
				}
				// TODO(mygo 1.0): .Background(tone) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(6), s.Height(6), s.Radius(6), s.Background(tone))
				ui.Text(terminalFamilyName(endpoint.Family)).Style(s.FontSize(12), s.FontWeight(600), s.SingleLine(true))
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if selected {
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(endpoint.URL).Style(s.FontSize(10), s.Font("monospace"), s.TextColor(p.TextMuted), s.SingleLine(true))
				}
			})
			// TODO(mygo 1.0): this handler changes c.terminalFamily, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			button.OnClick(func() {
				c.terminalFamily = endpoint.Family
				c.invalidate()
			})
		}
	})
}

func (c *Controller) selectedTerminalEndpoint(access control.TerminalAccess) (control.TerminalEndpoint, bool) {
	var selected, fallback control.TerminalEndpoint
	hasSelected, hasFallback := false, false
	for _, endpoint := range access.Endpoints {
		if endpoint.Family == c.terminalFamily {
			selected, hasSelected = endpoint, true
			if endpoint.Available {
				return endpoint, true
			}
		}
		if endpoint.Available && !hasFallback {
			fallback, hasFallback = endpoint, true
		}
	}
	if hasFallback {
		c.terminalFamily = fallback.Family
		return fallback, true
	}
	if hasSelected {
		return selected, true
	}
	if len(access.Endpoints) > 0 {
		c.terminalFamily = access.Endpoints[0].Family
		return access.Endpoints[0], true
	}
	return control.TerminalEndpoint{}, false
}

func (c *Controller) terminalEndpointCard(endpoint control.TerminalEndpoint) {
	p := c.colors()
	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text(terminalFamilyName(endpoint.Family)+" 代理地址").Style(s.FontSize(12), s.FontWeight(650), s.SingleLine(true))
				// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(endpoint.URL).Style(s.FontSize(12), s.Font("monospace"), s.TextColor(p.TextMuted), s.SingleLine(true)).Tooltip(endpoint.URL)
			})
			c.smallPill(func() string {
				if endpoint.Available {
					return "可用"
				}
				return "不可用"
			}(), func() s.Color {
				if endpoint.Available {
					return p.Success
				}
				return p.Warning
			}(), func() s.Color {
				if endpoint.Available {
					return p.SuccessSoft
				}
				return p.WarningSoft
			}())
		})
		if !endpoint.Available {
			// TODO(mygo 1.0): .TextColor(p.Warning) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(terminalValueOrDefault(endpoint.Reason, "当前地址族没有可用的出口地址")).Style(s.FontSize(11.5), s.TextColor(p.Warning))
			return
		}
		for _, command := range endpoint.Commands {
			c.terminalCommandRow(command)
		}
	})
}

func (c *Controller) terminalCommandRow(command control.TerminalCommand) {
	p := c.colors()
	// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(p.BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Padding(12, 13), s.Radius(10), s.Background(p.SurfaceAlt), s.BorderWidth(1), s.BorderColor(p.BorderSoft), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text(command.Label).Style(s.FontSize(11.5), s.FontWeight(650), s.Grow(1), s.SingleLine(true))
			// TODO(mygo 1.0): .Background(p.Surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(p.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			button := ui.ButtonBase().Key("terminal-copy-"+command.ID).Label("复制 "+command.Label).
				Style(s.Height(28), s.Padding(0, 10), s.Radius(7), s.Background(p.Surface), s.BorderWidth(1), s.BorderColor(p.Border), s.TextColor(p.TextMuted))
			button.Children(func() {
				// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Icon(iconCopy).Style(s.FontSize(13), s.TextColor(p.TextMuted))
				// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("复制").Style(s.FontSize(11), s.FontWeight(600), s.TextColor(p.TextMuted))
			})
			button.OnClick(func() {
				c.copyTerminalCommand(command.Label, command.Command)
			})
		})
		// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(command.Command).Style(s.FontSize(10.5), s.Font("monospace"), s.TextColor(p.TextMuted), s.LineHeight(1.55))
	})
}

func terminalFamilyName(family control.TerminalFamily) string {
	if family == control.TerminalFamilyIPv6 {
		return "IPv6"
	}
	return "IPv4"
}

func terminalFamilyHint(access control.TerminalAccess) string {
	available := 0
	for _, endpoint := range access.Endpoints {
		if endpoint.Available {
			available++
		}
	}
	if len(access.Endpoints) > 1 {
		return fmt.Sprintf("检测到 %d 个地址族，其中 %d 个可用。双栈监听会同时展示 IPv4 与 IPv6，默认优先 IPv4。", len(access.Endpoints), available)
	}
	if access.Source != nil && access.Source.Listen.Host == "0.0.0.0" {
		return "当前仅监听 IPv4 通配地址，代理地址取本机默认路由的 IPv4 出口地址。"
	}
	return "代理命令使用当前检测到的地址；网络或路由变化后可点击“重新检测地址”。"
}

func terminalTimeLabel(value time.Time) string {
	if value.IsZero() {
		return "—"
	}
	return value.Local().Format("2006-01-02 15:04:05")
}

func terminalValueOrDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
