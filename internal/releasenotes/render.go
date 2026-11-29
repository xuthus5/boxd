package releasenotes

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type RenderOptions struct {
	Version    string
	Repository string
	Channel    string
	Commit     string
	Image      string
	Published  string
}

func Render(release GitHubRelease, assets []Asset, opts RenderOptions) (string, error) {
	if err := ValidateRequired(assets, opts.Channel); err != nil {
		return "", err
	}
	version := opts.Version
	if version == "" {
		version = release.EffectiveTag()
	}
	if version == "" {
		return "", fmt.Errorf("release version is empty")
	}
	image := opts.Image
	if image == "" {
		image = "ghcr.io/xuthus5/boxd"
	}
	commit := opts.Commit
	if len(commit) > 12 {
		commit = commit[:12]
	}
	status := "正式版本"
	if release.EffectivePrerelease() {
		status = "预发布版本"
	}
	if opts.Channel == "nightly" {
		status = "Nightly 自动构建"
	}

	var out strings.Builder
	fmt.Fprintf(&out, "# BOXD %s\n\n", version)
	fmt.Fprintf(&out, "> 发布日期：%s · 提交：`%s` · 发布通道：%s · %s\n\n",
		formatReleaseDate(opts.Published), shortValue(commit, "unknown"), displayChannel(opts.Channel), status)
	if opts.Channel == "nightly" {
		out.WriteString("> [!WARNING]\n")
		out.WriteString("> 这是自动构建的 nightly 版本，可能包含未完成功能。\n")
		out.WriteString("> 该 Release 会被后续构建覆盖，不建议用于生产环境。\n\n")
	}

	out.WriteString("## 快速下载\n\n")
	out.WriteString("| 使用场景 | 平台 | 推荐产物 | 大小 | SHA-256 | 下载 |\n")
	out.WriteString("|---|---|---|---|---|---|\n")
	for _, asset := range quickPicks(assets) {
		fmt.Fprintf(&out, "| %s | %s %s | `%s` | %s | `%s` | [下载](%s) |\n",
			quickScenario(asset), asset.Platform, asset.Arch, asset.Name, humanSize(asset.Size), shortSHA(asset.SHA256), asset.URL)
	}
	out.WriteString("\n")

	out.WriteString("## 本次更新\n\n")
	body := strings.TrimSpace(release.Body)
	if body == "" {
		out.WriteString("_本次发布没有提供额外的变更说明。_\n\n")
	} else {
		out.WriteString(body)
		out.WriteString("\n\n")
	}

	out.WriteString("## 容器镜像\n\n")
	out.WriteString("```bash\n")
	fmt.Fprintf(&out, "docker pull %s:%s\n", image, containerTag(version, opts.Channel))
	if opts.Channel != "nightly" && !release.EffectivePrerelease() {
		fmt.Fprintf(&out, "docker pull %s:latest\n", image)
	}
	out.WriteString("```\n\n")

	out.WriteString("## 全部下载\n\n")
	for _, category := range []string{CategoryHeadless, CategoryWindows, CategoryLinux, CategoryMacOS, CategoryMetadata, CategoryOther} {
		group := assetsInCategory(assets, category)
		if len(group) == 0 {
			continue
		}
		fmt.Fprintf(&out, "### %s\n\n", category)
		out.WriteString("| 产物 | 平台 / 架构 | 类型 | 大小 | SHA-256 | 下载 |\n")
		out.WriteString("|---|---|---|---|---|---|\n")
		for _, asset := range group {
			fmt.Fprintf(&out, "| `%s` | %s / %s | %s | %s | `%s` | [下载](%s) |\n",
				asset.Name, asset.Platform, asset.Arch, asset.Kind, humanSize(asset.Size), shortSHA(asset.SHA256), asset.URL)
		}
		out.WriteString("\n")
	}

	out.WriteString("<details>\n<summary>查看完整 SHA-256</summary>\n\n")
	out.WriteString("| 产物 | SHA-256 |\n|---|---|\n")
	for _, asset := range assets {
		fmt.Fprintf(&out, "| `%s` | `%s` |\n", asset.Name, asset.SHA256)
	}
	out.WriteString("\n</details>\n\n")

	out.WriteString("## 安装与升级\n\n")
	out.WriteString("### Windows\n\n")
	out.WriteString("- 安装版：运行 `boxd-desktop-windows-amd64-setup.exe`，默认安装到当前用户目录，不需要管理员权限。\n")
	out.WriteString("- 绿色版：解压 `boxd-desktop-windows-amd64-portable.zip` 后直接运行 `boxd-desktop.exe`。\n")
	out.WriteString("- 卸载安装版不会删除 `%APPDATA%\\boxd-desktop` 中的数据。\n\n")
	out.WriteString("### Debian / Ubuntu\n\n")
	out.WriteString("```bash\nsudo apt install ./boxd-desktop-linux-amd64.deb\n```\n\n")
	out.WriteString("### Fedora / RHEL\n\n")
	out.WriteString("```bash\nsudo rpm -Uvh boxd-desktop-linux-amd64.rpm\n```\n\n")
	out.WriteString("### Linux 服务器 / Headless\n\n")
	out.WriteString("```bash\ntar -xzf boxd-linux-amd64.tar.gz\ncd boxd-linux-amd64\nsudo ./install.sh\n```\n\n")
	out.WriteString("### macOS\n\n")
	out.WriteString("```bash\nchmod +x boxd-desktop-darwin-arm64\n./boxd-desktop-darwin-arm64\n```\n\n")

	out.WriteString("## 校验下载\n\n")
	out.WriteString("下载 `checksums.txt` 后，在产物所在目录执行：\n\n")
	out.WriteString("```bash\nsha256sum -c checksums.txt\n```\n\n")
	out.WriteString("Windows PowerShell 可使用 `Get-FileHash -Algorithm SHA256` 对照上表校验。\n\n")
	out.WriteString("## 系统要求\n\n")
	out.WriteString("- Windows 10/11 x64。\n- macOS 12 或更高版本（amd64 / Apple Silicon）。\n")
	out.WriteString("- Linux 桌面包需要 glibc 桌面环境；TUN 模式需要相应网络权限。\n")
	out.WriteString("- 容器镜像支持 `linux/amd64` 与 `linux/arm64`，TUN 模式需要 `NET_ADMIN` 权限。\n\n")
	out.WriteString("## 已知限制\n\n")
	out.WriteString("- macOS 产物当前未签名、未公证，首次运行可能需要在系统设置中手动允许。\n")
	out.WriteString("- Windows 安装包未进行代码签名，SmartScreen 可能显示未知发布者提示。\n")
	out.WriteString("- Linux 安装包只为桌面二进制授予 `CAP_NET_RAW`，不会自动授予 `CAP_NET_ADMIN`。\n")
	if opts.Channel == "nightly" {
		out.WriteString("- Nightly 产物不提供长期支持，也不保证数据格式向后兼容。\n")
	}

	note := out.String()
	if err := ValidateNote(note); err != nil {
		return "", err
	}
	return note, nil
}

