package mygo

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/internal/connectionview"
	"github.com/xuthus5/boxd/kernel"
)

func (c *Controller) egressPage() {
	p := c.colors()
	c.pageScroll(func() {
		c.card("egress-workspace", func() {
			c.sectionHeader("出口资源", "策略组决定出口选择方式，代理链路定义实际经过的跳点顺序", nil)
			c.sectionHeader("策略组", fmt.Sprintf("%d 个策略组 · 可手动选择或自动测速", len(c.snapshot.Catalog.Groups)), nil)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(c.snapshot.Catalog.Groups) == 0 {
				c.emptyState("尚未创建策略组", "策略组可以把多个节点组合为手动选择或自动测速出口。", nil)
			} else {
				groups := append([]control.Group(nil), c.snapshot.Catalog.Groups...)
				sort.SliceStable(groups, func(i, j int) bool { return strings.ToLower(groups[i].Name) < strings.ToLower(groups[j].Name) })
				nameWidth, currentWidth := float32(180), float32(180)
				if c.narrow {
					nameWidth, currentWidth = 130, 80
				}
				cols := []ui.TableColumn{
					{Title: "名称", MinWidth: nameWidth},
					{Title: "类型", Width: 100},
					{Title: "当前出口", MinWidth: currentWidth},
					{Title: "成员", Width: 64, Align: style.End},
					{Title: "测速间隔", Width: 92, Align: style.End},
					{Title: "操作", Width: tableActionColumnWidth(2), Fixed: true},
				}
				stripedRowTable(tableOf(groups, cols), c.stripedRowBackground, func(row, col int) {
					group := groups[row]
					switch col {
					case 0:
						ui.Text(group.Name).Style(style.FontSize(12.5), style.FontWeight(600), style.SingleLine(true)).Tooltip(group.Name)
					case 1:
						c.smallPill(groupKindLabel(string(group.Kind)), p.Violet, p.SurfaceAlt)
					case 2:
						names := make([]string, 0, len(group.Members))
						for _, id := range group.Members {
							if node, ok := c.snapshot.NodesByID[id]; ok {
								names = append(names, node.Name)
							} else {
								names = append(names, id)
							}
						}
						if group.Kind == control.GroupKindSelector && len(names) > 0 {
							selected := nodeName(c.snapshot, group.Selected)
							selectString(&selected, selected, names, "当前出口", func(string) {
								c.selectGroupMember(group.ID, group.Members[optionIndexByLabel(names, selected)])
							})
						} else {
							// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Textf("自动选择 · %s", nodeName(c.snapshot, group.Selected)).Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.SingleLine(true))
						}
					case 3:
						ui.Text(strconv.Itoa(len(group.Members))).Style(style.FontSize(12), style.TextAlign(style.End))
					case 4:
						// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(humanInterval(group.IntervalSeconds)).Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.TextAlign(style.End))
					case 5:
						ui.Row().Style(style.Gap(4)).Children(func() {
							c.iconAction(iconEdit, "编辑策略组 "+group.Name, false).OnClick(func() {
								c.openEditor(editorGroup, group.ID)
							})
							c.iconAction(iconTrash, "删除策略组 "+group.Name, true).OnClick(func() {
								c.askDelete("group", group.ID, group.Name)
							})
						})
					}
				}).Style(style.Grow(1), style.Height(c.tableHeightForRows(len(groups))))
			}
			c.sectionDivider()
			c.sectionHeader("代理链路", fmt.Sprintf("%d 条链路 · 按顺序串联多个出口", len(c.snapshot.Catalog.Chains)), nil)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(c.snapshot.Catalog.Chains) == 0 {
				c.emptyState("还没有代理链路", "链路用于串联多个出口，例如本地节点 → 中转节点 → 目标网络。", nil)
			} else {
				chains := append([]control.ProxyChain(nil), c.snapshot.Catalog.Chains...)
				sort.SliceStable(chains, func(i, j int) bool { return strings.ToLower(chains[i].Name) < strings.ToLower(chains[j].Name) })
				nameWidth, orderWidth := float32(190), float32(300)
				if c.narrow {
					nameWidth, orderWidth = 140, 200
				}
				cols := []ui.TableColumn{
					{Title: "名称", MinWidth: nameWidth},
					{Title: "链路顺序", MinWidth: orderWidth},
					{Title: "跳点", Width: 64, Align: style.End},
					{Title: "操作", Width: tableActionColumnWidth(2), Fixed: true},
				}
				stripedRowTable(tableOf(chains, cols), c.stripedRowBackground, func(row, col int) {
					chain := chains[row]
					switch col {
					case 0:
						ui.Text(chain.Name).Style(style.FontSize(12.5), style.FontWeight(600), style.SingleLine(true)).Tooltip(chain.Name)
					case 1:
						parts := make([]string, 0, len(chain.Hops))
						for _, hop := range chain.Hops {
							parts = append(parts, labelForEgress(control.EgressRef{Kind: hop.Kind, ID: hop.ID}, c.snapshot))
						}
						text := strings.Join(parts, "  →  ")
						// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(text).Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.SingleLine(true)).Tooltip(text)
					case 2:
						ui.Text(strconv.Itoa(len(chain.Hops))).Style(style.FontSize(12), style.TextAlign(style.End))
					case 3:
						ui.Row().Style(style.Gap(4)).Children(func() {
							c.iconAction(iconEdit, "编辑链路 "+chain.Name, false).OnClick(func() {
								c.openEditor(editorChain, chain.ID)
							})
							c.iconAction(iconTrash, "删除链路 "+chain.Name, true).OnClick(func() {
								c.askDelete("chain", chain.ID, chain.Name)
							})
						})
					}
				}).Style(style.Grow(1), style.Height(c.tableHeightForRows(len(chains))))
			}
		})
	})
}

