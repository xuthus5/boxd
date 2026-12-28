package mygo

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/xuthus5/boxd/control"
)

func (c *Controller) dialogs() {
	c.editorDialog()
	ui.AlertDialog(c.deleteOpenSig, "删除“"+c.deleteName+"”？", "此操作会立即写入控制面，并且无法撤销。",
		ui.AlertButton{Label: "取消"},
		ui.AlertButton{Label: "删除", Destructive: true, OnClick: c.confirmDelete})
}

func (c *Controller) editorDialog() {
	ctx := ui.Current()
	p := c.colors()
	ui.Dialog(c.editorOpenSig, func(panel ui.Element) {
		const dialogChromeWidth = 48
		contentWidth := editorWidth(c.editor.kind)
		panel.Style(style.MaxWidth(contentWidth + dialogChromeWidth))
		// TODO(mygo 1.0): .Width(contentWidth) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(contentWidth), style.Gap(14), style.Padding(4)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(10)).Children(func() {
				ui.Column().Style(style.Grow(1), style.Gap(3)).Children(func() {
					ui.Text(editorTitle(c.editor)).Style(style.FontSize(17), style.FontWeight(720), style.SingleLine(true))
					// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(editorHint(c.editor.kind)).Style(style.FontSize(11), style.TextColor(p.TextMuted), style.SingleLine(true))
				})
				closeButton := c.iconAction(iconClose, "关闭编辑器", false)
				closeButton.OnClick(func() {
					c.editorOpen = false
					c.editorOpenSig.Set(false)
				})
			})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if c.editor.kind == editorGroup || c.editor.kind == editorChain || c.editor.kind == editorRouteLayer || c.editor.kind == editorDNSRule {
				// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
				height := ctx.Size().Get().Height
				limit := float32(520)
				if c.editor.kind == editorChain {
					limit = 420
				}
				if c.editor.kind == editorRouteLayer || c.editor.kind == editorDNSRule {
					limit = 560
				}
				bodyHeight := min(limit, max(float32(300), height-300))
				// TODO(mygo 1.0): .Height(bodyHeight) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.ScrollView().Key("editor-body").Style(style.Width(style.Fill), style.Height(bodyHeight), style.Gap(14), style.Padding(0, 2, 8, 2)).Children(func() {
					c.editorFields()
				})
			} else {
				c.editorFields()
			}
			if c.editorErr != "" {
				c.editorErrorBanner(c.editorErr)
			}
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.End), style.Gap(8)).Children(func() {
				c.labeledAction(nil, "取消", false).OnClick(func() {
					c.editorOpen = false
					c.editorOpenSig.Set(false)
				})
				c.labeledAction(iconCheck, "保存", true).OnClick(func() {
					c.submitEditor()
				})
			})
		})
	})
}

func editorWidth(kind editorKind) float32 {
	switch kind {
	case editorRouteRule:
		return 700
	case editorRouteLayer:
		return 760
	case editorDNSRule:
		return 760
	case editorImportLinks:
		return 600
	case editorInbound:
		return 620
	case editorGroup:
		return 820
	case editorChain:
		return 780
	default:
		return 540
	}
}

func editorTitle(e editorState) string {
	action := "编辑"
	if e.id == "" {
		action = "添加"
	}
	switch e.kind {
	case editorInbound:
		return action + "入口"
	case editorSubscription:
		return action + "订阅"
	case editorNode:
		return action + "节点"
	case editorImportLinks:
		return "导入节点链接"
	case editorGroup:
		return action + "策略组"
	case editorChain:
		return action + "代理链路"
	case editorRouteRule:
		return action + "路由规则"
	case editorRouteLayer:
		return "编辑策略层 " + e.name
	case editorDNS:
		return "编辑 " + dnsSlotLabel(e.dnsSlot)
	case editorDNSRule:
		return action + " DNS 规则"
	case editorRuleSet:
		if e.builtin {
			return "编辑内置规则集"
		}
		return action + "规则集"
	default:
		return "编辑"
	}
}

