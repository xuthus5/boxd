// Package autostart manages login-time startup for the native desktop client.
package autostart

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ErrUnsupported is returned when login-time startup is unavailable.
var ErrUnsupported = errors.New("login-time startup is not supported on this platform")

// Manager reads and updates the operating system's per-user startup entry.
type Manager interface {
	Enabled() (bool, error)
	SetEnabled(enabled bool) error
}

// New creates a manager for the currently running executable.
func New() (Manager, error) {
	executable, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("resolve desktop executable: %w", err)
	}
	absolute, err := filepath.Abs(executable)
	if err != nil {
		return nil, fmt.Errorf("resolve absolute desktop executable: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(absolute); err == nil {
		absolute = resolved
	}
	absolute = strings.TrimSpace(absolute)
	if absolute == "" {
		return nil, fmt.Errorf("desktop executable path is empty")
	}
	return newManager(absolute)
}
