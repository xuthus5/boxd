package mygo

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/kernel"
)

func TestMergedLogsStripTerminalFormatting(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.snapshot.KernelLogs = []kernel.LogEntry{{
		Time: time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC), Level: "trace", Source: "sing-box",
		Message: "\x1b[37mTRACE\x1b[0m[0364] outbound: connected",
	}}
	logs := controller.snapshot.mergedLogs(false, true)
	if len(logs) != 1 {
		t.Fatalf("logs = %+v", logs)
	}
	if logs[0].Message != "outbound: connected" {
		t.Fatalf("message = %q", logs[0].Message)
	}
}

func TestMergedLogsCleanUpstreamStrippedColorFragments(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.snapshot.KernelLogs = []kernel.LogEntry{{
		Time: time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC), Level: "trace", Source: "sing-box",
		Message: "[37mTRACE[0m[0364] outbound: connected",
	}}
	logs := controller.snapshot.mergedLogs(false, true)
	if len(logs) != 1 || logs[0].Message != "outbound: connected" {
		t.Fatalf("logs = %+v", logs)
	}
}

func TestRecentMergedLogsUsesNewestEntriesFromBothSources(t *testing.T) {
	base := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	var snapshot snapshot
	for i := 0; i < 30; i++ {
		snapshot.Activity = append(snapshot.Activity, control.ActivityLogEntry{
			ID: uint64(i + 1), Time: base.Add(time.Duration(2*i) * time.Second), Level: "info",
			Source: "desktop", Message: fmt.Sprintf("app-%02d", i),
		})
		snapshot.KernelLogs = append(snapshot.KernelLogs, kernel.LogEntry{
			Time: base.Add(time.Duration(2*i+1) * time.Second), Level: "info",
			Source: "sing-box", Message: fmt.Sprintf("kernel-%02d", i),
		})
	}
	logs := snapshot.recentMergedLogs(10, false, false)
	if len(logs) != 10 {
		t.Fatalf("logs = %d entries, want 10", len(logs))
	}
	if logs[0].Message != "app-25" || logs[1].Message != "kernel-25" || logs[9].Message != "kernel-29" {
		t.Fatalf("recent logs = %+v", logs)
	}
	if logs[1].ID != "kernel-25" {
		t.Fatalf("kernel log ID = %q, want kernel-25", logs[1].ID)
	}
}

func TestSnapshotChangedForPageIgnoresOtherPagesLiveData(t *testing.T) {
	base := snapshot{
		Kernel:  kernel.Status{State: kernel.StateRunning},
		Traffic: kernel.TrafficSnapshot{UploadTotal: 1, At: time.Unix(1, 0).UTC()},
	}
	trafficOnly := base
	trafficOnly.Traffic = kernel.TrafficSnapshot{UploadTotal: 2, At: time.Unix(2, 0).UTC()}
	if snapshotChangedForPage(pageLogs, base, trafficOnly) {
		t.Fatal("traffic change rebuilt the logs page")
	}
	if !snapshotChangedForPage(pageOverview, base, trafficOnly) {
		t.Fatal("traffic change did not rebuild the overview page")
	}
	newLogs := base
	newLogs.Activity = []control.ActivityLogEntry{{ID: 1, Time: time.Unix(3, 0).UTC(), Message: "new"}}
	if !snapshotChangedForPage(pageLogs, base, newLogs) {
		t.Fatal("new activity did not rebuild the logs page")
	}
}

func TestSnapshotChangedForPageNormalizesDisplayedTimes(t *testing.T) {
	base := time.Date(2026, 12, 18, 12, 0, 10, 0, time.UTC)
	previous := snapshot{
		Kernel:    kernel.Status{State: kernel.StateRunning},
		Traffic:   kernel.TrafficSnapshot{UploadTotal: 10, At: base},
		Scheduler: control.SchedulerStatus{Running: true, NextRunAt: base.Add(time.Minute)},
	}
	next := previous
	next.Traffic.At = base.Add(45 * time.Second)
	next.Scheduler.NextRunAt = previous.Scheduler.NextRunAt.Add(45 * time.Second)
	if snapshotChangedForPage(pageOverview, previous, next) {
		t.Fatal("seconds-only timer changes rebuilt the overview page")
	}
	if snapshotChangedForPage(pageSettings, previous, next) {
		t.Fatal("scheduler next-run time rebuilt the settings page")
	}
	next.Traffic.At = base.Add(50 * time.Second)
	next.Traffic.UploadTotal = 11
	if !snapshotChangedForPage(pageOverview, previous, next) {
		t.Fatal("displayed traffic total did not rebuild the overview page")
	}
}

func TestSnapshotChangedForPageTracksTerminalOnlyOnTerminalPage(t *testing.T) {
	previous := snapshot{Terminal: control.TerminalAccess{Configured: false, Error: "missing"}}
	next := snapshot{Terminal: control.TerminalAccess{Configured: true}}
	if !snapshotChangedForPage(pageTerminal, previous, next) {
		t.Fatal("terminal change did not rebuild the terminal page")
	}
	if snapshotChangedForPage(pageLogs, previous, next) {
		t.Fatal("terminal change rebuilt the logs page")
	}
}