func (c *Controller) routesPage() {
	p := c.colors()
	c.pageScroll(func() {
		c.card("routes-workspace", func() {
			c.sectionHeader("基础策略", "运行模式与默认出口决定未命中规则时的流量去向", nil)
			ui.Row().Style(style.Width(style.Fill), style.Gap(16), style.Align(style.End)).Children(func() {
				ui.Column().Style(style.Width(190), style.Gap(6)).Children(func() {
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("运行模式").Style(style.FontSize(11), style.FontWeight(600), style.TextColor(p.TextMuted))
					labels := []string{"规则分流", "全局代理", "全局直连"}
					values := []control.RouteMode{control.RouteModeRules, control.RouteModeGlobal, control.RouteModeDirect}
					current := routeModeLabel(string(c.snapshot.Routes.Mode))
					selectString(&current, current, labels, "运行模式", func(string) {
						c.setRouteMode(values[optionIndexByLabel(labels, current)])
					})
				})
				ui.Column().Style(style.Grow(1), style.MinWidth(220), style.Gap(6)).Children(func() {
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("默认出口").Style(style.FontSize(11), style.FontWeight(600), style.TextColor(p.TextMuted))
					options := egressOptions(c.snapshot)
					current := egressOptionLabel(c.snapshot.Routes.DefaultEgress, c.snapshot)
					selectString(&current, current, options, "默认出口", func(string) {
						c.setDefaultEgress(egressRefFromLabel(current, c.snapshot))
					})
				})
				ui.Column().Style(style.Grow(1), style.MinWidth(220), style.Gap(4)).Children(func() {
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("策略分层").Style(style.FontSize(11), style.FontWeight(600), style.TextColor(p.TextMuted))
					// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("代理类策略跟随默认出口，可在下方逐层启用或停用。").Style(style.FontSize(10.5), style.TextColor(p.TextFaint))
				})
			})
			c.sectionDivider()
			c.sectionHeader("策略分层", "按优先级从上到下匹配；代理层跟随默认出口", nil)
			c.routeLayerTable()
			c.sectionDivider()
			c.sectionHeader("自定义规则", fmt.Sprintf("%d 条规则 · 按显示顺序自上而下匹配", len(c.snapshot.Routes.Rules)), nil)
			if len(c.snapshot.Routes.Rules) == 0 {
				c.emptyState("还没有自定义规则", "预设策略会继续生效；添加规则可实现更精细的分流。", nil)
				return
			}
			rules := c.snapshot.Routes.Rules
			orderWidth, nameWidth, matchWidth, actionWidth, targetWidth, statusWidth, operationWidth := float32(72), float32(180), float32(280), float32(92), float32(160), float32(72), tableActionColumnWidth(2)
			if c.narrow {
				orderWidth, nameWidth, matchWidth, actionWidth, targetWidth, statusWidth, operationWidth = 56, 140, 180, 70, 90, 54, tableActionColumnWidth(2)
			}
			cols := []ui.TableColumn{
				{Title: "顺序", Width: orderWidth, Fixed: true},
				{Title: "名称", MinWidth: nameWidth},
				{Title: "匹配条件", MinWidth: matchWidth},
				{Title: "动作", Width: actionWidth},
				{Title: "目标出口", Width: targetWidth},
				{Title: "状态", Width: statusWidth},
				{Title: "操作", Width: operationWidth, Fixed: true},
			}
			c.styleSpaciousTable(rowTable(tableOf(rules, cols), func(row, col int) {
				rule := rules[row]
				switch col {
				case 0:
					ui.Row().Style(style.Gap(2)).Children(func() {
						// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						up := ui.ButtonBase().Label("上移规则").Style(style.Width(24), style.Height(24), style.Radius(6), style.Padding(0), style.Background(p.SurfaceAlt))
						up.Children(func() {
							// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Icon(iconChevronUp).Style(style.FontSize(12), style.TextColor(p.TextMuted))
						})
						up.OnClick(func() {
							c.moveRule(rule.ID, -1)
						})
						// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						down := ui.ButtonBase().Label("下移规则").Style(style.Width(24), style.Height(24), style.Radius(6), style.Padding(0), style.Background(p.SurfaceAlt))
						down.Children(func() {
							// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Icon(iconChevronDown).Style(style.FontSize(12), style.TextColor(p.TextMuted))
						})
						down.OnClick(func() {
							c.moveRule(rule.ID, 1)
						})
					})
				case 1:
					ui.Text(rule.Name).Style(style.FontSize(12.5), style.FontWeight(600), style.SingleLine(true)).Tooltip(rule.Name)
				case 2:
					text := routeMatchSummary(rule.Match)
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(text).Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.SingleLine(true)).Tooltip(text)
				case 3:
					c.smallPill(routeActionLabel(string(rule.Action)), p.Sky, p.SurfaceAlt)
				case 4:
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(labelForEgress(rule.Egress, c.snapshot)).Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.SingleLine(true))
				case 5:
					c.smallPill(boolLabel(!rule.Disabled, "启用", "停用"), func() style.Color {
						if rule.Disabled {
							return p.TextMuted
						}
						return p.Success
					}(), func() style.Color {
						if rule.Disabled {
							return p.SurfaceAlt
						}
						return p.SuccessSoft
					}())
				case 6:
					ui.Row().Style(style.Gap(4)).Children(func() {
						c.iconAction(iconEdit, "编辑规则 "+rule.Name, false).OnClick(func() {
							c.openEditor(editorRouteRule, rule.ID)
						})
						c.iconAction(iconTrash, "删除规则 "+rule.Name, true).OnClick(func() {
							c.askDelete("rule", rule.ID, rule.Name)
						})
					})
				}
			}), len(rules))
		})
	})
}

func (c *Controller) dnsPage() {
	p := c.colors()
	c.pageScroll(func() {
		c.card("dns-workspace", func() {
			c.sectionHeader("全局解析策略", "统一控制地址族偏好、本地缓存与三个解析槽位的启停", nil)
			ui.Row().Style(style.Width(style.Fill), style.Gap(18), style.Align(style.End)).Children(func() {
				ui.Column().Style(style.Width(200), style.Gap(6)).Children(func() {
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("解析策略").Style(style.FontSize(11), style.FontWeight(600), style.TextColor(p.TextMuted))
					labels, values := dnsStrategyChoices()
					current := optionLabel(labels, values, c.snapshot.DNS.Strategy)
					selectString(&current, current, labels, "解析策略", func(string) {
						c.setDNSStrategy(values[optionIndexByLabel(labels, current)])
					})
				})
				ui.Column().Style(style.Gap(6)).Children(func() {
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("本地缓存").Style(style.FontSize(11), style.FontWeight(600), style.TextColor(p.TextMuted))
					cache := c.snapshot.DNS.Cache
					switchBool(&cache, "本地缓存", func(bool) {
						c.setDNSCache(cache)
					})
				})
				ui.Box().Style(style.Grow(1))
				c.smallPill(fmt.Sprintf("%d / 3 个槽位启用", dnsEnabledCount(c.snapshot.DNS)), p.TextMuted, p.SurfaceAlt)
			})
			c.sectionDivider()
			c.sectionHeader("解析槽位", "每类场景独立维护协议、地址与出口策略", nil)
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch), style.Gap(18)).Children(func() {
				c.dnsSlotBlock("domestic", "国内 DNS", "国内域名与直连场景", c.snapshot.DNS.Domestic)
				// TODO(mygo 1.0): .Background(p.BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Width(1), style.Height(112), style.Background(p.BorderSoft))
				c.dnsSlotBlock("foreign", "国外 DNS", "代理场景与海外域名", c.snapshot.DNS.Foreign)
				// TODO(mygo 1.0): .Background(p.BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Width(1), style.Height(112), style.Background(p.BorderSoft))
				c.dnsSlotBlock("default", "默认 DNS", "前两个槽位未命中时使用", c.snapshot.DNS.Default)
			})
			c.sectionDivider()
			c.sectionHeader("解析规则", fmt.Sprintf("%d 条规则 · 按显示顺序自上而下匹配", len(c.snapshot.DNS.Rules)), nil)
			if len(c.snapshot.DNS.Rules) == 0 {
				c.emptyState("还没有 DNS 解析规则", "规则决定域名使用哪个解析槽位，或直接返回空结果。", func() {
					c.labeledAction(iconPlus, "新建规则", true).OnClick(func() {
						c.openEditor(editorDNSRule, "")
					})
				})
			} else {
				c.dnsRuleTable()
			}
			c.sectionDivider()
			c.sectionHeader("最近探测", "点击页头的“测试解析”后显示真实请求结果", nil)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(c.dnsResults) == 0 {
				ui.Row().Style(style.Width(style.Fill), style.Padding(10, 0), style.Align(style.Center)).Children(func() {
					// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("—").Style(style.FontSize(15), style.TextColor(p.TextFaint), style.Width(32))
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("尚未执行解析探测").Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.SingleLine(true))
				})
				return
			}
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			ui.Column().Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
				for _, result := range c.dnsResults {
					status := duration(result.Latency)
					tone := p.Success
					if result.Skipped {
						status = result.Reason
						tone = p.TextMuted
					} else if result.Error != "" {
						status = oneLine(result.Error)
						tone = p.Danger
					}
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(12), style.Padding(9, 12), style.Radius(9), style.Background(p.SurfaceAlt)).Children(func() {
						ui.Text(dnsSlotLabel(result.Key)).Style(style.FontSize(11.5), style.FontWeight(600), style.Width(110), style.SingleLine(true))
						// TODO(mygo 1.0): .TextColor(tone) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(status).Style(style.FontSize(11.5), style.TextColor(tone), style.Grow(1), style.SingleLine(true)).Tooltip(status)
						// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(shortTime(result.TestedAt)).Style(style.FontSize(10.5), style.TextColor(p.TextFaint), style.SingleLine(true))
					})
				}
			})
		})
	})
}

