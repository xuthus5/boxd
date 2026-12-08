package mygo

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/xuthus5/boxd/control"
)

type egressPick struct {
	Kind   control.EgressKind
	ID     string
	Name   string
	Detail string
	Search string
}

func (c *Controller) groupEditorFields(e *editorState) {
	d := &e.group
	if d.Kind == "" {
		d.Kind = control.GroupKindSelector
	}
	d.ensureSelection()
	p := c.colors()

	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.End)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0)).Children(func() {
			ui.Field("名称", func() {
				// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep d.Name in a *ui.Signal and pass it
				ui.TextInput(stringSignal(&d.Name)).AutoFocus().Label("策略组名称")
			})
		})
		ui.Column().Style(s.Width(156)).Children(func() {
			ui.Field("类型", func() {
				labels := []string{"手动选择", "自动测速"}
				values := []string{string(control.GroupKindSelector), string(control.GroupKindURLTest)}
				current := groupKindLabel(string(d.Kind))
				selectString(&current, current, labels, "策略组类型", func(string) {
					d.Kind = control.GroupKind(optionValueByLabel(labels, values, current))
					d.ensureSelection()
				})
			})
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if d.Kind == control.GroupKindURLTest {
			ui.Column().Style(s.Width(126)).Children(func() {
				ui.Field("测速间隔（秒）", func() {
					// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep d.Interval in a *ui.Signal and pass it
					ui.TextInput(stringSignal(&d.Interval)).Label("测速间隔（秒）")
				})
			})
		}
	})

	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		c.smallPill(fmt.Sprintf("%d 个节点", len(d.Members)), p.Accent, p.AccentSoft)
		summary := groupDraftSummary(*d, c.snapshot)
		// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(summary).Style(s.FontSize(11.5), s.TextColor(p.TextMuted), s.SingleLine(true)).Tooltip(summary)
		ui.Box().Style(s.Grow(1))
		// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("拖动成员可调整顺序").Style(s.FontSize(10.5), s.TextColor(p.TextFaint), s.SingleLine(true))
	})

	ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Start)).Children(func() {
		c.groupAvailableNodes(d)
		c.groupSelectedMembers(d)
	})

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if d.Kind == control.GroupKindSelector {
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("当前出口").Style(s.FontSize(11), s.FontWeight(600), s.TextColor(p.TextMuted))
			if len(d.Members) == 0 {
				// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("添加成员后可选择当前出口").Style(s.FontSize(11), s.TextColor(p.TextFaint), s.SingleLine(true))
			} else {
				names, values := groupMemberChoices(c.snapshot, d.Members)
				selected := optionLabel(names, values, d.Selected)
				selectString(&selected, selected, names, "当前出口", func(string) {
					d.Selected = optionValueByLabel(names, values, selected)
				})
			}
		})
	} else {
		ui.Field("测速 URL", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep d.URL in a *ui.Signal and pass it
			ui.TextInput(stringSignal(&d.URL)).Placeholder("https://www.gstatic.com/generate_204").Label("测速 URL")
		})
	}

	c.egressIssues(d.issues(c.snapshot), nil)
}