func editorHint(kind editorKind) string {
	switch kind {
	case editorInbound:
		return "入口修改会立即写入控制面；内核运行时会自动应用新配置"
	case editorSubscription:
		return "订阅地址只保存在本地控制面数据库中"
	case editorNode:
		return "协议参数使用 JSON 对象；具体字段由协议类型决定"
	case editorImportLinks:
		return "支持每行一个 VMess、VLESS、Trojan、Shadowsocks 等分享链接"
	case editorGroup:
		return "搜索并添加节点，拖拽或使用上下按钮调整成员顺序"
	case editorChain:
		return "按本地到目标的顺序选择跳点；支持拖拽与上下按钮排序"
	case editorRouteRule:
		return "规则按列表顺序求值，越靠前优先级越高"
	case editorRouteLayer:
		return "策略层按固定优先级求值；可直接修改动作、出口与完整匹配条件"
	case editorDNS:
		return "地址、协议与出口组合会直接编译为内核 DNS 配置"
	case editorDNSRule:
		return "DNS 规则只决定域名如何解析；连接走向仍由路由策略决定"
	case editorRuleSet:
		return "内置规则集只能修改启用状态，不能删除或替换来源"
	default:
		return ""
	}
}

func (c *Controller) editorFields() {
	e := &c.editor
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch e.kind {
	case editorInbound:
		ui.Field("名称", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.name in a *ui.Signal and pass it
			ui.TextInput(stringSignal(&e.name)).AutoFocus().Label("名称")
		})
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(12)).Children(func() {
			c.smallPill(inboundKindLabel(e.inboundKind), c.colors().SkyText, c.colors().SkySoft)
			ui.Column().Style(style.Grow(1)).Children(func() {
				// TODO(mygo 1.0): .TextColor(c.colors().TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(inboundKindHint(e.inboundKind)).Style(style.FontSize(11), style.TextColor(c.colors().TextMuted), style.SingleLine(true))
			})
			// TODO(mygo 1.0): .TextColor(c.colors().TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("启用入口").Style(style.FontSize(11.5), style.TextColor(c.colors().TextMuted))
			// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep e.enabled in a *ui.Signal and pass it
			// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
			ui.Switch(boolSignal(&e.enabled), "启用入口")
		})
		if e.inboundKind == control.InboundKindMixed {
			ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
				ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
					ui.Field("监听地址", func() {
						// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.listenHost in a *ui.Signal and pass it
						ui.TextInput(stringSignal(&e.listenHost)).Placeholder("::").Label("监听地址")
					})
				})
				ui.Column().Style(style.Width(140)).Children(func() {
					ui.Field("监听端口", func() {
						// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.listenPort in a *ui.Signal and pass it
						ui.TextInput(stringSignal(&e.listenPort)).Placeholder("1090").Label("监听端口")
					})
				})
			})
			// TODO(mygo 1.0): .TextColor(c.colors().TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(":: 表示同时监听 IPv4 和 IPv6；127.0.0.1 仅允许本机访问，0.0.0.0 监听全部 IPv4 地址。").
				Style(style.FontSize(10.5), style.TextColor(c.colors().TextFaint), style.LineHeight(1.5))
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
				ui.Column().Style(style.Grow(1), style.Gap(2)).Children(func() {
					ui.Text("UDP 转发").Style(style.FontSize(12.5), style.FontWeight(600), style.SingleLine(true))
					// TODO(mygo 1.0): .TextColor(c.colors().TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("允许 SOCKS UDP Associate 通过入口转发").Style(style.FontSize(10.5), style.TextColor(c.colors().TextFaint), style.SingleLine(true))
				})
				// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep e.udp in a *ui.Signal and pass it
				// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
				ui.Switch(boolSignal(&e.udp), "UDP 转发")
			})
		} else {
			ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
				ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
					ui.Field("接口名称", func() {
						// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.tunInterface in a *ui.Signal and pass it
						ui.TextInput(stringSignal(&e.tunInterface)).Placeholder("留空使用系统默认").Label("接口名称")
					})
				})
				ui.Column().Style(style.Width(130)).Children(func() {
					ui.Field("MTU", func() {
						// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.tunMTU in a *ui.Signal and pass it
						ui.TextInput(stringSignal(&e.tunMTU)).Label("MTU")
					})
				})
				ui.Column().Style(style.Width(150)).Children(func() {
					ui.Field("协议栈", func() {
						labels := []string{"混合", "系统", "GVisor"}
						values := []string{"mixed", "system", "gvisor"}
						current := optionLabel(labels, values, e.tunStack)
						selectString(&current, current, labels, "协议栈", func(string) {
							e.tunStack = optionValueByLabel(labels, values, current)
						})
					})
				})
			})
			ui.Field("接口地址（每行一个 CIDR）", func() {
				// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.tunAddresses in a *ui.Signal and pass it
				ui.TextArea(stringSignal(&e.tunAddresses)).Style(style.Height(76), style.Font("monospace")).Label("接口地址")
			})
			ui.Row().Style(style.Width(style.Fill), style.Gap(28)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(10)).Children(func() {
					// TODO(mygo 1.0): .TextColor(c.colors().TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("自动路由").Style(style.FontSize(11.5), style.TextColor(c.colors().TextMuted))
					// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep e.tunAutoRoute in a *ui.Signal and pass it
					// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
					ui.Switch(boolSignal(&e.tunAutoRoute), "自动路由")
				})
				ui.Row().Style(style.Align(style.Center), style.Gap(10)).Children(func() {
					// TODO(mygo 1.0): .TextColor(c.colors().TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("严格路由").Style(style.FontSize(11.5), style.TextColor(c.colors().TextMuted))
					// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep e.tunStrictRoute in a *ui.Signal and pass it
					// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
					ui.Switch(boolSignal(&e.tunStrictRoute), "严格路由")
				})
			})
			// TODO(mygo 1.0): .TextColor(c.colors().TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("Windows 上启用 TUN 需要管理员权限；如果当前账户没有网络适配器权限，保存会自动回滚并给出错误。").
				Style(style.FontSize(10.5), style.TextColor(c.colors().TextFaint), style.LineHeight(1.5))
		}
	case editorSubscription:
		ui.Field("名称", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.name in a *ui.Signal and pass it
			ui.TextInput(stringSignal(&e.name)).AutoFocus().Label("名称")
		})
		ui.Field("订阅地址", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.url in a *ui.Signal and pass it
			ui.TextInput(stringSignal(&e.url)).Placeholder("https://example.com/subscription").Label("订阅地址")
		})
		ui.Field("同步间隔（秒）", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.interval in a *ui.Signal and pass it
			ui.TextInput(stringSignal(&e.interval)).Label("同步间隔（秒）")
		})
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(c.colors().TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("启用此订阅").Style(style.FontSize(11.5), style.TextColor(c.colors().TextMuted), style.Grow(1))
			// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep e.enabled in a *ui.Signal and pass it
			// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
			ui.Switch(boolSignal(&e.enabled), "启用此订阅")
		})
	case editorNode:
		ui.Field("名称", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.name in a *ui.Signal and pass it
			ui.TextInput(stringSignal(&e.name)).AutoFocus().Label("名称")
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
			ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
				ui.Field("协议", func() { protocolSelector(&e.protocol) })
			})
			ui.Column().Style(style.Width(110)).Children(func() {
				ui.Field("端口", func() {
					// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.port in a *ui.Signal and pass it
					ui.TextInput(stringSignal(&e.port)).Label("端口")
				})
			})
		})
		ui.Field("服务器地址", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.server in a *ui.Signal and pass it
			ui.TextInput(stringSignal(&e.server)).Placeholder("example.com 或 203.0.113.1").Label("服务器地址")
		})
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(c.colors().TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("允许 UDP").Style(style.FontSize(11.5), style.TextColor(c.colors().TextMuted), style.Grow(1))
			// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep e.udp in a *ui.Signal and pass it
			// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
			ui.Switch(boolSignal(&e.udp), "允许 UDP")
		})
		ui.Field("协议参数（JSON）", func() {
			// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.options in a *ui.Signal and pass it
			ui.TextArea(stringSignal(&e.options)).Style(style.Height(190), style.Font("monospace")).Label("协议参数（JSON）")
		})
	case editorImportLinks:
		ui.Row().Style(style.Width(style.Fill), style.Gap(12), style.Align(style.End)).Children(func() {
			ui.Column().Style(style.Grow(1), style.Basis(0), style.Gap(6)).Children(func() {
				// TODO(mygo 1.0): .TextColor(c.colors().TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("导入到策略组").Style(style.FontSize(11), style.FontWeight(600), style.TextColor(c.colors().TextMuted))
				options, values := importGroupOptions(c.snapshot, e.groupID)
				selected := optionLabel(options, values, e.groupID)
				selectString(&selected, selected, options, "导入到策略组", func(string) {
					e.groupID = optionValueByLabel(options, values, selected)
				})
			})
			// TODO(mygo 1.0): .TextColor(c.colors().TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("留空时仅保存为未分组节点").Style(style.FontSize(10.5), style.TextColor(c.colors().TextFaint), style.Padding(0, 0, 9, 0))
		})
		ui.Field("节点分享链接", func() {
			// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.links in a *ui.Signal and pass it
			ui.TextArea(stringSignal(&e.links)).Placeholder("vless://...\nss://...").Style(style.Height(250), style.Font("monospace")).AutoFocus().Label("节点分享链接")
		})
	case editorGroup:
		c.groupEditorFields(e)
	case editorChain:
		c.chainEditorFields(e)
	case editorRouteRule:
		ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
			ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
				ui.Field("规则名称", func() {
					// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.name in a *ui.Signal and pass it
					ui.TextInput(stringSignal(&e.name)).AutoFocus().Label("规则名称")
				})
			})
			ui.Column().Style(style.Width(150)).Children(func() {
				ui.Field("动作", func() {
					labels := []string{"指定出口", "直连", "拒绝"}
					values := []string{string(control.RouteActionEgress), string(control.RouteActionDirect), string(control.RouteActionReject)}
					current := routeActionLabel(e.action)
					selectString(&current, current, labels, "动作", func(string) {
						e.action = optionValueByLabel(labels, values, current)
						switch control.RouteAction(e.action) {
						case control.RouteActionDirect:
							e.egressKind, e.egressID = string(control.EgressKindDirect), ""
						case control.RouteActionReject:
							e.egressKind, e.egressID = string(control.EgressKindReject), ""
						default:
							if e.egressKind != string(control.EgressKindNode) && e.egressKind != string(control.EgressKindGroup) && e.egressKind != string(control.EgressKindChain) {
								e.egressKind, e.egressID = defaultEgressSelection(c.snapshot)
							}
						}
					})
				})
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(12), style.Align(style.End)).Children(func() {
			ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
				ui.Field("目标出口", func() {
					options := egressOptions(c.snapshot)
					current := egressOptionLabel(control.EgressRef{Kind: control.EgressKind(e.egressKind), ID: e.egressID}, c.snapshot)
					selector := selectString(&current, current, options, "目标出口", func(string) {
						ref := egressRefFromLabel(current, c.snapshot)
						e.egressKind, e.egressID = string(ref.Kind), ref.ID
					})
					selector.Disabled(e.action != string(control.RouteActionEgress))
				})
			})
			ui.Column().Style(style.Gap(7), style.Padding(0, 0, 3, 0)).Children(func() {
				// TODO(mygo 1.0): .TextColor(c.colors().TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("停用规则").Style(style.FontSize(10.5), style.TextColor(c.colors().TextMuted))
				disabled := e.rule.Disabled
				switchBool(&disabled, "停用规则", func(bool) {
					e.rule.Disabled = disabled
				})
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
			ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
				ui.Field("域名（每行一个）", func() {
					// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.matchDomains in a *ui.Signal and pass it
					ui.TextArea(stringSignal(&e.matchDomains)).Style(style.Height(86), style.Font("monospace")).Label("域名")
				})
			})
			ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
				ui.Field("域名后缀（每行一个）", func() {
					// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.matchSuffixes in a *ui.Signal and pass it
					ui.TextArea(stringSignal(&e.matchSuffixes)).Style(style.Height(86), style.Font("monospace")).Label("域名后缀")
				})
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
			ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
				ui.Field("规则集（每行一个）", func() {
					// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.matchRuleSets in a *ui.Signal and pass it
					ui.TextArea(stringSignal(&e.matchRuleSets)).Style(style.Height(72), style.Font("monospace")).Label("规则集")
				})
				// TODO(mygo 1.0): .TextColor(c.colors().TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("仅可引用已安装的规则集；停用的规则集会在保存时自动启用").Style(style.FontSize(10), style.TextColor(c.colors().TextMuted))
			})
			ui.Column().Style(style.Width(160)).Children(func() {
				ui.Field("端口（逗号分隔）", func() {
					// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.matchPorts in a *ui.Signal and pass it
					ui.TextInput(stringSignal(&e.matchPorts)).Label("端口")
				})
			})
		})
	case editorRouteLayer:
		c.routeLayerEditorFields()
	case editorDNS:
		ui.Field("服务器地址", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.dnsServer.Address in a *ui.Signal and pass it
			ui.TextInput(stringSignal(&e.dnsServer.Address)).AutoFocus().Label("服务器地址")
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
			ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
				ui.Field("协议", func() {
					labels := []string{"UDP", "DoH", "DoT"}
					values := []string{string(control.DNSProtocolUDP), string(control.DNSProtocolDoH), string(control.DNSProtocolDoT)}
					current := strings.ToUpper(string(e.dnsServer.Protocol))
					selectString(&current, current, labels, "协议", func(string) {
						e.dnsServer.Protocol = control.DNSProtocol(optionValueByLabel(labels, values, current))
					})
				})
			})
			ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
				ui.Field("出口", func() {
					labels := []string{"直连", "跟随路由", "指定出口"}
					values := []string{string(control.DNSDetourDirect), string(control.DNSDetourRouteDefault), string(control.DNSDetourEgress)}
					current := dnsDetourLabel(e.dnsServer.Detour)
					selectString(&current, current, labels, "出口", func(string) {
						e.dnsServer.Detour = control.DNSDetour(optionValueByLabel(labels, values, current))
					})
				})
			})
			ui.Column().Style(style.Width(120)).Children(func() {
				ui.Field("超时（秒）", func() {
					textInputApply(strconv.Itoa(e.dnsServer.TimeoutSeconds), func(v string) {
						value, err := strconv.Atoi(strings.TrimSpace(v))
						if err == nil {
							e.dnsServer.TimeoutSeconds = value
						}
					}).Label("超时（秒）")
				})
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(24)).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(10)).Children(func() {
				// TODO(mygo 1.0): .TextColor(c.colors().TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("启用槽位").Style(style.FontSize(11.5), style.TextColor(c.colors().TextMuted))
				// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep e.dnsServer.Enabled in a *ui.Signal and pass it
				// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
				ui.Switch(boolSignal(&e.dnsServer.Enabled), "启用槽位")
			})
			if e.dnsSlot == "default" {
				ui.Row().Style(style.Align(style.Center), style.Gap(10)).Children(func() {
					// TODO(mygo 1.0): .TextColor(c.colors().TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("沿用国外 DNS").Style(style.FontSize(11.5), style.TextColor(c.colors().TextMuted))
					// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep e.dnsServer.FollowForeign in a *ui.Signal and pass it
					// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
					ui.Switch(boolSignal(&e.dnsServer.FollowForeign), "沿用国外 DNS")
				})
			}
		})
	case editorDNSRule:
		c.dnsRuleEditorFields()
	case editorRuleSet:
		ui.Field("名称", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.name in a *ui.Signal and pass it
			input := ui.TextInput(stringSignal(&e.name)).Label("名称")
			if e.builtin {
				input.Disabled(true)
			}
		})
		ui.Field("来源 URL", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.url in a *ui.Signal and pass it
			input := ui.TextInput(stringSignal(&e.url)).Label("来源 URL")
			if e.builtin {
				input.Disabled(true)
			}
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(12), style.Align(style.End)).Children(func() {
			ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
				ui.Field("格式", func() {
					labels := []string{"二进制", "源码"}
					values := []string{string(control.RuleSetFormatBinary), string(control.RuleSetFormatSource)}
					current := string(e.format)
					if current == "source" {
						current = "源码"
					} else {
						current = "二进制"
					}
					selector := selectString(&current, current, labels, "格式", func(string) {
						e.format = optionValueByLabel(labels, values, current)
					})
					selector.Disabled(e.builtin)
				})
			})
			ui.Column().Style(style.Gap(7), style.Padding(0, 0, 3, 0)).Children(func() {
				// TODO(mygo 1.0): .TextColor(c.colors().TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("启用规则集").Style(style.FontSize(10.5), style.TextColor(c.colors().TextMuted))
				// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep e.enabled in a *ui.Signal and pass it
				// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
				ui.Switch(boolSignal(&e.enabled), "启用规则集").Disabled(e.builtin && !e.optional)
			})
		})
	}
}

