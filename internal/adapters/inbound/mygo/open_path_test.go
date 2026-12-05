package mygo

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSettingsDataDirectoryOpensFileManager(t *testing.T) {
	var opened string
	controller := newViewTestController(ControllerOptions{
		OnOpenPath: func(path string) error {
			opened = path
			return nil
		},
	})
	controller.page = pageSettings
	tester := ui.NewTester(controller.View, 1320, 1600)

	if !tester.HasText("打开数据目录") {
		t.Fatalf("data directory action missing; texts=%q", tester.Texts())
	}
	if tester.HasText("数据库") {
		t.Fatalf("database path row should be removed; texts=%q", tester.Texts())
	}
	if err := tester.Click("打开数据目录"); err != nil {
		t.Fatalf("click data directory: %v", err)
	}
	if opened != controller.runtime.DataDir {
		t.Fatalf("opened path = %q, want %q", opened, controller.runtime.DataDir)
	}
}

func TestSettingsDataDirectoryOpenFailureShowsNotice(t *testing.T) {
	controller := newViewTestController(ControllerOptions{
		OnOpenPath: func(string) error {
			return errors.New("file manager unavailable")
		},
	})
	controller.page = pageSettings
	tester := ui.NewTester(controller.View, 1320, 1600)

	if err := tester.Click("打开数据目录"); err != nil {
		t.Fatalf("click data directory: %v", err)
	}
	if !controller.noticeErr || controller.notice != "打开数据目录失败：file manager unavailable" {
		t.Fatalf("notice = %q, error = %v", controller.notice, controller.noticeErr)
	}
}