func (c *Controller) dnsSlotBlock(slot, title, hint string, server control.DNSServerConfig) {
	p := c.colors()
	ui.Column().Key("dns-"+slot).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(9)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
			ui.Column().Style(style.Grow(1), style.Gap(3)).Children(func() {
				ui.Text(title).Style(style.FontSize(13), style.FontWeight(660), style.SingleLine(true))
				// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(hint).Style(style.FontSize(10.5), style.TextColor(p.TextFaint), style.SingleLine(true))
			})
			c.smallPill(boolLabel(server.Enabled, "启用", "停用"), func() style.Color {
				if server.Enabled {
					return p.Success
				}
				return p.TextMuted
			}(), func() style.Color {
				if server.Enabled {
					return p.SuccessSoft
				}
				return p.SurfaceAlt
			}())
		})
		// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(valueOrDash(server.Address)).Style(style.FontSize(12), style.Font("monospace"), style.TextColor(p.TextMuted), style.SingleLine(true)).Tooltip(server.Address)
		ui.Row().Style(style.Gap(6)).Children(func() {
			c.smallPill(strings.ToUpper(string(server.Protocol)), p.Sky, p.SurfaceAlt)
			c.smallPill(dnsDetourLabel(server.Detour), p.TextMuted, p.SurfaceAlt)
			if server.FollowForeign {
				c.smallPill("沿用国外", p.Violet, p.SurfaceAlt)
			}
		})
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.End)).Children(func() {
			c.labeledAction(iconEdit, "编辑", false).OnClick(func() {
				c.openEditor(editorDNS, slot)
			})
		})
	})
}

func (c *Controller) dnsRuleTable() {
	p := c.colors()
	rules := c.snapshot.DNS.Rules
	orderWidth, nameWidth, matchWidth, actionWidth, targetWidth, statusWidth, operationWidth := float32(72), float32(180), float32(300), float32(82), float32(140), float32(70), tableActionColumnWidth(2)
	if c.narrow {
		orderWidth, nameWidth, matchWidth, actionWidth, targetWidth, statusWidth, operationWidth = 56, 140, 180, 70, 90, 56, tableActionColumnWidth(2)
	}
	cols := []ui.TableColumn{
		{Title: "顺序", Width: orderWidth, Fixed: true},
		{Title: "规则", MinWidth: nameWidth},
		{Title: "匹配条件", MinWidth: matchWidth},
		{Title: "动作", Width: actionWidth},
		{Title: "目标 / 响应", Width: targetWidth},
		{Title: "启用", Width: statusWidth, Align: style.Center},
		{Title: "操作", Width: operationWidth, Fixed: true},
	}
	c.styleSpaciousTable(rowTable(tableOf(rules, cols), func(row, col int) {
		rule := rules[row]
		switch col {
		case 0:
			ui.Row().Style(style.Gap(2)).Children(func() {
				// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				up := ui.ButtonBase().Label("上移 DNS 规则 "+rule.Name).Style(style.Width(24), style.Height(24), style.Radius(6), style.Padding(0), style.Background(p.SurfaceAlt))
				up.Children(func() {
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Icon(iconChevronUp).Style(style.FontSize(12), style.TextColor(p.TextMuted))
				})
				up.OnClick(func() {
					c.moveDNSRule(rule.ID, -1)
				})
				// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				down := ui.ButtonBase().Label("下移 DNS 规则 "+rule.Name).Style(style.Width(24), style.Height(24), style.Radius(6), style.Padding(0), style.Background(p.SurfaceAlt))
				down.Children(func() {
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Icon(iconChevronDown).Style(style.FontSize(12), style.TextColor(p.TextMuted))
				})
				down.OnClick(func() {
					c.moveDNSRule(rule.ID, 1)
				})
			})
		case 1:
			ui.Column().Style(style.Gap(2)).Children(func() {
				ui.Text(rule.Name).Style(style.FontSize(12.5), style.FontWeight(600), style.SingleLine(true)).Tooltip(rule.Name)
				// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(dnsRuleActionLabel(rule.Action)).Style(style.FontSize(10.5), style.TextColor(p.TextMuted), style.SingleLine(true))
			})
		case 2:
			text := dnsRuleMatchSummary(rule.Match)
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.SingleLine(true)).Tooltip(text)
		case 3:
			tone, fill := p.Sky, p.SurfaceAlt
			if rule.Action == control.DNSRuleActionReject {
				tone, fill = p.Danger, p.DangerSoft
			} else if rule.Action == control.DNSRuleActionPredefined {
				tone = p.Violet
			}
			c.smallPill(dnsRuleActionShortLabel(rule.Action), tone, fill)
		case 4:
			text := dnsRuleResultLabel(rule)
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.SingleLine(true)).Tooltip(text)
		case 5:
			enabled := !rule.Disabled
			// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep enabled in a *ui.Signal and pass it
			// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			switchBoolCompact(&enabled, "启用 DNS 规则 "+rule.Name, func(bool) {
				disabled := !enabled
				c.patchDNSRule(rule.ID, control.DNSRulePatch{Disabled: &disabled})
			})
		case 6:
			ui.Row().Style(style.Gap(4)).Children(func() {
				c.iconAction(iconEdit, "编辑 DNS 规则 "+rule.Name, false).OnClick(func() {
					c.openEditor(editorDNSRule, rule.ID)
				})
				c.iconAction(iconTrash, "删除 DNS 规则 "+rule.Name, true).OnClick(func() {
					c.askDelete("dns-rule", rule.ID, rule.Name)
				})
			})
		}
	}), len(rules))
}

func dnsRuleActionLabel(action control.DNSRuleAction) string {
	switch action {
	case control.DNSRuleActionRoute:
		return "解析到槽位"
	case control.DNSRuleActionReject:
		return "拒绝解析"
	case control.DNSRuleActionPredefined:
		return "返回指定响应"
	default:
		return string(action)
	}
}

func dnsRuleActionShortLabel(action control.DNSRuleAction) string {
	switch action {
	case control.DNSRuleActionRoute:
		return "解析"
	case control.DNSRuleActionReject:
		return "拒绝"
	case control.DNSRuleActionPredefined:
		return "空响应"
	default:
		return string(action)
	}
}

func dnsRuleResultLabel(rule control.DNSRule) string {
	switch rule.Action {
	case control.DNSRuleActionReject:
		return "—"
	case control.DNSRuleActionPredefined:
		return valueOrDash(rule.RCode)
	default:
		return dnsSlotLabel(string(rule.Target))
	}
}

func dnsRuleMatchSummary(match control.DNSRuleMatch) string {
	parts := make([]string, 0, 7)
	if len(match.Domains) > 0 {
		parts = append(parts, "域名 "+strings.Join(match.Domains, ", "))
	}
	if len(match.DomainSuffixes) > 0 {
		parts = append(parts, "后缀 "+strings.Join(match.DomainSuffixes, ", "))
	}
	if len(match.DomainKeywords) > 0 {
		parts = append(parts, "关键字 "+strings.Join(match.DomainKeywords, ", "))
	}
	if len(match.RuleSets) > 0 {
		parts = append(parts, "规则集 "+strings.Join(match.RuleSets, ", "))
	}
	if len(match.QueryTypes) > 0 {
		parts = append(parts, "类型 "+strings.Join(match.QueryTypes, "/"))
	}
	if len(match.InboundIDs) > 0 {
		parts = append(parts, "入口 "+strings.Join(match.InboundIDs, ", "))
	}
	if len(match.SourceIPCIDRs) > 0 {
		parts = append(parts, "来源 "+strings.Join(match.SourceIPCIDRs, ", "))
	}
	if len(parts) == 0 {
		return "匹配全部 DNS 查询"
	}
	return strings.Join(parts, " · ")
}