func (c *Controller) dnsRuleEditorFields() {
	e := &c.editor
	p := c.colors()
	ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("规则名称", func() {
				// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.name in a *ui.Signal and pass it
				ui.TextInput(stringSignal(&e.name)).AutoFocus().Label("规则名称")
			})
		})
		ui.Column().Style(style.Width(180)).Children(func() {
			ui.Field("动作", func() {
				labels := []string{"解析到槽位", "拒绝解析", "返回指定响应"}
				values := []string{string(control.DNSRuleActionRoute), string(control.DNSRuleActionReject), string(control.DNSRuleActionPredefined)}
				current := dnsRuleActionLabel(e.dnsRule.Action)
				selectString(&current, current, labels, "动作", func(string) {
					e.dnsRule.Action = control.DNSRuleAction(optionValueByLabel(labels, values, current))
				})
			})
		})
	})
	ui.Row().Style(style.Width(style.Fill), style.Gap(12), style.Align(style.End)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("目标槽位", func() {
				labels := []string{"国内 DNS", "国外 DNS", "默认 DNS"}
				values := []string{string(control.DNSRouteTargetDomestic), string(control.DNSRouteTargetForeign), string(control.DNSRouteTargetDefault)}
				current := dnsSlotLabel(string(e.dnsRule.Target))
				selector := selectString(&current, current, labels, "目标槽位", func(string) {
					e.dnsRule.Target = control.DNSRouteTarget(optionValueByLabel(labels, values, current))
				})
				selector.Disabled(e.dnsRule.Action != control.DNSRuleActionRoute)
			})
		})
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("响应码", func() {
				values := []string{"NOERROR", "NXDOMAIN", "REFUSED", "SERVFAIL", "FORMERR", "NOTIMP"}
				current := e.dnsRule.RCode
				if current == "" {
					current = "NOERROR"
				}
				selector := selectString(&current, current, values, "响应码", func(string) {
					e.dnsRule.RCode = current
				})
				selector.Disabled(e.dnsRule.Action != control.DNSRuleActionPredefined)
			})
		})
		ui.Column().Style(style.Gap(7), style.Padding(0, 0, 3, 0)).Children(func() {
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("停用规则").Style(style.FontSize(10.5), style.TextColor(p.TextMuted))
			// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep e.dnsRule.Disabled in a *ui.Signal and pass it
			// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
			ui.Switch(boolSignal(&e.dnsRule.Disabled), "停用规则")
		})
	})
	// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text("至少填写一项匹配条件；规则集必须已安装，保存时会自动启用。").
		Style(style.FontSize(10.5), style.TextColor(p.TextFaint), style.Padding(0, 0, 4, 0))
	ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("域名（每行一个）", func() {
				// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.matchDomains in a *ui.Signal and pass it
				ui.TextArea(stringSignal(&e.matchDomains)).Style(style.Height(80), style.Font("monospace")).Label("域名")
			})
		})
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("域名后缀（每行一个）", func() {
				// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.matchSuffixes in a *ui.Signal and pass it
				ui.TextArea(stringSignal(&e.matchSuffixes)).Style(style.Height(80), style.Font("monospace")).Label("域名后缀")
			})
		})
	})
	ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("域名关键字（每行一个）", func() {
				// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.matchKeywords in a *ui.Signal and pass it
				ui.TextArea(stringSignal(&e.matchKeywords)).Style(style.Height(72), style.Font("monospace")).Label("域名关键字")
			})
		})
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("规则集（每行一个）", func() {
				// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.matchRuleSets in a *ui.Signal and pass it
				ui.TextArea(stringSignal(&e.matchRuleSets)).Style(style.Height(72), style.Font("monospace")).Label("规则集")
			})
		})
	})
	ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("查询类型（逗号分隔）", func() {
				// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.matchQueryTypes in a *ui.Signal and pass it
				ui.TextInput(stringSignal(&e.matchQueryTypes)).Placeholder("A, AAAA").Label("查询类型")
			})
		})
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("来源 IP CIDR（每行一个）", func() {
				// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.matchSourceCIDRs in a *ui.Signal and pass it
				ui.TextArea(stringSignal(&e.matchSourceCIDRs)).Style(style.Height(64), style.Font("monospace")).Label("来源 IP CIDR")
			})
		})
	})
	ui.Field("入口 ID（逗号分隔）", func() {
		// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.matchInboundIDs in a *ui.Signal and pass it
		ui.TextInput(stringSignal(&e.matchInboundIDs)).Placeholder("mixed, tun").Label("入口 ID")
	})
	inboundIDs := make([]string, 0, len(c.snapshot.Inbounds))
	for _, inbound := range c.snapshot.Inbounds {
		inboundIDs = append(inboundIDs, inbound.ID)
	}
	// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text("可用入口："+valueOrDash(strings.Join(inboundIDs, ", "))).Style(style.FontSize(10), style.TextColor(p.TextFaint))
}

