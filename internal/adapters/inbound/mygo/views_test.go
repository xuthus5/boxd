package mygo

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/kernel"
)

func TestNativePagesRenderFromControlPlaneSnapshot(t *testing.T) {
	for _, item := range navigation {
		t.Run(item.ID, func(t *testing.T) {
			controller := newViewTestController(ControllerOptions{})
			controller.page = item.ID
			tester := ui.NewTester(controller.View, 1320, 860)
			if !tester.HasText(item.Label) {
				t.Fatalf("page %s did not render its title; texts=%q", item.ID, tester.Texts())
			}
		})
	}
}

func TestOverviewUsesUnavailablePlaceholders(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	tester := ui.NewTester(controller.View, 1320, 860)
	if !tester.HasText("内核未启动，未采集数据") {
		t.Fatalf("overview placeholder missing; texts=%q", tester.Texts())
	}
	if !tester.HasText("—") {
		t.Fatalf("overview dash placeholder missing; texts=%q", tester.Texts())
	}
}

func TestOverviewShowsKernelFailureCause(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.snapshot.Kernel.State = kernel.StateFailed
	controller.snapshot.Kernel.LastError = kernel.WrapError(
		kernel.ErrCodeInternal,
		"driver.singbox.start",
		"start sing-box instance",
		errors.New("bind: address already in use"),
	)
	tester := ui.NewTester(controller.View, 1320, 860)
	if !tester.HasText("bind: address already in use") {
		t.Fatalf("kernel failure cause is hidden; texts=%q", tester.Texts())
	}
}

func TestTerminalPageShowsDualStackEndpoints(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageTerminal
	tester := ui.NewTester(controller.View, 1320, 860)
	for _, text := range []string{"应用到终端", "IPv4", "IPv6", "http://192.0.2.10:1080"} {
		if !tester.HasText(text) {
			t.Fatalf("terminal page missing %q; texts=%q", text, tester.Texts())
		}
	}
}

func TestTerminalPageSwitchesAddressFamily(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageTerminal
	tester := ui.NewTester(controller.View, 1320, 860)
	if err := tester.Click("IPv6"); err != nil {
		t.Fatalf("click IPv6 endpoint: %v", err)
	}
	if controller.terminalFamily != control.TerminalFamilyIPv6 {
		t.Fatalf("terminal family = %q, want ipv6", controller.terminalFamily)
	}
	if !tester.HasText("IPv6 代理地址") || !tester.HasText("http://[2001:db8::10]:1080") {
		t.Fatalf("IPv6 endpoint not selected; texts=%q", tester.Texts())
	}
}

func TestTerminalPageFallsBackToAvailableFamily(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.snapshot.Terminal.Endpoints[0].Available = false
	controller.snapshot.Terminal.Endpoints[0].Reason = "没有 IPv4 出口"
	controller.page = pageTerminal
	tester := ui.NewTester(controller.View, 1320, 860)
	if controller.terminalFamily != control.TerminalFamilyIPv6 {
		t.Fatalf("terminal family = %q, want ipv6 fallback", controller.terminalFamily)
	}
	if !tester.HasText("IPv6 代理地址") || !tester.HasText("http://[2001:db8::10]:1080") {
		t.Fatalf("fallback endpoint not selected; texts=%q", tester.Texts())
	}
}

func TestTerminalPageRendersFourCommandTemplates(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageTerminal
	tester := ui.NewTester(controller.View, 1320, 1400)
	for _, label := range []string{"Bash / Zsh", "Fish", "PowerShell", "Command Prompt"} {
		if !tester.HasText(label) {
			t.Fatalf("terminal page missing %q command; texts=%q", label, tester.Texts())
		}
	}
}

func TestOverviewActivityShowsTenMostRecentLogs(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	base := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	controller.snapshot.Activity = make([]control.ActivityLogEntry, 15)
	for i := range controller.snapshot.Activity {
		controller.snapshot.Activity[i] = control.ActivityLogEntry{
			ID: uint64(i + 1), Time: base.Add(time.Duration(i) * time.Minute), Level: "info",
			Source: "desktop", Message: fmt.Sprintf("activity event %02d", i),
		}
	}
	tester := ui.NewTester(controller.View, 1320, 860)
	for i := 5; i < 15; i++ {
		if !tester.HasText(fmt.Sprintf("activity event %02d", i)) {
			t.Fatalf("recent activity omitted event %d; texts=%q", i, tester.Texts())
		}
	}
	for i := 0; i < 5; i++ {
		if tester.HasText(fmt.Sprintf("activity event %02d", i)) {
			t.Fatalf("recent activity kept old event %d; texts=%q", i, tester.Texts())
		}
	}
}

