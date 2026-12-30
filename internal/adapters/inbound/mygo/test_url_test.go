package mygo

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/internal/testurl"
)

func TestNodeTestURLPickerSupportsPresetsAndCustomInput(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageNodes
	tester := ui.NewTester(controller.View, 1320, 960)
	tester.Frame()

	if !tester.HasText("Google gstatic（默认）") {
		t.Fatalf("default preset not shown; texts=%q", tester.Texts())
	}
	assertTooltip := func(want string) {
		t.Helper()
		info, ok := tester.AccessByRole(ui.RolePopUpButton, "URL 测试地址")
		if !ok {
			t.Fatal("URL test preset select was not exposed")
		}
		if !strings.Contains(info.Description, "当前地址："+want) {
			t.Fatalf("URL test tooltip = %q, want current URL %q", info.Description, want)
		}
	}
	assertTooltip(testurl.Default)

	if err := tester.Click("Google gstatic（默认）"); err != nil {
		t.Fatalf("open test URL preset select: %v", err)
	}
	tester.Frame()
	if err := tester.Click("ChatGPT · chatgpt.com"); err != nil {
		t.Fatalf("choose ChatGPT preset: %v", err)
	}
	tester.Frame()
	if controller.nodeTestURL != "https://chatgpt.com/" {
		t.Fatalf("nodeTestURL = %q, want ChatGPT preset", controller.nodeTestURL)
	}
	assertTooltip("https://chatgpt.com/")
	if err := tester.Click("ChatGPT · chatgpt.com"); err != nil {
		t.Fatalf("reopen test URL preset select: %v", err)
	}
	tester.Frame()
	if err := tester.Click("Cloudflare · cp.cloudflare.com"); err != nil {
		t.Fatalf("choose Cloudflare preset: %v", err)
	}
	tester.Frame()
	const cloudflareURL = "https://cp.cloudflare.com/generate_204"
	if controller.nodeTestURL != cloudflareURL {
		t.Fatalf("nodeTestURL = %q, want %q", controller.nodeTestURL, cloudflareURL)
	}
	assertTooltip(cloudflareURL)

	if err := tester.Click("Cloudflare · cp.cloudflare.com"); err != nil {
		t.Fatalf("reopen test URL preset select: %v", err)
	}
	tester.Frame()
	if err := tester.Click("自定义 URL"); err != nil {
		t.Fatalf("choose custom URL: %v", err)
	}
	tester.Frame()
	if !controller.nodeTestURLCustom {
		t.Fatal("custom URL mode was not enabled")
	}
	if err := tester.Focus("自定义 URL 测试地址"); err != nil {
		t.Fatalf("focus custom URL input: %v", err)
	}
	const customURL = "https://probe.example/generate_204"
	tester.Type(customURL)
	tester.Frame()
	if controller.nodeTestURL != customURL || controller.nodeTestCustomURL != customURL {
		t.Fatalf("custom URL state = %q / %q, want %q", controller.nodeTestURL, controller.nodeTestCustomURL, customURL)
	}
	assertTooltip(customURL)

	if err := tester.Click("自定义 URL"); err != nil {
		t.Fatalf("reopen custom test URL preset select: %v", err)
	}
	tester.Frame()
	if err := tester.Click("Apple · captive.apple.com"); err != nil {
		t.Fatalf("choose Apple preset: %v", err)
	}
	tester.Frame()
	if controller.nodeTestURLCustom || controller.nodeTestURL != "https://captive.apple.com/hotspot-detect.html" {
		t.Fatalf("preset after custom = custom:%v url:%q", controller.nodeTestURLCustom, controller.nodeTestURL)
	}
	if controller.nodeTestCustomURL != customURL {
		t.Fatalf("custom URL was not retained: %q", controller.nodeTestCustomURL)
	}
}

