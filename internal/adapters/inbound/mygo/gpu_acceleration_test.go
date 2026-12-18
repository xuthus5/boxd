package mygo

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSettingsPageRendersGPUAccelerationPreference(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		controller := newViewTestController(ControllerOptions{GPUAcceleration: enabled})
		controller.page = pageSettings
		tester := ui.NewTester(controller.View, 1320, 1800)
		want := "使用 CPU 渲染界面，常驻内存更低 · 重启 BOXD 后生效"
		if enabled {
			want = "使用 GPU 渲染界面，动画更流畅、内存占用更高 · 重启 BOXD 后生效"
		}
		if !tester.HasText("GPU 加速") || !tester.HasText(want) {
			t.Fatalf("GPU acceleration preference missing; texts=%q", tester.Texts())
		}
	}
}

func TestGPUAccelerationPreferenceNotifiesDesktopHost(t *testing.T) {
	var persisted bool
	controller := newViewTestController(ControllerOptions{OnGPUAccelerationChange: func(enabled bool) error {
		persisted = enabled
		return nil
	}})
	controller.setGPUAcceleration(true)
	if !controller.GPUAcceleration() || !persisted {
		t.Fatalf("GPU acceleration = %v, persisted = %v", controller.GPUAcceleration(), persisted)
	}
	if controller.noticeErr || !strings.Contains(controller.notice, "重启 BOXD 后生效") {
		t.Fatalf("notice = %q, error = %v", controller.notice, controller.noticeErr)
	}
}

func TestGPUAccelerationPreferenceRollsBackOnError(t *testing.T) {
	controller := newViewTestController(ControllerOptions{
		GPUAcceleration: true,
		OnGPUAccelerationChange: func(bool) error {
			return errors.New("disk full")
		},
	})
	controller.setGPUAcceleration(false)
	if !controller.GPUAcceleration() {
		t.Fatal("GPU acceleration should roll back after a host error")
	}
	if !controller.noticeErr || !strings.Contains(controller.notice, "GPU 加速设置失败") {
		t.Fatalf("notice = %q, error = %v", controller.notice, controller.noticeErr)
	}
}
