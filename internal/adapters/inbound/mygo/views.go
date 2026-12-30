package mygo

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/kernel"
)

const overviewActivityLimit = 10

// View is the root of the native window. It only reads controller state and
// dispatches host actions; all persisted data comes from control.Application.
func (c *Controller) View() {
	c.uiCtx = ui.Current()
	ui.Dynamic(func() {
		_ = c.revision.Get()
		c.viewBody()
	})
}

func (c *Controller) viewBody() {
	ctx := ui.Current()
	p := c.applyTheme()
	// TODO(mygo 1.0): .Background(p.Background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(p.Text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ctx.Root().Style(s.Background(p.Background), s.TextColor(p.Text))
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	width := ctx.Size().Get().Width
	narrow := width < 1080
	c.setNarrow(narrow)

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		bar := ctx.TitleBar().Get()
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if bar.Height > 0 || bar.Bottom > 0 {
			// TODO(mygo 1.0): .Height(max(bar.Height, 38)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(bar.Right + 18) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(p.Background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Height(max(bar.Height, 38)), s.Width(s.Fill), s.Padding(0, bar.Right+18, 0, bar.Left+18), s.Background(p.Background), s.Align(s.Center), s.NoShrink(true)).DragWindow().Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("BOXD").Style(s.FontSize(11), s.FontWeight(700), s.TextColor(p.TextMuted), s.SingleLine(true))
					// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("DESKTOP").Style(s.FontSize(8.5), s.FontWeight(650), s.TextColor(p.TextFaint), s.SingleLine(true))
				})
			})
		}
		ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
			c.sidebar(narrow)
			ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
				c.header()
				if c.notice != "" {
					c.noticeBanner()
				}
				if c.runtime == nil && c.loading {
					c.bootView()
					return
				}
				if c.runtime == nil {
					c.unavailableView()
					return
				}
				c.pageView()
			})
		})
	})
	c.dialogs()
}

func (c *Controller) sidebar(narrow bool) {
	ctx := ui.Current()
	p := c.colors()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	height := ctx.Size().Get().Height
	compact := height < 760
	width := c.sidebarWidth()
	itemHeight := float32(38)
	if compact {
		itemHeight = 34
	}
	// TODO(mygo 1.0): .Width(width) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(p.Sidebar) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .BorderColor(p.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	side := ui.Column().Style(s.Width(width), s.Height(s.Fill), s.Background(p.Sidebar), s.BorderColor(p.Border), s.Padding(14, 12), s.Gap(6), s.NoShrink(true), s.BorderWidth(0, 0, 0, 1))
	side.Children(func() {
		ui.Row().Style(s.Height(52), s.Padding(0, 4), s.Align(s.Center), s.Gap(11)).Children(func() {
			ui.Image(logoBitmap).Style(s.Width(34), s.Height(34))
			if !narrow {
				ui.Column().Style(s.Gap(1)).Children(func() {
					ui.Text("BOXD").Style(s.FontSize(17), s.FontWeight(760), s.SingleLine(true))
					// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("CONTROL PLANE").Style(s.FontSize(8.5), s.FontWeight(700), s.TextColor(p.TextFaint), s.SingleLine(true))
				})
			}
		})
		ui.Box().Style(s.Height(10))
		ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
			for _, item := range navigation {
				if item.ID == pageTerminal {
					continue
				}
				c.sidebarNavButton(item, narrow, itemHeight)
			}
		})
		// TODO(mygo 1.0): .Background(p.BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(p.BorderSoft))
		for _, item := range navigation {
			if item.ID == pageTerminal {
				c.sidebarNavButton(item, narrow, itemHeight)
				break
			}
		}
	})
}

func (c *Controller) sidebarNavButton(item navItem, narrow bool, itemHeight float32) {
	p := c.colors()
	selected := c.page == item.ID
	button := ui.ButtonBase().Key("nav-"+item.ID).Label(item.Label).Style(s.Height(itemHeight), s.Padding(0, 11), s.Radius(10), s.Gap(11), s.Align(s.Center)).Tooltip(item.Label)
	if selected {
		button.Style(s.Background(p.AccentSoft), s.BorderWidth(1), s.BorderColor(p.Accent.Alpha(0.18)), s.TextColor(p.Accent))
	} else {
		button.Style(s.TextColor(p.TextMuted))
	}
	button.Children(func() {
		iconColor := p.TextMuted
		if selected {
			iconColor = p.Accent
		}
		// TODO(mygo 1.0): .TextColor(iconColor) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Icon(navIcon(item.ID)).Style(s.FontSize(18), s.TextColor(iconColor))
		if !narrow {
			// TODO(mygo 1.0): .FontWeight(func() int { if selected { return 650 } return 550 }()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontWeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(iconColor) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(item.Label).Style(s.FontSize(13), s.FontWeight(s.Weight(func() int {
				if selected {
					return 650
				}
				return 550
			}())), s.TextColor(iconColor), s.SingleLine(true), s.Grow(1))
		}
	})
	button.OnClick(func() {
		c.show(item.ID)
	})
}

