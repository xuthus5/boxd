package releasenotes

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var requiredNames = []string{
	"boxd-linux-amd64.tar.gz",
	"boxd-linux-arm64.tar.gz",
	"boxd-linux-amd64",
	"boxd-linux-arm64",
	"boxd-desktop-1.2.3-linux-amd64.tar.gz",
	"boxd-desktop-1.2.3-linux-arm64.tar.gz",
	"boxd-desktop_1.2.3_amd64.deb",
	"boxd-desktop_1.2.3_arm64.deb",
	"boxd-desktop-1.2.3-1.x86_64.rpm",
	"boxd-desktop-1.2.3-1.aarch64.rpm",
	"boxd-desktop-1.2.3-linux-x86_64.AppImage",
	"boxd-desktop-1.2.3-linux-arm64.AppImage",
	"boxd-desktop-1.2.3-darwin-universal.tar.gz",
	"boxd-desktop-1.2.3.dmg",
	"boxd-desktop-1.2.3-windows-amd64.tar.gz",
	"boxd-desktop-setup-1.2.3-amd64.exe",
	"install.sh",
	"install.ps1",
	"SHA256SUMS",
	"update-linux-amd64.json",
	"update-linux-arm64.json",
	"update-windows-amd64.json",
	"update-darwin-universal.json",
}

func TestClassifyAsset(t *testing.T) {
	tests := []struct {
		name, category, platform, arch, kind string
		recommended                          bool
	}{
		{"boxd-desktop-setup-1.2.3-amd64.exe", CategoryWindows, "Windows", "amd64", KindWindowsInstaller, true},
		{"boxd-desktop-1.2.3-windows-amd64.tar.gz", CategoryWindows, "Windows", "amd64", KindWindowsArchive, true},
		{"boxd-desktop_1.2.3~rc.1_arm64.deb", CategoryLinux, "Linux", "arm64", KindLinuxDeb, true},
		{"boxd-desktop-1.2.3-1.x86_64.rpm", CategoryLinux, "Linux", "amd64", KindLinuxRPM, true},
		{"boxd-desktop-1.2.3-linux-x86_64.AppImage", CategoryLinux, "Linux", "amd64", KindLinuxAppImage, true},
		{"boxd-desktop-1.2.3-linux-arm64.tar.gz", CategoryLinux, "Linux", "arm64", KindLinuxArchive, true},
		{"boxd-desktop-1.2.3-darwin-universal.tar.gz", CategoryMacOS, "macOS", "universal", KindMacOSArchive, false},
		{"boxd-desktop-1.2.3.dmg", CategoryMacOS, "macOS", "universal", KindMacOSDMG, true},
		{"update-linux-arm64.json", CategoryUpdates, "Linux", "arm64", KindUpdateManifest, false},
		{"boxd-desktop-1.1.0-to-1.2.3-darwin-universal.delta", CategoryUpdates, "macOS", "universal", KindDeltaUpdate, false},
		{"boxd-linux-amd64.tar.gz", CategoryHeadless, "Linux", "amd64", KindServerArchive, true},
		{"SHA256SUMS", CategoryMetadata, "Any", "any", KindMyGoChecksums, false},
		{"install.sh", CategoryMetadata, "Any", "any", KindInstallScript, false},
		{"checksums.txt", CategoryMetadata, "Any", "any", KindChecksums, false},
		{"vendor-note.txt", CategoryOther, "Unknown", "any", KindOther, false},
	}
	for _, test := range tests {
		actual := ClassifyAsset(test.name)
		if actual.Category != test.category || actual.Platform != test.platform || actual.Arch != test.arch || actual.Kind != test.kind || actual.Recommended != test.recommended {
			t.Errorf("ClassifyAsset(%q) = %+v", test.name, actual)
		}
	}
}