func TestNodeTestToolbarControlsShareHeightAndBaseline(t *testing.T) {
	tests := []struct {
		name   string
		width  float32
		height float32
	}{
		{name: "wide", width: 1320, height: 960},
		{name: "narrow", width: 960, height: 860},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			controller := newViewTestController(ControllerOptions{})
			controller.page = pageNodes
			tester := ui.NewTester(controller.View, test.width, test.height)
			tester.Frame()

			assertAligned := func(stage string, controls ...ui.AccessInfo) {
				t.Helper()
				wantY, wantHeight := controls[0].Bounds.Y, controls[0].Bounds.H
				if wantHeight < 33.5 || wantHeight > 34.5 {
					t.Fatalf("%s control height = %.2f, want 34", stage, wantHeight)
				}
				for _, control := range controls[1:] {
					if diff := control.Bounds.H - wantHeight; diff < -0.5 || diff > 0.5 {
						t.Fatalf("%s heights differ: %+v", stage, controls)
					}
					if diff := control.Bounds.Y - wantY; diff < -0.5 || diff > 0.5 {
						t.Fatalf("%s baselines differ: %+v", stage, controls)
					}
				}
			}
			access := func(role ui.AccessRole, name string) ui.AccessInfo {
				t.Helper()
				info, ok := tester.AccessByRole(role, name)
				if !ok {
					t.Fatalf("missing %v %q; texts=%q", role, name, tester.Texts())
				}
				return info
			}

			assertAligned("preset",
				access(ui.RolePopUpButton, "测速方式"),
				access(ui.RolePopUpButton, "URL 测试地址"),
				access(ui.RoleButton, "测试全部节点"),
			)

			if err := tester.Click("Google gstatic（默认）"); err != nil {
				t.Fatalf("open test URL preset select: %v", err)
			}
			tester.Frame()
			if err := tester.Click("自定义 URL"); err != nil {
				t.Fatalf("choose custom URL: %v", err)
			}
			tester.Frame()
			assertAligned("custom",
				access(ui.RolePopUpButton, "测速方式"),
				access(ui.RolePopUpButton, "URL 测试地址"),
				access(ui.RoleTextField, "自定义 URL 测试地址"),
				access(ui.RoleButton, "测试全部节点"),
			)
		})
	}
}

func TestNodeTestRejectsEmptyOrInvalidCustomURL(t *testing.T) {
	recorder := &recordingNodeTestAPI{}
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageNodes
	controller.refreshing = true
	controller.runtime.Control = &nodeTestControlApplication{nodes: recorder}
	controller.nodeTestURLCustom = true
	controller.nodeTestCustomURL = ""
	controller.nodeTestURL = ""
	tester := ui.NewTester(controller.View, 1320, 960)
	tester.Frame()

	controller.testNodes([]string{"node-1"}, control.NodeTestKindURL, controller.nodeTestURL)
	tester.Frame()
	if recorder.calls != 0 {
		t.Fatalf("node test calls = %d, want 0 for empty custom URL", recorder.calls)
	}
	if !tester.HasText("请填写自定义测速 URL") {
		t.Fatalf("empty custom URL notice missing; texts=%q", tester.Texts())
	}

	recorder.calls = 0
	controller.nodeTestCustomURL = "probe.example/generate_204"
	controller.nodeTestURL = controller.nodeTestCustomURL
	controller.testNodes([]string{"node-1"}, control.NodeTestKindURL, controller.nodeTestURL)
	tester.Frame()
	if recorder.calls != 0 {
		t.Fatalf("node test calls = %d, want 0 for invalid custom URL", recorder.calls)
	}
	if !tester.HasText("测速 URL 必须是有效的 http:// 或 https:// 地址") {
		t.Fatalf("invalid custom URL notice missing; texts=%q", tester.Texts())
	}
}

