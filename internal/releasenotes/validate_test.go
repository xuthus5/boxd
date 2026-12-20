package releasenotes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestVerifyURLsUsesAssetAPIForDraftRelease(t *testing.T) {
	var apiHits, browserHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/assets/1":
			apiHits.Add(1)
			if r.Method != http.MethodGet {
				t.Errorf("method = %q, want GET", r.Method)
			}
			if got := r.Header.Get("Authorization"); got != "Bearer secret" {
				t.Errorf("Authorization = %q, want bearer token", got)
			}
			if got := r.Header.Get("Accept"); got != "application/octet-stream" {
				t.Errorf("Accept = %q, want application/octet-stream", got)
			}
			if got := r.Header.Get("Range"); got != "bytes=0-0" {
				t.Errorf("Range = %q, want bytes=0-0", got)
			}
			w.WriteHeader(http.StatusPartialContent)
		case "/download/v0.0.1/boxd-linux-amd64":
			browserHits.Add(1)
			w.WriteHeader(http.StatusUnauthorized)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	assets := []Asset{{
		Name:   "boxd-linux-amd64",
		URL:    server.URL + "/download/v0.0.1/boxd-linux-amd64",
		APIURL: server.URL + "/api/assets/1",
	}}
	if err := VerifyURLs(context.Background(), assets, "secret", true); err != nil {
		t.Fatalf("VerifyURLs returned error: %v", err)
	}
	if apiHits.Load() != 1 || browserHits.Load() != 0 {
		t.Fatalf("requests: api=%d browser=%d, want api=1 browser=0", apiHits.Load(), browserHits.Load())
	}
}

func TestVerifyURLsUsesPublicURLAfterPublishing(t *testing.T) {
	var apiHits, browserHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/assets/1":
			apiHits.Add(1)
			if r.Method != http.MethodGet {
				t.Errorf("API method = %q, want GET", r.Method)
			}
			if got := r.Header.Get("Authorization"); got != "Bearer secret" {
				t.Errorf("API Authorization = %q, want bearer token", got)
			}
			w.WriteHeader(http.StatusPartialContent)
		case "/download/v0.0.1/boxd-linux-amd64":
			browserHits.Add(1)
			if r.Method != http.MethodHead {
				t.Errorf("method = %q, want HEAD", r.Method)
			}
			if got := r.Header.Get("Authorization"); got != "" {
				t.Errorf("public download request carried Authorization %q", got)
			}
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	assets := []Asset{{
		Name:   "boxd-linux-amd64",
		URL:    server.URL + "/download/v0.0.1/boxd-linux-amd64",
		APIURL: server.URL + "/api/assets/1",
	}}
	if err := VerifyURLs(context.Background(), assets, "secret", false); err != nil {
		t.Fatalf("VerifyURLs returned error: %v", err)
	}
	if apiHits.Load() != 1 || browserHits.Load() != 1 {
		t.Fatalf("requests: api=%d browser=%d, want api=1 browser=1", apiHits.Load(), browserHits.Load())
	}
}

func TestVerifyURLsFallsBackToPublicURLWithoutAPIURL(t *testing.T) {
	var browserHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		browserHits.Add(1)
		if r.Method != http.MethodHead {
			t.Errorf("method = %q, want HEAD", r.Method)
		}
		if got := r.Header.Get("Authorization"); got != "" {
			t.Errorf("public download request carried Authorization %q", got)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	assets := []Asset{{Name: "boxd-linux-amd64", URL: server.URL + "/download/v0.0.1/boxd-linux-amd64"}}
	if err := VerifyURLs(context.Background(), assets, "secret", false); err != nil {
		t.Fatalf("VerifyURLs returned error: %v", err)
	}
	if browserHits.Load() != 1 {
		t.Fatalf("browser hits = %d, want 1", browserHits.Load())
	}
}

func TestVerifyURLsRejectsDraftWithoutToken(t *testing.T) {
	assets := []Asset{{Name: "boxd-linux-amd64", URL: "https://example.com/download", APIURL: "https://api.example.com/assets/1"}}
	err := VerifyURLs(context.Background(), assets, "", true)
	if err == nil || !strings.Contains(err.Error(), "requires a GitHub token") {
		t.Fatalf("error = %v, want missing token error", err)
	}
}

func TestVerifyURLsReportsDraftAssetAPIError(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	assets := []Asset{{Name: "boxd-linux-amd64", URL: "https://example.com/download", APIURL: server.URL + "/assets/1"}}
	err := VerifyURLs(context.Background(), assets, "secret", true)
	if err == nil || !strings.Contains(err.Error(), "draft asset boxd-linux-amd64 returned HTTP 404") {
		t.Fatalf("error = %v, want draft API HTTP error", err)
	}
}

func TestBuildCatalogKeepsAssetAPIURL(t *testing.T) {
	assetsDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(assetsDir, "boxd-linux-amd64"), []byte("binary"), 0o644); err != nil {
		t.Fatal(err)
	}
	release := GitHubRelease{TagName: "v0.0.1", Assets: []GitHubAsset{{
		Name:               "boxd-linux-amd64",
		BrowserDownloadURL: "https://github.com/xuthus5/boxd/releases/download/v0.0.1/boxd-linux-amd64",
		URL:                "https://api.github.com/repos/xuthus5/boxd/releases/assets/1",
		State:              "uploaded",
	}}}
	assets, err := BuildCatalog(release, assetsDir)
	if err != nil {
		t.Fatalf("BuildCatalog returned error: %v", err)
	}
	if len(assets) != 1 || assets[0].APIURL != release.Assets[0].URL {
		t.Fatalf("catalog assets = %+v, want API URL %q", assets, release.Assets[0].URL)
	}
}