func TestOverviewPairsRelatedCardsByRow(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	tester := ui.NewTester(controller.View, 1320, 860)
	components, ok := tester.Find("订阅、策略与数据面状态")
	if !ok {
		t.Fatalf("overview components card missing; texts=%q", tester.Texts())
	}
	inventory, ok := tester.Find("当前控制面中已保存的对象")
	if !ok {
		t.Fatalf("inventory card missing; texts=%q", tester.Texts())
	}
	connections, ok := tester.Find("最近建立的真实连接")
	if !ok {
		t.Fatalf("connections card missing; texts=%q", tester.Texts())
	}
	activity, ok := tester.Find("来自控制面事件日志")
	if !ok {
		t.Fatalf("activity card missing; texts=%q", tester.Texts())
	}
	if components.Y != inventory.Y {
		t.Fatalf("components and inventory are not in the same row: %.1f vs %.1f", components.Y, inventory.Y)
	}
	if connections.Y != activity.Y {
		t.Fatalf("connections and activity are not in the same row: %.1f vs %.1f", connections.Y, activity.Y)
	}
	if connections.Y <= components.Y {
		t.Fatalf("connections/activity row did not move below components/inventory: %.1f <= %.1f", connections.Y, components.Y)
	}
}

func TestNavigationAndNarrowSidebar(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	tester := ui.NewTester(controller.View, 1000, 800)
	if !controller.narrow {
		t.Fatal("sidebar did not switch to its compact width")
	}
	if err := tester.Click("订阅"); err != nil {
		t.Fatalf("click subscriptions: %v", err)
	}
	if controller.page != pageSubscriptions || !tester.HasText("订阅管理") {
		t.Fatalf("page = %q, texts=%q", controller.page, tester.Texts())
	}
	tester.Resize(1320, 860)
	tester.Frame()
	if controller.narrow {
		t.Fatal("sidebar did not expand with the window")
	}
}

func TestSidebarTerminalStaysFixedAcrossPages(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	const width, height = 1320, 860
	tester := ui.NewTester(controller.View, float32(width), float32(height))
	tester.SetTitleBar(ui.TitleBar{Height: 38})
	tester.Frame()
	var fixed ui.Rect
	for _, item := range navigation {
		controller.page = item.ID
		tester.Frame()
		terminal, ok := tester.Find("终端")
		if !ok {
			t.Fatalf("terminal navigation is missing on %s; texts=%q", item.ID, tester.Texts())
		}
		if terminal.Y < 0 || terminal.Y+terminal.H > float32(height) {
			t.Fatalf("terminal navigation is outside the window on %s: y=%.1f h=%.1f window=%d", item.ID, terminal.Y, terminal.H, height)
		}
		if fixed == (ui.Rect{}) {
			fixed = terminal
		} else if terminal.Y != fixed.Y || terminal.H != fixed.H {
			t.Fatalf("terminal navigation moved on %s: got y=%.1f h=%.1f, want y=%.1f h=%.1f", item.ID, terminal.Y, terminal.H, fixed.Y, fixed.H)
		}
	}
	controller.page = pageOverview
	tester.Frame()
	if err := tester.Click("终端"); err != nil {
		t.Fatalf("click terminal navigation: %v", err)
	}
	if controller.page != pageTerminal {
		t.Fatalf("page = %q, want terminal", controller.page)
	}
}

func TestSettingsEmbedInboundsAndExposeListenPortEditor(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageSettings
	tester := ui.NewTester(controller.View, 1320, 1200)
	if !tester.HasText("入口管理") || !tester.HasText("[::]:1080") {
		t.Fatalf("settings page missing inbound section; texts=%q", tester.Texts())
	}
	if err := tester.Click("编辑入口 Mixed"); err != nil {
		t.Fatalf("open inbound editor: %v", err)
	}
	if !controller.editorOpen || controller.editor.kind != editorInbound || controller.editor.listenPort != "1080" {
		t.Fatalf("inbound editor = %+v, open=%v", controller.editor, controller.editorOpen)
	}
	tester.Frame()
	if !tester.HasText("监听端口") || !tester.HasText("监听地址") {
		t.Fatalf("inbound editor missing listen fields; texts=%q", tester.Texts())
	}
}

func TestNavigationOmitsStandaloneInboundsPage(t *testing.T) {
	for _, item := range navigation {
		if item.ID == "inbounds" {
			t.Fatalf("navigation still contains the standalone inbounds page: %+v", item)
		}
	}
}