func (c *Controller) ruleSetsPage() {
	c.pageScroll(func() {
		builtinRuleSets, customRuleSets := splitRuleSets(c.snapshot.RuleSets)
		c.card("rulesets-builtin", func() {
			c.sectionHeader("默认内置规则集", fmt.Sprintf("%d 个 · 路由预设依赖", len(builtinRuleSets)), nil)
			c.ruleSetTable("rulesets-builtin-table", builtinRuleSets, false)
		})
		c.card("rulesets-custom", func() {
			enabled := 0
			for _, ruleSet := range customRuleSets {
				if ruleSet.Enabled {
					enabled++
				}
			}
			c.sectionHeader("自定义规则集", fmt.Sprintf("%d 个 · %d 个已启用", len(customRuleSets), enabled), nil)
			if len(customRuleSets) == 0 {
				c.emptyState("还没有自定义规则集", "添加 source 或 binary 规则集后即可在路由规则中引用。", nil)
				return
			}
			c.ruleSetTable("rulesets-custom-table", customRuleSets, true)
		})
	})
}

func splitRuleSets(ruleSets []control.RuleSet) ([]control.RuleSet, []control.RuleSet) {
	builtin := make([]control.RuleSet, 0, len(ruleSets))
	custom := make([]control.RuleSet, 0, len(ruleSets))
	for _, ruleSet := range ruleSets {
		if ruleSet.Builtin {
			builtin = append(builtin, ruleSet)
		} else {
			custom = append(custom, ruleSet)
		}
	}
	sort.SliceStable(builtin, func(i, j int) bool { return strings.ToLower(builtin[i].Name) < strings.ToLower(builtin[j].Name) })
	sort.SliceStable(custom, func(i, j int) bool { return strings.ToLower(custom[i].Name) < strings.ToLower(custom[j].Name) })
	return builtin, custom
}

func (c *Controller) ruleSetTable(key string, ruleSets []control.RuleSet, allowDelete bool) {
	p := c.colors()
	actionWidth := tableActionColumnWidth(2)
	if allowDelete {
		actionWidth = tableActionColumnWidth(3)
	}
	nameWidth, formatWidth, sizeWidth, timeWidth, statusWidth := float32(200), float32(90), float32(90), float32(130), float32(100)
	if c.narrow {
		nameWidth, formatWidth, sizeWidth, timeWidth, statusWidth = 150, 80, 70, 110, 90
	}
	cols := []ui.TableColumn{
		{Title: "名称", MinWidth: nameWidth},
		{Title: "格式", Width: formatWidth},
		{Title: "大小", Width: sizeWidth, Align: style.End},
		{Title: "更新时间", Width: timeWidth},
		{Title: "状态", Width: statusWidth},
		{Title: "操作", Width: actionWidth, Fixed: true},
	}
	stripedRowTable(tableOf(ruleSets, cols), c.stripedRowBackground, func(row, col int) {
		item := ruleSets[row]
		switch col {
		case 0:
			ui.Row().Style(style.Gap(7), style.Align(style.Center)).Children(func() {
				ui.Text(item.Name).Style(style.FontSize(12.5), style.FontWeight(600), style.SingleLine(true)).Tooltip(item.Name)
				if item.Builtin {
					c.smallPill("内置", p.Violet, p.SurfaceAlt)
				}
			})
		case 1:
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(string(item.Format)).Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.SingleLine(true))
		case 2:
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(humanBytes(item.Status.SizeBytes)).Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.TextAlign(style.End))
		case 3:
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(relativeTime(item.Status.UpdatedAt)).Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.SingleLine(true))
		case 4:
			status := boolLabel(item.Enabled, "启用", "停用")
			tone := p.Success
			fill := p.SuccessSoft
			if !item.Enabled {
				tone, fill = p.TextMuted, p.SurfaceAlt
			}
			if item.Status.Error != "" {
				status, tone, fill = "刷新失败", p.Danger, p.DangerSoft
			}
			c.smallPill(status, tone, fill)
		case 5:
			ui.Row().Style(style.Gap(4)).Children(func() {
				c.iconAction(iconEdit, "编辑规则集 "+item.Name, false).OnClick(func() {
					c.openEditor(editorRuleSet, item.Name)
				})
				c.iconAction(iconRefresh, "刷新规则集 "+item.Name, false).OnClick(func() {
					c.refreshRuleSet(item.Name)
				})
				if allowDelete && !item.Builtin {
					c.iconAction(iconTrash, "删除规则集 "+item.Name, true).OnClick(func() {
						c.askDelete("ruleset", item.Name, item.Name)
					})
				}
			})
		}
	}).Style(style.Grow(1), style.Height(c.tableHeightForRows(len(ruleSets))))
}

