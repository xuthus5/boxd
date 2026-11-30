//go:build linux

package autostart

import (
	"fmt"
	"os"
	"path/filepath"
)

func newManager(executable string) (Manager, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("resolve user config directory: %w", err)
	}
	path := filepath.Join(configDir, "autostart", "boxd-desktop.desktop")
	return newFileManager(path, linuxDesktopEntry(executable)), nil
}