func TestLongTableValueKeepsSingleLineHeight(t *testing.T) {
	longName := "Very long node name " + strings.Repeat("that must not expand the table row ", 4)
	controller := newViewTestController(ControllerOptions{})
	controller.snapshot.Catalog.Nodes[0].Name = longName
	controller.page = pageNodes
	tester := ui.NewTester(controller.View, 1320, 860)
	bounds, ok := tester.Find(longName)
	if !ok {
		t.Fatalf("long table value was not rendered; texts=%q", tester.Texts())
	}
	if bounds.H > 30 {
		t.Fatalf("long cell expanded to %.1f px", bounds.H)
	}
}

func TestNarrowTablesKeepRowActionsInsideViewport(t *testing.T) {
	tests := []struct {
		page   string
		action string
	}{
		{page: pageSubscriptions, action: "编辑订阅 Primary subscription"},
		{page: pageNodes, action: "编辑节点 Tokyo Edge"},
		{page: pageEgress, action: "编辑策略组 Auto Select"},
		{page: pageRoutes, action: "编辑规则 Private domains"},
		{page: pageDNS, action: "编辑 DNS 规则 Domestic queries"},
		{page: pageRuleSets, action: "编辑规则集 geoip-cn"},
		{page: pageConnections, action: "关闭连接 api.github.com:443"},
	}
	for _, test := range tests {
		t.Run(test.page, func(t *testing.T) {
			controller := newViewTestController(ControllerOptions{})
			controller.page = test.page
			if test.page == pageConnections {
				controller.snapshot.Kernel.State = kernel.StateRunning
				controller.snapshot.Connections = []kernel.Connection{{
					ID: 1, Network: "tcp", Source: "127.0.0.1:51622", Target: "api.github.com:443",
					Outbound: "Auto Select", Rule: "GitHub", Process: "Code",
				}}
			}
			tester := ui.NewTester(controller.View, 960, 720)
			bounds, ok := tester.Find(test.action)
			if !ok {
				t.Fatalf("row action %q was not rendered; texts=%q", test.action, tester.Texts())
			}
			if right := bounds.X + bounds.W; right > 940 {
				t.Fatalf("row action %q ended at %.1fpx, outside the narrow content area", test.action, right)
			}
		})
	}
}

func TestPrimaryTableColumnsExpandWithWindowWidth(t *testing.T) {
	longName := "Very long display name " + strings.Repeat("with meaningful segments ", 4)
	tests := []struct {
		name   string
		page   string
		height int
		setup  func(*Controller)
	}{
		{name: "subscriptions", page: pageSubscriptions, setup: func(c *Controller) { c.snapshot.Subscriptions[0].Name = longName }},
		{name: "nodes", page: pageNodes, setup: func(c *Controller) { c.snapshot.Catalog.Nodes[0].Name = longName }},
		{name: "inbounds", page: pageSettings, height: 1200, setup: func(c *Controller) { c.snapshot.Inbounds[0].Name = longName }},
		{name: "groups", page: pageEgress, setup: func(c *Controller) { c.snapshot.Catalog.Groups[0].Name = longName }},
		{name: "chains", page: pageEgress, setup: func(c *Controller) { c.snapshot.Catalog.Chains[0].Name = longName }},
		{name: "routes", page: pageRoutes, setup: func(c *Controller) { c.snapshot.Routes.Rules[0].Name = longName }},
		{name: "rule sets", page: pageRuleSets, setup: func(c *Controller) { c.snapshot.RuleSets[0].Name = longName }},
		{name: "dns rules", page: pageDNS, setup: func(c *Controller) { c.snapshot.DNS.Rules[0].Name = longName }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			height := test.height
			if height == 0 {
				height = 860
			}
			measure := func(width int) float32 {
				controller := newViewTestController(ControllerOptions{})
				controller.page = test.page
				test.setup(controller)
				tester := ui.NewTester(controller.View, float32(width), float32(height))
				bounds, ok := tester.Find(longName)
				if !ok {
					t.Fatalf("long value was not rendered at %dpx; texts=%q", width, tester.Texts())
				}
				return bounds.W
			}
			narrowWidth := measure(1000)
			wideWidth := measure(1320)
			if wideWidth <= narrowWidth+5 {
				t.Fatalf("primary column did not use the extra window width: narrow=%.1fpx wide=%.1fpx", narrowWidth, wideWidth)
			}
		})
	}
}