func (c *Controller) logsPage() {
	p := c.colors()
	ui.Column().Style(style.Grow(1), style.Width(style.Fill), style.MinWidth(0), style.Padding(28), style.Gap(12)).Children(func() {
		sourceLogs := c.snapshot.mergedLogs(c.logFilter == 1, c.logFilter == 2)
		sourceCount := len(sourceLogs)
		logs := filterMergedLogs(sourceLogs, c.logLevel, c.logQuery)
		for i, j := 0, len(logs)-1; i < j; i, j = i+1, j-1 {
			logs[i], logs[j] = logs[j], logs[i]
		}
		// TODO(mygo 1.0): .Background(p.Surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(p.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		panel := ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Background(p.Surface), style.BorderWidth(1), style.BorderColor(p.Border), style.Radius(14), style.Overflow(style.Clip))
		panel.Children(func() {
			// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .BorderColor(p.BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Height(40), style.Padding(0, 14), style.Background(p.SurfaceAlt), style.BorderColor(p.BorderSoft), style.Align(style.Center), style.Gap(10), style.BorderWidth(0, 0, 1, 0)).Children(func() {
				// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				summary := fmt.Sprintf("%d 条记录 · 点击任意行复制", len(logs))
				if len(logs) != sourceCount {
					summary = fmt.Sprintf("显示 %d / %d 条记录 · 点击任意行复制", len(logs), sourceCount)
				}
				ui.Text(summary).Style(style.FontSize(10.5), style.TextColor(p.TextMuted), style.Grow(1), style.SingleLine(true))
				c.smallPill([]string{"全部日志", "应用日志", "内核日志"}[c.logFilter], p.TextMuted, p.Surface)
			})
			levelLabels, levelValues := logLevelFilterOptions()
			currentLevel := logLevelFilterLabel(c.logLevel)
			ui.Row().Style(style.Width(style.Fill), style.Padding(10, 14), style.Background(p.Surface), style.BorderColor(p.BorderSoft), style.BorderWidth(0, 0, 1, 0), style.Align(style.End), style.Gap(10)).Children(func() {
				ui.Column().Style(style.Width(150), style.Gap(5)).Children(func() {
					ui.Text("日志级别").Style(style.FontSize(10.5), style.FontWeight(600), style.TextColor(p.TextMuted))
					selectString(&currentLevel, currentLevel, levelLabels, "日志级别筛选", func(string) {
						c.logLevel = levelValues[optionIndexByLabel(levelLabels, currentLevel)]
						c.invalidate()
					})
				})
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(5)).Children(func() {
					ui.Text("关键字").Style(style.FontSize(10.5), style.FontWeight(600), style.TextColor(p.TextMuted))
					searchFieldApply(c.logQuery, func(value string) {
						c.logQuery = value
						c.invalidate()
					}).Placeholder("搜索消息、来源或级别").Label("日志关键字筛选")
				})
				if c.logLevel != "all" || strings.TrimSpace(c.logQuery) != "" {
					c.labeledAction(iconClose, "清除筛选", false).OnClick(func() {
						c.logLevel = "all"
						c.logQuery = ""
						c.invalidate()
					})
				}
			})
			if len(logs) == 0 {
				if sourceCount > 0 {
					c.emptyState("暂无匹配日志", "调整日志级别、关键字或来源筛选。", nil)
				} else {
					c.emptyState("暂无日志", "应用或内核产生日志后会自动出现在这里。", nil)
				}
				return
			}
			ui.ScrollView().Style(style.Overflow(style.ScrollBoth), style.Grow(1), style.Width(style.Fill), style.MinWidth(0), style.Padding(0)).Key("logs-scroll").Children(func() {
				// TODO(mygo 1.0): .Width(c.logsContentWidth()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Key("logs-content").Label("日志内容").Style(style.Width(c.logsContentWidth()), style.Gap(1), style.Padding(5, 6, 24, 6)).Children(func() {
					// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					for index, entry := range logs {
						levelColor := logLevelColor(p, entry.Level)
						background := p.Surface
						if index%2 == 1 {
							background = p.SurfaceAlt
						}
						line := entry.Time.Local().Format("2006-01-02 15:04:05.000") + "  " +
							strings.ToUpper(entry.Level) + "  " + oneLine(entry.Message)
						// TODO(mygo 1.0): .Background(background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						row := ui.ButtonBase().Key("log-"+entry.ID).Label(line).Style(style.Width(style.Fill), style.Height(27), style.Padding(0, 8), style.Radius(5), style.Gap(0), style.Align(style.Center), style.Background(background)).
							Tooltip("点击复制此日志")
						row.Children(func() {
							// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(entry.Time.Local().Format("01-02 15:04:05.000")).Style(style.FontSize(10.5), style.Font("monospace"), style.TextColor(p.TextFaint), style.Width(148), style.SingleLine(true))
							// TODO(mygo 1.0): .TextColor(levelColor) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(strings.ToUpper(entry.Level)).Style(style.FontSize(10), style.FontWeight(700), style.TextColor(levelColor), style.Width(72), style.SingleLine(true))
							// TODO(mygo 1.0): .TextColor(p.Text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(oneLine(entry.Message)).Style(style.FontSize(10.5), style.Font("monospace"), style.TextColor(p.Text), style.Grow(1), style.MinWidth(0), style.SingleLine(true)).Tooltip(entry.Message)
						})
						row.OnClick(func() {
							c.copyLog(entry)
						})
					}
				})
			})
		})
	})
}

func logLevelFilterOptions() ([]string, []string) {
	return []string{"全部级别", "TRACE", "DEBUG", "INFO", "WARN", "ERROR"}, []string{"all", "trace", "debug", "info", "warn", "error"}
}

func logLevelFilterLabel(level string) string {
	level = strings.ToLower(strings.TrimSpace(level))
	if level == "" || level == "all" {
		return "全部级别"
	}
	return strings.ToUpper(canonicalLogLevel(level))
}

func runtimeLogLevelLabel(level string) string {
	return strings.ToUpper(control.NormalizeRuntimeLogLevel(level))
}

func runtimeLogLevelDescription(level string) string {
	switch control.NormalizeRuntimeLogLevel(level) {
	case control.RuntimeLogLevelTrace:
		return "记录全部 TRACE 及以上日志，信息最完整，适合深入排查"
	case control.RuntimeLogLevelDebug:
		return "记录 DEBUG 及以上日志，适合排查连接、规则与转发过程"
	case control.RuntimeLogLevelWarn:
		return "仅记录 WARN 及以上日志，减少日常运行时的信息噪声"
	case control.RuntimeLogLevelError:
		return "仅记录 ERROR 日志，只保留明确的错误事件"
	default:
		return "记录 INFO 及以上日志，在运行状态和日志量之间保持平衡"
	}
}

func (c *Controller) logsContentWidth() float32 {
	ctx := ui.Current()
	const minimum = 1560
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	width := ctx.Size().Get().Width
	// The page padding and log panel together account for 58px, and the panel
	// has a 1px border on both sides. Below the minimum, ScrollBoth keeps the
	// full log line available through horizontal scrolling.
	return max(minimum, width-c.sidebarWidth()-58)
}

func (c *Controller) connectionsPage() {
	ctx := ui.Current()
	p := c.colors()
	c.pageScroll(func() {
		c.card("connections-table", func() {
			c.sectionHeader("连接明细", "数据来自当前内核连接表，并按建立时间倒序排列", nil)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if c.snapshot.Kernel.State != kernel.StateRunning {
				ui.Row().Style(style.Width(style.Fill), style.Padding(12, 0), style.Align(style.Center)).Children(func() {
					// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("—").Style(style.FontSize(16), style.TextColor(p.TextFaint), style.Width(34))
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("内核未启动，未采集数据").Style(style.FontSize(12), style.TextColor(p.TextMuted), style.SingleLine(true))
				})
				return
			}
			if len(c.snapshot.Connections) == 0 {
				c.emptyState("当前没有活动连接", "新的代理连接会自动出现在这里。", nil)
				return
			}
			conns := append([]kernel.Connection(nil), c.snapshot.Connections...)
			sort.Slice(conns, func(i, j int) bool { return conns[i].StartedAt.After(conns[j].StartedAt) })
			networkWidth, sourceWidth, targetWidth, outboundWidth := float32(62), float32(180), float32(240), float32(130)
			ruleWidth, processWidth, trafficWidth, actionWidth := float32(130), float32(110), float32(90), tableActionColumnWidth(1)
			if width := ctx.Size().Get().Width; c.narrow || width < 1280 {
				networkWidth, sourceWidth, targetWidth, outboundWidth = 64, 120, 160, 90
				ruleWidth, processWidth, trafficWidth, actionWidth = 80, 80, 64, tableActionColumnWidth(1)
			}
			cols := []ui.TableColumn{
				{Title: "网络", Width: networkWidth},
				{Title: "来源", Width: sourceWidth},
				{Title: "目标", MinWidth: targetWidth},
				{Title: "出口", Width: outboundWidth},
				{Title: "规则", Width: ruleWidth},
				{Title: "进程", MinWidth: processWidth},
				{Title: "流量", Width: trafficWidth, Align: style.End},
				{Title: "操作", Width: actionWidth, Fixed: true},
			}
			stripedRowTable(tableOf(conns, cols), c.stripedRowBackground, func(row, col int) {
				conn := conns[row]
				labels := connectionview.Describe(conn, c.snapshot.Routes, c.snapshot.Inbounds, c.snapshot.Catalog)
				switch col {
				case 0:
					c.smallPill(strings.ToUpper(conn.Network), p.Sky, p.SurfaceAlt)
				case 1:
					tableMonoCell(conn.Source, p.TextMuted)
				case 2:
					tableMonoCell(conn.Target, p.Text)
				case 3:
					text := labels.Outbound
					tone := p.TextMuted
					switch labels.Decision {
					case connectionview.DecisionDirect:
						tone = p.Success
					case connectionview.DecisionProxy:
						tone = p.Accent
						text = "代理 · " + text
					case connectionview.DecisionReject:
						tone = p.Danger
					}
					// TODO(mygo 1.0): .TextColor(tone) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(text).Style(style.FontSize(11.5), style.TextColor(tone), style.SingleLine(true)).Tooltip(labels.OutboundHint)
				case 4:
					tone := p.Text
					if labels.Rule == "默认出口" {
						tone = p.TextMuted
					}
					// TODO(mygo 1.0): .TextColor(tone) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(valueOrDash(labels.Rule)).Style(style.FontSize(11.5), style.TextColor(tone), style.SingleLine(true)).Tooltip(labels.RuleHint)
				case 5:
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(valueOrDash(conn.Process)).Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.SingleLine(true)).Tooltip(conn.Process)
				case 6:
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(humanBytes(conn.Upload+conn.Download)).Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.TextAlign(style.End))
				case 7:
					c.iconAction(iconClose, "关闭连接 "+conn.Target, true).OnClick(func() {
						c.closeConnection(conn.ID)
					})
				}
			}).Style(style.Grow(1), style.Height(c.tableHeightForRows(len(conns))))
		})
	})
}

