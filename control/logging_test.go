package control

import (
	"context"
	"testing"
)

func TestRuntimeLogLevelNormalizationAndRanking(t *testing.T) {
	tests := []struct {
		input      string
		normalized string
		valid      bool
		rank       int
	}{
		{input: "trace", normalized: RuntimeLogLevelTrace, valid: true, rank: 0},
		{input: " DEBUG ", normalized: RuntimeLogLevelDebug, valid: true, rank: 1},
		{input: "info", normalized: RuntimeLogLevelInfo, valid: true, rank: 2},
		{input: "warning", normalized: RuntimeLogLevelWarn, valid: true, rank: 3},
		{input: "ERROR", normalized: RuntimeLogLevelError, valid: true, rank: 4},
		{input: "fatal", normalized: DefaultRuntimeLogLevel, valid: false, rank: 4},
		{input: "verbose", normalized: DefaultRuntimeLogLevel, valid: false, rank: 2},
	}
	for _, test := range tests {
		if got := NormalizeRuntimeLogLevel(test.input); got != test.normalized {
			t.Errorf("NormalizeRuntimeLogLevel(%q) = %q, want %q", test.input, got, test.normalized)
		}
		if got := ValidRuntimeLogLevel(test.input); got != test.valid {
			t.Errorf("ValidRuntimeLogLevel(%q) = %v, want %v", test.input, got, test.valid)
		}
		if got := RuntimeLogLevelRank(test.input); got != test.rank {
			t.Errorf("RuntimeLogLevelRank(%q) = %d, want %d", test.input, got, test.rank)
		}
	}
	if !RuntimeLogLevelAllows("info", "warn") || RuntimeLogLevelAllows("warn", "info") {
		t.Fatal("runtime log level threshold comparison is incorrect")
	}
}

func TestRuntimeLogLevelContextDefaultsToInfo(t *testing.T) {
	if got := RuntimeLogLevel(context.Background()); got != RuntimeLogLevelInfo {
		t.Fatalf("default runtime log level = %q, want info", got)
	}
	ctx := WithRuntimeLogLevel(context.Background(), "DEBUG")
	if got := RuntimeLogLevel(ctx); got != RuntimeLogLevelDebug {
		t.Fatalf("runtime log level from context = %q, want debug", got)
	}
}