func (c *Controller) groupAvailableNodes(d *groupDraft) {
	p := c.colors()
	nodes := c.filteredGroupNodes(d)
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(330), s.Gap(7)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("可用节点").Style(s.FontSize(11), s.FontWeight(650), s.TextColor(p.TextMuted))
			ui.Box().Style(s.Grow(1))
			// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("%d 个可添加", len(nodes)).Style(s.FontSize(10.5), s.TextColor(p.TextFaint), s.SingleLine(true))
		})
		searchFieldApply(d.Query, func(v string) {
			d.Query = v
			c.invalidate()
		}).Placeholder("搜索名称、协议、服务器或订阅").Label("搜索可用节点")
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(nodes) == 0 {
			title, hint := "没有可添加的节点", "调整搜索条件，或先到节点页面添加节点。"
			if strings.TrimSpace(d.Query) == "" && len(c.snapshot.Catalog.Nodes) > 0 {
				title, hint = "所有节点都已加入成员", "如需调整，请先从右侧移除节点。"
			}
			// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(p.BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Height(196), s.Background(p.SurfaceAlt), s.BorderWidth(1), s.BorderColor(p.BorderSoft), s.Radius(10), s.Padding(16), s.Gap(5), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(title).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(p.TextMuted))
				// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(hint).Style(s.FontSize(10.5), s.TextColor(p.TextFaint), s.TextAlign(s.Center))
			})
		} else {
			// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(p.BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			rowList(rowsOf(nodes).RowHeight(46).Label(func(row int) string { return nodes[row].Name }), func(row int) {
				pick := nodes[row]
				ui.Row().Style(s.Width(s.Fill), s.Height(44), s.Padding(6, 8), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(2)).Children(func() {
						ui.Text(pick.Name).Style(s.FontSize(12), s.FontWeight(600), s.SingleLine(true)).Tooltip(pick.Name)
						// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(pick.Detail).Style(s.FontSize(10.5), s.TextColor(p.TextFaint), s.SingleLine(true)).Tooltip(pick.Detail)
					})
					c.iconAction(iconPlus, "添加节点 "+pick.Name, false).OnClick(func() {
						d.addMember(pick.ID)
						c.invalidate()
					})
				})
			}).Style(s.Width(s.Fill), s.Height(196), s.Padding(3), s.Background(p.SurfaceAlt), s.BorderWidth(1), s.BorderColor(p.BorderSoft), s.Radius(10))
		}
		button := c.labeledAction(iconPlus, "添加全部筛选节点", false)
		if len(nodes) == 0 {
			button.Disabled(true)
		} else {
			button.OnClick(func() {
				ids := make([]string, 0, len(nodes))
				for _, node := range nodes {
					ids = append(ids, node.ID)
				}
				d.addMembers(ids)
				c.invalidate()
			})
		}
	})
}

func (c *Controller) groupSelectedMembers(d *groupDraft) {
	p := c.colors()
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(330), s.Gap(7)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("已选成员").Style(s.FontSize(11), s.FontWeight(650), s.TextColor(p.TextMuted))
			ui.Box().Style(s.Grow(1))
			// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("%d / %d", len(d.Members), len(c.snapshot.Catalog.Nodes)).Style(s.FontSize(10.5), s.TextColor(p.TextFaint), s.SingleLine(true))
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(d.Members) == 0 {
			// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(p.BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Height(225), s.Background(p.SurfaceAlt), s.BorderWidth(1), s.BorderColor(p.BorderSoft), s.Radius(10), s.Padding(16), s.Gap(5), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("还没有成员").Style(s.FontSize(12), s.FontWeight(600), s.TextColor(p.TextMuted))
				// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("从左侧搜索并添加节点。成员顺序会原样写入内核。").Style(s.FontSize(10.5), s.TextColor(p.TextFaint), s.TextAlign(s.Center))
			})
		} else {
			// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(p.BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			rowList(rowsOf(d.Members).
				RowHeight(54).
				Label(func(row int) string { return nodeName(c.snapshot, d.Members[row]) }).
				Reorder(func(rows []int, to int) {
					d.reorderMembers(rows, to)
					d.ensureSelection()
					c.invalidate()
				}), func(row int) {
				nodeID := d.Members[row]
				node, exists := c.snapshot.NodesByID[nodeID]
				name := nodeName(c.snapshot, nodeID)
				detail := nodePickDetail(c.snapshot, node)
				if !exists {
					detail = "节点已不存在"
				}
				ui.Row().Style(s.Width(s.Fill), s.Height(52), s.Padding(5, 8), s.Gap(7), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(strconv.Itoa(row+1)).Style(s.Width(18), s.FontSize(10.5), s.FontWeight(650), s.TextColor(p.TextFaint), s.TextAlign(s.End))
					// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Icon(iconGrip).Style(s.FontSize(14), s.TextColor(p.TextFaint))
					ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(2)).Children(func() {
						ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
							ui.Text(name).Style(s.FontSize(12), s.FontWeight(600), s.SingleLine(true)).Tooltip(name)
							if d.Kind == control.GroupKindSelector && nodeID == d.Selected {
								c.smallPill("当前", p.Accent, p.AccentSoft)
							}
						})
						// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(detail).Style(s.FontSize(10.5), s.TextColor(p.TextFaint), s.SingleLine(true)).Tooltip(detail)
					})
					c.iconAction(iconChevronUp, "上移节点 "+name, false).Disabled(row == 0).OnClick(func() {
						d.moveMember(row, -1)
						c.invalidate()
					})
					c.iconAction(iconChevronDown, "下移节点 "+name, false).Disabled(row == len(d.Members)-1).OnClick(func() {
						d.moveMember(row, 1)
						c.invalidate()
					})
					c.iconAction(iconTrash, "移除节点 "+name, true).OnClick(func() {
						d.removeMember(nodeID)
						c.invalidate()
					})
				})
			}).Style(s.Width(s.Fill), s.Height(196), s.Padding(3), s.Background(p.SurfaceAlt), s.BorderWidth(1), s.BorderColor(p.BorderSoft), s.Radius(10))
		}
		clear := c.labeledAction(iconTrash, "清空成员", false)
		if len(d.Members) == 0 {
			clear.Disabled(true)
		} else {
			clear.OnClick(func() {
				d.Members = nil
				d.Selected = ""
			})
		}
	})
}

