package mygo

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/kernel"
)

func TestFilterMergedLogsByLevelAndKeyword(t *testing.T) {
	logs := []mergedLog{
		{Level: "trace", Source: "sing-box", Message: "trace stream", App: false},
		{Level: "debug", Source: "desktop", Message: "debug cache", App: true},
		{Level: "info", Source: "desktop", Message: "connected Tokyo", App: true},
		{Level: "warn", Source: "subscriptions", Message: "retry soon", App: true},
		{Level: "error", Source: "sing-box", Message: "dial failed", App: false},
		{Level: "panic", Source: "sing-box", Message: "worker panic", App: false},
	}
	tests := []struct {
		name     string
		level    string
		query    string
		messages []string
	}{
		{name: "all", level: "all", messages: []string{"trace stream", "debug cache", "connected Tokyo", "retry soon", "dial failed", "worker panic"}},
		{name: "warn", level: "WARN", messages: []string{"retry soon"}},
		{name: "errors include panic", level: "error", messages: []string{"dial failed", "worker panic"}},
		{name: "keyword", level: "all", query: "TOKYO", messages: []string{"connected Tokyo"}},
		{name: "source keyword", level: "all", query: "app 应用", messages: []string{"debug cache", "connected Tokyo", "retry soon"}},
		{name: "combined", level: "debug", query: "cache", messages: []string{"debug cache"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			filtered := filterMergedLogs(logs, test.level, test.query)
			if len(filtered) != len(test.messages) {
				t.Fatalf("filtered logs = %+v, want %d", filtered, len(test.messages))
			}
			for index, message := range test.messages {
				if filtered[index].Message != message {
					t.Fatalf("filtered[%d] = %q, want %q", index, filtered[index].Message, message)
				}
			}
		})
	}
}

func TestLogsPageFiltersByLevelAndKeyword(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageLogs
	base := time.Date(2026, 12, 27, 6, 0, 0, 0, time.UTC)
	controller.snapshot.Activity = []control.ActivityLogEntry{
		{ID: 1, Time: base, Level: "info", Source: "desktop", Message: "connected Tokyo"},
		{ID: 2, Time: base.Add(time.Second), Level: "warn", Source: "subscriptions", Message: "disk full warning"},
	}
	controller.snapshot.KernelLogs = []kernel.LogEntry{
		{Time: base.Add(2 * time.Second), Level: "debug", Source: "sing-box", Message: "cache miss"},
		{Time: base.Add(3 * time.Second), Level: "error", Source: "sing-box", Message: "dial failed"},
	}

	controller.logLevel = "warn"
	tester := ui.NewTester(controller.View, 1320, 900)
	texts := strings.Join(tester.Texts(), "\n")
	if !strings.Contains(texts, "disk full warning") || !strings.Contains(texts, "显示 1 / 4 条记录") {
		t.Fatalf("warn filter result missing; texts=%q", texts)
	}
	for _, hidden := range []string{"connected Tokyo", "cache miss", "dial failed"} {
		if strings.Contains(texts, hidden) {
			t.Fatalf("warn filter leaked %q; texts=%q", hidden, texts)
		}
	}

	controller.logLevel = "all"
	controller.logQuery = ""
	tester = ui.NewTester(controller.View, 1320, 900)
	if err := tester.Focus("日志关键字筛选"); err != nil {
		t.Fatalf("focus log keyword filter: %v", err)
	}
	tester.Type("disk")
	texts = strings.Join(tester.Texts(), "\n")
	if controller.logQuery != "disk" || !strings.Contains(texts, "disk full warning") || strings.Contains(texts, "connected Tokyo") {
		t.Fatalf("keyword filter result incorrect; texts=%q", texts)
	}

	tester.Type(" missing")
	tester = ui.NewTester(controller.View, 1320, 900)
	if !tester.HasText("暂无匹配日志") {
		t.Fatalf("empty filter state missing; texts=%q", tester.Texts())
	}
}

func TestSettingsPageSavesRuntimeLogLevel(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageSettings
	controller.syncDrafts()
	if got := controller.settingsDraft[control.SettingRuntimeLogLevel]; got != control.RuntimeLogLevelInfo {
		t.Fatalf("default runtime log level = %q, want info", got)
	}
	controller.settingsDraft[control.SettingRuntimeLogLevel] = control.RuntimeLogLevelDebug
	controller.refreshing = true
	recorder := &recordingSettingsAPI{sets: make(chan control.Setting, 1)}
	controller.runtime.Control = &settingsRecordingApplication{settings: recorder}
	tester := ui.NewTester(controller.View, 1320, 1800)
	if !tester.HasText("日志采集") || !tester.HasText("保存日志设置") {
		t.Fatalf("log collection settings section missing; texts=%q", tester.Texts())
	}
	if err := tester.Click("保存日志设置"); err != nil {
		t.Fatalf("click save log settings: %v", err)
	}
	select {
	case setting := <-recorder.sets:
		if setting.Key != control.SettingRuntimeLogLevel || setting.Value != control.RuntimeLogLevelDebug {
			t.Fatalf("saved setting = %+v, want debug runtime log level", setting)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("runtime log level setting was not saved")
	}
	deadline := time.Now().Add(2 * time.Second)
	for !tester.HasText("保存日志采集级别完成") {
		if time.Now().After(deadline) {
			t.Fatalf("save completion was not rendered; texts=%q", tester.Texts())
		}
		time.Sleep(time.Millisecond)
		tester.Frame()
	}
}

type settingsRecordingApplication struct {
	control.Application
	settings control.SettingsAPI
}

func (a *settingsRecordingApplication) Settings() control.SettingsAPI { return a.settings }

type recordingSettingsAPI struct {
	control.SettingsAPI
	sets chan control.Setting
}

func (a *recordingSettingsAPI) Set(_ context.Context, key, value string) (control.Setting, error) {
	setting := control.Setting{Key: key, Value: value, UpdatedAt: time.Now().UTC()}
	a.sets <- setting
	return setting, nil
}
