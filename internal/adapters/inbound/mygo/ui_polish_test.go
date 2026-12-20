package mygo

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/xuthus5/boxd/control"
)

func TestPageHeadingsRenderOnceForDistinctTitles(t *testing.T) {
	for _, item := range navigation {
		if item.Title == item.Label {
			continue
		}
		controller := newViewTestController(ControllerOptions{})
		controller.page = item.ID
		tester := ui.NewTester(controller.View, 1320, 860)
		if count := countExactText(tester.Texts(), item.Title); count != 1 {
			t.Fatalf("page %s rendered title %q %d times, want 1; texts=%q", item.ID, item.Title, count, tester.Texts())
		}
	}
}

func TestSettingsDraftUsesProductDefaults(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.syncDrafts()
	if got := controller.settingsDraft[control.SettingSubscriptionMaxAttempts]; got != "3" {
		t.Fatalf("max attempts = %q, want 3", got)
	}
	if got := controller.settingsDraft[control.SettingSubscriptionConflictPolicy]; got != control.SubscriptionConflictFollowRemote {
		t.Fatalf("conflict policy = %q", got)
	}
	if got := controller.settingsDraft[control.SettingAutoRefresh]; got != "true" {
		t.Fatalf("auto refresh = %q", got)
	}
	if got := controller.settingsDraft[control.SettingKernelAutoStart]; got != "false" {
		t.Fatalf("kernel auto start = %q, want false", got)
	}
}

func TestDNSStrategyUsesFriendlyLabel(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageDNS
	tester := ui.NewTester(controller.View, 1320, 860)
	if !tester.HasText("偏好 IPv4") {
		t.Fatalf("friendly DNS strategy missing; texts=%q", tester.Texts())
	}
	if tester.HasText("prefer_ipv4") {
		t.Fatalf("raw DNS strategy leaked into the UI; texts=%q", tester.Texts())
	}
}

func TestDNSStrategyChoicesMatchControlPlane(t *testing.T) {
	labels, values := dnsStrategyChoices()
	if strings.Join(values, ",") != "auto,prefer_ipv4,prefer_ipv6" {
		t.Fatalf("values = %q", values)
	}
	for i, value := range values {
		if got := dnsStrategyLabel(value); got != labels[i] {
			t.Fatalf("label for %q = %q, want %q", value, got, labels[i])
		}
	}
}

func TestCompactVersionFitsNarrowSidebar(t *testing.T) {
	if got := compactVersion("0.1.0-dev"); got != "v0.1.0" {
		t.Fatalf("compact version = %q", got)
	}
	if got := compactVersion("v1.2.3+build.7"); got != "v1.2.3" {
		t.Fatalf("compact version = %q", got)
	}
}

func TestAboutPageIsDedicatedToProductInformation(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageAbout
	tester := ui.NewTester(controller.View, 960, 640)
	for _, forbidden := range []string{"内核未启动", "内核能力", "内核版本", "配置版本", "启动时间"} {
		if tester.HasText(forbidden) {
			t.Fatalf("about page rendered kernel information %q; texts=%q", forbidden, tester.Texts())
		}
	}
}

func TestAboutPageOmitsAuditHistory(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageAbout
	tester := ui.NewTester(controller.View, 1320, 860)
	if tester.HasText("最近审计") || tester.HasText("暂无可展示的审计记录") {
		t.Fatalf("about page still renders audit history; texts=%q", tester.Texts())
	}
}

func TestSettingsRuntimeOmitsImplementationNotes(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageSettings
	tester := ui.NewTester(controller.View, 1320, 860)
	if !tester.HasText("本地环境") {
		t.Fatalf("runtime card missing; texts=%q", tester.Texts())
	}
	if !tester.HasText("随程序启动内核") {
		t.Fatalf("kernel auto-start switch missing; texts=%q", tester.Texts())
	}
	if tester.HasText("桌面进程直接持有控制面") || tester.HasText("不经过 HTTP 管理端口") {
		t.Fatalf("settings page leaked implementation details; texts=%q", tester.Texts())
	}
}

func TestRouteEgressOptionsUseHumanLabels(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	options := strings.Join(egressOptions(controller.snapshot), "\n")
	for _, expected := range []string{"直连", "策略组 · Auto Select", "链路 · Two hop", "节点 · Tokyo Edge"} {
		if !strings.Contains(options, expected) {
			t.Fatalf("options = %q, missing %q", options, expected)
		}
	}
	for _, leaked := range []string{"direct:", "group:", "chain:", "node:", "node-1"} {
		if strings.Contains(options, leaked) {
			t.Fatalf("options leaked internal value %q: %q", leaked, options)
		}
	}
	ref := egressRefFromLabel("策略组 · Auto Select", controller.snapshot)
	if ref.Kind != control.EgressKindGroup || ref.ID != "group-1" {
		t.Fatalf("resolved ref = %+v", ref)
	}
}

