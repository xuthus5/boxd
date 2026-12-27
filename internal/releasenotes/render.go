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
		out.WriteString("> 这是自动构建的 Nightly 预发布版本，可能包含未完成功能。\n")
		out.WriteString("> 每个 Nightly 使用独立的版本标签，默认稳定版不会自动升级到它。\n\n")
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
	for _, category := range []string{CategoryHeadless, CategoryWindows, CategoryLinux, CategoryMacOS, CategoryUpdates, CategoryMetadata, CategoryOther} {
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
	out.WriteString("桌面端更新清单、完整归档和增量更新均由 MyGo 签名，应用使用内置公钥校验通过后再安装。\n\n")
	out.WriteString("### Windows\n\n")
	windowsInstaller := firstAsset(assets, CategoryWindows, KindWindowsInstaller, "amd64")
	windowsArchive := firstAsset(assets, CategoryWindows, KindWindowsArchive, "amd64")
	fmt.Fprintf(&out, "- 安装版：运行 `%s`，默认安装到当前用户目录，不需要管理员权限，并支持 MyGo 签名自更新。\n", windowsInstaller.Name)
	fmt.Fprintf(&out, "- 便携版：解压 `%s` 后直接运行 `BOXD.exe`。\n", windowsArchive.Name)
	out.WriteString("- 安装脚本：`install.ps1` 会下载并校验对应安装包，适合 PowerShell 一键安装。\n")
	out.WriteString("- 卸载安装版不会删除应用数据目录中的配置和数据库。\n\n")
	out.WriteString("### Debian / Ubuntu\n\n")
	linuxDeb := firstAsset(assets, CategoryLinux, KindLinuxDeb, "amd64")
	fmt.Fprintf(&out, "```bash\nsudo apt install ./%s\n```\n\n", linuxDeb.Name)
	out.WriteString("### Fedora / RHEL\n\n")
	linuxRPM := firstAsset(assets, CategoryLinux, KindLinuxRPM, "amd64")
	fmt.Fprintf(&out, "```bash\nsudo dnf install ./%s\n```\n\n", linuxRPM.Name)
	out.WriteString("Debian/RPM 包由系统包管理器更新，包管理器安装的副本不会自我替换。\n\n")
	out.WriteString("### Linux AppImage\n\n")
	appImage := firstAsset(assets, CategoryLinux, KindLinuxAppImage, "amd64")
	fmt.Fprintf(&out, "```bash\nchmod +x %s\n./%s\n```\n\n", appImage.Name, appImage.Name)
	out.WriteString("AppImage 支持 MyGo 签名自更新。\n\n")
	out.WriteString("### Linux 用户目录安装\n\n")
	if opts.Channel != "nightly" && !release.EffectivePrerelease() {
		imageRepo := opts.Repository
		if imageRepo == "" {
			imageRepo = "xuthus5/boxd"
		}
		fmt.Fprintf(&out, "```bash\ncurl -fsSL https://github.com/%s/releases/latest/download/install.sh | sh\n```\n\n", imageRepo)
	} else {
		out.WriteString("下载 `install.sh` 后执行 `sh install.sh`。预发布版本建议优先使用当前页面的安装包或 AppImage。\n\n")
	}
	out.WriteString("该脚本将应用安装到用户目录，支持 MyGo 签名自更新。\n\n")
	out.WriteString("### Linux 服务器 / Headless\n\n")
	out.WriteString("```bash\ntar -xzf boxd-linux-amd64.tar.gz\ncd boxd-linux-amd64\nsudo ./install.sh\n```\n\n")
	out.WriteString("### macOS\n\n")
	macDMG := firstAsset(assets, CategoryMacOS, KindMacOSDMG, "universal")
	fmt.Fprintf(&out, "- 打开 `%s`，将 `BOXD.app` 拖入“应用程序”。\n", macDMG.Name)
	out.WriteString("- macOS 安装版支持 MyGo 签名自更新；更新包使用通用架构，覆盖 Intel 与 Apple Silicon。\n\n")

	out.WriteString("## 校验下载\n\n")
	out.WriteString("MyGo 发布的 `SHA256SUMS` 覆盖安装包、归档、脚本和更新文件；项目附加的 `checksums.txt` 覆盖发布清单及可分发产物。在产物所在目录执行：\n\n")
	out.WriteString("```bash\nsha256sum -c --ignore-missing SHA256SUMS\nsha256sum -c --ignore-missing checksums.txt\n```\n\n")
	out.WriteString("Windows PowerShell 可使用 `Get-FileHash -Algorithm SHA256` 对照上表校验。\n\n")
	out.WriteString("## 系统要求\n\n")
	out.WriteString("- Windows 10/11 x64。\n- macOS 13 或更高版本（Intel / Apple Silicon 通用构建）。\n")
	out.WriteString("- Linux 桌面包需要 glibc 桌面环境；TUN 模式需要相应网络权限。\n")
	out.WriteString("- 容器镜像支持 `linux/amd64` 与 `linux/arm64`，TUN 模式需要 `NET_ADMIN` 权限。\n\n")
	out.WriteString("## 已知限制\n\n")
	out.WriteString("- macOS 产物当前使用 ad-hoc 签名且未公证，首次运行可能需要在系统设置中手动允许。\n")
	out.WriteString("- Windows 安装包未进行代码签名，SmartScreen 可能显示未知发布者提示。\n")
	out.WriteString("- Debian/RPM 安装由包管理器更新，应用内自更新按 MyGo 官方规则保持禁用。\n")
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
		if asset.Kind == KindWindowsArchive {
			return "Windows 便携版"
		}
		return "Windows 安装版"
	case CategoryLinux:
		switch asset.Kind {
		case KindLinuxDeb:
			return "Debian / Ubuntu"
		case KindLinuxRPM:
			return "Fedora / RHEL"
		case KindLinuxAppImage:
			return "Linux AppImage"
		case KindLinuxArchive:
			return "Linux 用户目录安装"
		default:
			return "Linux 桌面端"
		}
	case CategoryMacOS:
		if asset.Arch == "universal" {
			return "macOS 通用版"
		}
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

func firstAsset(assets []Asset, category, kind, arch string) Asset {
	for _, asset := range assets {
		if asset.Category == category && asset.Kind == kind && asset.Arch == arch {
			return asset
		}
	}
	for _, asset := range assets {
		if asset.Category == category && asset.Kind == kind {
			return asset
		}
	}
	return Asset{Name: "unknown-" + kind, Arch: arch}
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