func TestConnectionsTableFitsSupportedWindowWidths(t *testing.T) {
	for _, width := range []int{1080, 1120, 1160, 1200, 1240, 1280, 1320} {
		t.Run(fmt.Sprintf("%d", width), func(t *testing.T) {
			controller := newViewTestController(ControllerOptions{})
			controller.page = pageConnections
			controller.snapshot.Kernel.State = kernel.StateRunning
			connections := make([]kernel.Connection, 40)
			for index := range connections {
				connections[index] = kernel.Connection{
					ID: int64(index + 1), Network: "tcp", Source: "127.0.0.1:51622", Target: "api.github.com:443",
					Outbound: "Auto Select", Rule: "GitHub",
					Process: strings.Repeat("very-long-process-path/", 8),
				}
			}
			controller.snapshot.Connections = connections
			tester := ui.NewTester(controller.View, float32(width), 860)
			bounds, ok := tester.Find("关闭连接 api.github.com:443")
			if !ok {
				t.Fatalf("connection action was not rendered; texts=%q", tester.Texts())
			}
			if right := bounds.X + bounds.W; right > float32(width-20) {
				t.Fatalf("connection action ended at %.1fpx, outside %dpx content area", right, width-20)
			}
		})
	}
}

func TestConnectionsShowFriendlyRuleAndOutboundLabels(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageConnections
	controller.snapshot.Kernel.State = kernel.StateRunning
	controller.snapshot.Routes.DefaultEgress = control.EgressRef{Kind: control.EgressKindGroup, ID: "group-1"}
	controller.snapshot.Connections = []kernel.Connection{{
		ID: 1, Network: "tcp", Source: "127.0.0.1:1234", Target: "github.com:443",
		Outbound: control.GroupTag("group-1"), Rule: "final", RuleIndex: -1,
	}}
	tester := ui.NewTester(controller.View, 1320, 860)
	texts := strings.Join(tester.Texts(), "\n")
	if !strings.Contains(texts, "默认出口") {
		t.Fatalf("connection list did not label final as default egress; texts=%q", texts)
	}
	if !strings.Contains(texts, "代理 · Auto Select / Tokyo Edge") {
		t.Fatalf("connection list did not resolve the outbound tag; texts=%q", texts)
	}
	if strings.Contains(texts, "final") {
		t.Fatalf("connection list still exposes the raw final placeholder; texts=%q", texts)
	}
}
func TestThemeToggleNotifiesDesktopHost(t *testing.T) {
	var persisted bool
	controller := newViewTestController(ControllerOptions{OnThemeChange: func(dark bool) error {
		persisted = dark
		return nil
	}})
	tester := ui.NewTester(controller.View, 1320, 860)
	if err := tester.Click("切换深色模式"); err != nil {
		t.Fatalf("click theme toggle: %v", err)
	}
	if !controller.dark || !persisted {
		t.Fatalf("dark = %v, persisted = %v", controller.dark, persisted)
	}
	tester.Frame()
	if tester.HasText("切换深色模式") {
		t.Fatalf("dark mode rendered both theme controls; texts=%q", tester.Texts())
	}
	if !tester.HasText("切换浅色模式") {
		t.Fatalf("light-mode control missing; texts=%q", tester.Texts())
	}
}