func TestRenderStableReleaseNote(t *testing.T) {
	assets, release, _ := testCatalog(t, []string{"checksums.txt"})
	release.Body = "### Features\n\n- A useful feature"
	note, err := Render(release, assets, RenderOptions{Version: "v1.2.3", Channel: "stable", Commit: "abcdef123456", Published: "2026-11-30T12:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"# BOXD v1.2.3", "Windows 安装版", "Windows 便携版", "Debian / Ubuntu",
		"Fedora / RHEL", "Linux AppImage", "macOS 通用版",
		"boxd-desktop-setup-1.2.3-amd64.exe", "boxd-desktop-1.2.3.dmg",
		"docker pull ghcr.io/xuthus5/boxd:v1.2.3",
		"docker pull ghcr.io/xuthus5/boxd:latest", "A useful feature", "查看完整 SHA-256",
	} {
		if !strings.Contains(note, want) {
			t.Errorf("stable note does not contain %q", want)
		}
	}
	if strings.Contains(note, "nightly") {
		t.Error("stable note must not contain the nightly warning")
	}
}

func TestRenderNightlyEmptyChangelog(t *testing.T) {
	assets, release, _ := testCatalog(t, []string{"checksums.txt"})
	release.Body = ""
	release.Prerelease = true
	note, err := Render(release, assets, RenderOptions{Version: "v0.0.0-nightly.1", Channel: "nightly", Commit: "1234567890ab", Published: "2026-11-30T12:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"> [!WARNING]", "每个 Nightly 使用独立的版本标签", "本次发布没有提供额外的变更说明", "docker pull ghcr.io/xuthus5/boxd:nightly"} {
		if !strings.Contains(note, want) {
			t.Errorf("nightly note does not contain %q", want)
		}
	}
}

func TestPrereleaseDoesNotAdvertiseLatest(t *testing.T) {
	assets, release, _ := testCatalog(t, []string{"checksums.txt"})
	release.Prerelease = true
	note, err := Render(release, assets, RenderOptions{Version: "v1.3.0-rc.1", Channel: "stable"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(note, "boxd:latest") {
		t.Error("prerelease note must not advertise the latest tag")
	}
	if !strings.Contains(note, "预发布版本") {
		t.Error("prerelease note must label its stability")
	}
}

func TestUnknownAssetAppearsInOtherAndRequiredAssetFails(t *testing.T) {
	assets, _, _ := testCatalog(t, []string{"checksums.txt", "vendor-note.txt"})
	if assetsInCategory(assets, CategoryOther)[0].Name != "vendor-note.txt" {
		t.Fatal("unknown asset was not classified as Other")
	}
	if err := ValidateRequired(assets[2:], "stable"); err == nil {
		t.Fatal("ValidateRequired accepted an incomplete asset set")
	}
}

func TestValidateRequiredRejectsMissingUpdateManifest(t *testing.T) {
	assets, _, _ := testCatalog(t, []string{"checksums.txt"})
	filtered := make([]Asset, 0, len(assets)-1)
	for _, asset := range assets {
		if asset.Name != "update-darwin-universal.json" {
			filtered = append(filtered, asset)
		}
	}
	err := ValidateRequired(filtered, "stable")
	if err == nil || !strings.Contains(err.Error(), "macOS universal update manifest") {
		t.Fatalf("ValidateRequired error = %v, want missing macOS update manifest", err)
	}
}

func TestWriteMyGoChecksumsMergesDesktopAndDeltaAssets(t *testing.T) {
	delta := "boxd-desktop-1.1.0-to-1.2.3-linux-amd64.delta"
	_, _, assetsDir := testCatalog(t, []string{"checksums.txt", delta})
	out := filepath.Join(t.TempDir(), "SHA256SUMS")
	if err := WriteMyGoChecksums(out, assetsDir); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		"  boxd-desktop-1.2.3-linux-amd64.tar.gz\n",
		"  boxd-desktop_1.2.3_amd64.deb\n",
		"  boxd-desktop-setup-1.2.3-amd64.exe\n",
		"  boxd-desktop-1.2.3.dmg\n",
		"  install.sh\n",
		"  install.ps1\n",
		"  " + delta + "\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("SHA256SUMS does not contain %q", want)
		}
	}
	for _, unwanted := range []string{
		"  boxd-linux-amd64.tar.gz\n",
		"  update-linux-amd64.json\n",
		"  SHA256SUMS\n",
		"  checksums.txt\n",
	} {
		if strings.Contains(text, unwanted) {
			t.Errorf("SHA256SUMS unexpectedly contains %q", unwanted)
		}
	}
}

func TestManifestAndChecksums(t *testing.T) {
	assets, _, assetsDir := testCatalog(t, []string{"checksums.txt"})
	out := t.TempDir()
	manifestPath := filepath.Join(out, "boxd-manifest.json")
	if err := WriteManifest(manifestPath, assets, ManifestOptions{
		Repository: "xuthus5/boxd", Version: "v1.2.3", ReleaseTag: "v1.2.3", Commit: "abcdef123456",
		Channel: "stable", Published: "2026-11-30T12:00:00Z", Image: "ghcr.io/xuthus5/boxd",
	}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	distributable := 0
	for _, name := range requiredNames {
		if ClassifyAsset(name).Category != CategoryMetadata {
			distributable++
		}
	}
	if manifest.SchemaVersion != 2 || len(manifest.Assets) != distributable {
		t.Fatalf("unexpected manifest: %+v", manifest)
	}
	for _, asset := range manifest.Assets {
		if asset.Category == CategoryMetadata {
			t.Fatal("manifest must not publish checksum metadata as a distributable")
		}
	}
	checksumPath := filepath.Join(out, "checksums.txt")
	if err := WriteChecksums(checksumPath, assetsDir, assets, manifestPath); err != nil {
		t.Fatal(err)
	}
	checksums, err := os.ReadFile(checksumPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(checksums), "  boxd-manifest.json\n") || strings.Contains(string(checksums), "checksums.txt") {
		t.Fatalf("unexpected checksums file:\n%s", checksums)
	}
}

func testCatalog(t *testing.T, extra []string) ([]Asset, GitHubRelease, string) {
	t.Helper()
	dir := t.TempDir()
	names := append(append([]string{}, requiredNames...), extra...)
	release := GitHubRelease{TagName: "v1.2.3", Body: "changes"}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("content-"+name), 0o644); err != nil {
			t.Fatal(err)
		}
		release.Assets = append(release.Assets, GitHubAsset{
			Name: name, BrowserDownloadURL: "https://example.com/download/" + name, State: "uploaded",
		})
	}
	assets, err := BuildCatalog(release, dir)
	if err != nil {
		t.Fatal(err)
	}
	return assets, release, dir
}