func (c *Controller) sidebarWidth() float32 {
	if c.narrow {
		return sidebarNarrowWidth
	}
	return sidebarWidth
}

func (c *Controller) header() {
	p := c.colors()
	title, hint := c.pageTitle()
	// TODO(mygo 1.0): .Background(p.Surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .BorderColor(p.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Height(76), s.Width(s.Fill), s.Background(p.Surface), s.BorderColor(p.Border), s.NoShrink(true), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 28), s.Justify(s.Center)).Children(func() {
			content := ui.Row().Style(s.Height(s.Fill), s.Width(s.Fill), s.Align(s.Center), s.Gap(14))
			if c.page != pageLogs {
				content.Style(s.MaxWidth(contentMaxWidth))
			}
			content.Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
					ui.Text(title).Style(s.FontSize(20), s.FontWeight(700), s.SingleLine(true))
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(hint).Style(s.FontSize(11.5), s.TextColor(p.TextMuted), s.SingleLine(true))
				})
				c.pageHeaderActions()
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if c.busy {
					// TODO(mygo 1.0): .TextColor(p.Accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Spinner().Style(s.Width(18), s.Height(18), s.TextColor(p.Accent))
				}
				themeIcon, themeLabel := iconMoon, "切换深色模式"
				if c.dark {
					themeIcon, themeLabel = iconSun, "切换浅色模式"
				}
				themeButton := c.iconAction(themeIcon, themeLabel, false)
				themeButton.OnClick(func() {
					c.toggleTheme()
				})
				refresh := c.iconAction(iconRefresh, "刷新数据", false)
				refresh.OnClick(func() {
					c.refresh(true)
				})
			})
		})
	})
}

func (c *Controller) pageHeaderActions() {
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch c.page {
	case pageSubscriptions:
		c.labeledAction(iconRefresh, "刷新全部", false).OnClick(func() {
			c.refreshAllSubscriptions()
		})
		c.labeledAction(iconPlus, "添加订阅", true).OnClick(func() {
			c.openEditor(editorSubscription, "")
		})
	case pageNodes:
		c.labeledAction(iconPlus, "导入链接", false).OnClick(func() {
			c.openEditor(editorImportLinks, "")
		})
		c.labeledAction(iconPlus, "添加节点", true).OnClick(func() {
			c.openEditor(editorNode, "")
		})
	case pageEgress:
		c.labeledAction(iconPlus, "新建策略组", false).OnClick(func() {
			c.openEditor(editorGroup, "")
		})
		c.labeledAction(iconPlus, "新建链路", true).OnClick(func() {
			c.openEditor(editorChain, "")
		})
	case pageRoutes:
		c.labeledAction(iconPlus, "添加规则", true).OnClick(func() {
			c.openEditor(editorRouteRule, "")
		})
	case pageDNS:
		c.labeledAction(iconRefresh, "刷新缓存", false).OnClick(func() {
			c.flushDNS()
		})
		c.labeledAction(iconPlay, "测试解析", false).OnClick(func() {
			c.testDNS()
		})
		c.labeledAction(iconPlus, "添加规则", true).OnClick(func() {
			c.openEditor(editorDNSRule, "")
		})
	case pageRuleSets:
		c.labeledAction(iconRefresh, "刷新全部", false).OnClick(func() {
			c.refreshAllRuleSets()
		})
		c.labeledAction(iconPlus, "添加规则集", true).OnClick(func() {
			c.openEditor(editorRuleSet, "")
		})
	case pageLogs:
		segmented(&c.logFilter, []string{"全部", "应用", "内核"}, "日志来源", c.setLogFilter)
	case pageConnections:
		c.labeledAction(iconRefresh, "刷新", false).OnClick(func() {
			c.refresh(true)
		})
		enabled := c.snapshot.Kernel.State == kernel.StateRunning && len(c.snapshot.Connections) > 0
		c.dangerAction("关闭全部").Disabled(!enabled).OnClick(func() {
			c.closeAllConnections()
		})
	case pageTerminal:
		c.labeledAction(iconRefresh, "重新检测地址", false).OnClick(func() {
			c.refreshTerminalAccess()
		})
	}
}

