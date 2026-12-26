package control

import (
	"context"
	"strings"
)

const (
	SettingRuntimeLogLevel = "runtime-log-level"

	DefaultRuntimeLogLevel = "info"
	RuntimeLogLevelTrace   = "trace"
	RuntimeLogLevelDebug   = "debug"
	RuntimeLogLevelInfo    = "info"
	RuntimeLogLevelWarn    = "warn"
	RuntimeLogLevelError   = "error"
)

type runtimeLogLevelContextKey struct{}

func canonicalRuntimeLogLevel(value string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case RuntimeLogLevelTrace:
		return RuntimeLogLevelTrace, true
	case RuntimeLogLevelDebug:
		return RuntimeLogLevelDebug, true
	case RuntimeLogLevelInfo:
		return RuntimeLogLevelInfo, true
	case RuntimeLogLevelWarn, "warning":
		return RuntimeLogLevelWarn, true
	case RuntimeLogLevelError:
		return RuntimeLogLevelError, true
	default:
		return "", false
	}
}

func ValidRuntimeLogLevel(value string) bool {
	_, valid := canonicalRuntimeLogLevel(value)
	return valid
}

func NormalizeRuntimeLogLevel(value string) string {
	if normalized, valid := canonicalRuntimeLogLevel(value); valid {
		return normalized
	}
	return DefaultRuntimeLogLevel
}

func RuntimeLogLevelRank(level string) int {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case RuntimeLogLevelTrace:
		return 0
	case RuntimeLogLevelDebug:
		return 1
	case RuntimeLogLevelInfo, "":
		return 2
	case RuntimeLogLevelWarn, "warning":
		return 3
	case RuntimeLogLevelError, "fatal", "panic":
		return 4
	default:
		return 2
	}
}

func RuntimeLogLevelAllows(minimum, level string) bool {
	return RuntimeLogLevelRank(level) >= RuntimeLogLevelRank(NormalizeRuntimeLogLevel(minimum))
}

func WithRuntimeLogLevel(ctx context.Context, level string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, runtimeLogLevelContextKey{}, NormalizeRuntimeLogLevel(level))
}

func RuntimeLogLevel(ctx context.Context) string {
	if ctx != nil {
		if level, ok := ctx.Value(runtimeLogLevelContextKey{}).(string); ok {
			return NormalizeRuntimeLogLevel(level)
		}
	}
	return DefaultRuntimeLogLevel
}
