package mygo

import (
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/xuthus5/boxd/control"
)

func (c *Controller) inboundsSettingsSection() {
	p := c.colors()
	c.sectionHeader("入口管理", "配置本地监听地址、代理端口与 TUN 接入方式", func() {
		c.labeledAction(iconTerminal, "在终端中使用", false).OnClick(func() {
			c.show(pageTerminal)
		})
	})
	enabled := 0
	mixed := control.InboundProfile{}
	tun := control.InboundProfile{}
	for _, inbound := range c.snapshot.Inbounds {
		if inbound.Enabled {
			enabled++
		}
		switch inbound.Kind {
		case control.InboundKindMixed:
			mixed = inbound
		case control.InboundKindTun:
			tun = inbound
		}
	}
	// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Padding(10, 12), s.Radius(10), s.Background(p.SurfaceAlt), s.Align(s.Center), s.Gap(9)).Children(func() {
		// TODO(mygo 1.0): .Background(func() s.Color { if enabled > 0 { return p.Success } return p.TextFaint }()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(6), s.Height(6), s.Radius(6), s.Background(func() s.Color {
			if enabled > 0 {
				return p.Success
			}
			return p.TextFaint
		}()))
		// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("%d / %d 个入口已启用 · Mixed %s · TUN %s",
			enabled, len(c.snapshot.Inbounds), listenAddressLabel(mixed.Listen), boolLabel(tun.Enabled, "已启用", "未启用")).
			Style(s.FontSize(11.5), s.TextColor(p.TextMuted), s.Grow(1), s.SingleLine(true)).Tooltip(inboundStateHint(mixed))
	})

	inbounds := append([]control.InboundProfile(nil), c.snapshot.Inbounds...)
	sort.SliceStable(inbounds, func(i, j int) bool {
		if inbounds[i].Kind == inbounds[j].Kind {
			return strings.ToLower(inbounds[i].Name) < strings.ToLower(inbounds[j].Name)
		}
		return inbounds[i].Kind == control.InboundKindMixed
	})
	nameWidth, listenWidth := float32(170), float32(250)
	if c.narrow {
		nameWidth, listenWidth = 140, 180
	}
	cols := []ui.TableColumn{
		{Title: "名称", MinWidth: nameWidth},
		{Title: "类型", Width: 90},
		{Title: "监听 / 接口", MinWidth: listenWidth},
		{Title: "UDP", Width: 70},
		{Title: "状态", Width: 82},
		{Title: "操作", Width: tableActionColumnWidth(1), Fixed: true},
	}
	stripedRowTable(tableOf(inbounds, cols), c.stripedRowBackground, func(row, col int) {
		inbound := inbounds[row]
		switch col {
		case 0:
			ui.Text(inbound.Name).Style(s.FontSize(12.5), s.FontWeight(600), s.SingleLine(true)).Tooltip(inbound.Name)
		case 1:
			c.smallPill(inboundKindLabel(inbound.Kind), p.SkyText, p.SkySoft)
		case 2:
			label := listenAddressLabel(inbound.Listen)
			if inbound.Kind == control.InboundKindTun {
				label = tunInterfaceSummary(inbound)
			}
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(11.5), s.Font("monospace"), s.TextColor(p.TextMuted), s.SingleLine(true)).Tooltip(label)
		case 3:
			label := "—"
			if inbound.Kind == control.InboundKindMixed {
				label = boolLabel(inbound.UDP, "开启", "关闭")
			}
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(11.5), s.TextColor(p.TextMuted), s.TextAlign(s.End))
		case 4:
			tone, fill := p.TextMuted, p.SurfaceHover
			if inbound.Enabled {
				tone, fill = p.Success, p.SuccessSoft
			}
			c.smallPill(boolLabel(inbound.Enabled, "已启用", "已停用"), tone, fill)
		case 5:
			c.iconAction(iconEdit, "编辑入口 "+inbound.Name, false).OnClick(func() {
				c.openEditor(editorInbound, inbound.ID)
			})
		}
	}).Style(s.Grow(1), s.Height(c.tableHeightForRows(len(inbounds))))

	ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(8)).Children(func() {
		// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Icon(iconAlert).Style(s.FontSize(13), s.TextColor(p.TextFaint))
		// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("修改端口后，运行中的内核会重新应用配置。Windows 上启用 TUN 需要管理员权限。").
			Style(s.FontSize(10.5), s.TextColor(p.TextFaint), s.Grow(1), s.LineHeight(1.5))
	})
}

func inboundKindLabel(kind control.InboundKind) string {
	switch kind {
	case control.InboundKindMixed:
		return "Mixed"
	case control.InboundKindTun:
		return "TUN"
	default:
		return string(kind)
	}
}

func inboundKindHint(kind control.InboundKind) string {
	switch kind {
	case control.InboundKindMixed:
		return "HTTP / SOCKS 混合代理入口"
	case control.InboundKindTun:
		return "系统级透明网络入口"
	default:
		return "本地网络入口"
	}
}

func listenAddressLabel(address control.ListenAddress) string {
	if address.Host == "" && address.Port == 0 {
		return "—"
	}
	return net.JoinHostPort(address.Host, strconv.Itoa(int(address.Port)))
}

func inboundStateHint(inbound control.InboundProfile) string {
	if inbound.ID == "" {
		return "未配置"
	}
	if !inbound.Enabled {
		return "入口已停用"
	}
	if inbound.Kind == control.InboundKindTun {
		return "TUN 已启用"
	}
	return "监听 TCP / UDP"
}

func tunInterfaceSummary(inbound control.InboundProfile) string {
	if inbound.ID == "" {
		return "未配置"
	}
	name := strings.TrimSpace(inbound.Tun.InterfaceName)
	if name == "" {
		name = "系统默认接口"
	}
	if len(inbound.Tun.Addresses) == 0 {
		return name
	}
	return fmt.Sprintf("%s · %s", name, strings.Join(inbound.Tun.Addresses, ", "))
}