func (c *Controller) noticeBanner() {
	p := c.colors()
	tone, fill, border := p.Success, p.SuccessSoft, p.Success.Alpha(0.2)
	if c.noticeErr {
		tone, fill, border = p.Danger, p.DangerSoft, p.Danger.Alpha(0.2)
	}
	// TODO(mygo 1.0): .Background(fill) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .BorderColor(border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Padding(9, 24), s.Background(fill), s.BorderColor(border), s.Align(s.Center), s.Gap(10), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if c.busy {
			// TODO(mygo 1.0): .TextColor(tone) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Spinner().Style(s.Width(14), s.Height(14), s.TextColor(tone))
		} else if c.noticeErr {
			// TODO(mygo 1.0): .TextColor(tone) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Icon(iconAlert).Style(s.FontSize(14), s.TextColor(tone))
		} else {
			// TODO(mygo 1.0): .TextColor(tone) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Icon(iconCheck).Style(s.FontSize(14), s.TextColor(tone))
		}
		// TODO(mygo 1.0): .TextColor(tone) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(c.notice).Style(s.FontSize(11.5), s.TextColor(tone), s.Grow(1), s.SingleLine(true)).Tooltip(c.notice)
		closeButton := c.iconAction(iconClose, "关闭提示", false)
		closeButton.OnClick(func() {
			c.clearNotice()
		})
	})
}

func (c *Controller) bootView() {
	p := c.colors()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(14)).Children(func() {
		ui.Image(logoBitmap).Style(s.Width(52), s.Height(52))
		// TODO(mygo 1.0): .TextColor(p.Accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Spinner().Style(s.Width(22), s.Height(22), s.TextColor(p.Accent))
		ui.Text("正在连接控制面").Style(s.FontSize(14), s.FontWeight(650))
		// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("正在打开本地数据存储并恢复运行状态…").Style(s.FontSize(12), s.TextColor(p.TextMuted))
	})
}

func (c *Controller) unavailableView() {
	p := c.colors()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(40), s.Gap(12)).Children(func() {
		ui.Image(logoBitmap).Style(s.Width(52), s.Height(52))
		ui.Text("控制面不可用").Style(s.FontSize(18), s.FontWeight(700))
		// TODO(mygo 1.0): .TextColor(p.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(c.notice).Style(s.FontSize(12), s.TextColor(p.Danger), s.TextAlign(s.Center))
		ui.Button("重新初始化").OnClick(c.Boot)
	})
}

func (c *Controller) pageView() {
	switch c.page {
	case pageOverview:
		c.overviewPage()
	case pageSubscriptions:
		c.subscriptionsPage()
	case pageNodes:
		c.nodesPage()
	case pageEgress:
		c.egressPage()
	case pageRoutes:
		c.routesPage()
	case pageDNS:
		c.dnsPage()
	case pageRuleSets:
		c.ruleSetsPage()
	case pageLogs:
		c.logsPage()
	case pageConnections:
		c.connectionsPage()
	case pageTerminal:
		c.terminalPage()
	case pageSettings:
		c.settingsPage()
	case pageAbout:
		c.aboutPage()
	default:
		c.overviewPage()
	}
}

func (c *Controller) pageScroll(fn func()) {
	ui.ScrollView().Key("page-"+c.page).Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.Padding(28)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MaxWidth(contentMaxWidth), s.Gap(18)).Children(fn)
		})
	})
}