func (c *Controller) routeLayerEditorFields() {
	e := &c.editor
	p := c.colors()
	ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("策略名称", func() {
				// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.name in a *ui.Signal and pass it
				ui.TextInput(stringSignal(&e.name)).Label("策略名称").Disabled(true)
			})
		})
		ui.Column().Style(style.Width(150)).Children(func() {
			ui.Field("动作", func() {
				labels := []string{"指定出口", "直连", "拒绝"}
				values := []string{string(control.RouteActionEgress), string(control.RouteActionDirect), string(control.RouteActionReject)}
				current := routeActionLabel(e.action)
				selectString(&current, current, labels, "动作", func(string) {
					e.action = optionValueByLabel(labels, values, current)
					switch control.RouteAction(e.action) {
					case control.RouteActionDirect:
						e.egressKind, e.egressID = string(control.EgressKindDirect), ""
					case control.RouteActionReject:
						e.egressKind, e.egressID = string(control.EgressKindReject), ""
					default:
						e.egressKind, e.egressID = "", ""
					}
				})
			})
		})
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("目标出口", func() {
				options := append([]string{"跟随默认出口"}, egressOptions(c.snapshot)...)
				current := "跟随默认出口"
				if e.egressKind != "" {
					current = egressOptionLabel(control.EgressRef{Kind: control.EgressKind(e.egressKind), ID: e.egressID}, c.snapshot)
				}
				selector := selectString(&current, current, options, "目标出口", func(string) {
					if current == "跟随默认出口" {
						e.egressKind, e.egressID = "", ""
					} else {
						ref := egressRefFromLabel(current, c.snapshot)
						e.egressKind, e.egressID = string(ref.Kind), ref.ID
					}
				})
				selector.Disabled(e.action != string(control.RouteActionEgress))
			})
		})
	})
	ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("域名（每行一个）", func() {
				// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.matchDomains in a *ui.Signal and pass it
				ui.TextArea(stringSignal(&e.matchDomains)).Style(style.Height(64), style.Font("monospace")).Label("域名")
			})
		})
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("域名后缀（每行一个）", func() {
				// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.matchSuffixes in a *ui.Signal and pass it
				ui.TextArea(stringSignal(&e.matchSuffixes)).Style(style.Height(64), style.Font("monospace")).Label("域名后缀")
			})
		})
	})
	ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("域名关键字（每行一个）", func() {
				// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.matchKeywords in a *ui.Signal and pass it
				ui.TextArea(stringSignal(&e.matchKeywords)).Style(style.Height(64), style.Font("monospace")).Label("域名关键字")
			})
		})
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("规则集（每行一个）", func() {
				// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.matchRuleSets in a *ui.Signal and pass it
				ui.TextArea(stringSignal(&e.matchRuleSets)).Style(style.Height(64), style.Font("monospace")).Label("规则集")
			})
		})
	})
	ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("IP CIDR（每行一个）", func() {
				// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.matchIPCIDRs in a *ui.Signal and pass it
				ui.TextArea(stringSignal(&e.matchIPCIDRs)).Style(style.Height(56), style.Font("monospace")).Label("IP CIDR")
			})
		})
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("来源 IP CIDR（每行一个）", func() {
				// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.matchSourceCIDRs in a *ui.Signal and pass it
				ui.TextArea(stringSignal(&e.matchSourceCIDRs)).Style(style.Height(56), style.Font("monospace")).Label("来源 IP CIDR")
			})
		})
	})
	ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("进程名（每行一个）", func() {
				// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.matchProcessNames in a *ui.Signal and pass it
				ui.TextArea(stringSignal(&e.matchProcessNames)).Style(style.Height(56), style.Font("monospace")).Label("进程名")
			})
		})
		ui.Column().Style(style.Grow(1), style.Basis(0)).Children(func() {
			ui.Field("进程路径（每行一个）", func() {
				// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep e.matchProcessPaths in a *ui.Signal and pass it
				ui.TextArea(stringSignal(&e.matchProcessPaths)).Style(style.Height(56), style.Font("monospace")).Label("进程路径")
			})
		})
	})
	ui.Row().Style(style.Width(style.Fill), style.Gap(16), style.Align(style.End)).Children(func() {
		ui.Column().Style(style.Width(160)).Children(func() {
			ui.Field("网络（tcp,udp）", func() {
				// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.matchNetworks in a *ui.Signal and pass it
				ui.TextInput(stringSignal(&e.matchNetworks)).Label("网络")
			})
		})
		ui.Column().Style(style.Width(160)).Children(func() {
			ui.Field("端口（逗号分隔）", func() {
				// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep e.matchPorts in a *ui.Signal and pass it
				ui.TextInput(stringSignal(&e.matchPorts)).Label("端口")
			})
		})
		ui.Column().Style(style.Gap(7), style.Padding(0, 0, 3, 0)).Children(func() {
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("私网来源").Style(style.FontSize(10.5), style.TextColor(p.TextMuted))
			// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep e.matchSourcePrivateIP in a *ui.Signal and pass it
			// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
			ui.Switch(boolSignal(&e.matchSourcePrivateIP), "私网来源")
		})
		ui.Column().Style(style.Gap(7), style.Padding(0, 0, 3, 0)).Children(func() {
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("私网目标").Style(style.FontSize(10.5), style.TextColor(p.TextMuted))
			// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep e.matchPrivateIP in a *ui.Signal and pass it
			// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
			ui.Switch(boolSignal(&e.matchPrivateIP), "私网目标")
		})
	})
	// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text("留空的字段表示不限制；规则集会按需自动安装并启用。").Style(style.FontSize(10), style.TextColor(p.TextMuted))
}
func protocolSelector(value *string) {
	labels := []string{"Shadowsocks", "VMess", "VLESS", "Trojan", "Hysteria", "Hysteria2", "TUIC", "AnyTLS", "WireGuard"}
	values := []string{"shadowsocks", "vmess", "vless", "trojan", "hysteria", "hysteria2", "tuic", "anytls", "wireguard"}
	current := protocolLabel(*value)
	selectString(&current, current, labels, "协议", func(string) {
		*value = optionValueByLabel(labels, values, current)
	})
}

func importGroupOptions(s snapshot, selected string) ([]string, []string) {
	options := []string{"不加入策略组"}
	values := []string{""}
	for _, group := range s.Catalog.Groups {
		options = append(options, group.Name)
		values = append(values, group.ID)
	}
	return options, values
}

func optionLabel(labels, values []string, current string) string {
	for i, value := range values {
		if value == current {
			return labels[i]
		}
	}
	if len(labels) > 0 {
		return labels[0]
	}
	return ""
}

func optionValueByLabel(labels, values []string, label string) string {
	for i, candidate := range labels {
		if candidate == label && i < len(values) {
			return values[i]
		}
	}
	if len(values) > 0 {
		return values[0]
	}
	return ""
}

func optionIndexByLabel(labels []string, label string) int {
	for i, candidate := range labels {
		if candidate == label {
			return i
		}
	}
	return 0
}

var _ = fmt.Sprintf
