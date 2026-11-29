package singbox

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/xuthus5/boxd/kernel"
)

func TestInstallDefaultsNormalizesCachePath(t *testing.T) {
	ctx := context.Background()
	workDir := t.TempDir()
	document := kernel.ConfigDocument{Format: "json", Body: []byte(`{}`)}
	parsed, err := parseOptions(ctx, document, workDir)
	if err != nil {
		t.Fatalf("parseOptions() error = %v", err)
	}
	engine := newEngine(kernelOpenOptions(workDir, document), parsed)
	result, summary, err := engine.InstallDefaults(ctx, document, "cache")
	if err != nil {
		t.Fatalf("InstallDefaults() error = %v", err)
	}
	if result.Format != "json" || result.Revision == "" {
		t.Fatalf("InstallDefaults() = %+v", result)
	}
	var emitted struct {
		Experimental struct {
			CacheFile struct {
				Path string `json:"path"`
			} `json:"cache_file"`
		} `json:"experimental"`
	}
	if err := json.Unmarshal(result.Body, &emitted); err != nil {
		t.Fatalf("decode InstallDefaults() body: %v", err)
	}
	expectedCachePath := filepath.Join(workDir, cacheFileName)
	if emitted.Experimental.CacheFile.Path != expectedCachePath {
		t.Fatalf("cache path = %q, want %q", emitted.Experimental.CacheFile.Path, expectedCachePath)
	}
	cachePath, _ := summary.(map[string]any)["cache_path"].(string)
	if cachePath != expectedCachePath {
		t.Fatalf("defaults summary = %+v", summary)
	}
	if _, _, err := engine.InstallDefaults(ctx, document, "unknown"); err == nil {
		t.Fatal("InstallDefaults() accepted an unsupported section")
	}
}