func (c *Controller) settingsPage() {
	p := c.colors()
	c.pageScroll(func() {
		c.card("settings-workspace", func() {
			c.sectionHeader("订阅同步", "统一管理所有订阅的后台刷新、重试与节点冲突处理", func() {
				c.smallPill(boolLabel(c.snapshot.Scheduler.Running, "调度器运行中", "调度器已停止"), func() style.Color {
					if c.snapshot.Scheduler.Running {
						return p.Success
					}
					return p.TextMuted
				}(), func() style.Color {
					if c.snapshot.Scheduler.Running {
						return p.SuccessSoft
					}
					return p.SurfaceAlt
				}())
				c.labeledAction(iconPlay, "立即同步", false).OnClick(func() {
					c.runSchedulerOnce()
				})
			})
			autoRefresh := settingBool(c.settingsDraft, control.SettingAutoRefresh, true)
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
				ui.Column().Style(style.Grow(1), style.Gap(2)).Children(func() {
					ui.Text("自动同步").Style(style.FontSize(12.5), style.FontWeight(600), style.SingleLine(true))
					// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("按订阅各自的间隔后台刷新节点").Style(style.FontSize(10.5), style.TextColor(p.TextFaint), style.SingleLine(true))
				})
				switchBool(&autoRefresh, "自动同步", func(bool) {
					c.settingsDraft[control.SettingAutoRefresh] = strconv.FormatBool(autoRefresh)
				})
			})
			ui.Row().Style(style.Width(style.Fill), style.Gap(18), style.Align(style.End)).Children(func() {
				ui.Column().Style(style.Width(180), style.Gap(6)).Children(func() {
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("失败重试次数").Style(style.FontSize(11), style.FontWeight(600), style.TextColor(p.TextMuted))
					value := c.settingsDraft[control.SettingSubscriptionMaxAttempts]
					textInputApply(value, func(v string) {
						c.settingsDraft[control.SettingSubscriptionMaxAttempts] = v
					}).Placeholder("3").Label("失败重试次数")
				})
				ui.Column().Style(style.Grow(1), style.MinWidth(240), style.Gap(6)).Children(func() {
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("节点冲突策略").Style(style.FontSize(11), style.FontWeight(600), style.TextColor(p.TextMuted))
					labels := []string{"保留本地修改", "以远端为准"}
					values := []string{control.SubscriptionConflictKeepLocal, control.SubscriptionConflictFollowRemote}
					current := conflictPolicyLabel(c.settingsDraft[control.SettingSubscriptionConflictPolicy])
					selectString(&current, current, labels, "节点冲突策略", func(string) {
						c.settingsDraft[control.SettingSubscriptionConflictPolicy] = values[optionIndexByLabel(labels, current)]
					})
				})
			})
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.End)).Children(func() {
				c.labeledAction(iconCheck, "保存同步设置", true).OnClick(func() {
					c.saveSettings()
				})
			})
			c.sectionDivider()
			c.inboundsSettingsSection()
			c.sectionDivider()
			c.sectionHeader("日志采集", "最低采集级别，默认 INFO；保存后重新应用内核配置", nil)
			levelLabels := []string{"TRACE", "DEBUG", "INFO", "WARN", "ERROR"}
			levelValues := []string{
				control.RuntimeLogLevelTrace,
				control.RuntimeLogLevelDebug,
				control.RuntimeLogLevelInfo,
				control.RuntimeLogLevelWarn,
				control.RuntimeLogLevelError,
			}
			currentLogLevel := runtimeLogLevelLabel(c.settingsDraft[control.SettingRuntimeLogLevel])
			ui.Row().Style(style.Width(style.Fill), style.Gap(18), style.Align(style.End)).Children(func() {
				ui.Column().Style(style.Width(190), style.Gap(6)).Children(func() {
					ui.Text("采集级别").Style(style.FontSize(11), style.FontWeight(600), style.TextColor(p.TextMuted))
					selectString(&currentLogLevel, currentLogLevel, levelLabels, "日志采集级别", func(string) {
						c.settingsDraft[control.SettingRuntimeLogLevel] = levelValues[optionIndexByLabel(levelLabels, currentLogLevel)]
					})
				})
				ui.Column().Style(style.Grow(1), style.MinWidth(240), style.Gap(6)).Children(func() {
					ui.Text("级别说明").Style(style.FontSize(11), style.FontWeight(600), style.TextColor(p.TextMuted))
					ui.Text(runtimeLogLevelDescription(c.settingsDraft[control.SettingRuntimeLogLevel])).
						Style(style.FontSize(11), style.TextColor(p.TextMuted), style.LineHeight(1.45))
				})
			})
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.End)).Children(func() {
				c.labeledAction(iconCheck, "保存日志设置", true).Disabled(c.busy).OnClick(func() {
					c.saveRuntimeLogLevel()
				})
			})
			c.sectionDivider()
			c.sectionHeader("外观", "界面偏好即时生效并保存在本地", nil)
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
				ui.Column().Style(style.Grow(1), style.Gap(2)).Children(func() {
					ui.Text("深色模式").Style(style.FontSize(12.5), style.FontWeight(600), style.SingleLine(true))
					// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("默认使用白底与克制的品牌渐变").Style(style.FontSize(10.5), style.TextColor(p.TextFaint), style.SingleLine(true))
				})
				dark := c.dark
				switchBool(&dark, "深色模式", func(bool) {
					c.toggleTheme()
				})
			})
			c.sectionDivider()
			c.sectionHeader("渲染", "选择界面渲染方式，切换后需重启 BOXD 生效", nil)
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
				ui.Column().Style(style.Grow(1), style.Gap(2)).Children(func() {
					ui.Text("GPU 加速").Style(style.FontSize(12.5), style.FontWeight(600), style.SingleLine(true))
					// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					description := "使用 CPU 渲染界面，常驻内存更低 · 重启 BOXD 后生效"
					if c.gpuAcceleration {
						description = "使用 GPU 渲染界面，动画更流畅、内存占用更高 · 重启 BOXD 后生效"
					}
					ui.Text(description).Style(style.FontSize(10.5), style.TextColor(p.TextFaint), style.SingleLine(true))
				})
				gpuAcceleration := c.gpuAcceleration
				switchBool(&gpuAcceleration, "GPU 加速", func(enabled bool) {
					c.setGPUAcceleration(enabled)
				})
			})
			c.sectionDivider()
			c.sectionHeader("窗口", "控制关闭主窗口时的行为", nil)
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
				ui.Column().Style(style.Grow(1), style.Gap(2)).Children(func() {
					ui.Text("关闭主窗口时").Style(style.FontSize(12.5), style.FontWeight(600), style.SingleLine(true))
					// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("最小化到托盘后可通过托盘图标重新打开").Style(style.FontSize(10.5), style.TextColor(p.TextFaint), style.SingleLine(true))
				})
				ui.Column().Style(style.Width(190), style.Gap(6)).Children(func() {
					labels := []string{"最小化到托盘", "退出应用"}
					values := []string{CloseBehaviorMinimize, CloseBehaviorExit}
					current := closeBehaviorLabel(c.closeBehavior)
					selectString(&current, current, labels, "关闭主窗口时", func(string) {
						c.setCloseBehavior(values[optionIndexByLabel(labels, current)])
					})
				})
			})
			c.sectionDivider()
			c.sectionHeader("启动", "控制系统登录与 BOXD 启动时的行为", nil)
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
				ui.Column().Style(style.Grow(1), style.Gap(2)).Children(func() {
					ui.Text("开机自启动").Style(style.FontSize(12.5), style.FontWeight(600), style.SingleLine(true))
					// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("登录系统后自动启动 BOXD").Style(style.FontSize(10.5), style.TextColor(p.TextFaint), style.SingleLine(true))
				})
				launchAtLogin := c.launchAtLogin
				switchBool(&launchAtLogin, "开机自启动", func(bool) {
					c.setLaunchAtLogin(launchAtLogin)
				})
			})
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
				ui.Column().Style(style.Grow(1), style.Gap(2)).Children(func() {
					ui.Text("随程序启动内核").Style(style.FontSize(12.5), style.FontWeight(600), style.SingleLine(true))
					// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("BOXD 启动后自动启动内核，无需手动点击").Style(style.FontSize(10.5), style.TextColor(p.TextFaint), style.SingleLine(true))
				})
				kernelAutoStart := settingBool(c.settingsDraft, control.SettingKernelAutoStart, false)
				switchBool(&kernelAutoStart, "随程序启动内核", func(bool) {
					c.setKernelAutoStart(kernelAutoStart)
				})
			})
			c.sectionDivider()
			c.sectionHeader("本地环境", "应用数据与配置仅保存在当前设备", nil)
			c.pathRow("数据目录", c.runtime.DataDir, c.openDataDirectory)
		})
	})
}

