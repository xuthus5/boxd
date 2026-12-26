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

func TestOperationLoggerRespectsMinimumCollectionLevel(t *testing.T) {
	ctx := context.Background()
	var output bytes.Buffer
	activity := controlplane.NewActivityService(10)
	logger := controlplane.NewOperationLogger(activity, slog.New(slog.NewTextHandler(&output, nil)))
	logger.SetMinLevel(control.RuntimeLogLevelWarn)

	logger.Info(ctx, "test", "info filtered", nil)
	if len(activity.Recent(10)) != 0 || output.Len() != 0 {
		t.Fatalf("info log passed WARN threshold: activity=%+v output=%q", activity.Recent(10), output.String())
	}
	logger.Error(ctx, "test", "error kept", nil, errors.New("failure"))
	entries := activity.Recent(10)
	if len(entries) != 1 || entries[0].Level != control.RuntimeLogLevelError {
		t.Fatalf("activity entries = %+v, want one error", entries)
	}
	if !strings.Contains(output.String(), "error kept: failure") {
		t.Fatalf("process logger output = %q, want error", output.String())
	}
}
