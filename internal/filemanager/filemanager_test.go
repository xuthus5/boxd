package filemanager

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenDirectoryRejectsEmptyPath(t *testing.T) {
	if err := OpenDirectory("  "); err == nil {
		t.Fatal("OpenDirectory() accepted an empty path")
	}
}

func TestOpenDirectoryRejectsFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "boxd.sqlite")
	if err := os.WriteFile(path, []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := OpenDirectory(path); err == nil {
		t.Fatal("OpenDirectory() accepted a file")
	}
}