func newViewTestController(options ControllerOptions) *Controller {
	controller := NewController(nil, options)
	controller.runtime = &Runtime{
		DataDir: "/tmp/boxd-desktop-test",
		Version: "0.1.0-test",
		Commit:  "test",
		BuiltAt: "2026-11-25T00:00:00Z",
	}
	controller.snapshot = snapshot{
		Kernel: kernel.Status{State: kernel.StateStopped},
		Inbounds: []control.InboundProfile{
			{ID: "mixed", Name: "Mixed", Kind: control.InboundKindMixed, Enabled: true, Listen: control.ListenAddress{Host: "::", Port: 1080}, UDP: true},
			{ID: "tun", Name: "TUN", Kind: control.InboundKindTun, Enabled: false, Tun: control.TunOptions{Addresses: []string{"172.19.0.1/30"}, MTU: 9000, Stack: "mixed", AutoRoute: true}},
		},
		Terminal: control.TerminalAccess{
			Configured: true,
			Source:     &control.TerminalSource{ID: "mixed", Name: "Mixed", Listen: control.ListenAddress{Host: "::", Port: 1080}},
			CheckedAt:  time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC),
			Endpoints: []control.TerminalEndpoint{
				{
					Family: control.TerminalFamilyIPv4, Host: "192.0.2.10", Port: 1080,
					URL: "http://192.0.2.10:1080", Available: true,
					Commands: terminalTestCommands("http://192.0.2.10:1080"),
				},
				{
					Family: control.TerminalFamilyIPv6, Host: "2001:db8::10", Port: 1080,
					URL: "http://[2001:db8::10]:1080", Available: true,
					Commands: terminalTestCommands("http://[2001:db8::10]:1080"),
				},
			},
		},
		Scheduler: control.SchedulerStatus{
			Running:         true,
			IntervalSeconds: 60,
			NextRunAt:       time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC),
		},
		Subscriptions: []control.Subscription{{
			ID: "sub-1", Name: "Primary subscription", URL: "https://subscription.example/feed", Enabled: true, IntervalSeconds: 3600,
		}},
		Catalog: control.EgressCatalog{
			Nodes: []control.Node{{
				ID: "node-1", Name: "Tokyo Edge", Protocol: "vless", Server: "edge.example", Port: 443,
			}},
			Groups: []control.Group{{
				ID: "group-1", Name: "Auto Select", Kind: control.GroupKindSelector, Members: []string{"node-1"}, Selected: "node-1", IntervalSeconds: 300,
			}},
			Chains: []control.ProxyChain{{
				ID: "chain-1", Name: "Two hop", Hops: []control.ProxyHop{{Kind: control.EgressKindNode, ID: "node-1"}},
			}},
		},
		Routes: control.RouteProfile{
			Mode:          control.RouteModeRules,
			DefaultEgress: control.EgressRef{Kind: control.EgressKindDirect},
			Rules: []control.RouteRule{{
				ID: "rule-1", Name: "Private domains", Action: control.RouteActionDirect,
				Match: control.RouteMatch{DomainSuffixes: []string{"internal.example"}},
			}},
		},
		DNS: control.DNSProfile{
			Strategy: "prefer_ipv4",
			Cache:    true,
			Domestic: control.DNSServerConfig{Enabled: true, Protocol: control.DNSProtocolDoH, Address: "https://dns.example/dns-query", Detour: control.DNSDetourDirect},
			Foreign:  control.DNSServerConfig{Enabled: true, Protocol: control.DNSProtocolDoH, Address: "https://1.1.1.1/dns-query", Detour: control.DNSDetourRouteDefault},
			Default:  control.DNSServerConfig{Enabled: true, Protocol: control.DNSProtocolDoH, Detour: control.DNSDetourRouteDefault, FollowForeign: true},
			Rules: []control.DNSRule{{
				ID: "dns-rule-1", Name: "Domestic queries", Action: control.DNSRuleActionRoute,
				Target: control.DNSRouteTargetDomestic,
				Match:  control.DNSRuleMatch{DomainSuffixes: []string{".cn"}},
			}},
		},
		RuleSets: []control.RuleSet{{
			Name: "geoip-cn", URL: "https://rules.example/geoip-cn.srs", Format: control.RuleSetFormatBinary, Enabled: true, Builtin: true,
		}},
		Activity: []control.ActivityLogEntry{{
			ID: 1, Time: time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC), Level: "info", Source: "desktop", Message: "control plane ready",
		}},
	}
	controller.snapshot.SubscriptionsByID = map[string]control.Subscription{}
	for _, subscription := range controller.snapshot.Subscriptions {
		controller.snapshot.SubscriptionsByID[subscription.ID] = subscription
	}
	controller.snapshot.NodesByID = map[string]control.Node{}
	for _, node := range controller.snapshot.Catalog.Nodes {
		controller.snapshot.NodesByID[node.ID] = node
	}
	controller.snapshot.GroupsByID = map[string]control.Group{}
	for _, group := range controller.snapshot.Catalog.Groups {
		controller.snapshot.GroupsByID[group.ID] = group
	}
	controller.snapshot.ChainsByID = map[string]control.ProxyChain{}
	for _, chain := range controller.snapshot.Catalog.Chains {
		controller.snapshot.ChainsByID[chain.ID] = chain
	}
	controller.snapshot.SettingsByKey = map[string]string{}
	return controller
}

func terminalTestCommands(url string) []control.TerminalCommand {
	return []control.TerminalCommand{
		{ID: "bash", Label: "Bash / Zsh", Command: `export http_proxy="` + url + `"`},
		{ID: "fish", Label: "Fish", Command: `set -x http_proxy "` + url + `"`},
		{ID: "powershell", Label: "PowerShell", Command: `$env:HTTP_PROXY="` + url + `"`},
		{ID: "cmd", Label: "Command Prompt", Command: `set "http_proxy=` + url + `"`},
	}
}