func (c *Controller) pathRow(label, value string, action func()) {
	p := c.colors()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if action == nil {
		ui.Row().Style(style.Width(style.Fill), style.Padding(8, 0), style.Align(style.Center), style.Gap(12)).Children(func() {
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.Width(100), style.SingleLine(true))
			ui.Text(valueOrDash(value)).Style(style.FontSize(11.5), style.Font("monospace"), style.Grow(1), style.SingleLine(true)).Tooltip(value)
		})
		return
	}
	row := ui.ButtonBase().Key("path-"+label).Label("打开"+label).Style(style.Width(style.Fill), style.Height(36), style.Padding(8, 10), style.Radius(8), style.Align(style.Center), style.Gap(12), style.Cursor(style.CursorPointer)).Tooltip("在文件管理器中打开" + label)
	row.Children(func() {
		// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.Width(100), style.SingleLine(true))
		ui.Text(valueOrDash(value)).Style(style.FontSize(11.5), style.Font("monospace"), style.Grow(1), style.SingleLine(true))
		// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Icon(iconArrowRight).Style(style.FontSize(13), style.TextColor(p.TextFaint))
	})
	row.Style(style.Hover(style.Background(p.SurfaceAlt)))
	row.OnClick(func() {
		action()
	})
}

func (c *Controller) aboutPage() {
	p := c.colors()
	c.pageScroll(func() {
		c.card("about-product", func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(16)).Children(func() {
				ui.Image(logoBitmap).Style(style.Width(56), style.Height(56))
				ui.Column().Style(style.Grow(1), style.Gap(4)).Children(func() {
					ui.Text("BOXD").Style(style.FontSize(24), style.FontWeight(740), style.SingleLine(true))
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("本地网络控制面 · 原生桌面客户端").Style(style.FontSize(12), style.TextColor(p.TextMuted), style.SingleLine(true))
				})
				c.smallPill(c.project.License, p.TextMuted, p.SurfaceAlt)
			})
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("统一管理订阅、节点、出口编排、路由与 DNS，让网络配置保持清晰、可审计，并将运行状态留在当前设备。").
				Style(style.FontSize(12.5), style.TextColor(p.TextMuted), style.LineHeight(1.6))
			c.sectionDivider()
			c.sectionHeader("版本信息", "当前安装的桌面客户端构建", nil)
			ui.Row().Style(style.Width(style.Fill), style.Gap(24), style.Align(style.Stretch)).Children(func() {
				c.aboutMeta("版本", valueOrDash(c.runtime.Version))
				c.aboutMeta("提交", shortVersion(c.runtime.Commit))
				c.aboutMeta("构建时间", fullTimeFromText(c.runtime.BuiltAt))
			})
			c.sectionDivider()
			c.aboutRepositorySection()
		})
	})
}

func (c *Controller) aboutMeta(label, value string) {
	p := c.colors()
	ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(5)).Children(func() {
		// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(style.FontSize(10.5), style.FontWeight(600), style.TextColor(p.TextFaint), style.SingleLine(true))
		// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(value).Style(style.FontSize(12.5), style.Font("monospace"), style.TextColor(p.TextMuted), style.SingleLine(true)).Tooltip(value)
	})
}

func (c *Controller) aboutRepositorySection() {
	p := c.colors()
	c.sectionHeader("GitHub 仓库", "查看源码、反馈问题并获取正式版本", nil)
	ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(12)).Children(func() {
		// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(36), style.Height(36), style.Radius(10), style.Background(p.SurfaceAlt), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(p.Accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Icon(iconRepository).Style(style.FontSize(18), style.TextColor(p.Accent))
		})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
			ui.Text(c.project.Slug).Style(style.FontSize(14), style.FontWeight(680), style.SingleLine(true)).Tooltip(c.project.URL)
			// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(strings.TrimPrefix(c.project.URL, "https://")).Style(style.FontSize(10.5), style.Font("monospace"), style.TextColor(p.TextFaint), style.SingleLine(true)).Tooltip(c.project.URL)
		})
	})
	c.aboutUpdateStatus()
	ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Center)).Children(func() {
		c.labeledAction(iconRepository, "打开仓库", false).OnClick(func() {
			c.openExternal(c.project.URL, "打开仓库")
		})
		c.labeledAction(iconArrowRight, "问题反馈", false).OnClick(func() {
			c.openExternal(c.project.IssuesURL, "打开问题反馈")
		})
		ui.Box().Style(style.Grow(1))
		checking := c.update.state == updateChecking || c.options.UpdateChecker == nil
		c.labeledAction(iconRefresh, "检查更新", true).Disabled(checking).OnClick(func() {
			c.checkForUpdates()
		})
	})
}

