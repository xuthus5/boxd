//go:build windows

package autostart

import "testing"

func TestWindowsManagerQuotesExecutable(t *testing.T) {
	manager, err := newManager(`C:\Program Files\BOXD\boxd-desktop.exe`)
	if err != nil {
		t.Fatalf("newManager() error = %v", err)
	}
	windows, ok := manager.(*windowsManager)
	if !ok {
		t.Fatalf("manager type = %T, want *windowsManager", manager)
	}
	want := `"C:\Program Files\BOXD\boxd-desktop.exe"`
	if windows.command != want {
		t.Fatalf("startup command = %q, want %q", windows.command, want)
	}
}
