package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tc-hib/winres"
)

func TestBuildResourceSetIncludesIconAndVersionInfo(t *testing.T) {
	icon, err := loadIcon(filepath.Join("..", "..", "resources", "icon.png"))
	if err != nil {
		t.Fatalf("load icon: %v", err)
	}
	resources, err := buildResourceSet(icon, "1.2.3-beta.1")
	if err != nil {
		t.Fatalf("build resource set: %v", err)
	}
	var iconGroups, versionBlocks int
	resources.Walk(func(typeID, _ winres.Identifier, _ uint16, _ []byte) bool {
		switch typeID {
		case winres.RT_GROUP_ICON:
			iconGroups++
		case winres.RT_VERSION:
			versionBlocks++
		}
		return true
	})
	if iconGroups != 1 {
		t.Fatalf("icon groups = %d, want 1", iconGroups)
	}
	if versionBlocks != 1 {
		t.Fatalf("version blocks = %d, want 1", versionBlocks)
	}
}

func TestWriteResourceFiles(t *testing.T) {
	dir := t.TempDir()
	resourcePath := filepath.Join(dir, "rsrc_windows_amd64.syso")
	iconPath := filepath.Join(dir, "boxd-desktop.ico")
	if err := writeResourceFiles(filepath.Join("..", "..", "resources", "icon.png"), resourcePath, iconPath, winres.ArchAMD64, "1.2.3"); err != nil {
		t.Fatalf("write resource files: %v", err)
	}
	for _, path := range []string{resourcePath, iconPath} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat %s: %v", path, err)
		}
		if info.Size() == 0 {
			t.Fatalf("%s is empty", path)
		}
	}
	icoFile, err := os.Open(iconPath)
	if err != nil {
		t.Fatalf("open generated ICO: %v", err)
	}
	defer icoFile.Close()
	if _, err := winres.LoadICO(icoFile); err != nil {
		t.Fatalf("load generated ICO: %v", err)
	}
}
