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
	CategoryUpdates  = "Signed Updates"
	CategoryMetadata = "Checksums & Metadata"
	CategoryOther    = "Other"
)

const (
	KindServerArchive    = "Server archive"
	KindServerBinary     = "Server binary"
	KindLinuxArchive     = "Linux archive"
	KindLinuxDeb         = "Debian / Ubuntu package"
	KindLinuxRPM         = "Fedora / RHEL package"
	KindLinuxAppImage    = "AppImage"
	KindWindowsInstaller = "Windows installer"
	KindWindowsArchive   = "Windows portable archive"
	KindMacOSDMG         = "macOS disk image"
	KindMacOSArchive     = "macOS update archive"
	KindUpdateManifest   = "Signed update manifest"
	KindDeltaUpdate      = "Signed delta update"
	KindChecksums        = "SHA-256 checksums"
	KindMyGoChecksums    = "MyGo SHA256SUMS"
	KindInstallScript    = "Install script"
	KindReleaseManifest  = "Release manifest"
	KindSBOM             = "Software bill of materials"
	KindOther            = "Other"
)

var (
	archPattern   = regexp.MustCompile(`(?:^|[-_.])(amd64|arm64|x86_64|aarch64)(?:[-_.]|$)`)
	targetPattern = regexp.MustCompile(`(linux|windows|darwin)-(amd64|arm64|universal)(?:\.|$)`)
)

