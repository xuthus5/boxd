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

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("stderr is not available in GUI mode")
}
