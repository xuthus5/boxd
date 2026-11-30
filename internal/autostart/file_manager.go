package autostart

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type fileManager struct {
	path    string
	content []byte
}

func newFileManager(path string, content []byte) Manager {
	return &fileManager{path: path, content: append([]byte(nil), content...)}
}

func (m *fileManager) Enabled() (bool, error) {
	info, err := os.Stat(m.path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("stat startup entry: %w", err)
	}
	return !info.IsDir(), nil
}

func (m *fileManager) SetEnabled(enabled bool) error {
	if !enabled {
		if err := os.Remove(m.path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove startup entry: %w", err)
		}
		return nil
	}

	directory := filepath.Dir(m.path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return fmt.Errorf("create startup directory: %w", err)
	}
	file, err := os.CreateTemp(directory, ".boxd-autostart-*.tmp")
	if err != nil {
		return fmt.Errorf("create startup entry: %w", err)
	}
	temporaryPath := file.Name()
	defer os.Remove(temporaryPath)
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return fmt.Errorf("secure startup entry: %w", err)
	}
	if _, err := file.Write(m.content); err != nil {
		_ = file.Close()
		return fmt.Errorf("write startup entry: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close startup entry: %w", err)
	}
	if err := os.Rename(temporaryPath, m.path); err != nil {
		// Windows cannot rename over an existing file, so retry after removing it.
		if removeErr := os.Remove(m.path); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			return fmt.Errorf("replace startup entry: %w", err)
		}
		if retryErr := os.Rename(temporaryPath, m.path); retryErr != nil {
			return fmt.Errorf("replace startup entry: %w", retryErr)
		}
	}
	return nil
}
