package main

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
)

func TestBestEffortWriterDoesNotBlockFileLogging(t *testing.T) {
	var file bytes.Buffer
	writer := io.MultiWriter(&file, bestEffortWriter{target: failingWriter{}})
	logger := slog.New(slog.NewTextHandler(writer, nil))
	logger.Info("application event", slog.String("action", "subscriptions.refresh"))
	if !strings.Contains(file.String(), "action=subscriptions.refresh") {
		t.Fatalf("file log = %q", file.String())
	}
}

func TestIsNightlyBuild(t *testing.T) {
	tests := map[string]bool{
		"0.0.0-nightly.12.1": true,
		"0.1.0":              false,
		"0.1.0-rc.1":         false,
		"0.1.0-dev":          false,
	}
	for version, want := range tests {
		if got := isNightlyBuild(version); got != want {
			t.Errorf("isNightlyBuild(%q) = %v, want %v", version, got, want)
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("stderr is not available in GUI mode")
}
