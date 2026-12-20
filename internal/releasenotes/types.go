package releasenotes

import (
	"encoding/json"
	"fmt"
	"os"
)

type GitHubRelease struct {
	TagName     string        `json:"tag_name"`
	TagNameCLI  string        `json:"tagName"`
	Name        string        `json:"name"`
	Body        string        `json:"body"`
	HTMLURL     string        `json:"html_url"`
	HTMLURLCli  string        `json:"url"`
	Draft       bool          `json:"draft"`
	DraftCLI    bool          `json:"isDraft"`
	Prerelease  bool          `json:"prerelease"`
	PreCLI      bool          `json:"isPrerelease"`
	PublishedAt string        `json:"published_at"`
	CreatedAt   string        `json:"created_at"`
	Assets      []GitHubAsset `json:"assets"`
}

type GitHubAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	URL                string `json:"url"`
	Size               int64  `json:"size"`
	State              string `json:"state"`
}

func (a GitHubAsset) DownloadURL() string {
	if a.BrowserDownloadURL != "" {
		return a.BrowserDownloadURL
	}
	return a.URL
}

func (r GitHubRelease) EffectiveTag() string {
	if r.TagName != "" {
		return r.TagName
	}
	return r.TagNameCLI
}

func (r GitHubRelease) EffectiveDraft() bool {
	return r.Draft || r.DraftCLI
}

func (r GitHubRelease) EffectivePrerelease() bool {
	return r.Prerelease || r.PreCLI
}

func (r GitHubRelease) EffectivePublishedAt() string {
	if r.PublishedAt != "" {
		return r.PublishedAt
	}
	if r.CreatedAt != "" {
		return r.CreatedAt
	}
	return ""
}

type Asset struct {
	Name        string `json:"name"`
	URL         string `json:"downloadUrl"`
	APIURL      string `json:"-"`
	Size        int64  `json:"size"`
	SHA256      string `json:"sha256"`
	Category    string `json:"category"`
	Platform    string `json:"platform"`
	Arch        string `json:"arch"`
	Kind        string `json:"kind"`
	Recommended bool   `json:"recommended"`
}

type Manifest struct {
	SchemaVersion int       `json:"schemaVersion"`
	Version       string    `json:"version"`
	ReleaseTag    string    `json:"releaseTag"`
	Repository    string    `json:"repository"`
	Channel       string    `json:"channel"`
	Commit        string    `json:"commit"`
	PublishedAt   string    `json:"publishedAt"`
	Container     Container `json:"container"`
	Assets        []Asset   `json:"assets"`
}

type Container struct {
	Registry string   `json:"registry"`
	Image    string   `json:"image"`
	Tags     []string `json:"tags"`
}

func LoadRelease(path string) (GitHubRelease, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return GitHubRelease{}, fmt.Errorf("read release JSON: %w", err)
	}
	var release GitHubRelease
	if err := json.Unmarshal(data, &release); err != nil {
		return GitHubRelease{}, fmt.Errorf("decode release JSON: %w", err)
	}
	if release.EffectiveTag() == "" {
		return GitHubRelease{}, fmt.Errorf("release JSON does not contain a tag name")
	}
	return release, nil
}
