package mygo

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestLaunchAtLoginDefaultsOffAndRendersInSettings(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	if controller.LaunchAtLogin() {
		t.Fatal("launch at login should default to off")
	}
	controller.page = pageSettings
	tester := ui.NewTester(controller.View, 1320, 1600)
	if !tester.HasText("开机自启动") || !tester.HasText("登录系统后自动启动 BOXD") {
		t.Fatalf("launch at login preference missing; texts=%q", tester.Texts())
	}
}

func TestLaunchAtLoginPreferenceNotifiesDesktopHost(t *testing.T) {
	var persisted bool
	controller := newViewTestController(ControllerOptions{OnLaunchAtLoginChange: func(enabled bool) error {
		persisted = enabled
		return nil
	}})
	controller.setLaunchAtLogin(true)
	if !controller.LaunchAtLogin() || !persisted {
		t.Fatalf("launch at login = %v, persisted = %v", controller.LaunchAtLogin(), persisted)
	}
}

func TestLaunchAtLoginPreferenceRollsBackOnError(t *testing.T) {
	controller := newViewTestController(ControllerOptions{OnLaunchAtLoginChange: func(bool) error {
		return errors.New("permission denied")
	}})
	controller.setLaunchAtLogin(true)
	if controller.LaunchAtLogin() {
		t.Fatal("launch at login should roll back after a host error")
	}
	if !controller.noticeErr || !strings.Contains(controller.notice, "开机自启动设置失败") {
		t.Fatalf("notice = %q, error = %v", controller.notice, controller.noticeErr)
	}
}
