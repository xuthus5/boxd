package releasenotes

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type ManifestOptions struct {
	Repository string
	Version    string
	ReleaseTag string
	Commit     string
	Channel    string
	Published  string
	Image      string
	Prerelease bool
}

func BuildCatalog(release GitHubRelease, assetsDir string) ([]Asset, error) {
	entries, err := os.ReadDir(assetsDir)
	if err != nil {
		return nil, fmt.Errorf("read release assets: %w", err)
	}
	attached := make(map[string]struct{}, len(release.Assets))
	assets := make([]Asset, 0, len(release.Assets))
	for _, remote := range release.Assets {
		if remote.State != "" && remote.State != "uploaded" {
			continue
		}
		if remote.Name == "" {
			return nil, fmt.Errorf("release JSON contains an asset without a name")
		}
		attached[remote.Name] = struct{}{}
		localPath := filepath.Join(assetsDir, remote.Name)
		info, err := os.Stat(localPath)
		if err != nil {
			return nil, fmt.Errorf("release asset %s is not present locally: %w", remote.Name, err)
		}
		if info.Size() <= 0 {
			return nil, fmt.Errorf("release asset %s is empty", remote.Name)
		}
		digest, err := fileSHA256(localPath)
		if err != nil {
			return nil, err
		}
		asset := ClassifyAsset(remote.Name)
		asset.URL = remote.DownloadURL()
		asset.APIURL = remote.URL
		asset.Size = info.Size()
		asset.SHA256 = digest
		if asset.URL == "" {
			return nil, fmt.Errorf("release asset %s has no download URL", remote.Name)
		}
		assets = append(assets, asset)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if _, ok := attached[entry.Name()]; !ok {
			return nil, fmt.Errorf("local asset %s is not attached to the release", entry.Name())
		}
	}
	SortAssets(assets)
	return assets, nil
}

func WriteManifest(path string, assets []Asset, opts ManifestOptions) error {
	distributable := make([]Asset, 0, len(assets))
	for _, asset := range assets {
		if asset.Category == CategoryMetadata {
			continue
		}
		distributable = append(distributable, asset)
	}
	registry, image := splitImage(opts.Image)
	manifest := Manifest{
		SchemaVersion: 2,
		Version:       opts.Version,
		ReleaseTag:    opts.ReleaseTag,
		Repository:    opts.Repository,
		Channel:       opts.Channel,
		Commit:        opts.Commit,
		PublishedAt:   opts.Published,
		Container: Container{
			Registry: registry,
			Image:    image,
			Tags:     containerTags(opts.Version, opts.Channel, opts.Commit, opts.Prerelease),
		},
		Assets: distributable,
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create manifest directory: %w", err)
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("encode release manifest: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write release manifest: %w", err)
	}
	return nil
}

func WriteChecksums(path, assetsDir string, assets []Asset, manifestPath string) error {
	files := make([]string, 0, len(assets)+1)
	for _, asset := range assets {
		if asset.Category == CategoryMetadata {
			continue
		}
		files = append(files, asset.Name)
	}
	if manifestPath != "" {
		files = append(files, filepath.Base(manifestPath))
	}
	sort.Strings(files)
	var builder strings.Builder
	for _, name := range files {
		localPath := filepath.Join(assetsDir, name)
		if manifestPath != "" && name == filepath.Base(manifestPath) {
			localPath = manifestPath
		}
		digest, err := fileSHA256(localPath)
		if err != nil {
			return err
		}
		fmt.Fprintf(&builder, "%s  %s\n", digest, name)
	}
	if err := os.WriteFile(path, []byte(builder.String()), 0o644); err != nil {
		return fmt.Errorf("write checksums: %w", err)
	}
	return nil
}

// WriteMyGoChecksums rebuilds the merged SHA256SUMS that mygo build uploads
// from each platform. Parallel uploads can leave one platform's checksum file
// replacing another's, so finalization writes the complete file from every
// attached MyGo distributable.
func WriteMyGoChecksums(path, assetsDir string) error {
	entries, err := os.ReadDir(assetsDir)
	if err != nil {
		return fmt.Errorf("read release assets: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if MyGoChecksumAsset(ClassifyAsset(entry.Name())) {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	var builder strings.Builder
	for _, name := range names {
		digest, err := fileSHA256(filepath.Join(assetsDir, name))
		if err != nil {
			return err
		}
		fmt.Fprintf(&builder, "%s  %s\n", digest, name)
	}
	if err := os.WriteFile(path, []byte(builder.String()), 0o644); err != nil {
		return fmt.Errorf("write MyGo checksums: %w", err)
	}
	return nil
}

func MyGoChecksumAsset(asset Asset) bool {
	switch asset.Category {
	case CategoryWindows, CategoryLinux, CategoryMacOS:
		return true
	case CategoryUpdates:
		return asset.Kind == KindDeltaUpdate
	case CategoryMetadata:
		return asset.Kind == KindInstallScript
	default:
		return false
	}
}

func fileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("hash %s: %w", path, err)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func splitImage(image string) (string, string) {
	image = strings.TrimSpace(image)
	image = strings.TrimSuffix(image, ":"+filepath.Base(image))
	parts := strings.SplitN(image, "/", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return "ghcr.io", image
}

func containerTags(version, channel, commit string, prerelease bool) []string {
	if channel == "nightly" {
		short := commit
		if len(short) > 7 {
			short = short[:7]
		}
		if short == "" {
			return []string{"nightly"}
		}
		return []string{"nightly", "nightly-" + short}
	}
	version = strings.TrimPrefix(version, "v")
	if prerelease {
		return []string{"v" + version}
	}
	parts := strings.SplitN(version, ".", 3)
	tags := []string{"v" + version}
	if len(parts) >= 2 {
		tags = append(tags, parts[0]+"."+parts[1])
	}
	if len(parts) >= 1 {
		tags = append(tags, parts[0])
	}
	return append(tags, "latest")
}