func (c *Controller) chainEditorFields(e *editorState) {
	d := &e.chain
	p := c.colors()

	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.End)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0)).Children(func() {
			ui.Field("名称", func() {
				// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep d.Name in a *ui.Signal and pass it
				ui.TextInput(stringSignal(&d.Name)).AutoFocus().Label("链路名称")
			})
		})
		c.smallPill(fmt.Sprintf("%d / %d 跳点", len(d.Hops), maxChainHops), p.Accent, p.AccentSoft)
	})
	summary := chainPathSummary(*d, c.snapshot)
	// TODO(mygo 1.0): .TextColor(p.Text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(summary).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(p.Text), s.SingleLine(true)).Tooltip(summary)

	ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Start)).Children(func() {
		c.chainResourcePicker(d)
		c.chainPathEditor(d)
	})
	c.egressIssues(d.issues(c.snapshot), c.chainUDPWarnings(*d))
}

func (c *Controller) chainResourcePicker(d *chainDraft) {
	p := c.colors()
	nodes := c.filteredChainNodes(d)
	groups := c.filteredChainGroups(d)
	full := len(d.Hops) >= maxChainHops
	ui.Column().Style(s.Width(330), s.Gap(7)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("添加跳点").Style(s.FontSize(11), s.FontWeight(650), s.TextColor(p.TextMuted))
			ui.Box().Style(s.Grow(1))
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if full {
				// TODO(mygo 1.0): .TextColor(p.Warning) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("已达上限").Style(s.FontSize(10.5), s.FontWeight(600), s.TextColor(p.Warning))
			}
		})
		searchFieldApply(d.Query, func(v string) {
			d.Query = v
			c.invalidate()
		}).Placeholder("搜索节点或策略组").Label("搜索跳点资源")
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if !full && len(nodes) > 0 {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("节点").Style(s.FontSize(10.5), s.FontWeight(650), s.TextColor(p.TextFaint))
				ui.Box().Style(s.Grow(1))
			})
			// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(p.BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			rowList(rowsOf(nodes).RowHeight(44).Label(func(row int) string { return nodes[row].Name }), func(row int) {
				c.chainPickRow(nodes[row], d)
			}).Style(s.Width(s.Fill), s.Height(112), s.Padding(3), s.Background(p.SurfaceAlt), s.BorderWidth(1), s.BorderColor(p.BorderSoft), s.Radius(10))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if !full && len(groups) > 0 {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("策略组").Style(s.FontSize(10.5), s.FontWeight(650), s.TextColor(p.TextFaint))
				ui.Box().Style(s.Grow(1))
			})
			// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(p.BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			rowList(rowsOf(groups).RowHeight(44).Label(func(row int) string { return groups[row].Name }), func(row int) {
				c.chainPickRow(groups[row], d)
			}).Style(s.Width(s.Fill), s.Height(100), s.Padding(3), s.Background(p.SurfaceAlt), s.BorderWidth(1), s.BorderColor(p.BorderSoft), s.Radius(10))
		}
		if full {
			c.emptyHint("链路最多 4 个跳点", "移除已有跳点后才能继续添加。", 210)
		} else if len(nodes) == 0 && len(groups) == 0 {
			title, hint := "没有匹配的资源", "调整搜索条件，或先创建节点和策略组。"
			if strings.TrimSpace(d.Query) == "" && len(c.snapshot.Catalog.Nodes)+len(c.snapshot.Catalog.Groups) > 0 {
				title, hint = "所有资源都已加入链路", "移除已有跳点后可重新添加。"
			}
			c.emptyHint(title, hint, 210)
		}
	})
}

