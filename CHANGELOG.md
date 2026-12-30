# Changelog

All notable changes to boxd are documented here. The project follows
[Semantic Versioning](https://semver.org/) after the first stable release and
uses [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) conventions.

## [Unreleased]

### Added

- Added ten international connectivity test URL presets, with manual custom URL
  input, for node latency tests and URL Test strategy groups in both the native
  desktop app and the Web console.

### Changed

- Refreshed frontend and Go dependencies: Playwright 1.66.1, Globals 17.15.1,
  Stylelint 18.3.0, MyGo v1.0.0-beta.19, sing-box v1.14.12, and compatible
  transitive updates including ESLint's `minimatch` 11.0.31. `npm audit` and
  `govulncheck` report no known vulnerabilities.

### Fixed

- Aligned the native desktop node testing method, URL test address, and test-all
  controls to the same 34px line, with the selected URL available as a tooltip
  instead of adding a separate line under the address selector.

## [0.1.1] - 2026-12-28

### Changed

- Unified every native desktop sidebar icon on the same Lucide 24px stroke grid
  with matching visual bounds and clearer meanings for overview, subscriptions,
  nodes, egress orchestration, routing, DNS, rule sets, logs, connections,
  terminal, settings, and about.
- Standardized the desktop light and dark palettes: semantic badges now use
  matching soft backgrounds and readable text tones, weak text contrast was
  improved, and window chrome follows the active theme.
- Applied the same alternating table row treatment to route rules, policy
  layers, and DNS rules as the other desktop lists, while retaining spacious
  row spacing.
- Updated all semantic pill colors: direct actions use success green, reject
  actions use danger red, and egress/route actions use the brand accent.

### Fixed

- Fixed the incomplete settings gear and replaced the circular-arrows
  connections icon with a consistent activity pulse.
- Fixed strategy-group and proxy-chain editor pickers using an unrelated blue
  surface; dialog lists now share the dialog surface and border system.
- Fixed neutral row action buttons disappearing on alternating row
  backgrounds and kept validation errors visually distinct from warnings.

## [0.1.0] - 2026-12-27

### Added

- Native MyGo desktop client for Linux, macOS, and Windows with overview,
  inbound listener/TUN editing, subscriptions, nodes, egress groups/chains,
  routes, DNS, rule sets, terminal access, streaming logs, connections, settings, and about
  pages. It runs the control plane in-process, never exposes an HTTP management
  listener or Web login, and supports single-instance startup, tray integration,
  persisted window/theme preferences, and graceful shutdown.
- Terminal access in both the Web console and native desktop with copy-ready
  Bash/Zsh, Fish, PowerShell, and Command Prompt HTTP/HTTPS proxy commands.
  Address discovery supports explicit IPs, IPv4 wildcard default-route lookup,
  and dual-stack IPv4/IPv6 display for `::` listeners, with a one-minute address
  cache and a manual refresh path.
- Control-plane activity log and observation sampling are now transport-neutral
  and shared by Web and desktop ingress; typed patch commands remove handler-side
  merge logic from the HTTP adapter.
- Architecture tests enforce independence between Web and desktop ingress and
  prevent client-specific branching in the control plane.

- Native HTTPS serving through `-tls-cert` and `-tls-key`, with TLS 1.2 as the
  minimum version, secure session cookies, and HSTS responses.
- Web settings password rotation that generates a one-time 32-character random
  administrator secret, rejects user-supplied replacements, revokes prior
  sessions, and never persists plaintext in the browser.
- Embedded responsive Web control plane covering overview, inbounds, egress
  nodes, groups, chains, routing, DNS, subscriptions, rule sets,
  observability, streaming application/kernel logs, and settings.
- Real REST and SSE APIs for kernel lifecycle, atomic configuration apply,
  subscription synchronization, node import and latency tests, DNS probes,
  connection snapshots, and runtime logs.
- SQLite-backed desired state, configuration history, node test history,
  settings, credentials, and audit events.
- sing-box v1.14.x driver with transaction rollback, runtime metrics, and
  support for VLESS Reality and QUIC-based protocols.
- Linux `amd64` and `arm64` binaries, hardened systemd unit, installation and
  uninstallation scripts, and multi-architecture GHCR images.
- GitHub Actions for CI, release assets, nightly builds, and container
  publishing.
- Playwright end-to-end coverage for authentication, navigation, CRUD,
  responsive layouts, cross-browser behavior, accessibility, and kernel
  lifecycle, executed in CI.
- OpenAPI 3.1 contract, deployment documentation, browser compatibility
  matrix, security policy, and release checklist.
- Apache-2.0 licensing, NOTICE attribution, dependency update automation, and
  release packages that include governance and API documentation.

### Changed

- Desktop packaging and signed updates now use MyGo's official `mygo build`
  flow for Linux, macOS, and Windows, including delta updates and signed update
  manifests; GoReleaser now owns only headless server binaries and containers.
- Subscription synchronization now defaults to the `follow_remote` conflict
  policy when no setting exists. Local-copy retention requires explicitly
  selecting `keep_local` in both the Web and native desktop settings.
- Embedded sing-box runtime updated to `v1.14.11`.
- Go module dependencies refreshed to their latest compatible releases.

### Fixed

- Subscription refreshes now remember nodes deleted locally under the
  `keep_local` conflict policy instead of restoring them as newly discovered
  remote nodes. Switching to `follow_remote` clears those local exclusions.

### Security

- PBKDF2 password verifiers, rate-limited authentication, in-memory sessions,
  same-origin write protection, strict CSP, and sensitive-view redaction.
- Administrator authentication now lives exclusively in the Web ingress
  (`internal/webauth` plus `httpapi`) and is no longer exposed through
  `control.Application`, keeping future desktop hosts outside the Web password
  and cookie trust boundary.
- Go module and standard-library dependency baselines are checked with
  `govulncheck`; known reachable vulnerabilities block release.

### Known limitations

- Single local administrator only; multi-user RBAC, SSO, and multi-tenancy are
  not part of the current product boundary.
- Backup and restore are intentionally excluded from the product.
- Mobile host integration and WebView-based wrappers are out of scope for the
  current native-desktop release line.
