package mygo

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAboutPageShowsGitHubRepositoryAndOpensLinks(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageAbout
	tester := ui.NewTester(controller.View, 1320, 1200)

	for _, want := range []string{"GitHub 仓库", "xuthus5/boxd", "github.com/xuthus5/boxd", "Apache-2.0", "打开仓库", "问题反馈", "检查更新"} {
		if !tester.HasText(want) {
			t.Fatalf("about page missing %q; texts=%q", want, tester.Texts())
		}
	}
	if err := tester.Click("打开仓库"); err != nil {
		t.Fatalf("click repository: %v", err)
	}
	if err := tester.Click("问题反馈"); err != nil {
		t.Fatalf("click issues: %v", err)
	}
	opened := tester.OpenedURLs()
	if len(opened) != 2 || opened[0] != "https://github.com/xuthus5/boxd" || opened[1] != "https://github.com/xuthus5/boxd/issues" {
		t.Fatalf("opened URLs = %v", opened)
	}
}

func TestAboutPageShowsMyGoSignedUpdater(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageAbout
	tester := ui.NewTester(controller.View, 1320, 1200)
	for _, want := range []string{"MyGo 签名更新", "自动检查并验证官方发布的签名更新，下载后安全替换并在重启后生效", "检查更新"} {
		if !tester.HasText(want) {
			t.Fatalf("MyGo update status missing %q; texts=%q", want, tester.Texts())
		}
	}
}