func quickPicks(assets []Asset) []Asset {
	picks := make([]Asset, 0, 10)
	for _, asset := range assets {
		if asset.Recommended && asset.Category != CategoryMetadata {
			picks = append(picks, asset)
		}
	}
	return picks
}

func quickScenario(asset Asset) string {
	switch asset.Category {
	case CategoryWindows:
		if asset.Kind == "Portable ZIP" {
			return "Windows 绿色版"
		}
		return "Windows 安装版"
	case CategoryLinux:
		switch asset.Kind {
		case "Debian / Ubuntu package":
			return "Debian / Ubuntu"
		case "Fedora / RHEL package":
			return "Fedora / RHEL"
		default:
			return "Linux 桌面端"
		}
	case CategoryMacOS:
		if asset.Arch == "arm64" {
			return "macOS Apple Silicon"
		}
		return "macOS Intel"
	case CategoryHeadless:
		return "Linux 服务器"
	default:
		return "其他"
	}
}

func assetsInCategory(assets []Asset, category string) []Asset {
	var result []Asset
	for _, asset := range assets {
		if asset.Category == category {
			result = append(result, asset)
		}
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}

func humanSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for value := size / unit; value >= unit; value /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(size)/float64(div), "KMGTPE"[exp])
}

func shortSHA(value string) string {
	if len(value) > 12 {
		return value[:12]
	}
	return value
}

func shortValue(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func displayChannel(channel string) string {
	if channel == "nightly" {
		return "Nightly"
	}
	return "Stable"
}

func formatReleaseDate(value string) string {
	if value == "" {
		return time.Now().UTC().Format("2006-01-02")
	}
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed.UTC().Format("2006-01-02")
	}
	return value
}

func containerTag(version, channel string) string {
	if channel == "nightly" {
		return "nightly"
	}
	if strings.HasPrefix(version, "v") {
		return version
	}
	return "v" + version
}