func TestRouteDefaultEgressDoesNotExposeInternalValue(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageRoutes
	tester := ui.NewTester(controller.View, 1320, 860)
	if !tester.HasText("直连") {
		t.Fatalf("default egress label missing; texts=%q", tester.Texts())
	}
	if tester.HasText("direct:直连") {
		t.Fatalf("internal egress value rendered; texts=%q", tester.Texts())
	}
}

func TestHeaderPrimaryActionStillOpensEditor(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageSubscriptions
	tester := ui.NewTester(controller.View, 1320, 860)
	if err := tester.Click("添加订阅"); err != nil {
		t.Fatalf("click header action: %v", err)
	}
	if !controller.editorOpen || controller.editor.kind != editorSubscription {
		t.Fatalf("editor state = %+v, open=%v", controller.editor, controller.editorOpen)
	}
}

func TestWideHeaderAlignsWithPageContent(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageOverview
	tester := ui.NewTester(controller.View, 1920, 1080)
	title, ok := tester.Find("运行总览")
	if !ok {
		t.Fatalf("page title was not rendered; texts=%q", tester.Texts())
	}
	section, ok := tester.Find("运行指标")
	if !ok {
		t.Fatalf("overview metrics section was not rendered; texts=%q", tester.Texts())
	}
	if delta := section.X - title.X; delta < 16 || delta > 24 {
		t.Fatalf("header and page content are not aligned: title x=%.1f, content x=%.1f", title.X, section.X)
	}
}

func TestRouteAndDNSTablesUseSpacedRowsAndCompactSwitches(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.snapshot.Routes.Layers = control.DefaultRouteLayers()
	controller.snapshot.DNS.Rules = append(controller.snapshot.DNS.Rules, control.DNSRule{
		ID: "dns-rule-2", Name: "Overseas domains", Action: control.DNSRuleActionRoute,
		Target: control.DNSRouteTargetForeign,
		Match:  control.DNSRuleMatch{DomainSuffixes: []string{".google.com"}},
	})

	controller.page = pageRoutes
	tester := ui.NewTester(controller.View, 1320, 1100)
	firstLayer, firstOK := tester.Find("私网直连")
	secondLayer, secondOK := tester.Find("广告与追踪拦截")
	if !firstOK || !secondOK {
		t.Fatalf("route layer rows were not rendered; texts=%q", tester.Texts())
	}
	if delta := secondLayer.Y - firstLayer.Y; delta < 50 {
		t.Fatalf("route layer rows are too dense: %.1fpx between rows, want at least 50px", delta)
	}
	if _, ok := tester.Find("海外基础代理"); !ok {
		t.Fatalf("last route layer was clipped or omitted; texts=%q", tester.Texts())
	}
	routeSwitch, ok := tester.Find("启用 私网直连")
	if !ok {
		t.Fatalf("route layer switch was not rendered; texts=%q", tester.Texts())
	}
	if routeSwitch.W > 40 {
		t.Fatalf("route layer switch is %.1fpx wide, want a compact switch without an inline label", routeSwitch.W)
	}

	controller.page = pageDNS
	tester = ui.NewTester(controller.View, 1320, 1100)
	firstRule, firstOK := tester.Find("Domestic queries")
	secondRule, secondOK := tester.Find("Overseas domains")
	if !firstOK || !secondOK {
		t.Fatalf("DNS rule rows were not rendered; texts=%q", tester.Texts())
	}
	if delta := secondRule.Y - firstRule.Y; delta < 50 {
		t.Fatalf("DNS rule rows are too dense: %.1fpx between rows, want at least 50px", delta)
	}
	dnsSwitch, ok := tester.Find("启用 DNS 规则 Domestic queries")
	if !ok {
		t.Fatalf("DNS rule switch was not rendered; texts=%q", tester.Texts())
	}
	if dnsSwitch.W > 40 {
		t.Fatalf("DNS rule switch is %.1fpx wide, want a compact switch without an inline label", dnsSwitch.W)
	}
}

func countExactText(texts []string, want string) int {
	count := 0
	for _, text := range texts {
		if text == want {
			count++
		}
	}
	return count
}