func (c *Controller) chainPickRow(pick egressPick, d *chainDraft) {
	p := c.colors()
	ui.Row().Style(s.Width(s.Fill), s.Height(42), s.Padding(5, 8), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(1)).Children(func() {
			ui.Text(pick.Name).Style(s.FontSize(12), s.FontWeight(600), s.SingleLine(true)).Tooltip(pick.Name)
			// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(pick.Detail).Style(s.FontSize(10), s.TextColor(p.TextFaint), s.SingleLine(true)).Tooltip(pick.Detail)
		})
		c.iconAction(iconPlus, "添加跳点 "+pick.Name, false).OnClick(func() {
			d.addHop(pick.Kind, pick.ID)
			c.invalidate()
		})
	})
}

func (c *Controller) chainPathEditor(d *chainDraft) {
	p := c.colors()
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(350), s.Gap(7)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("链路路径").Style(s.FontSize(11), s.FontWeight(650), s.TextColor(p.TextMuted))
			ui.Box().Style(s.Grow(1))
			// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("本地 → 目标网络").Style(s.FontSize(10.5), s.TextColor(p.TextFaint), s.SingleLine(true))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(7), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Background(p.Sky) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(7), s.Height(7), s.Radius(7), s.Background(p.Sky))
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("本地").Style(s.FontSize(11), s.FontWeight(600), s.TextColor(p.TextMuted))
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(d.Hops) == 0 {
			c.emptyHint("链路还没有跳点", "从左侧添加节点或策略组，顺序即数据流经过的顺序。", 220)
		} else {
			// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(p.BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			rowList(rowsOf(d.Hops).
				RowHeight(57).
				Label(func(row int) string {
					return labelForEgress(control.EgressRef{Kind: d.Hops[row].Kind, ID: d.Hops[row].ID}, c.snapshot)
				}).
				Reorder(func(rows []int, to int) {
					d.reorderHops(rows, to)
					c.invalidate()
				}), func(row int) {
				hop := d.Hops[row]
				name := labelForEgress(control.EgressRef{Kind: hop.Kind, ID: hop.ID}, c.snapshot)
				detail := c.hopDetail(hop)
				ui.Row().Style(s.Width(s.Fill), s.Height(55), s.Padding(6, 8), s.Gap(8), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Icon(iconGrip).Style(s.FontSize(14), s.TextColor(p.TextFaint))
					ui.Column().Style(s.Width(22), s.Gap(1), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .TextColor(p.Accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(strconv.Itoa(row+1)).Style(s.FontSize(11), s.FontWeight(700), s.TextColor(p.Accent))
						// TODO(mygo 1.0): .Background(p.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(s.Width(1), s.Height(12), s.Background(p.Border))
					})
					ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(2)).Children(func() {
						ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
							ui.Text(name).Style(s.FontSize(12), s.FontWeight(600), s.SingleLine(true)).Tooltip(name)
							c.smallPill(hopKindLabel(hop.Kind), p.Sky, p.SurfaceAlt)
						})
						// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(detail).Style(s.FontSize(10.5), s.TextColor(p.TextFaint), s.SingleLine(true)).Tooltip(detail)
					})
					c.iconAction(iconChevronUp, "上移跳点 "+name, false).Disabled(row == 0).OnClick(func() {
						d.moveHop(row, -1)
						c.invalidate()
					})
					c.iconAction(iconChevronDown, "下移跳点 "+name, false).Disabled(row == len(d.Hops)-1).OnClick(func() {
						d.moveHop(row, 1)
						c.invalidate()
					})
					c.iconAction(iconTrash, "移除跳点 "+name, true).OnClick(func() {
						d.removeHop(row)
						c.invalidate()
					})
				})
			}).Style(s.Width(s.Fill), s.Height(220), s.Padding(3), s.Background(p.SurfaceAlt), s.BorderWidth(1), s.BorderColor(p.BorderSoft), s.Radius(10))
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(7), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Background(p.Success) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(7), s.Height(7), s.Radius(7), s.Background(p.Success))
			// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("目标网络").Style(s.FontSize(11), s.FontWeight(600), s.TextColor(p.TextMuted))
		})
	})
}

func (c *Controller) emptyHint(title, hint string, height float32) {
	p := c.colors()
	// TODO(mygo 1.0): .Background(p.SurfaceAlt) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(p.BorderSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Height(height), s.Background(p.SurfaceAlt), s.BorderWidth(1), s.BorderColor(p.BorderSoft), s.Radius(10), s.Padding(16), s.Gap(5), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		// TODO(mygo 1.0): .TextColor(p.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(p.TextMuted))
		// TODO(mygo 1.0): .TextColor(p.TextFaint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(hint).Style(s.FontSize(10.5), s.TextColor(p.TextFaint), s.TextAlign(s.Center))
	})
}

