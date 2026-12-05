package controlplane_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/internal/controlplane"
)

func TestApplicationLogsRecordAuditAndRefresh(t *testing.T) {
	ctx := context.Background()
	var output bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&output, nil))
	audit := &memoryAuditRepository{}
	downloader := &recordingDownloader{result: control.DownloadResult{Body: []byte(`{"outbounds":[]}`), ETag: `"v1"`}}
	parser := &staticSubscriptionParser{nodes: []control.Node{{
		Name: "HK", Protocol: "shadowsocks", Server: "127.0.0.1", Port: 8388,
	}}}
	application := newApplicationWithDependencies(t, controlplane.Dependencies{
		Logger:             logger,
		AuditRepository:    audit,
		Downloader:         downloader,
		SubscriptionParser: parser,
	})

	if _, err := application.Egress().SaveNode(ctx, control.Node{
		ID: "node-a", Name: "A", Protocol: "shadowsocks", Server: "127.0.0.1", Port: 8388,
	}); err != nil {
		t.Fatalf("SaveNode() error = %v", err)
	}
	entries := application.ActivityLogs().Recent(100)
	if findActivity(entries, func(entry control.ActivityLogEntry) bool {
		return entry.Fields["action"] == "egress.save_node"
	}) == nil {
		t.Fatalf("audit mutation did not reach the activity log: %+v", entries)
	}
	if !strings.Contains(output.String(), "action=egress.save_node") {
		t.Fatalf("application log file output = %q", output.String())
	}

	subscription, err := application.Subscriptions().Save(ctx, control.Subscription{
		Name: "Provider", URL: "https://example.com/subscription", Enabled: true,
	})
	if err != nil {
		t.Fatalf("Subscriptions().Save() error = %v", err)
	}
	if _, err := application.Subscriptions().Refresh(ctx, subscription.ID); err != nil {
		t.Fatalf("Refresh() error = %v", err)
	}
	entries = application.ActivityLogs().Recent(200)
	if findActivity(entries, func(entry control.ActivityLogEntry) bool {
		return entry.Source == "subscriptions" && entry.Fields["name"] == "Provider" && entry.Fields["added"] == 1
	}) == nil {
		t.Fatalf("successful refresh did not reach the activity log: %+v", entries)
	}
	if !strings.Contains(output.String(), "action=subscriptions.refresh") {
		t.Fatalf("refresh was not written to the application log file: %q", output.String())
	}

	parser.err = errors.New("remote parse failed")
	downloader.set(control.DownloadResult{Body: []byte(`{"outbounds":[]}`), ETag: `"v2"`})
	if _, err := application.Subscriptions().Refresh(ctx, subscription.ID); err == nil {
		t.Fatal("Refresh() succeeded after parser failure")
	}
	entries = application.ActivityLogs().Recent(200)
	failure := findActivity(entries, func(entry control.ActivityLogEntry) bool {
		return entry.Source == "subscriptions" && entry.Level == "error"
	})
	if failure == nil {
		t.Fatalf("failed refresh did not reach the activity log: %+v", entries)
	}
	if message, _ := failure.Fields["error"].(string); !strings.Contains(message, "remote parse failed") {
		t.Fatalf("refresh failure fields = %+v", failure.Fields)
	}
	if !strings.Contains(output.String(), "remote parse failed") {
		t.Fatalf("refresh failure was not written to the application log file: %q", output.String())
	}
}

func findActivity(entries []control.ActivityLogEntry, match func(control.ActivityLogEntry) bool) *control.ActivityLogEntry {
	for index := range entries {
		if match(entries[index]) {
			return &entries[index]
		}
	}
	return nil
}