func TestLogsPageNeverRendersTerminalEscapeSequences(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.snapshot.KernelLogs = []kernel.LogEntry{{
		Time: time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC), Level: "trace", Source: "sing-box",
		Message: "\x1b[37mTRACE\x1b[0m[0364] outbound: connected",
	}}
	controller.page = pageLogs
	tester := ui.NewTester(controller.View, 1320, 860)
	if !tester.HasText("outbound: connected") {
		t.Fatalf("log message missing; texts=%q", tester.Texts())
	}
	if tester.HasText("\x1b") || tester.HasText("[37m") || tester.HasText("[0m") {
		t.Fatalf("terminal escape sequence rendered; texts=%q", tester.Texts())
	}
	if tester.HasText("TRACE[0364]") {
		t.Fatalf("duplicate structured level rendered; texts=%q", tester.Texts())
	}
	if tester.HasText("sing-box") {
		t.Fatalf("redundant source column rendered; texts=%q", tester.Texts())
	}
}

func TestCopiedLogMatchesVisibleColumns(t *testing.T) {
	line := mergedLog{
		Time: time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC), Level: "trace",
		Source: "sing-box", Message: "outbound: connected",
	}
	text := formatLogForCopy(line)
	if !strings.Contains(text, "[TRACE] outbound: connected") {
		t.Fatalf("copied log = %q", text)
	}
	if strings.Contains(text, "sing-box") || strings.ContainsAny(text, "\x1b") {
		t.Fatalf("copied log contains hidden metadata: %q", text)
	}
}

func TestLogLevelColorsUseSemanticTones(t *testing.T) {
	p := lightPalette()
	tests := []struct {
		level string
		want  s.Color
	}{
		{level: "trace", want: p.TextFaint},
		{level: "debug", want: p.VioletText},
		{level: "info", want: p.SkyText},
		{level: "warn", want: p.Warning},
		{level: "warning", want: p.Warning},
		{level: "error", want: p.Danger},
		{level: "fatal", want: p.Danger},
		{level: "panic", want: p.Danger},
		{level: "unknown", want: p.TextMuted},
	}
	for _, test := range tests {
		if got := logLevelColor(p, test.level); got != test.want {
			t.Errorf("logLevelColor(%q) = %v, want %v", test.level, got, test.want)
		}
	}
}

func TestLogsPageUsesAvailableWidth(t *testing.T) {
	for _, width := range []int{1920, 2560} {
		t.Run(fmt.Sprintf("%dpx", width), func(t *testing.T) {
			controller := newViewTestController(ControllerOptions{})
			controller.page = pageLogs
			tester := ui.NewTester(controller.View, float32(width), 1000)
			bounds, ok := tester.Find("日志内容")
			if !ok {
				t.Fatalf("log content did not render; texts=%q", tester.Texts())
			}
			if right := bounds.X + bounds.W; right < float32(width)-60 {
				t.Fatalf("log content ended at %.1fpx in a %dpx window", right, width)
			}
		})
	}
}

func TestLogsPageKeepsBottomRowAboveViewportEdge(t *testing.T) {
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageLogs
	base := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	controller.snapshot.Activity = make([]control.ActivityLogEntry, 80)
	for i := range controller.snapshot.Activity {
		controller.snapshot.Activity[i] = control.ActivityLogEntry{
			ID:      uint64(i + 1),
			Time:    base.Add(time.Duration(i) * time.Second),
			Level:   "info",
			Source:  "desktop",
			Message: fmt.Sprintf("log row %03d", i),
		}
	}
	tester := ui.NewTester(controller.View, 960, 640)
	viewport, ok := tester.Find("日志内容")
	if !ok {
		t.Fatalf("log content did not render; texts=%q", tester.Texts())
	}
	tester.Scroll(ui.Point{X: viewport.X + viewport.W/2, Y: viewport.Y + viewport.H/2}, 0, 100000)
	tester.Frame()

	viewport, ok = tester.Find("日志内容")
	if !ok {
		t.Fatalf("log content disappeared after scrolling; texts=%q", tester.Texts())
	}
	oldest := controller.snapshot.Activity[0]
	label := oldest.Time.Local().Format("2006-01-02 15:04:05.000") + "  INFO  " + oldest.Message
	row, ok := tester.Find(label)
	if !ok {
		t.Fatalf("oldest log row was not rendered after scrolling; texts=%q", tester.Texts())
	}
	if row.H < 26 {
		t.Fatalf("oldest log row was clipped to %.1fpx", row.H)
	}
	if gap := viewport.Y + viewport.H - (row.Y + row.H); gap < 20 {
		t.Fatalf("oldest log row ended %.1fpx from the viewport edge, want at least 20px", gap)
	}
}