func (c *Controller) aboutUpdateStatus() {
	p := c.colors()
	tone, fill := p.TextMuted, p.SurfaceAlt
	switch c.update.state {
	case updateChecking:
		tone, fill = p.Accent, p.AccentSoft
	case updateCurrent:
		tone, fill = p.Success, p.SuccessSoft
	case updateAvailable:
		tone, fill = p.Success, p.SuccessSoft
	case updateNoRelease, updateUnknown:
		tone, fill = p.Warning, p.WarningSoft
	case updateFailed:
		tone, fill = p.Danger, p.DangerSoft
	}
	if c.options.UpdateChecker == nil {
		tone, fill = p.TextMuted, p.SurfaceAlt
	}
	// TODO(mygo 1.0): .Background(fill) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(tone.Alpha(0.16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Width(style.Fill), style.Padding(12, 14), style.Radius(12), style.Background(fill), style.BorderWidth(1), style.BorderColor(tone.Alpha(0.16)), style.Align(style.Center), style.Gap(10)).Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if c.update.state == updateChecking {
			// TODO(mygo 1.0): .TextColor(tone) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Spinner().Style(style.Width(16), style.Height(16), style.TextColor(tone))
		} else {
			icon := iconRefresh
			switch c.update.state {
			case updateCurrent, updateAvailable:
				icon = iconCheck
			case updateNoRelease, updateUnknown, updateFailed:
				icon = iconAlert
			}
			// TODO(mygo 1.0): .TextColor(tone) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Icon(icon).Style(style.FontSize(16), style.TextColor(tone))
		}
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
			// TODO(mygo 1.0): .TextColor(tone) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(c.updateTitle()).Style(style.FontSize(12), style.FontWeight(650), style.TextColor(tone), style.SingleLine(true))
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(c.updateDetail()).Style(style.FontSize(10.5), style.TextColor(p.TextMuted), style.SingleLine(true)).Tooltip(c.updateDetail())
		})
		switch c.update.state {
		case updateAvailable, updateUnknown:
			c.tonedAction(iconArrowRight, "查看版本", tone, fill).OnClick(func() {
				c.openExternal(c.updateReleaseURL(), "打开发布版本")
			})
		case updateNoRelease:
			c.tonedAction(iconArrowRight, "发布记录", tone, fill).OnClick(func() {
				c.openExternal(c.project.ReleasesURL, "打开发布记录")
			})
		}
	})
}

func (c *Controller) openExternal(url, action string) {
	ctx := ui.Current()
	ctx.OpenURLThen(url, func(err error) {
		if err != nil {
			c.setNotice(action+"失败："+err.Error(), true)
		}
	})
}

func nodeName(snapshot snapshot, id string) string {
	if id == "" {
		return "未选择"
	}
	if node, ok := snapshot.NodesByID[id]; ok {
		return node.Name
	}
	return id
}

func egressOptionLabel(ref control.EgressRef, s snapshot) string {
	switch ref.Kind {
	case control.EgressKindDirect:
		return "直连"
	case control.EgressKindReject:
		return "拒绝"
	case control.EgressKindGroup:
		if group, ok := s.GroupsByID[ref.ID]; ok {
			return "策略组 · " + group.Name
		}
	case control.EgressKindChain:
		if chain, ok := s.ChainsByID[ref.ID]; ok {
			return "链路 · " + chain.Name
		}
	case control.EgressKindNode:
		if node, ok := s.NodesByID[ref.ID]; ok {
			return "节点 · " + node.Name
		}
	}
	return ref.ID
}

func (c *Controller) routeLayerTable() {
	p := c.colors()
	layers := c.snapshot.Routes.Layers
	cols := []ui.TableColumn{
		{Title: "策略", MinWidth: 220},
		{Title: "匹配条件", MinWidth: 260},
		{Title: "动作", Width: 88},
		{Title: "目标", Width: 190},
		{Title: "状态", Width: 80},
		{Title: "启用", Width: 64, Align: style.Center, Fixed: true},
		{Title: "操作", Width: 64, Fixed: true},
	}
	c.styleSpaciousTable(rowTable(tableOf(layers, cols), func(row, col int) {
		layer := layers[row]
		definition, _ := control.RouteLayerDefinitionByID(layer.ID)
		match := layer.EffectiveMatch(definition)
		switch col {
		case 0:
			ui.Column().Style(style.Gap(2)).Children(func() {
				ui.Text(definition.Name).Style(style.FontSize(12.5), style.FontWeight(600), style.SingleLine(true))
				// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(definition.Description).Style(style.FontSize(10.5), style.TextColor(p.TextMuted), style.SingleLine(true)).Tooltip(definition.Description)
			})
		case 1:
			text := routeMatchSummary(match)
			if layer.Match != nil {
				text += " · 自定义"
			}
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.SingleLine(true)).Tooltip(text)
		case 2:
			c.smallPill(routeActionLabel(string(layer.Action)), p.Sky, p.SurfaceAlt)
		case 3:
			text := routeLayerTargetLabel(c.snapshot.Routes, layer, c.snapshot)
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(style.FontSize(11.5), style.TextColor(p.TextMuted), style.SingleLine(true)).Tooltip(text)
		case 4:
			status := boolLabel(layer.Enabled, "启用", "停用")
			tone, fill := p.Success, p.SuccessSoft
			if !layer.Enabled {
				tone, fill = p.TextMuted, p.SurfaceAlt
			}
			c.smallPill(status, tone, fill)
		case 5:
			enabled := layer.Enabled
			switchBoolCompact(&enabled, "启用 "+definition.Name, func(bool) {
				c.patchRouteLayer(layer.ID, control.RouteLayerPatch{Enabled: &enabled})
			})
		case 6:
			c.iconAction(iconEdit, "编辑策略层 "+definition.Name, false).OnClick(func() {
				c.openEditor(editorRouteLayer, layer.ID)
			})
		}
	}), len(layers))
}
func routeLayerTargetLabel(routes control.RouteProfile, layer control.RouteLayer, s snapshot) string {
	switch layer.Action {
	case control.RouteActionDirect:
		return "直连"
	case control.RouteActionReject:
		return "拒绝"
	}
	if layer.Egress.Kind == "" {
		return "默认出口（" + labelForEgress(routes.DefaultEgress, s) + "）"
	}
	return labelForEgress(layer.Egress, s)
}

func routeMatchSummary(match control.RouteMatch) string {
	parts := make([]string, 0, 8)
	if match.PrivateIP {
		parts = append(parts, "私网地址")
	}
	if match.SourcePrivateIP {
		parts = append(parts, "来源私网地址")
	}
	if len(match.Domains) > 0 {
		parts = append(parts, "域名 "+strings.Join(match.Domains, ", "))
	}
	if len(match.DomainSuffixes) > 0 {
		parts = append(parts, "后缀 "+strings.Join(match.DomainSuffixes, ", "))
	}
	if len(match.DomainKeywords) > 0 {
		parts = append(parts, "关键字 "+strings.Join(match.DomainKeywords, ", "))
	}
	if len(match.IPCIDRs) > 0 {
		parts = append(parts, "IP "+strings.Join(match.IPCIDRs, ", "))
	}
	if len(match.RuleSets) > 0 {
		parts = append(parts, "规则集 "+strings.Join(match.RuleSets, ", "))
	}
	if len(match.Ports) > 0 {
		portText := make([]string, 0, len(match.Ports))
		for _, port := range match.Ports {
			portText = append(portText, strconv.Itoa(int(port)))
		}
		parts = append(parts, "端口 "+strings.Join(portText, ", "))
	}
	if len(parts) == 0 {
		return "匹配全部流量"
	}
	return strings.Join(parts, " · ")
}

func dnsSlotLabel(slot string) string {
	switch slot {
	case "domestic":
		return "国内 DNS"
	case "foreign":
		return "国外 DNS"
	case "default":
		return "默认 DNS"
	default:
		return slot
	}
}

func dnsDetourLabel(detour control.DNSDetour) string {
	switch detour {
	case control.DNSDetourDirect:
		return "直连"
	case control.DNSDetourEgress:
		return "指定出口"
	case control.DNSDetourRouteDefault:
		return "跟随路由"
	default:
		return string(detour)
	}
}

func conflictPolicyLabel(value string) string {
	if value == control.SubscriptionConflictFollowRemote {
		return "以远端为准"
	}
	return "保留本地修改"
}

func fullTimeFromText(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "—"
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return value
	}
	return fullTime(parsed)
}

func valueOrDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "—"
	}
	return value
}

var _ = time.Now
