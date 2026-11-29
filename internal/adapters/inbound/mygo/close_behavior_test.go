package mygo

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestNormalizeCloseBehavior(t *testing.T) {
	tests := map[string]string{
		"":           CloseBehaviorMinimize,
		"minimize":   CloseBehaviorMinimize,
		" MINIMIZE ": CloseBehaviorMinimize,
		"exit":       CloseBehaviorExit,
		" EXIT ":     CloseBehaviorExit,
		"unknown":    CloseBehaviorMinimize,
	}
	for input, want := range tests {
		if got := NormalizeCloseBehavior(input); got != want {
			t.Fatalf("NormalizeCloseBehavior(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestCloseShouldHide(t *testing.T) {
	tests := []struct {
		name     string
		quitting bool
		behavior string
		want     bool
	}{
		{name: "minimize", behavior: CloseBehaviorMinimize, want: true},
		{name: "exit", behavior: CloseBehaviorExit, want: false},
		{name: "quitting overrides minimize", quitting: true, behavior: CloseBehaviorMinimize, want: false},
		{name: "unknown defaults to minimize", behavior: "unknown", want: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := closeShouldHide(test.quitting, test.behavior); got != test.want {
				t.Fatalf("closeShouldHide() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestSettingsPageRendersCloseBehaviorPreference(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageSettings
	tester := ui.NewTester(controller.View, 1320, 1200)
	if !tester.HasText("关闭主窗口时") || !tester.HasText("最小化到托盘") {
		t.Fatalf("close behavior preference missing; texts=%q", tester.Texts())
	}
}

func TestCloseBehaviorPreferenceNotifiesDesktopHost(t *testing.T) {
	var persisted string
	controller := newViewTestController(ControllerOptions{OnCloseBehaviorChange: func(behavior string) error {
		persisted = behavior
		return nil
	}})
	controller.setCloseBehavior(CloseBehaviorExit)
	if controller.CloseBehavior() != CloseBehaviorExit || persisted != CloseBehaviorExit {
		t.Fatalf("close behavior = %q, persisted = %q", controller.CloseBehavior(), persisted)
	}
}