func (c *Controller) overviewPage() {
	p := c.colors()
	c.pageScroll(func() {
		c.overviewHero()
		running := c.snapshot.Kernel.State == kernel.StateRunning
		upload, download, rate, hint := "—", "—", "—", "内核未启动，未采集数据"
		if running {
			upload = humanBytes(c.snapshot.Traffic.UploadTotal)
			download = humanBytes(c.snapshot.Traffic.DownloadTotal)
			rate = humanRate(c.snapshot.Traffic.UploadRate + c.snapshot.Traffic.DownloadRate)
			hint = "采样于 " + shortTime(c.snapshot.Traffic.At)
		}
		activeConnections, activeHint := "—", "内核未启动，未采集数据"
		if running {
			activeConnections = fmt.Sprintf("%d", len(c.snapshot.Connections))
			activeHint = "当前内核会话"
		}
		c.card("overview-metrics", func() {
			c.sectionHeader("运行指标", "流量与连接数据来自当前内核的实时采集", nil)
			c.sectionDivider()
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Stretch), s.Gap(18)).Children(func() {
				c.compactStat("累计上传", upload, hint, p.Indigo)
				c.verticalRule()
				c.compactStat("累计下载", download, hint, p.Sky)
				c.verticalRule()
				c.compactStat("实时吞吐", rate, hint, p.Violet)
				c.verticalRule()
				c.compactStat("活动连接", activeConnections, activeHint, p.Success)
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Stretch)).Children(func() {
			ui.Column().Style(s.Grow(3), s.Basis(0), s.MinWidth(0)).Children(func() { c.overviewComponents() })
			ui.Column().Style(s.Grow(2), s.Basis(0), s.MinWidth(0)).Children(func() { c.overviewInventory() })
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Stretch)).Children(func() {
			ui.Column().Style(s.Grow(3), s.Basis(0), s.MinWidth(0)).Children(func() { c.overviewConnections() })
			ui.Column().Style(s.Grow(2), s.Basis(0), s.MinWidth(0)).Children(func() { c.overviewActivity() })
		})
	})
}

func (c *Controller) overviewHero() {
	p := c.colors()
	running := c.snapshot.Kernel.State == kernel.StateRunning
	title, subtitle := "内核尚未启动", "启动后即可观察实时流量、连接和规则命中。"
	if running {
		title = "控制面运行正常"
		subtitle = "本地代理内核正在运行，所有指标均来自实时采集。"
	}
	if c.snapshot.Kernel.State == kernel.StateFailed {
		title = "内核需要处理"
		subtitle = "最近一次启动失败，请在下方查看状态并重试。"
	}
	// TODO(mygo 1.0): .Border(p.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	hero := ui.Row().Style(s.Width(s.Fill), s.Padding(24), s.Radius(14), s.BorderWidth(1), s.BorderColor(p.Border), s.Align(s.Center), s.Gap(20))
	c.heroGradient(hero)
	hero.Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(7)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(9)).Children(func() {
				// TODO(mygo 1.0): .Background(func() s.Color { if running { return p.Success } return p.Warning }()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(9), s.Height(9), s.Radius(9), s.Background(func() s.Color {
					if running {
						return p.Success
					}
					return p.Warning
				}()))
				ui.Text(title).Style(s.FontSize(20), s.FontWeight(740), s.SingleLine(true))
			})
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(subtitle).Style(s.FontSize(12.5), s.TextColor(p.TextMuted), s.SingleLine(true))
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if c.snapshot.Kernel.LastError != nil {
				// TODO(mygo 1.0): .TextColor(p.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(oneLine(c.snapshot.Kernel.LastError.Error())).Style(s.FontSize(11.5), s.TextColor(p.Danger), s.SingleLine(true)).Tooltip(c.snapshot.Kernel.LastError.Error())
			}
		})
		ui.Column().Style(s.Gap(8), s.Align(s.End)).Children(func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				if running {
					c.tonedAction(iconStop, "停止内核", p.Danger, p.DangerSoft).OnClick(func() {
						c.stopKernel()
					})
					c.tonedAction(iconRefresh, "重启内核", p.Accent, p.AccentSoft).OnClick(func() {
						c.restartKernel()
					})
				} else {
					c.labeledAction(iconPlay, "启动内核", true).OnClick(func() {
						c.startKernel()
					})
				}
			})
			// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(kernelRuntimeLabel(c.snapshot)).Style(s.FontSize(10.5), s.TextColor(p.TextFaint), s.SingleLine(true))
		})
	})
}