func (c *Controller) egressIssues(issues, warnings []string) {
	if len(issues) == 0 && len(warnings) == 0 {
		return
	}
	p := c.colors()
	// TODO(mygo 1.0): .Background(p.WarningSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(p.Warning.Alpha(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.Padding(9, 11), s.Radius(10), s.Background(p.WarningSoft), s.BorderWidth(1), s.BorderColor(p.Warning.Alpha(0.25))).Children(func() {
		for _, issue := range issues {
			// TODO(mygo 1.0): .TextColor(p.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("• "+issue).Style(s.FontSize(11), s.TextColor(p.Danger), s.LineHeight(1.45))
		}
		for _, warning := range warnings {
			// TODO(mygo 1.0): .TextColor(p.Warning) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("• "+warning).Style(s.FontSize(11), s.TextColor(p.Warning), s.LineHeight(1.45))
		}
	})
}

func (c *Controller) editorErrorBanner(message string) {
	p := c.colors()
	// TODO(mygo 1.0): .Background(p.DangerSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(p.Danger.Alpha(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Padding(10, 12), s.Radius(10), s.Background(p.DangerSoft), s.BorderWidth(1), s.BorderColor(p.Danger.Alpha(0.25)), s.Align(s.Start), s.Gap(8)).Children(func() {
		// TODO(mygo 1.0): .TextColor(p.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Icon(iconClose).Style(s.FontSize(13), s.TextColor(p.Danger))
		// TODO(mygo 1.0): .TextColor(p.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(message).Style(s.FontSize(11), s.TextColor(p.Danger), s.Grow(1), s.LineHeight(1.45))
	})
}

func (c *Controller) filteredGroupNodes(d *groupDraft) []egressPick {
	picks := make([]egressPick, 0, len(c.snapshot.Catalog.Nodes))
	for _, node := range c.snapshot.Catalog.Nodes {
		if containsString(d.Members, node.ID) {
			continue
		}
		pick := nodePick(c.snapshot, node)
		if matchesEgressSearch(d.Query, pick) {
			picks = append(picks, pick)
		}
	}
	sort.SliceStable(picks, func(i, j int) bool { return strings.ToLower(picks[i].Name) < strings.ToLower(picks[j].Name) })
	return picks
}

func (c *Controller) filteredChainNodes(d *chainDraft) []egressPick {
	picks := make([]egressPick, 0, len(c.snapshot.Catalog.Nodes))
	for _, node := range c.snapshot.Catalog.Nodes {
		if chainContainsHop(*d, control.EgressKindNode, node.ID) {
			continue
		}
		pick := nodePick(c.snapshot, node)
		if matchesEgressSearch(d.Query, pick) {
			picks = append(picks, pick)
		}
	}
	sort.SliceStable(picks, func(i, j int) bool { return strings.ToLower(picks[i].Name) < strings.ToLower(picks[j].Name) })
	return picks
}

func (c *Controller) filteredChainGroups(d *chainDraft) []egressPick {
	picks := make([]egressPick, 0, len(c.snapshot.Catalog.Groups))
	for _, group := range c.snapshot.Catalog.Groups {
		if chainContainsHop(*d, control.EgressKindGroup, group.ID) {
			continue
		}
		pick := egressPick{
			Kind: control.EgressKindGroup, ID: group.ID, Name: group.Name,
			Detail: fmt.Sprintf("策略组 · %s · %d 个成员", groupKindLabel(string(group.Kind)), len(group.Members)),
			Search: strings.ToLower(strings.Join([]string{group.Name, group.ID, groupKindLabel(string(group.Kind))}, " ")),
		}
		if matchesEgressSearch(d.Query, pick) {
			picks = append(picks, pick)
		}
	}
	sort.SliceStable(picks, func(i, j int) bool { return strings.ToLower(picks[i].Name) < strings.ToLower(picks[j].Name) })
	return picks
}

func nodePick(snapshot snapshot, node control.Node) egressPick {
	detail := nodePickDetail(snapshot, node)
	return egressPick{
		Kind: control.EgressKindNode, ID: node.ID, Name: node.Name, Detail: detail,
		Search: strings.ToLower(strings.Join([]string{node.Name, node.ID, node.Protocol, node.Server, detail}, " ")),
	}
}

func nodePickDetail(snapshot snapshot, node control.Node) string {
	if node.ID == "" {
		return "节点已不存在"
	}
	parts := []string{strings.ToUpper(node.Protocol), fmt.Sprintf("%s:%d", node.Server, node.Port)}
	if node.SubscriptionID != "" {
		parts = append(parts, subscriptionName(snapshot, node.SubscriptionID))
	}
	return strings.Join(parts, " · ")
}

