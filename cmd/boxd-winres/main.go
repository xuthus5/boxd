package main

import (
	"flag"
	"fmt"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
)

const (
	defaultIconPath = "resources/icon.png"
	defaultOutPath  = "cmd/boxd-desktop/rsrc_windows_amd64.syso"
	defaultICOPath  = "cmd/boxd-desktop/rsrc_windows_amd64.ico"
	defaultVersion  = "0.1.0-dev"
)

func main() {
	iconPath := flag.String("icon", defaultIconPath, "PNG icon to embed")
	outPath := flag.String("out", defaultOutPath, "COFF resource file to write")
	icoPath := flag.String("ico", defaultICOPath, "ICO file to generate for the Windows installer")
	archName := flag.String("arch", "amd64", "target architecture")
	appVersion := flag.String("version", defaultVersion, "application version")
	verifyPath := flag.String("verify", "", "verify an existing Windows executable instead")
	flag.Parse()

	var err error
	if *verifyPath != "" {
		err = verifyExecutable(*verifyPath)
	} else {
		var arch winres.Arch
		arch, err = parseArch(*archName)
		if err == nil {
			err = writeResourceFiles(*iconPath, *outPath, *icoPath, arch, *appVersion)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func writeResourceFiles(iconPath, outPath, icoPath string, arch winres.Arch, appVersion string) error {
	icon, err := loadIcon(iconPath)
	if err != nil {
		return err
	}
	resources, err := buildResourceSet(icon, appVersion)
	if err != nil {
		return err
	}
	if err := writeAtomically(outPath, func(writer io.Writer) error {
		return resources.WriteObject(writer, arch)
	}); err != nil {
		return fmt.Errorf("write Windows resources: %w", err)
	}
	if icoPath == "" {
		return nil
	}
	if err := writeAtomically(icoPath, icon.SaveICO); err != nil {
		return fmt.Errorf("write Windows installer icon: %w", err)
	}
	return nil
}

func loadIcon(path string) (*winres.Icon, error) {
	iconFile, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open PNG icon: %w", err)
	}
	defer iconFile.Close()

	sourceImage, err := png.Decode(iconFile)
	if err != nil {
		return nil, fmt.Errorf("decode PNG icon: %w", err)
	}
	icon, err := winres.NewIconFromResizedImage(sourceImage, nil)
	if err != nil {
		return nil, fmt.Errorf("build Windows icon: %w", err)
	}
	return icon, nil
}

func buildResourceSet(icon *winres.Icon, appVersion string) (*winres.ResourceSet, error) {
	resources := &winres.ResourceSet{}
	if err := resources.SetIcon(winres.ID(1), icon); err != nil {
		return nil, fmt.Errorf("add Windows icon resource: %w", err)
	}

	appVersion = strings.TrimPrefix(strings.TrimSpace(appVersion), "v")
	if appVersion == "" {
		appVersion = defaultVersion
	}
	info := version.Info{}
	for _, field := range []struct {
		key   string
		value string
	}{
		{version.ProductName, "BOXD"},
		{version.FileDescription, "BOXD desktop control plane"},
		{version.CompanyName, "BOXD"},
		{version.LegalCopyright, "Copyright (c) BOXD contributors"},
		{version.InternalName, "boxd-desktop"},
		{version.OriginalFilename, "boxd-desktop.exe"},
	} {
		if err := info.Set(version.LangDefault, field.key, field.value); err != nil {
			return nil, fmt.Errorf("set Windows version field %s: %w", field.key, err)
		}
	}
	info.SetFileVersion(appVersion)
	info.SetProductVersion(appVersion)
	resources.SetVersionInfo(info)
	return resources, nil
}

func writeAtomically(path string, write func(io.Writer) error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	output, err := os.CreateTemp(filepath.Dir(path), ".boxd-winres-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}
	tempPath := output.Name()
	defer os.Remove(tempPath)

	if err := write(output); err != nil {
		_ = output.Close()
		return err
	}
	if err := output.Close(); err != nil {
		return fmt.Errorf("close temporary file: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("replace output file: %w", err)
	}
	return nil
}

func verifyExecutable(path string) error {
	executable, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open Windows executable: %w", err)
	}
	defer executable.Close()

	resources, err := winres.LoadFromEXE(executable)
	if err != nil {
		return fmt.Errorf("load Windows executable resources: %w", err)
	}
	if _, err := resources.GetIcon(winres.ID(1)); err != nil {
		return fmt.Errorf("load embedded application icon: %w", err)
	}
	var versionBlocks int
	resources.WalkType(winres.RT_VERSION, func(winres.Identifier, uint16, []byte) bool {
		versionBlocks++
		return false
	})
	if versionBlocks == 0 {
		return fmt.Errorf("Windows executable has no version information")
	}
	fmt.Printf("%s: embedded icon and version information verified\n", path)
	return nil
}

func parseArch(name string) (winres.Arch, error) {
	switch name {
	case string(winres.ArchI386):
		return winres.ArchI386, nil
	case string(winres.ArchAMD64):
		return winres.ArchAMD64, nil
	case string(winres.ArchARM):
		return winres.ArchARM, nil
	case string(winres.ArchARM64):
		return winres.ArchARM64, nil
	default:
		return "", fmt.Errorf("unsupported Windows architecture %q", name)
	}
}