func (c *Controller) overviewComponents() {
	p := c.colors()
	c.card("overview-components", func() {
		c.sectionHeader("控制面组件", "订阅、策略与数据面状态", nil)
		rows := []struct {
			label, value, hint string
			ok                 bool
		}{
			{"订阅调度", boolLabel(c.snapshot.Scheduler.Running, "运行中", "已停止"), "下次同步 " + shortTime(c.snapshot.Scheduler.NextRunAt), c.snapshot.Scheduler.Running},
			{"DNS 策略", dnsStrategyLabel(c.snapshot.DNS.Strategy), fmt.Sprintf("缓存%s · %d 个槽位启用", boolLabel(c.snapshot.DNS.Cache, "开启", "关闭"), dnsEnabledCount(c.snapshot.DNS)), dnsEnabledCount(c.snapshot.DNS) > 0},
			{"路由策略", routeModeLabel(string(c.snapshot.Routes.Mode)), fmt.Sprintf("%d 条规则 · 默认出口 %s", len(c.snapshot.Routes.Rules), labelForEgress(c.snapshot.Routes.DefaultEgress, c.snapshot)), len(c.snapshot.Routes.Rules) > 0 || c.snapshot.Routes.Mode != control.RouteModeRules},
			{"出口资源", fmt.Sprintf("%d 节点 / %d 策略组", len(c.snapshot.Catalog.Nodes), len(c.snapshot.Catalog.Groups)), fmt.Sprintf("%d 条链路", len(c.snapshot.Catalog.Chains)), len(c.snapshot.Catalog.Nodes) > 0},
		}
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, row := range rows {
			ui.Row().Style(s.Width(s.Fill), s.Padding(10, 0), s.Align(s.Center), s.Gap(12)).Children(func() {
				// TODO(mygo 1.0): .Background(func() s.Color { if row.ok { return p.Success } return p.TextFaint }()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(7), s.Height(7), s.Radius(7), s.Background(func() s.Color {
					if row.ok {
						return p.Success
					}
					return p.TextFaint
				}()))
				ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
					ui.Text(row.label).Style(s.FontSize(12), s.FontWeight(600), s.SingleLine(true))
					// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(row.hint).Style(s.FontSize(10.5), s.TextColor(p.TextFaint), s.SingleLine(true))
				})
				// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(row.value).Style(s.FontSize(12), s.FontWeight(650), s.TextColor(p.TextMuted), s.SingleLine(true))
			})
		}
	}).Style(s.Height(s.Fill))
}

func (c *Controller) overviewActivity() {
	p := c.colors()
	c.card("overview-activity", func() {
		c.sectionHeader("最近活动", "来自控制面事件日志", func() {
			c.labeledAction(nil, "查看日志", false).OnClick(func() {
				c.show(pageLogs)
			})
		})
		logs := c.snapshot.recentMergedLogs(overviewActivityLimit, false, false)
		if len(logs) == 0 {
			c.emptyState("暂无日志", "控制面操作和内核输出会实时出现在这里。", nil)
			return
		}
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, entry := range logs {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(entry.Time.Local().Format("15:04:05")).Style(s.FontSize(10), s.Font("monospace"), s.TextColor(p.TextFaint), s.Width(58))
				levelColor := logLevelColor(p, entry.Level)
				// TODO(mygo 1.0): .Background(levelColor) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(6), s.Height(6), s.Radius(6), s.Background(levelColor))
				// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(oneLine(entry.Message)).Style(s.FontSize(11), s.TextColor(p.TextMuted), s.Grow(1), s.SingleLine(true)).Tooltip(entry.Message)
			})
		}
	}).Style(s.Height(s.Fill))
}

func (c *Controller) overviewConnections() {
	p := c.colors()
	c.card("overview-connections", func() {
		c.sectionHeader("活动连接", "最近建立的真实连接", func() {
			c.labeledAction(nil, "全部连接", false).OnClick(func() {
				c.show(pageConnections)
			})
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if c.snapshot.Kernel.State != kernel.StateRunning {
			ui.Row().Style(s.Width(s.Fill), s.Padding(12, 0), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("—").Style(s.FontSize(16), s.TextColor(p.TextFaint), s.Width(34))
				// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("内核未启动，未采集数据").Style(s.FontSize(11.5), s.TextColor(p.TextMuted), s.SingleLine(true))
			})
			return
		}
		conns := append([]kernel.Connection(nil), c.snapshot.Connections...)
		sort.Slice(conns, func(i, j int) bool { return conns[i].StartedAt.After(conns[j].StartedAt) })
		if len(conns) == 0 {
			c.emptyState("当前没有活动连接", "通过代理的流量会即时显示在这里。", nil)
			return
		}
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, conn := range conns[:min(6, len(conns))] {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				// TODO(mygo 1.0): .TextColor(p.Sky) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(conn.Network).Style(s.FontSize(9.5), s.FontWeight(650), s.TextColor(p.SkyText), s.Width(40), s.SingleLine(true))
				ui.Column().Style(s.Grow(1), s.Gap(1)).Children(func() {
					ui.Text(conn.Target).Style(s.FontSize(11.5), s.Font("monospace"), s.SingleLine(true)).Tooltip(conn.Target)
					// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(conn.Process).Style(s.FontSize(10), s.TextColor(p.TextFaint), s.SingleLine(true)).Tooltip(conn.Process)
				})
				// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(humanBytes(conn.Upload+conn.Download)).Style(s.FontSize(10.5), s.TextColor(p.TextMuted), s.SingleLine(true))
			})
		}
	}).Style(s.Height(s.Fill))
}