func ClassifyAsset(name string) Asset {
	lower := strings.ToLower(filepath.Base(name))
	arch := ""
	if match := archPattern.FindStringSubmatch(lower); len(match) == 2 {
		arch = normalizeArch(match[1])
	}

	asset := Asset{Name: name, Arch: arch, Category: CategoryOther, Platform: "Unknown", Kind: KindOther}
	switch {
	case lower == "sha256sums":
		asset.Category = CategoryMetadata
		asset.Platform = "Any"
		asset.Arch = "any"
		asset.Kind = KindMyGoChecksums
	case lower == "checksums.txt":
		asset.Category = CategoryMetadata
		asset.Platform = "Any"
		asset.Arch = "any"
		asset.Kind = KindChecksums
	case lower == "boxd-manifest.json":
		asset.Category = CategoryMetadata
		asset.Platform = "Any"
		asset.Arch = "any"
		asset.Kind = KindReleaseManifest
	case strings.HasSuffix(lower, ".sbom"):
		asset.Category = CategoryMetadata
		asset.Platform = "Any"
		asset.Arch = "any"
		asset.Kind = KindSBOM
	case lower == "install.sh" || lower == "install.ps1":
		asset.Category = CategoryMetadata
		asset.Platform = "Any"
		asset.Arch = "any"
		asset.Kind = KindInstallScript
	case strings.HasPrefix(lower, "update-") && strings.HasSuffix(lower, ".json"):
		platform, targetArch, ok := parseTarget(lower)
		if ok {
			asset.Category = CategoryUpdates
			asset.Platform = platform
			asset.Arch = targetArch
			asset.Kind = KindUpdateManifest
		}
	case strings.HasSuffix(lower, ".delta"):
		platform, targetArch, ok := parseTarget(lower)
		if ok {
			asset.Category = CategoryUpdates
			asset.Platform = platform
			asset.Arch = targetArch
			asset.Kind = KindDeltaUpdate
		}
	case strings.HasPrefix(lower, "boxd-desktop-setup-") && strings.HasSuffix(lower, ".exe"):
		asset.Category = CategoryWindows
		asset.Platform = "Windows"
		asset.Kind = KindWindowsInstaller
		asset.Recommended = true
	case strings.HasPrefix(lower, "boxd-desktop_") && strings.HasSuffix(lower, ".deb"):
		asset.Category = CategoryLinux
		asset.Platform = "Linux"
		asset.Kind = KindLinuxDeb
		asset.Recommended = true
	case strings.HasPrefix(lower, "boxd-desktop-") && strings.HasSuffix(lower, ".rpm"):
		asset.Category = CategoryLinux
		asset.Platform = "Linux"
		asset.Kind = KindLinuxRPM
		asset.Recommended = true
	case strings.HasPrefix(lower, "boxd-desktop-") && strings.Contains(lower, "-linux-") && strings.HasSuffix(lower, ".appimage"):
		asset.Category = CategoryLinux
		asset.Platform = "Linux"
		asset.Kind = KindLinuxAppImage
		asset.Recommended = true
	case strings.HasPrefix(lower, "boxd-desktop-") && strings.HasSuffix(lower, ".dmg"):
		asset.Category = CategoryMacOS
		asset.Platform = "macOS"
		if asset.Arch == "" {
			asset.Arch = "universal"
		}
		asset.Kind = KindMacOSDMG
		asset.Recommended = true
	case strings.HasPrefix(lower, "boxd-desktop-") && strings.HasSuffix(lower, ".tar.gz"):
		if platform, targetArch, ok := parseTarget(lower); ok {
			asset.Platform = platform
			asset.Arch = targetArch
			switch platform {
			case "Linux":
				asset.Category = CategoryLinux
				asset.Kind = KindLinuxArchive
				asset.Recommended = true
			case "Windows":
				asset.Category = CategoryWindows
				asset.Kind = KindWindowsArchive
				asset.Recommended = true
			case "macOS":
				asset.Category = CategoryMacOS
				asset.Kind = KindMacOSArchive
			}
		}
	case strings.HasPrefix(lower, "boxd-linux-"):
		asset.Category = CategoryHeadless
		asset.Platform = "Linux"
		if strings.HasSuffix(lower, ".tar.gz") {
			asset.Kind = KindServerArchive
			asset.Recommended = true
		} else {
			asset.Kind = KindServerBinary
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
		CategoryUpdates:  4,
		CategoryMetadata: 5,
		CategoryOther:    6,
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
	requiredNames := []string{
		"boxd-linux-amd64.tar.gz",
		"boxd-linux-arm64.tar.gz",
		"boxd-linux-amd64",
		"boxd-linux-arm64",
		"install.sh",
		"install.ps1",
		"SHA256SUMS",
	}
	byName := make(map[string]Asset, len(assets))
	for _, asset := range assets {
		byName[asset.Name] = asset
	}
	for _, name := range requiredNames {
		asset, ok := byName[name]
		if !ok {
			return fmt.Errorf("%s release is missing required asset %s", channel, name)
		}
		if err := validateRequiredAsset(asset); err != nil {
			return err
		}
	}

	requiredMatches := []struct {
		label string
		match func(Asset) bool
	}{
		{"Linux amd64 archive", desktopAsset(CategoryLinux, KindLinuxArchive, "amd64")},
		{"Linux arm64 archive", desktopAsset(CategoryLinux, KindLinuxArchive, "arm64")},
		{"Linux amd64 Debian package", desktopAsset(CategoryLinux, KindLinuxDeb, "amd64")},
		{"Linux arm64 Debian package", desktopAsset(CategoryLinux, KindLinuxDeb, "arm64")},
		{"Linux amd64 RPM package", desktopAsset(CategoryLinux, KindLinuxRPM, "amd64")},
		{"Linux arm64 RPM package", desktopAsset(CategoryLinux, KindLinuxRPM, "arm64")},
		{"Linux amd64 AppImage", desktopAsset(CategoryLinux, KindLinuxAppImage, "amd64")},
		{"Linux arm64 AppImage", desktopAsset(CategoryLinux, KindLinuxAppImage, "arm64")},
		{"Linux amd64 update manifest", desktopAsset(CategoryUpdates, KindUpdateManifest, "amd64", "Linux")},
		{"Linux arm64 update manifest", desktopAsset(CategoryUpdates, KindUpdateManifest, "arm64", "Linux")},
		{"Windows amd64 installer", desktopAsset(CategoryWindows, KindWindowsInstaller, "amd64")},
		{"Windows amd64 archive", desktopAsset(CategoryWindows, KindWindowsArchive, "amd64")},
		{"Windows amd64 update manifest", desktopAsset(CategoryUpdates, KindUpdateManifest, "amd64", "Windows")},
		{"macOS universal disk image", desktopAsset(CategoryMacOS, KindMacOSDMG, "universal")},
		{"macOS universal archive", desktopAsset(CategoryMacOS, KindMacOSArchive, "universal")},
		{"macOS universal update manifest", desktopAsset(CategoryUpdates, KindUpdateManifest, "universal", "macOS")},
	}
	for _, requirement := range requiredMatches {
		found := false
		for _, asset := range assets {
			if !requirement.match(asset) {
				continue
			}
			if err := validateRequiredAsset(asset); err != nil {
				return err
			}
			found = true
			break
		}
		if !found {
			return fmt.Errorf("%s release is missing required asset %s", channel, requirement.label)
		}
	}
	return nil
}

func normalizeArch(arch string) string {
	switch arch {
	case "x86_64":
		return "amd64"
	case "aarch64":
		return "arm64"
	default:
		return arch
	}
}

func parseTarget(lower string) (platform, arch string, ok bool) {
	match := targetPattern.FindStringSubmatch(lower)
	if len(match) != 3 {
		return "", "", false
	}
	switch match[1] {
	case "linux":
		platform = "Linux"
	case "windows":
		platform = "Windows"
	case "darwin":
		platform = "macOS"
	}
	return platform, match[2], true
}

func desktopAsset(category, kind, arch string, platforms ...string) func(Asset) bool {
	return func(asset Asset) bool {
		if asset.Category != category || asset.Kind != kind || asset.Arch != arch {
			return false
		}
		if len(platforms) == 0 {
			return true
		}
		for _, platform := range platforms {
			if asset.Platform == platform {
				return true
			}
		}
		return false
	}
}

func validateRequiredAsset(asset Asset) error {
	if asset.Size <= 0 {
		return fmt.Errorf("release asset %s is empty", asset.Name)
	}
	if len(asset.SHA256) != 64 {
		return fmt.Errorf("release asset %s has an invalid SHA-256", asset.Name)
	}
	return nil
}
