package autostart

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileManagerLifecycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "boxd-autostart")
	manager := newFileManager(path, []byte("start BOXD\n"))

	enabled, err := manager.Enabled()
	if err != nil || enabled {
		t.Fatalf("Enabled() = %v, %v; want false, nil", enabled, err)
	}
	if err := manager.SetEnabled(true); err != nil {
		t.Fatalf("SetEnabled(true) error = %v", err)
	}
	enabled, err = manager.Enabled()
	if err != nil || !enabled {
		t.Fatalf("Enabled() = %v, %v; want true, nil", enabled, err)
	}
	body, err := os.ReadFile(path)
	if err != nil || string(body) != "start BOXD\n" {
		t.Fatalf("startup entry = %q, %v", body, err)
	}

	// Rewriting an existing entry must work on every supported platform.
	if err := manager.SetEnabled(true); err != nil {
		t.Fatalf("SetEnabled(true) replacement error = %v", err)
	}
	if err := manager.SetEnabled(false); err != nil {
		t.Fatalf("SetEnabled(false) error = %v", err)
	}
	enabled, err = manager.Enabled()
	if err != nil || enabled {
		t.Fatalf("Enabled() = %v, %v; want false, nil", enabled, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("startup entry still exists: %v", err)
	}
	if err := manager.SetEnabled(false); err != nil {
		t.Fatalf("SetEnabled(false) when absent error = %v", err)
	}
}