func (c *Controller) overviewInventory() {
	p := c.colors()
	c.card("overview-inventory", func() {
		c.sectionHeader("资源概览", "当前控制面中已保存的对象", nil)
		items := []struct {
			label string
			count int
			page  string
		}{
			{"订阅", len(c.snapshot.Subscriptions), pageSubscriptions},
			{"节点", len(c.snapshot.Catalog.Nodes), pageNodes},
			{"策略组", len(c.snapshot.Catalog.Groups), pageEgress},
			{"链路", len(c.snapshot.Catalog.Chains), pageEgress},
			{"路由规则", len(c.snapshot.Routes.Rules), pageRoutes},
			{"规则集", len(c.snapshot.RuleSets), pageRuleSets},
		}
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, item := range items {
			row := ui.ButtonBase().Label(item.label).Style(s.Width(s.Fill), s.Height(36), s.Padding(0, 10), s.Radius(8), s.Align(s.Center), s.Gap(10))
			row.Children(func() {
				// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(item.label).Style(s.FontSize(11.5), s.TextColor(p.TextMuted), s.Grow(1), s.SingleLine(true))
				ui.Text(strconv.Itoa(item.count)).Style(s.FontSize(13), s.FontWeight(680), s.SingleLine(true))
				// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Icon(iconArrowRight).Style(s.FontSize(13), s.TextColor(p.TextFaint))
			})
			row.OnClick(func() {
				c.show(item.page)
			})
		}
	}).Style(s.Height(s.Fill))
}

func (c *Controller) subscriptionsPage() {
	p := c.colors()
	c.pageScroll(func() {
		c.card("subscriptions-table", func() {
			enabled := 0
			for _, sub := range c.snapshot.Subscriptions {
				if sub.Enabled {
					enabled++
				}
			}
			c.sectionHeader("订阅来源", fmt.Sprintf("%d 个订阅 · %d 个已启用", len(c.snapshot.Subscriptions), enabled), nil)
			if len(c.snapshot.Subscriptions) == 0 {
				c.emptyState("还没有订阅", "添加远程订阅地址，即可集中维护节点。", func() {
					c.labeledAction(iconPlus, "添加第一个订阅", true).OnClick(func() {
						c.openEditor(editorSubscription, "")
					})
				})
				return
			}
			counts := c.snapshot.nodeCountBySubscription()
			subs := append([]control.Subscription(nil), c.snapshot.Subscriptions...)
			nameWidth, urlWidth, nodeWidth, intervalWidth, syncWidth, statusWidth, actionWidth := float32(190), float32(260), float32(70), float32(92), float32(112), float32(80), float32(140)
			if c.narrow {
				nameWidth, urlWidth, nodeWidth, intervalWidth, syncWidth, statusWidth, actionWidth = 136, 140, 54, 84, 78, 58, tableActionColumnWidth(3)
			}
			cols := []ui.TableColumn{
				{Title: "名称", MinWidth: nameWidth},
				{Title: "订阅地址", MinWidth: urlWidth},
				{Title: "节点", Width: nodeWidth, Align: s.End},
				{Title: "同步间隔", Width: intervalWidth, Align: s.End},
				{Title: "上次同步", Width: syncWidth},
				{Title: "状态", Width: statusWidth},
				{Title: "操作", Width: actionWidth, Fixed: true},
			}
			stripedRowTable(tableOf(subs, cols), c.stripedRowBackground, func(row, col int) {
				sub := subs[row]
				switch col {
				case 0:
					ui.Text(sub.Name).Style(s.FontSize(12.5), s.FontWeight(600), s.SingleLine(true)).Tooltip(sub.Name)
				case 1:
					tableMonoCell(sub.URL, p.TextMuted)
				case 2:
					ui.Text(strconv.Itoa(counts[sub.ID])).Style(s.FontSize(12), s.TextAlign(s.End))
				case 3:
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(humanInterval(sub.IntervalSeconds)).Style(s.FontSize(11.5), s.TextColor(p.TextMuted), s.TextAlign(s.End))
				case 4:
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(relativeTime(sub.LastRefreshedAt)).Style(s.FontSize(11.5), s.TextColor(p.TextMuted), s.SingleLine(true))
				case 5:
					c.smallPill(boolLabel(sub.Enabled, "启用", "停用"), func() s.Color {
						if sub.Enabled {
							return p.Success
						}
						return p.TextMuted
					}(), func() s.Color {
						if sub.Enabled {
							return p.SuccessSoft
						}
						return p.SurfaceHover
					}())
				case 6:
					ui.Row().Style(s.Gap(4)).Children(func() {
						c.iconAction(iconEdit, "编辑订阅 "+sub.Name, false).OnClick(func() {
							c.openEditor(editorSubscription, sub.ID)
						})
						c.iconAction(iconRefresh, "刷新订阅 "+sub.Name, false).OnClick(func() {
							c.refreshSubscription(sub.ID)
						})
						c.iconAction(iconTrash, "删除订阅 "+sub.Name, true).OnClick(func() {
							c.askDelete("subscription", sub.ID, sub.Name)
						})
					})
				}
			}).Style(s.Grow(1), s.Height(c.tableHeightForRows(len(subs))))
		})
	})
}

