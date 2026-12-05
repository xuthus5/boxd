package filemanager

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// OpenDirectory opens an existing directory in the platform file manager.
func OpenDirectory(path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return errors.New("directory path is empty")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve directory: %w", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return fmt.Errorf("stat directory: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", abs)
	}
	return openDirectory(abs)
}
