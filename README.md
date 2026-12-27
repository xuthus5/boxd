<p align="center">
  <img src="webui/favicon.svg" alt="boxd logo" width="76" height="76">
</p>

<h1 align="center">boxd</h1>

<p align="center">
  基于 sing-box 的代理控制平面，内置 Web 控制台、REST/SSE API，以及 Linux、macOS、Windows 原生桌面客户端。
</p>

<p align="center">
  <a href="https://github.com/xuthus5/boxd/actions/workflows/ci.yml"><img src="https://github.com/xuthus5/boxd/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/xuthus5/boxd/releases"><img src="https://img.shields.io/github/v/release/xuthus5/boxd?display_name=tag" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/xuthus5/boxd" alt="Apache-2.0"></a>
  <a href="https://github.com/xuthus5/boxd/pkgs/container/boxd"><img src="https://img.shields.io/badge/container-ghcr.io%2Fxuthus5%2Fboxd-2496ed" alt="GHCR"></a>
  <a href="https://awesomemygo.dev/apps/boxd"><img src="https://awesomemygo.dev/badge.svg" alt="Listed on Awesome MyGo"></a>
</p>

<p align="center">
  <a href="#功能特性">功能特性</a> ·
  <a href="#界面预览">界面预览</a> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="#配置">配置</a> ·
  <a href="#从源码构建">从源码构建</a> ·
  <a href="#文档">文档</a>
</p>

## 简介

