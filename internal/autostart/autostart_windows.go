//go:build windows

package autostart

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	windowsRunKey = `Software\Microsoft\Windows\CurrentVersion\Run`
	windowsValue  = "BOXD"
)

type windowsManager struct {
	command string
}

func newManager(executable string) (Manager, error) {
	return &windowsManager{command: `"` + executable + `"`}, nil
}

func (m *windowsManager) Enabled() (bool, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, windowsRunKey, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("open startup registry key: %w", err)
	}
	defer key.Close()
	value, _, err := key.GetStringValue(windowsValue)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read startup registry value: %w", err)
	}
	return strings.TrimSpace(value) != "", nil
}

func (m *windowsManager) SetEnabled(enabled bool) error {
	if !enabled {
		key, err := registry.OpenKey(registry.CURRENT_USER, windowsRunKey, registry.QUERY_VALUE|registry.SET_VALUE)
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("open startup registry key: %w", err)
		}
		defer key.Close()
		if err := key.DeleteValue(windowsValue); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return fmt.Errorf("delete startup registry value: %w", err)
		}
		return nil
	}

	key, err := registry.OpenKey(registry.CURRENT_USER, windowsRunKey, registry.SET_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		key, _, err = registry.CreateKey(registry.CURRENT_USER, windowsRunKey, registry.SET_VALUE)
	}
	if err != nil {
		return fmt.Errorf("open startup registry key: %w", err)
	}
	defer key.Close()
	if err := key.SetStringValue(windowsValue, m.command); err != nil {
		return fmt.Errorf("write startup registry value: %w", err)
	}
	return nil
}
