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
	"boxd-desktop-linux-amd64",
	"boxd-desktop-linux-arm64",
	"boxd-desktop-linux-amd64.deb",
	"boxd-desktop-linux-arm64.deb",
	"boxd-desktop-linux-amd64.rpm",
	"boxd-desktop-linux-arm64.rpm",
	"boxd-desktop-darwin-amd64",
	"boxd-desktop-darwin-arm64",
	"boxd-desktop-windows-amd64.exe",
	"boxd-desktop-windows-amd64-portable.zip",
	"boxd-desktop-windows-amd64-setup.exe",
}

func TestClassifyAsset(t *testing.T) {
	tests := []struct {
		name, category, platform, arch, kind string
		recommended                          bool
	}{
		{"boxd-desktop-windows-amd64-setup.exe", CategoryWindows, "Windows", "amd64", "Installer", true},
		{"boxd-desktop-windows-amd64-portable.zip", CategoryWindows, "Windows", "amd64", "Portable ZIP", true},
		{"boxd-desktop-linux-arm64.deb", CategoryLinux, "Linux", "arm64", "Debian / Ubuntu package", true},
		{"boxd-desktop-linux-amd64.rpm", CategoryLinux, "Linux", "amd64", "Fedora / RHEL package", true},
		{"boxd-desktop-darwin-arm64", CategoryMacOS, "macOS", "arm64", "Binary", true},
		{"boxd-linux-amd64.tar.gz", CategoryHeadless, "Linux", "amd64", "Server archive", true},
		{"checksums.txt", CategoryMetadata, "Any", "any", "SHA-256 checksums", false},
		{"vendor-note.txt", CategoryOther, "Unknown", "any", "Other", false},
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
		"# BOXD v1.2.3", "Windows 安装版", "Windows 绿色版", "Debian / Ubuntu",
		"Fedora / RHEL", "macOS Apple Silicon", "docker pull ghcr.io/xuthus5/boxd:v1.2.3",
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
	note, err := Render(release, assets, RenderOptions{Version: "nightly", Channel: "nightly", Commit: "1234567890ab", Published: "2026-11-30T12:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"> [!WARNING]", "不建议用于生产环境", "本次发布没有提供额外的变更说明", "docker pull ghcr.io/xuthus5/boxd:nightly"} {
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
	if err := ValidateRequired(assets[1:], "stable"); err == nil {
		t.Fatal("ValidateRequired accepted an incomplete asset set")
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
	if manifest.SchemaVersion != 2 || len(manifest.Assets) != len(requiredNames) {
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