func subscriptionName(snapshot snapshot, id string) string {
	if subscription, exists := snapshot.SubscriptionsByID[id]; exists && subscription.Name != "" {
		return subscription.Name
	}
	for _, subscription := range snapshot.Subscriptions {
		if subscription.ID == id && subscription.Name != "" {
			return subscription.Name
		}
	}
	return "订阅节点"
}

func matchesEgressSearch(query string, pick egressPick) bool {
	query = strings.ToLower(strings.TrimSpace(query))
	return query == "" || strings.Contains(pick.Search, query)
}

func chainContainsHop(d chainDraft, kind control.EgressKind, id string) bool {
	for _, hop := range d.Hops {
		if hop.Kind == kind && hop.ID == id {
			return true
		}
	}
	return false
}

func chainPathSummary(d chainDraft, snapshot snapshot) string {
	parts := []string{"本地"}
	for _, hop := range d.Hops {
		parts = append(parts, labelForEgress(control.EgressRef{Kind: hop.Kind, ID: hop.ID}, snapshot))
	}
	parts = append(parts, "目标网络")
	return strings.Join(parts, " → ")
}

func groupDraftSummary(d groupDraft, snapshot snapshot) string {
	mode := groupKindLabel(string(d.Kind))
	if d.Kind == control.GroupKindSelector {
		selected := "尚未选择"
		if d.Selected != "" {
			selected = labelForEgress(control.EgressRef{Kind: control.EgressKindNode, ID: d.Selected}, snapshot)
		}
		return fmt.Sprintf("%d 个节点 · %s · 当前出口 %s", len(d.Members), mode, selected)
	}
	interval, _ := strconv.Atoi(strings.TrimSpace(d.Interval))
	if interval <= 0 {
		interval = 300
	}
	return fmt.Sprintf("%d 个节点 · %s · 每 %s测速", len(d.Members), mode, humanInterval(interval))
}

func groupMemberChoices(snapshot snapshot, members []string) ([]string, []string) {
	names := make([]string, 0, len(members))
	values := make([]string, 0, len(members))
	for _, member := range members {
		names = append(names, labelForEgress(control.EgressRef{Kind: control.EgressKindNode, ID: member}, snapshot))
		values = append(values, member)
	}
	return names, values
}

func (c *Controller) hopDetail(hop control.ProxyHop) string {
	switch hop.Kind {
	case control.EgressKindNode:
		if node, exists := c.snapshot.NodesByID[hop.ID]; exists {
			return nodePickDetail(c.snapshot, node)
		}
	case control.EgressKindGroup:
		if group, exists := c.snapshot.GroupsByID[hop.ID]; exists {
			return fmt.Sprintf("策略组 · %s · %d 个成员", groupKindLabel(string(group.Kind)), len(group.Members))
		}
	}
	return "资源已不存在"
}

func hopKindLabel(kind control.EgressKind) string {
	switch kind {
	case control.EgressKindNode:
		return "节点"
	case control.EgressKindGroup:
		return "策略组"
	default:
		return string(kind)
	}
}

func (c *Controller) chainUDPWarnings(d chainDraft) []string {
	udpEnabled := false
	for _, inbound := range c.snapshot.Inbounds {
		if inbound.Enabled && inbound.Kind == control.InboundKindMixed && inbound.UDP {
			udpEnabled = true
			break
		}
	}
	if !udpEnabled {
		return nil
	}
	seen := make(map[string]struct{})
	warnings := make([]string, 0, 2)
	addNode := func(nodeID string) {
		if _, exists := seen[nodeID]; exists {
			return
		}
		node, exists := c.snapshot.NodesByID[nodeID]
		if !exists || node.NodeSupportsUDP() {
			return
		}
		seen[nodeID] = struct{}{}
		warnings = append(warnings, fmt.Sprintf("节点“%s”未启用 UDP，但 Mixed 入口已开启 UDP；UDP 流量将无法通过该跳点。", nodeName(c.snapshot, nodeID)))
	}
	for _, hop := range d.Hops {
		switch hop.Kind {
		case control.EgressKindNode:
			addNode(hop.ID)
		case control.EgressKindGroup:
			if group, exists := c.snapshot.GroupsByID[hop.ID]; exists {
				for _, member := range group.Members {
					addNode(member)
				}
			}
		}
	}
	return warnings
}
