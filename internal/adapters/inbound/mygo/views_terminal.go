package mygo

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/xuthus5/boxd/control"
)

func (c *Controller) terminalPage(ctx *ui.Context) {
	p := c.colors()
	c.pageScroll(ctx, func() {
		access := c.snapshot.Terminal
		if !access.Configured {
			c.card(ctx, "terminal-empty", func() {
				c.sectionHeader(ctx, "终端代理", "把当前 Mixed 入口转换成可复制的 HTTP / HTTPS 代理命令", nil)
				c.emptyState(ctx, "还没有可用的 Mixed 入口", "启用 Mixed 入口并配置监听地址后，这里会生成终端代理命令。", func() {
					if c.labeledAction(ctx, iconSettings, "前往入口设置", true).Clicked() {
						c.show(pageSettings)
					}
				})
				if access.Error != "" {
					ui.Text(ctx, access.Error).FontSize(11.5).TextColor(p.TextMuted).Wrap()
				}
			})
			return
		}

		c.card(ctx, "terminal-workspace", func() {
			c.sectionHeader(ctx, "终端代理命令", "命令只写入剪贴板，不会执行任何 Shell 或系统命令", func() {
				if access.Source != nil {
					c.smallPill(ctx, access.Source.Name, p.Accent, p.AccentSoft)
				}
			})
			if access.Error != "" {
				ui.Row(ctx).FillWidth().Padding(11, 12).Radius(10).Background(p.DangerSoft).
					Border(1, p.Danger.Alpha(0.18)).AlignItems(ui.Center).Gap(9).Children(func() {
					ui.Icon(ctx, iconAlert).FontSize(15).TextColor(p.Danger)
					ui.Text(ctx, access.Error).FontSize(11.5).TextColor(p.Danger).Grow(1).Wrap()
				})
			}
			if access.Source != nil {
				ui.Row(ctx).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
					ui.Column(ctx).Grow(1).Gap(3).Children(func() {
						ui.Text(ctx, "监听地址").FontSize(10.5).FontWeight(600).TextColor(p.TextFaint).SingleLine()
						ui.Text(ctx, listenAddressLabel(access.Source.Listen)).FontSize(12).Font("monospace").TextColor(p.TextMuted).SingleLine()
					})
					ui.Column(ctx).Gap(3).AlignItems(ui.End).Children(func() {
						ui.Text(ctx, "检测时间").FontSize(10.5).FontWeight(600).TextColor(p.TextFaint).SingleLine()
						ui.Text(ctx, terminalTimeLabel(access.CheckedAt)).FontSize(11.5).TextColor(p.TextMuted).SingleLine()
					})
				})
			}
			if len(access.Endpoints) > 0 {
				endpoint, ok := c.selectedTerminalEndpoint(access)
				c.terminalFamilyTabs(ctx, access)
				if !ok {
					c.emptyState(ctx, "没有可用的代理地址", "检查 Mixed 监听地址与本机默认路由后重新检测。", nil)
					return
				}
				c.terminalEndpointCard(ctx, endpoint)
			}
			c.sectionDivider(ctx)
			ui.Row(ctx).FillWidth().AlignItems(ui.Start).Gap(8).Children(func() {
				ui.Icon(ctx, iconAlert).FontSize(13).TextColor(p.TextFaint)
				ui.Text(ctx, terminalFamilyHint(access)).FontSize(10.5).TextColor(p.TextFaint).Grow(1).Wrap().LineHeight(1.5)
			})
		})
	})
}

func (c *Controller) terminalFamilyTabs(ctx *ui.Context, access control.TerminalAccess) {
	p := c.colors()
	ui.Row(ctx).FillWidth().Gap(8).Children(func() {
		for _, endpoint := range access.Endpoints {
			endpoint := endpoint
			selected := endpoint.Family == c.terminalFamily
			button := ui.ButtonBase(ctx).Key("terminal-family-"+string(endpoint.Family)).
				Label(terminalFamilyName(endpoint.Family)).Height(38).Padding(0, 12).Radius(9).
				Gap(8).AlignItems(ui.Center)
			if selected {
				button.Background(p.AccentSoft).Border(1, p.Accent.Alpha(0.2)).TextColor(p.Accent)
			} else {
				button.Background(p.SurfaceAlt).Border(1, p.BorderSoft).TextColor(p.TextMuted)
			}
			button.Children(func() {
				tone := p.TextFaint
				if endpoint.Available {
					tone = p.Success
				}
				ui.Box(ctx).Size(6, 6).Radius(6).Background(tone)
				ui.Text(ctx, terminalFamilyName(endpoint.Family)).FontSize(12).FontWeight(600).SingleLine()
				if selected {
					ui.Text(ctx, endpoint.URL).FontSize(10).Font("monospace").TextColor(p.TextMuted).SingleLine()
				}
			})
			if button.Clicked() {
				c.terminalFamily = endpoint.Family
				c.invalidate()
			}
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

func (c *Controller) terminalEndpointCard(ctx *ui.Context, endpoint control.TerminalEndpoint) {
	p := c.colors()
	ui.Column(ctx).FillWidth().Gap(12).Children(func() {
		ui.Row(ctx).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Column(ctx).Grow(1).Gap(2).Children(func() {
				ui.Text(ctx, terminalFamilyName(endpoint.Family)+" 代理地址").FontSize(12).FontWeight(650).SingleLine()
				ui.Text(ctx, endpoint.URL).FontSize(12).Font("monospace").TextColor(p.TextMuted).SingleLine().Tooltip(endpoint.URL)
			})
			c.smallPill(ctx, func() string {
				if endpoint.Available {
					return "可用"
				}
				return "不可用"
			}(), func() ui.Color {
				if endpoint.Available {
					return p.Success
				}
				return p.Warning
			}(), func() ui.Color {
				if endpoint.Available {
					return p.SuccessSoft
				}
				return p.WarningSoft
			}())
		})
		if !endpoint.Available {
			ui.Text(ctx, terminalValueOrDefault(endpoint.Reason, "当前地址族没有可用的出口地址")).FontSize(11.5).
				TextColor(p.Warning).Wrap()
			return
		}
		for _, command := range endpoint.Commands {
			c.terminalCommandRow(ctx, command)
		}
	})
}

func (c *Controller) terminalCommandRow(ctx *ui.Context, command control.TerminalCommand) {
	p := c.colors()
	ui.Column(ctx).FillWidth().Padding(12, 13).Radius(10).Background(p.SurfaceAlt).Border(1, p.BorderSoft).Gap(8).Children(func() {
		ui.Row(ctx).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(ctx, command.Label).FontSize(11.5).FontWeight(650).Grow(1).SingleLine()
			button := ui.ButtonBase(ctx).Key("terminal-copy-"+command.ID).Label("复制 "+command.Label).
				Height(28).Padding(0, 10).Radius(7).Background(p.Surface).Border(1, p.Border).TextColor(p.TextMuted)
			button.Children(func() {
				ui.Icon(ctx, iconCopy).FontSize(13).TextColor(p.TextMuted)
				ui.Text(ctx, "复制").FontSize(11).FontWeight(600).TextColor(p.TextMuted)
			})
			if button.Clicked() {
				c.copyTerminalCommand(command.Label, command.Command)
			}
		})
		ui.Text(ctx, command.Command).FontSize(10.5).Font("monospace").TextColor(p.TextMuted).Wrap().LineHeight(1.55)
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