func TestNodeTestButtonUsesSelectedPresetURL(t *testing.T) {
	requests := make(chan control.NodeTestRequest, 1)
	recorder := &recordingNodeTestAPI{requests: requests}
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageNodes
	controller.refreshing = true
	controller.runtime.Control = &nodeTestControlApplication{nodes: recorder}
	tester := ui.NewTester(controller.View, 1320, 960)

	if err := tester.Click("Google gstatic（默认）"); err != nil {
		t.Fatalf("open test URL preset select: %v", err)
	}
	tester.Frame()
	if err := tester.Click("Cloudflare · cp.cloudflare.com"); err != nil {
		t.Fatalf("choose Cloudflare preset: %v", err)
	}
	tester.Frame()
	if err := tester.Click("测试全部节点"); err != nil {
		t.Fatalf("click test all nodes: %v", err)
	}
	select {
	case request := <-requests:
		if request.Kind != control.NodeTestKindURL || request.URL != "https://cp.cloudflare.com/generate_204" {
			t.Fatalf("node test request = %+v", request)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("node test request was not sent")
	}
}

func TestGroupDraftValidatesCustomTestURL(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	base := groupDraft{
		Name: "Auto", Kind: control.GroupKindURLTest, Members: []string{"node-1"},
		Interval: "300", URLCustom: true,
	}
	empty := base
	if issues := empty.issues(controller.snapshot); !containsString(issues, "请填写自定义测速 URL") {
		t.Fatalf("empty custom URL issues = %v", issues)
	}
	invalid := base
	invalid.URL = "probe.example/generate_204"
	if issues := invalid.issues(controller.snapshot); !containsString(issues, "测速 URL 必须是有效的 http:// 或 https:// 地址") {
		t.Fatalf("invalid custom URL issues = %v", issues)
	}
	valid := base
	valid.URL = "https://probe.example/generate_204"
	if issues := valid.issues(controller.snapshot); len(issues) != 0 {
		t.Fatalf("valid custom URL issues = %v", issues)
	}
}

func TestGroupEditorSupportsURLTestPresetAndCustomURL(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	group := controller.snapshot.Catalog.Groups[0]
	group.Kind = control.GroupKindURLTest
	group.URL = ""
	group.IntervalSeconds = 300
	controller.snapshot.Catalog.Groups[0] = group
	controller.snapshot.GroupsByID[group.ID] = group
	controller.page = pageEgress
	tester := ui.NewTester(controller.View, 1320, 1100)

	if err := tester.Click("编辑策略组 Auto Select"); err != nil {
		t.Fatalf("open group editor: %v", err)
	}
	tester.Frame()
	if !tester.HasText("测速 URL") {
		t.Fatalf("group test URL field missing; texts=%q", tester.Texts())
	}
	if !tester.HasText("当前地址：" + testurl.Default) {
		t.Fatalf("group test URL hint missing; texts=%q", tester.Texts())
	}
	if err := tester.Focus("测速 URL 预设"); err != nil {
		t.Fatalf("focus group test URL select: %v", err)
	}
	tester.Key(0, ui.KeyDown)
	tester.Frame()
	if err := tester.Click("Cloudflare · cp.cloudflare.com"); err != nil {
		t.Fatalf("choose Cloudflare in group editor: %v", err)
	}
	tester.Frame()
	const cloudflareURL = "https://cp.cloudflare.com/generate_204"
	if controller.editor.group.URL != cloudflareURL || controller.editor.group.URLCustom {
		t.Fatalf("group preset state = custom:%v url:%q", controller.editor.group.URLCustom, controller.editor.group.URL)
	}

	if err := tester.Focus("测速 URL 预设"); err != nil {
		t.Fatalf("refocus group test URL select: %v", err)
	}
	tester.Key(0, ui.KeyDown)
	tester.Frame()
	if err := tester.Click("自定义 URL"); err != nil {
		t.Fatalf("choose custom URL in group editor: %v", err)
	}
	tester.Frame()
	if !controller.editor.group.URLCustom {
		t.Fatal("group custom URL mode was not enabled")
	}
	if err := tester.Focus("自定义测速 URL"); err != nil {
		t.Fatalf("focus custom group URL input: %v", err)
	}
	const customURL = "https://group-probe.example/generate_204"
	tester.Type(customURL)
	tester.Frame()
	if controller.editor.group.URL != customURL || controller.editor.group.CustomURL != customURL {
		t.Fatalf("group custom URL = %q / %q, want %q", controller.editor.group.URL, controller.editor.group.CustomURL, customURL)
	}
}

func TestGroupEditorShowsURLTestFieldsAfterTypeChange(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageEgress
	tester := ui.NewTester(controller.View, 1320, 1100)

	if err := tester.Click("新建策略组"); err != nil {
		t.Fatalf("open new group editor: %v", err)
	}
	tester.Frame()
	if tester.HasText("测速 URL") {
		t.Fatalf("selector editor exposed URL Test field; texts=%q", tester.Texts())
	}
	if err := tester.Focus("策略组类型"); err != nil {
		t.Fatalf("focus group type select: %v", err)
	}
	tester.Key(0, ui.KeyDown)
	tester.Frame()
	if err := tester.Click("自动测速"); err != nil {
		t.Fatalf("choose URLTest group type: %v", err)
	}
	tester.Frame()
	if controller.editor.group.Kind != control.GroupKindURLTest {
		t.Fatalf("group kind = %q, want urltest", controller.editor.group.Kind)
	}
	if !tester.HasText("测速 URL") || !tester.HasText("测速间隔（秒）") {
		t.Fatalf("URLTest fields missing after type change; texts=%q", tester.Texts())
	}
}

type recordingNodeTestAPI struct {
	control.NodeAPI
	calls    int
	request  control.NodeTestRequest
	requests chan control.NodeTestRequest
}

func (a *recordingNodeTestAPI) Test(_ context.Context, request control.NodeTestRequest) ([]control.NodeTestOutcome, error) {
	a.calls++
	a.request = request
	if a.requests != nil {
		a.requests <- request
	}
	return []control.NodeTestOutcome{{NodeID: request.NodeIDs[0], Kind: request.Kind, Target: request.URL}}, nil
}

func TestGroupDraftPreservesStoredCustomURLWhenEditing(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	group := controller.snapshot.Catalog.Groups[0]
	group.Kind = control.GroupKindURLTest
	group.URL = "https://probe.example/generate_204"
	controller.snapshot.Catalog.Groups[0] = group
	controller.snapshot.GroupsByID[group.ID] = group
	controller.openEditor(editorGroup, group.ID)
	if !controller.editor.group.URLCustom || controller.editor.group.CustomURL != group.URL {
		t.Fatalf("stored custom URL not loaded into editor: %+v", controller.editor.group)
	}
	if got := strings.TrimSpace(controller.editor.group.controlGroup().URL); got != group.URL {
		t.Fatalf("controlGroup URL = %q, want %q", got, group.URL)
	}
}
