package controlplane_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/internal/controlplane"
	"github.com/xuthus5/boxd/internal/kernel/fake"
	"github.com/xuthus5/boxd/internal/kernel/manager"
	"github.com/xuthus5/boxd/internal/kernel/memstore"
	"github.com/xuthus5/boxd/kernel"
)

func TestRuntimeLogLevelSettingReconfiguresKernelAndActivityCollection(t *testing.T) {
	ctx := context.Background()
	store := &memstore.ConfigStore{}
	kernelManager, err := manager.New(ctx, manager.Options{Factory: fake.NewFactory(), Store: store})
	if err != nil {
		t.Fatalf("manager.New() error = %v", err)
	}
	t.Cleanup(func() { _ = kernelManager.Close() })

	compiler := &runtimeLogLevelCompiler{}
	profileService := controlplane.NewProfileService(kernelManager, newMemoryProfiles(), compiler)
	application := controlplane.NewWithDependencies(
		kernelManager,
		store,
		newMemorySettings(),
		profileService,
		controlplane.Dependencies{},
	)
	if _, err := application.Setup().EnsureDefaults(ctx); err != nil {
		t.Fatalf("EnsureDefaults() error = %v", err)
	}
	if got := compiler.last(); got != control.RuntimeLogLevelInfo {
		t.Fatalf("default compiled log level = %q, want info", got)
	}

	compiler.fail.Store(true)
	if _, err := application.Settings().Set(ctx, control.SettingRuntimeLogLevel, control.RuntimeLogLevelDebug); err == nil {
		t.Fatal("setting runtime log level succeeded while config apply failed")
	}
	setting, found, err := application.Settings().Get(ctx, control.SettingRuntimeLogLevel)
	if err != nil || !found || setting.Value != control.DefaultRuntimeLogLevel {
		t.Fatalf("rolled back setting = %+v, found=%v, err=%v", setting, found, err)
	}
	if entry := application.ActivityLogs().Record(ctx, control.ActivityLogEntry{Level: control.RuntimeLogLevelDebug, Source: "test", Message: "before"}); entry.ID != 0 {
		t.Fatalf("debug log entered activity buffer before threshold changed: %+v", entry)
	}

	compiler.fail.Store(false)
	if _, err := application.Settings().Set(ctx, control.SettingRuntimeLogLevel, "DEBUG"); err != nil {
		t.Fatalf("set debug log level: %v", err)
	}
	if got := compiler.last(); got != control.RuntimeLogLevelDebug {
		t.Fatalf("compiled log level = %q, want debug", got)
	}
	document, err := kernelManager.ReadConfig(ctx)
	if err != nil {
		t.Fatalf("ReadConfig() error = %v", err)
	}
	var compiled map[string]any
	if err := json.Unmarshal(document.Body, &compiled); err != nil {
		t.Fatalf("compiled document is not JSON: %v", err)
	}
	if got := compiled["log"].(map[string]any)["level"]; got != control.RuntimeLogLevelDebug {
		t.Fatalf("persisted kernel log level = %v, want debug", got)
	}
	if entry := application.ActivityLogs().Record(ctx, control.ActivityLogEntry{Level: control.RuntimeLogLevelDebug, Source: "test", Message: "kept"}); entry.ID == 0 {
		t.Fatal("debug log was filtered at DEBUG collection level")
	}

	if _, err := application.Settings().Set(ctx, control.SettingRuntimeLogLevel, control.RuntimeLogLevelWarn); err != nil {
		t.Fatalf("set warn log level: %v", err)
	}
	if entry := application.ActivityLogs().Record(ctx, control.ActivityLogEntry{Level: control.RuntimeLogLevelInfo, Source: "test", Message: "dropped"}); entry.ID != 0 {
		t.Fatalf("info log was collected at WARN level: %+v", entry)
	}
	if entry := application.ActivityLogs().Record(ctx, control.ActivityLogEntry{Level: control.RuntimeLogLevelError, Source: "test", Message: "kept"}); entry.ID == 0 {
		t.Fatal("error log was filtered at WARN collection level")
	}

	if _, err := application.Settings().Set(ctx, control.SettingRuntimeLogLevel, "verbose"); err == nil {
		t.Fatal("invalid runtime log level was accepted")
	} else {
		var serviceErr *kernel.Error
		if !errors.As(err, &serviceErr) || serviceErr.Code != kernel.ErrCodeInvalidConfig {
			t.Fatalf("invalid log level error = %v", err)
		}
	}
}

type runtimeLogLevelCompiler struct {
	fail   atomic.Bool
	mu     sync.Mutex
	levels []string
}

func (c *runtimeLogLevelCompiler) Compile(ctx context.Context, _ control.DesiredState) (kernel.ConfigDocument, error) {
	level := control.RuntimeLogLevel(ctx)
	c.mu.Lock()
	c.levels = append(c.levels, level)
	c.mu.Unlock()
	if c.fail.Load() {
		return kernel.ConfigDocument{}, kernel.NewError(kernel.ErrCodeInvalidConfig, "test.compile", "forced compile failure")
	}
	body, _ := json.Marshal(map[string]any{"log": map[string]any{"level": level}})
	return kernel.ConfigDocument{Format: "json", Body: body, Revision: "log-" + level}, nil
}

func (c *runtimeLogLevelCompiler) last() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.levels) == 0 {
		return ""
	}
	return c.levels[len(c.levels)-1]
}
