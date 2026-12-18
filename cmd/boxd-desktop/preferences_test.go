package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	desktop "github.com/xuthus5/boxd/internal/adapters/inbound/mygo"
)

func TestDesktopPreferencesRoundTrip(t *testing.T) {
	directory := t.TempDir()
	missing, err := loadDesktopPreferences(directory)
	defaultGPU := defaultGPUAcceleration()
	if err != nil || missing.isDark() || missing.Theme != "light" || missing.CloseBehavior != desktop.CloseBehaviorMinimize || missing.LaunchAtLogin || missing.gpuAccelerationEnabled() != defaultGPU {
		t.Fatalf("missing preferences = %+v, %v", missing, err)
	}

	savedGPU := !defaultGPU
	preferencesToSave := desktopPreferences{
		Theme:         preferenceTheme(true),
		CloseBehavior: desktop.CloseBehaviorExit,
		LaunchAtLogin: true,
	}
	preferencesToSave.setGPUAcceleration(savedGPU)
	if err := saveDesktopPreferences(directory, preferencesToSave); err != nil {
		t.Fatalf("saveDesktopPreferences() error = %v", err)
	}
	preferences, err := loadDesktopPreferences(directory)
	if err != nil || !preferences.isDark() || preferences.Theme != "dark" || preferences.CloseBehavior != desktop.CloseBehaviorExit || !preferences.LaunchAtLogin || preferences.gpuAccelerationEnabled() != savedGPU {
		t.Fatalf("loaded preferences = %+v, %v", preferences, err)
	}
	info, err := os.Stat(filepath.Join(directory, desktopPreferencesFile))
	if err != nil {
		t.Fatalf("stat preferences: %v", err)
	}
	if runtime.GOOS != "windows" {
		if mode := info.Mode().Perm(); mode != 0o600 {
			t.Fatalf("preferences mode = %o, want 600", mode)
		}
	}
}

func TestDesktopPreferencesRejectMalformedFile(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, desktopPreferencesFile), []byte("{"), 0o600); err != nil {
		t.Fatalf("write malformed preferences: %v", err)
	}
	preferences, err := loadDesktopPreferences(directory)
	if err == nil || preferences.Theme != "light" || preferences.isDark() || preferences.CloseBehavior != desktop.CloseBehaviorMinimize || preferences.LaunchAtLogin || preferences.gpuAccelerationEnabled() != defaultGPUAcceleration() {
		t.Fatalf("malformed preferences = %+v, %v", preferences, err)
	}
}