func (c *Controller) nodesPage() {
	p := c.colors()
	c.pageScroll(func() {
		c.card("nodes-table", func() {
			c.sectionHeader("节点目录", fmt.Sprintf("%d 个节点 · 支持导入、编辑与连通性测试", len(c.snapshot.Catalog.Nodes)), nil)
			// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.Radius(10), s.Background(p.SurfaceAlt), s.Align(s.End), s.Gap(12)).Children(func() {
				kindLabels, kindValues := nodeTestOptions()
				current := nodeTestLabel(c.nodeTestKind)
				ui.Column().Style(s.Width(170), s.Gap(6)).Children(func() {
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("测速方式").Style(s.FontSize(11), s.FontWeight(600), s.TextColor(p.TextMuted), s.SingleLine(true))
					selectString(&current, current, kindLabels, "测速方式", func(string) {
						c.nodeTestKind = kindValues[optionIndexByLabel(kindLabels, current)]
					}).Style(s.Height(nodeTestControlHeight))
				})
				ui.Column().Style(s.Gap(6), s.Grow(1)).Children(func() {
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("URL 测试地址（仅 URL 模式使用）").Style(s.FontSize(11), s.FontWeight(600), s.TextColor(p.TextMuted), s.SingleLine(true))
					c.testURLPickerInline(&c.nodeTestURL, &c.nodeTestCustomURL, &c.nodeTestURLCustom, "URL 测试地址", "自定义 URL 测试地址")
				})
				if c.nodeTesting {
					c.loadingAction("正在测速…", true)
				} else {
					c.labeledAction(iconPlay, "测试全部节点", true).Disabled(c.busy || len(c.snapshot.Catalog.Nodes) == 0).OnClick(func() {
						c.testAllNodes(c.nodeTestKind, c.nodeTestURL)
					})
				}
			})
			if len(c.snapshot.Catalog.Nodes) == 0 {
				c.emptyState("还没有节点", "添加单个节点，或从分享链接批量导入。", func() {
					c.labeledAction(iconPlus, "导入分享链接", true).OnClick(func() {
						c.openEditor(editorImportLinks, "")
					})
				})
				return
			}
			nodes := append([]control.Node(nil), c.snapshot.Catalog.Nodes...)
			sort.SliceStable(nodes, func(i, j int) bool { return strings.ToLower(nodes[i].Name) < strings.ToLower(nodes[j].Name) })
			nameWidth, serverWidth, protocolWidth, portWidth, groupWidth, testsWidth, actionWidth := float32(210), float32(180), float32(104), float32(64), float32(160), float32(140), tableActionColumnWidth(3)
			if c.narrow {
				nameWidth, serverWidth, protocolWidth, portWidth, groupWidth, testsWidth, actionWidth = 130, 110, 80, 48, 100, 90, tableActionColumnWidth(3)
			}
			cols := []ui.TableColumn{
				{Title: "名称", MinWidth: nameWidth},
				{Title: "协议", Width: protocolWidth},
				{Title: "服务器", MinWidth: serverWidth},
				{Title: "端口", Width: portWidth, Align: s.End},
				{Title: "策略组", Width: groupWidth},
				{Title: "连通性", Width: testsWidth},
				{Title: "操作", Width: actionWidth, Fixed: true},
			}
			stripedRowTable(tableOf(nodes, cols), c.stripedRowBackground, func(row, col int) {
				node := nodes[row]
				switch col {
				case 0:
					ui.Text(node.Name).Style(s.FontSize(12.5), s.FontWeight(600), s.SingleLine(true)).Tooltip(node.Name)
				case 1:
					c.smallPill(protocolLabel(node.Protocol), p.SkyText, p.SkySoft)
				case 2:
					tableMonoCell(node.Server, p.TextMuted)
				case 3:
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(strconv.Itoa(int(node.Port))).Style(s.FontSize(11.5), s.TextColor(p.TextMuted), s.TextAlign(s.End))
				case 4:
					groups := c.snapshot.groupNamesForNode(node.ID)
					text := "未分组"
					if len(groups) > 0 {
						text = strings.Join(groups, "、")
					}
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(text).Style(s.FontSize(11), s.TextColor(p.TextMuted), s.SingleLine(true)).Tooltip(text)
				case 5:
					status := c.nodeTests[node.ID]
					if status == "" {
						status = "未测试"
					}
					tone := p.TextMuted
					if strings.HasPrefix(status, "失败") {
						tone = p.Danger
					} else if status != "未测试" && status != "测速中…" {
						tone = p.Success
					}
					// TODO(mygo 1.0): .TextColor(tone) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(status).Style(s.FontSize(11), s.TextColor(tone), s.SingleLine(true)).Tooltip(status)
				case 6:
					ui.Row().Style(s.Gap(4)).Children(func() {
						c.iconAction(iconEdit, "编辑节点 "+node.Name, false).OnClick(func() {
							c.openEditor(editorNode, node.ID)
						})
						c.iconAction(iconPlay, "测试节点 "+node.Name, false).OnClick(func() {
							c.testNodes([]string{node.ID}, c.nodeTestKind, c.nodeTestURL)
						})
						c.iconAction(iconTrash, "删除节点 "+node.Name, true).OnClick(func() {
							c.askDelete("node", node.ID, node.Name)
						})
					})
				}
			}).Style(s.Grow(1), s.Height(c.tableHeightForRows(len(nodes))))
		})
	})
}