boxd 是一个围绕 [sing-box](https://sing-box.sagernet.org/) 构建的代理控制平面。它将内核生命周期、入站监听、节点与订阅、策略组、多跳链路、路由、DNS、规则集和运行观测统一到一个可审计、可回滚的管理模型中。

项目提供两种部署形态：

- **Web 控制台**：由 Go 二进制内嵌提供，同时暴露 REST 与 SSE API，适合服务器部署和远程管理。
- **原生桌面端**：基于 [MyGo](https://github.com/egoist/mygo) 构建，使用原生GPU进行页面绘制。


## 功能特性

- **内核管理**：启动、停止、重启、配置应用与失败回滚，内置单写入者状态机与配置历史。
- **入站与出站**：Mixed 双栈监听、TUN 入口、节点、Selector / URLTest 策略组及最多 4 跳代理链路。
- **路由与 DNS**：`rules` / `global` / `direct` 模式与有序规则；国内、国外和默认 DNS 槽位，支持 UDP、DoH、DoT。
- **订阅与节点**：支持 sing-box JSON、Base64、分享链接列表；支持条件刷新、定时同步、稳定节点 ID、冲突策略、节点测速与历史记录。
- **规则集与可观测性**：内置与自定义规则集、条件更新与依赖校验；真实连接快照、流量采样、DNS 探测、应用与内核日志流。
- **安全**：管理员口令使用 PBKDF2 存储，支持会话 Cookie、Bearer Token、同源写操作校验以及原生 HTTPS（TLS 1.2+）。
- **终端接入**：Web 控制台与桌面端均可生成 Bash/Zsh、Fish、PowerShell 和 CMD 的 HTTP/HTTPS 代理命令。
- **部署形态**：支持静态二进制、systemd、Docker/OCI 镜像和原生桌面安装包。

## 界面预览

![Web 控制台总览](docs/images/overview.png)

| 原生桌面端 | 出口编排与策略路由 |
|---|---|
| ![原生桌面端](docs/images/desktop-overview.png) | ![出口编排](docs/images/egress-chains.png) |

## 快速开始

服务端支持 Linux `amd64` / `arm64`，桌面端支持 Linux、macOS 和 Windows。

### Docker

```bash
docker run -d --name boxd --restart unless-stopped \
  -p 7662:7662 \
  -p 1080:1080 \
  -v boxd-data:/var/lib/boxd \
  ghcr.io/xuthus5/boxd:latest
```

启动后访问 `http://127.0.0.1:7662/`，首次访问需要初始化管理员口令。`:latest` 为稳定版，`:nightly` 跟踪 `main` 分支。

使用 TUN 需要宿主机网络与相应权限：

```bash
docker run -d --name boxd --restart unless-stopped \
  --network host \
  --device /dev/net/tun \
  --cap-add NET_ADMIN \
  --cap-add NET_RAW \
  -v boxd-data:/var/lib/boxd \
  ghcr.io/xuthus5/boxd:latest
```

镜像默认以 `root` 运行，请仅在可信主机上启用 TUN 或授予网络能力。

### 二进制与 systemd

从 [Releases](https://github.com/xuthus5/boxd/releases) 下载对应架构的压缩包并安装：

```bash
curl -fLO https://github.com/xuthus5/boxd/releases/latest/download/boxd-linux-amd64.tar.gz
tar -xzf boxd-linux-amd64.tar.gz
cd boxd-linux-amd64
sudo ./install.sh
```

`arm64` 主机请将文件名中的 `amd64` 替换为 `arm64`。安装脚本会将二进制安装到 `/usr/local/bin/boxd`、数据目录设为 `/var/lib/boxd`，并注册、启动 `boxd.service`。使用 `--no-start` 可只安装不启动；卸载执行 `sudo ./uninstall.sh`，添加 `--purge` 同时删除数据目录。

不安装 systemd 时可直接运行：

```bash
./boxd -data-dir ./boxd-data -web -listen '[::]:7662' -start
```

### 原生桌面端

Linux、macOS 和 Windows 的桌面安装包由 MyGo 官方 `mygo build` 流程生成并发布在 [Releases](https://github.com/xuthus5/boxd/releases)：

- Linux `amd64` / `arm64`：用户目录归档（含 `install.sh`）、`.deb`、`.rpm` 和 AppImage
- macOS universal（Intel 与 Apple Silicon）：`.dmg`、签名更新归档和 `install.sh`
- Windows `amd64`：当前用户 NSIS 安装包、便携归档和 `install.ps1`

桌面更新清单、完整更新归档与增量更新使用 MyGo Ed25519 签名，应用内置公钥校验通过后才会安装。Windows 安装版、macOS 应用以及 Linux AppImage / 用户目录安装支持自更新；Debian 与 RPM 包由系统包管理器更新。Nightly 使用独立的预发布标签 `v0.0.0-nightly.<run>.<attempt>`，不会成为稳定版应用的最新版本。

桌面端与 Web 服务使用各自独立的数据目录，不监听 Web 管理端口。

## 配置

服务端使用命令行参数启动，托管状态由 Web 控制台和 REST API 写入 SQLite，不读取独立的 YAML 配置文件。

| 参数 | 默认值 | 说明 |
|---|---|---|
| `-data-dir` | 用户配置目录下的 `boxd` | 数据目录，保存 `boxd.sqlite`、缓存等运行数据 |
| `-web` | `false` | 启用 Web 控制台与 HTTP API |
| `-listen` | `[::]:7662` | Web 控制台与 API 监听地址 |
| `-tls-cert` | — | HTTPS PEM 证书链，必须与 `-tls-key` 同时使用 |
| `-tls-key` | — | HTTPS PEM 私钥，必须与 `-tls-cert` 同时使用 |
| `-start` | `false` | 初始化完成后立即启动 sing-box 内核 |
| `-version` | — | 输出构建版本并退出 |

- 默认 Mixed 入口监听 `[::]:1080`，默认 Web 端口为 `7662`。
- 首次启动会创建默认入口、`rules` 路由模式、DNS 槽位和内置规则集。
- HTTPS 可通过 `-tls-cert` / `-tls-key` 直接启用，或部署在保留 SSE 流式响应的 TLS 反向代理之后。
- TUN 需要 `/dev/net/tun` 与 `CAP_NET_ADMIN`；systemd 单元已预留相应能力，普通用户运行时可先使用 Mixed 入口。

## 从源码构建

需要 Go `1.27.5+`、Node.js `24+`（用于 Web 质量检查与 E2E），以及 Linux 环境（用于 TUN 集成验证）。

```bash
git clone https://github.com/xuthus5/boxd.git
cd boxd
make build
./bin/boxd -version
```

桌面端：

```bash
make build-desktop       # 当前平台
make package-desktop     # 使用 MyGo 官方流程生成当前平台安装包
```

`make build-desktop` 用于本地直连开发；正式桌面产物使用 `mygo build`。生成签名更新时需提前设置 `MYGO_UPDATER_PRIVATE_KEY`，并确保 `mygo.json` 中的 `updates.publicKey` 与对应公钥一致。

常用检查：

```bash
make ci                  # gofmt、vet、测试与构建
make race                # 竞态测试
npm ci
npm run check            # ESLint、Stylelint、OpenAPI 与文档链接检查
```

生产构建默认启用 `with_utls,with_quic` 构建标签。Web 控制台静态资源位于 `webui/`，通过 Go embed 打包，不需要单独的前端构建步骤。

## 文档

REST API 前缀为 `/api/v1`，SSE 事件流为 `/api/v1/events`，完整契约与错误语义见以下文档。

- [控制面与 API 说明](docs/control-plane.md) · [OpenAPI 3.1](docs/openapi.yaml)
- [兼容性与支持矩阵](docs/compatibility.md) · [sing-box 版本策略](docs/sing-box-versioning.md)
- [变更日志](CHANGELOG.md) · [安全政策](SECURITY.md) · [贡献指南](CONTRIBUTING.md) · [行为准则](CODE_OF_CONDUCT.md)
- [发布检查清单](docs/release-checklist.md)

## 范围与安全

boxd 当前面向单机、单管理员部署，不提供多租户授权、多实例集群或跨主机高可用；不包含 Web Shell、任意命令执行、备份恢复和移动端应用。

生产部署建议：

- 使用 `-tls-cert` / `-tls-key` 或可信的反向代理终止 TLS，不要将 `7662`、`1080` 或 TUN 管理能力直接暴露到公网。
- 使用强管理员口令，并将数据目录限制为仅服务账号可读。
- 不要在不信任的主机上授予 `NET_ADMIN` 或启用 TUN。
- 发现安全问题请通过 [SECURITY.md](SECURITY.md) 中的私有渠道报告。

## 贡献

欢迎提交 Issue 和 Pull Request。提交前请阅读 [CONTRIBUTING.md](CONTRIBUTING.md)，并确保：

- 行为变更包含测试，用户可见变更更新 [CHANGELOG.md](CHANGELOG.md)。
- API 或数据结构变化同步更新 [docs/openapi.yaml](docs/openapi.yaml) 与相关文档。
- 本地检查通过：`make ci`、`make race`、`npm run check`。

参与项目即表示同意遵守 [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)。

## 许可证

本项目采用 [Apache License 2.0](LICENSE)。第三方组件及归属说明见 [NOTICE](NOTICE)。数据平面依赖 [sing-box](https://github.com/SagerNet/sing-box) 与 SagerNet 生态，感谢所有上游维护者。

使用本项目时请遵守所在国家或地区的法律法规以及网络服务提供方的使用条款。
