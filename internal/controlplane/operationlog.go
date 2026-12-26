package controlplane

import (
	"context"
	"errors"
	"log/slog"
	"sort"
	"sync/atomic"

	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/kernel"
)

// OperationLogger writes application-level events to the shared activity log
// shown by every host and, when configured, to the process logger on disk.
type OperationLogger struct {
	activity control.ActivityLogAPI
	logger   *slog.Logger
	minLevel atomic.Int32
}

func NewOperationLogger(activity control.ActivityLogAPI, logger *slog.Logger) *OperationLogger {
	result := &OperationLogger{activity: activity, logger: logger}
	result.minLevel.Store(int32(control.RuntimeLogLevelRank(control.DefaultRuntimeLogLevel)))
	return result
}

func (l *OperationLogger) SetMinLevel(level string) {
	if l == nil {
		return
	}
	l.minLevel.Store(int32(control.RuntimeLogLevelRank(control.NormalizeRuntimeLogLevel(level))))
}

func (l *OperationLogger) Info(ctx context.Context, source, message string, fields map[string]any) {
	l.log(ctx, "info", source, message, fields, nil)
}

func (l *OperationLogger) Error(ctx context.Context, source, message string, fields map[string]any, err error) {
	l.log(ctx, "error", source, message, fields, err)
}

func (l *OperationLogger) log(ctx context.Context, level, source, message string, fields map[string]any, err error) {
	if l == nil {
		return
	}
	if control.RuntimeLogLevelRank(level) < int(l.minLevel.Load()) {
		return
	}
	fields = cloneOperationFields(fields)
	if err != nil {
		if fields == nil {
			fields = make(map[string]any, 4)
		}
		fields["error"] = err.Error()
		var serviceErr *kernel.Error
		if errors.As(err, &serviceErr) {
			if serviceErr.Code != "" {
				fields["error_code"] = string(serviceErr.Code)
			}
			if serviceErr.Op != "" {
				fields["error_operation"] = serviceErr.Op
			}
			if serviceErr.Hint != "" {
				fields["hint"] = serviceErr.Hint
			}
		}
		message += ": " + err.Error()
	}
	if l.activity != nil {
		l.activity.Record(ctx, control.ActivityLogEntry{
			Level:   level,
			Source:  source,
			Message: message,
			Fields:  fields,
		})
	}
	if l.logger == nil {
		return
	}
	l.logger.Log(ctx, operationLevel(level), message, operationAttrs(fields)...)
}

func operationLevel(level string) slog.Level {
	switch level {
	case "error":
		return slog.LevelError
	case "warn", "warning":
		return slog.LevelWarn
	case "debug":
		return slog.LevelDebug
	default:
		return slog.LevelInfo
	}
}

func operationAttrs(fields map[string]any) []any {
	if len(fields) == 0 {
		return nil
	}
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	attrs := make([]any, 0, len(keys))
	for _, key := range keys {
		attrs = append(attrs, slog.Any(key, fields[key]))
	}
	return attrs
}

func cloneOperationFields(fields map[string]any) map[string]any {
	if len(fields) == 0 {
		return nil
	}
	result := make(map[string]any, len(fields))
	for key, value := range fields {
		result[key] = value
	}
	return result
}