func humanInterval(seconds int) string {
	if seconds <= 0 {
		return "手动"
	}
	if seconds%3600 == 0 {
		return fmt.Sprintf("%d 小时", seconds/3600)
	}
	if seconds%60 == 0 {
		return fmt.Sprintf("%d 分钟", seconds/60)
	}
	return fmt.Sprintf("%d 秒", seconds)
}

func boolLabel(value bool, yes, no string) string {
	if value {
		return yes
	}
	return no
}

func dnsEnabledCount(profile control.DNSProfile) int {
	count := 0
	for _, server := range []control.DNSServerConfig{profile.Domestic, profile.Foreign, profile.Default} {
		if server.Enabled {
			count++
		}
	}
	return count
}

func dnsStrategyLabel(strategy string) string {
	if strategy == "" {
		return "自动选择"
	}
	labels, values := dnsStrategyChoices()
	return optionLabel(labels, values, strategy)
}

func dnsStrategyChoices() ([]string, []string) {
	return []string{"自动选择", "偏好 IPv4", "偏好 IPv6"}, []string{"auto", "prefer_ipv4", "prefer_ipv6"}
}

func shortVersion(version string) string {
	if version == "" {
		return "—"
	}
	if len(version) > 16 {
		return version[:16]
	}
	return version
}

func compactVersion(version string) string {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	if version == "" {
		return "—"
	}
	if index := strings.IndexAny(version, "-+"); index >= 0 {
		version = version[:index]
	}
	if version == "" {
		return "—"
	}
	return "v" + version
}

func kernelRuntimeLabel(snapshot snapshot) string {
	kind := strings.TrimSpace(string(snapshot.Kernel.Kind))
	if kind == "" {
		kind = strings.TrimSpace(string(snapshot.Capabilities.Kind))
	}
	if kind == "" {
		kind = string(kernel.EngineSingBox)
	}
	version := strings.TrimSpace(snapshot.Kernel.Version)
	if version == "" {
		version = strings.TrimSpace(snapshot.Capabilities.Version)
	}
	if version == "" || strings.EqualFold(version, "unknown") {
		return kind
	}
	return kind + " · " + shortVersion(version)
}

func (c *Controller) version() string {
	if c.runtime == nil || c.runtime.Version == "" {
		return "0.1.1"
	}
	return c.runtime.Version
}

func nodeTestOptions() ([]string, []control.NodeTestKind) {
	return []string{"URL 测试", "TCP Ping", "ICMP Ping"}, []control.NodeTestKind{
		control.NodeTestKindURL, control.NodeTestKindTCP, control.NodeTestKindICMP,
	}
}

func nodeTestLabel(kind control.NodeTestKind) string {
	labels, values := nodeTestOptions()
	for i, value := range values {
		if value == kind {
			return labels[i]
		}
	}
	return labels[0]
}
