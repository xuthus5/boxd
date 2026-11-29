package releasenotes

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	CategoryHeadless = "Web / Headless"
	CategoryWindows  = "Desktop Windows"
	CategoryLinux    = "Desktop Linux"
	CategoryMacOS    = "Desktop macOS"
	CategoryMetadata = "Checksums & Metadata"
	CategoryOther    = "Other"
)

var archPattern = regexp.MustCompile(`(?:^|-)(amd64|arm64)(?:-|\.|$)`)

func ClassifyAsset(name string) Asset {
	lower := strings.ToLower(filepath.Base(name))
	arch := ""
	if match := archPattern.FindStringSubmatch(lower); len(match) == 2 {
		arch = match[1]
	}

	asset := Asset{Name: name, Arch: arch, Category: CategoryOther, Platform: "Unknown", Kind: "Other"}
	switch {
	case lower == "checksums.txt":
		asset.Category = CategoryMetadata
		asset.Platform = "Any"
		asset.Arch = "any"
		asset.Kind = "SHA-256 checksums"
	case lower == "boxd-manifest.json":
		asset.Category = CategoryMetadata
		asset.Platform = "Any"
		asset.Arch = "any"
		asset.Kind = "Release manifest"
	case strings.HasSuffix(lower, ".sbom"):
		asset.Category = CategoryMetadata
		asset.Platform = "Any"
		asset.Arch = "any"
		asset.Kind = "Software bill of materials"
	case strings.HasPrefix(lower, "boxd-desktop-windows-"):
		asset.Category = CategoryWindows
		asset.Platform = "Windows"
		switch {
		case strings.HasSuffix(lower, "-setup.exe"):
			asset.Kind = "Installer"
			asset.Recommended = true
		case strings.HasSuffix(lower, "-portable.zip"):
			asset.Kind = "Portable ZIP"
			asset.Recommended = true
		case strings.HasSuffix(lower, ".exe"):
			asset.Kind = "Binary"
		}
	case strings.HasPrefix(lower, "boxd-desktop-linux-"):
		asset.Category = CategoryLinux
		asset.Platform = "Linux"
		switch {
		case strings.HasSuffix(lower, ".deb"):
			asset.Kind = "Debian / Ubuntu package"
			asset.Recommended = true
		case strings.HasSuffix(lower, ".rpm"):
			asset.Kind = "Fedora / RHEL package"
			asset.Recommended = true
		default:
			asset.Kind = "Binary"
		}
	case strings.HasPrefix(lower, "boxd-desktop-darwin-"):
		asset.Category = CategoryMacOS
		asset.Platform = "macOS"
		asset.Kind = "Binary"
		asset.Recommended = true
	case strings.HasPrefix(lower, "boxd-linux-"):
		asset.Category = CategoryHeadless
		asset.Platform = "Linux"
		if strings.HasSuffix(lower, ".tar.gz") {
			asset.Kind = "Server archive"
			asset.Recommended = true
		} else {
			asset.Kind = "Server binary"
		}
	}
	if asset.Arch == "" {
		asset.Arch = "any"
	}
	return asset
}

func SortAssets(assets []Asset) {
	categoryOrder := map[string]int{
		CategoryHeadless: 0,
		CategoryWindows:  1,
		CategoryLinux:    2,
		CategoryMacOS:    3,
		CategoryMetadata: 4,
		CategoryOther:    5,
	}
	sort.SliceStable(assets, func(i, j int) bool {
		left, right := categoryOrder[assets[i].Category], categoryOrder[assets[j].Category]
		if left != right {
			return left < right
		}
		if assets[i].Platform != assets[j].Platform {
			return assets[i].Platform < assets[j].Platform
		}
		if assets[i].Arch != assets[j].Arch {
			return assets[i].Arch < assets[j].Arch
		}
		return assets[i].Name < assets[j].Name
	})
}

func ValidateRequired(assets []Asset, channel string) error {
	required := []string{
		"boxd-linux-amd64.tar.gz",
		"boxd-linux-arm64.tar.gz",
		"boxd-desktop-linux-amd64.deb",
		"boxd-desktop-linux-arm64.deb",
		"boxd-desktop-linux-amd64.rpm",
		"boxd-desktop-linux-arm64.rpm",
		"boxd-desktop-darwin-amd64",
		"boxd-desktop-darwin-arm64",
		"boxd-desktop-windows-amd64-setup.exe",
		"boxd-desktop-windows-amd64-portable.zip",
		"boxd-desktop-windows-amd64.exe",
	}
	byName := make(map[string]Asset, len(assets))
	for _, asset := range assets {
		byName[asset.Name] = asset
	}
	for _, name := range required {
		asset, ok := byName[name]
		if !ok {
			return fmt.Errorf("%s release is missing required asset %s", channel, name)
		}
		if asset.Size <= 0 {
			return fmt.Errorf("release asset %s is empty", name)
		}
		if len(asset.SHA256) != 64 {
			return fmt.Errorf("release asset %s has an invalid SHA-256", name)
		}
	}
	if channel == "stable" {
		for _, name := range []string{"boxd-linux-amd64", "boxd-linux-arm64"} {
			if asset, ok := byName[name]; !ok || asset.Size <= 0 {
				return fmt.Errorf("stable release is missing required asset %s", name)
			}
		}
	}
	return nil
}
