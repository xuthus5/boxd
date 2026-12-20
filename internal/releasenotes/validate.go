package releasenotes

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func ValidateCatalog(assets []Asset) error {
	seen := make(map[string]struct{}, len(assets))
	for _, asset := range assets {
		if _, ok := seen[asset.Name]; ok {
			return fmt.Errorf("duplicate release asset %s", asset.Name)
		}
		seen[asset.Name] = struct{}{}
		if asset.Size <= 0 {
			return fmt.Errorf("release asset %s is empty", asset.Name)
		}
		if len(asset.SHA256) != 64 {
			return fmt.Errorf("release asset %s has an invalid SHA-256", asset.Name)
		}
		if !strings.HasPrefix(asset.URL, "https://") {
			return fmt.Errorf("release asset %s has an insecure or empty download URL", asset.Name)
		}
	}
	return nil
}

func ValidateNote(note string) error {
	required := []string{
		"## 快速下载",
		"## 本次更新",
		"## 容器镜像",
		"## 全部下载",
		"## 安装与升级",
		"## 校验下载",
		"## 系统要求",
		"## 已知限制",
		"查看完整 SHA-256",
	}
	for _, section := range required {
		if !strings.Contains(note, section) {
			return fmt.Errorf("release note is missing section %q", section)
		}
	}
	for _, placeholder := range []string{"undefined", "{{", "TBD", "TODO", "<nil>"} {
		if strings.Contains(note, placeholder) {
			return fmt.Errorf("release note contains placeholder %q", placeholder)
		}
	}
	lines := strings.Split(note, "\n")
	for index, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "|") {
			continue
		}
		if strings.Contains(trimmed, "|  |") || strings.HasSuffix(trimmed, "| |") {
			return fmt.Errorf("release note contains an empty table cell on line %d", index+1)
		}
	}
	return nil
}

func VerifyURLs(ctx context.Context, assets []Asset, token string, draft bool) error {
	client := &http.Client{Timeout: 20 * time.Second}
	for _, asset := range assets {
		if draft {
			if asset.APIURL == "" {
				return fmt.Errorf("draft asset %s has no API URL", asset.Name)
			}
			if token == "" {
				return fmt.Errorf("verifying draft asset %s requires a GitHub token", asset.Name)
			}
			if err := checkAssetAPI(ctx, client, asset, token); err != nil {
				return fmt.Errorf("draft %w", err)
			}
			continue
		}
		if asset.APIURL != "" && token != "" {
			if err := checkAssetAPI(ctx, client, asset, token); err != nil {
				return err
			}
		}
		if err := checkPublicURL(ctx, client, asset); err != nil {
			return err
		}
	}
	return nil
}

func checkAssetAPI(ctx context.Context, client *http.Client, asset Asset, token string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.APIURL, nil)
	if err != nil {
		return fmt.Errorf("create API request for %s: %w", asset.Name, err)
	}
	request.Header.Set("Accept", "application/octet-stream")
	request.Header.Set("Range", "bytes=0-0")
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("check asset API for %s: %w", asset.Name, err)
	}
	_ = response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("asset %s returned HTTP %d from the GitHub asset API", asset.Name, response.StatusCode)
	}
	return nil
}

func checkPublicURL(ctx context.Context, client *http.Client, asset Asset) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodHead, asset.URL, nil)
	if err != nil {
		return fmt.Errorf("create request for %s: %w", asset.Name, err)
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("check download URL for %s: %w", asset.Name, err)
	}
	_ = response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("download URL for %s returned HTTP %d", asset.Name, response.StatusCode)
	}
	return nil
}
