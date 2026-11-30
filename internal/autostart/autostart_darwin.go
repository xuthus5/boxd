//go:build darwin

package autostart

import (
	"fmt"
	"os"
	"path/filepath"
)

func newManager(executable string) (Manager, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolve user home directory: %w", err)
	}
	path := filepath.Join(home, "Library", "LaunchAgents", launchAgentLabel+".plist")
	return newFileManager(path, darwinLaunchAgent(executable)), nil
}
