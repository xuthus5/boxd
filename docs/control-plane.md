# boxd v2 控制面应用层

## 1. 当前边界

控制面通过公开包 `control` 向外暴露统一门面。当前已实现 HTTP/SSE Web 入站适配器和 MyGo 原生桌面入站适配器；两者并行存在、互不导入，也不在业务代码中按宿主类型分支。适配器只依赖接口，不访问 SQLite、配置文件或 sing-box API。

```text
Web 入站适配器（httpapi）
  ├─ internal/webauth        浏览器管理员口令、PBKDF2 摘要、内存会话
  └─ control.Application     业务门面（不含 Web 认证）
MyGo 桌面入站适配器（mygo）
  └─ control.Application     同一个业务门面（无 HTTP、无浏览器会话）
            |
            v
internal/controlplane
  ProfileService + 各模块用例 + 校验 + 期望状态原子更新
            |
            v
control.ConfigCompiler  <----  internal/adapters/outbound/singboxconfig
control.ProfileRepository <-- internal/adapters/outbound/sqlite
kernel.Manager
```

MyGo 桌面宿主在进程内通过 `bootstrap` 构造 `control.Application`，不会获得 Web 管理员口令、Cookie 或浏览器会话；这些能力仅在启用 `boxd -web` 时由 HTTP 入站适配器构造。后续 CLI 或其他宿主同样只接入这个门面，禁止在控制面用例里新增“Web/桌面”条件分支。

公开包仍然只有 `kernel` 和 `control`。sing-box 依赖被限制在 `internal/driver/singbox`；sing-box JSON 编译器不导入 sing-box 类型。

## 2. Application 门面

| 模块 | 职责 |
| --- | --- |
| `Kernel()` | 启动、停止、重启、状态查询 |
| `Config()` | 原始配置读取、校验、诊断、应用、历史、按期望状态重编译 |
| `Setup()` | 幂等初始化默认状态、读取引擎能力 |
| `Inbounds()` | Mixed/TUN 入口 CRUD |
| `Egress()` | Node、Group、Chain CRUD 和 Selector 运行时切换 |
| `Subscriptions()` | 订阅 CRUD、条件刷新，以及订阅节点的原子替换 |
| `Scheduler()` | 订阅按周期自动刷新、立即执行、运行状态与启停 |
| `Nodes()` | 节点列表、筛选、批量导入、分享链接导入导出、单节点编辑、批量测速和测试历史 |
| `Policies()` | 路由与 DNS 策略的聚合读取，并复用各自用例入口 |
| `Routes()` | 一键模式、默认出口、预设、规则 CRUD 和排序替换 |
| `DNS()` | 国内、国外、默认三槽位 DNS 配置、刷写和真实延迟探测 |
| `RuleSets()` | 内置/自定义规则集定义、下载体积、刷新状态和预设依赖 |
| `Settings()` | 通用偏好键值 |
| `Observability()` | 最近日志、流量、活动/已关闭连接快照、关闭连接、事件订阅 |
| `ActivityLogs()` | 传输无关的应用活动日志记录、回放与订阅；由 HTTP 映射为 SSE，由桌面直接读取 |
| `Audit()` | 自动记录控制面变更，并提供按动作、操作者、来源和时间查询 |
| `Terminal()` | 从首个启用的 Mixed 入口生成可复制的 HTTP / HTTPS 终端代理命令，并处理 IPv4/IPv6 默认路由出口地址 |

## 3. 期望状态与原子应用

控制面以 `control.DesiredState` 作为 Managed 模式的唯一事实来源。每次业务变更按以下顺序执行：

1. 串行化读取当前快照。
2. 在副本上执行领域变更。
3. 规范化并执行领域校验。
4. 通过 `ConfigCompiler` 编译候选内核配置。
5. 保存新的期望状态快照。
6. 通过 `Kernel Manager` 统一校验、持久化和应用配置。
7. 配置应用失败时恢复上一份期望状态；管理器同时回滚配置数据库和运行实例。

因此 UI 不需要分别调用 “保存路由” 和 “应用配置”。一次领域操作就是一个可回滚的配置修订。

## 4. 领域约束

### 入站

- 第一版仅支持 `mixed` 和 `tun`。
- Mixed 首次初始化使用 `[::]:1080`、UDP 开启、认证关闭。
- Mixed 监听地址必须是合法 IP；默认双栈入口会接受 IPv4 和 IPv6。
- 同一启用地址不能重复绑定。
- 最多启用一个 TUN 入口。

### 出口编排

- 出口分为 Node、Group、Chain 三类。
- Group 成员是 Node ID；第一版不允许 Group 嵌套 Group，避免环路和选择语义混乱。
- Chain 最多 4 跳，方向为 `本机 -> Hop1 -> Hop2 -> ... -> 目标`。
- Chain 跳只能是 Node 或 Group，不能是 `direct`、`reject` 或另一个 Chain。
- 同一 Chain 禁止重复跳。
- Group 不能为空；Selector 的 `selected` 必须是成员。
- Selector 切换会写回期望状态并应用配置，重启后保持上次选择。
- Mixed 开启 UDP 时，所有 Chain 中的 Node 都必须支持 UDP。
- Node 的协议扩展字段放在 `options` 中；`type/tag/server/server_port/detour` 由系统管理，禁止覆盖。

### 路由

- 模式为 `rules`、`global`、`direct`，切换是单次原子操作。
- `global` 模式必须存在实际代理出口。
- 规则按切片顺序执行。
- 规则条件支持 inbound、域名、域名后缀、关键字、IP CIDR、源 IP CIDR、进程、规则集、网络、端口、私有地址。
- 内置预设包括局域网直连、中国大陆直连、广告拦截。
- `direct` 和 `reject` 只能作为规则动作，不能作为 Chain 跳。

### DNS

- 固定为国内、国外、默认三个槽位，不提供任意 DNS 规则编辑器。
- 协议支持 UDP、DoH、DoT。
- 查询出口支持直连、跟随路由默认出口、指定出口。
- 默认 DNS 可以跟随国外槽位。
- 至少一个槽位必须可用；默认槽位跟随国外时要求国外槽位启用。
- 域名型 DNS 服务器和代理节点域名解析使用隐藏的本地 `dns-bootstrap`，避免依赖国外 DNS 或代理链。

## 5. sing-box 配置映射

编译器把中性领域模型映射为 sing-box v1.14.x JSON：

- Mixed 使用 `mixed` inbound，TUN 使用 `tun` inbound。
- 入站 sniff 使用路由 `sniff` action；v1.14 已移除旧入站 sniff 字段。
- Node 使用协议名作为 outbound `type`，协议字段来自 `options`。
- Group 映射为 `selector` 或 `urltest`。
- Chain 每一跳生成独立 outbound；后一跳通过 `detour` 指向前一跳。
- Group 作为 Chain 跳时，会为每个成员生成带 `detour` 的副本，再生成该跳的 selector/urltest。
- DNS 使用 v1.14 的新服务器格式，`dns-bootstrap` 是内部 local 服务器。
- 路由规则产生 `route.rules`，预设规则集按稳定顺序生成远程 `.srs` 定义。
- 配置修订号是生成 JSON 的 SHA-256，相同期望状态得到相同配置修订。

## 6. 存储

- 期望状态整体保存在 `control_profile` 单行快照中，读写保持原子。
- 配置历史和当前配置指针继续使用 `config_history`、`config_metadata`。
- 设置使用 `settings`。
- 时间使用 UTC Unix 毫秒；JSON 只用于聚合快照和非核心查询字段。
- SQLite 驱动仍只允许出现在 `internal/adapters/outbound/sqlite`。

存储分层：

- `control_profile` 保存完整期望状态，包括入口、订阅、节点、分组、链、路由、DNS 和规则集定义。
- `subscriptions`/`nodes` 旧规范化表不再作为业务事实来源；订阅节点以 `control_profile` 为准。
- `rule_set_status` 保存 ETag、Last-Modified、SHA-256、下载字节数、刷新时间和错误，不触发配置重新应用。
- `test_results` 按稳定 node ID 保存测速历史，不依赖旧的规范化 `nodes` 表。
- `security_credential` 只保存盐、PBKDF2 摘要、迭代次数和更新时间，不保存明文口令。
- `audit_events` 保存动作、操作者、来源、JSON 详情和 UTC 时间，支持按动作、操作者、来源和时间范围查询。

## 7. 订阅、节点与规则集

### 订阅刷新

1. 读取订阅当前 ETag 和 Last-Modified。
2. 下载器执行带超时、响应体上限和条件请求的 HTTP GET。
3. 解析器把 sing-box JSON 或 Base64 JSON 转换为引擎无关节点。
4. 以订阅 ID 为范围生成稳定 node ID。
5. 在同一 profile 事务中更新订阅元数据并同步该订阅范围的节点；默认冲突策略为 `follow_remote`，直接镜像远端节点集；只有显式配置 `keep_local` 时才保留远端已移除节点的本地副本，并记住本地删除的节点 ID，避免后续刷新把它们当作新增节点恢复。
6. 候选状态通过完整领域校验后才会编译、落库和应用。

刷新失败不会留下半更新状态。若旧节点仍被分组、链路或路由引用，而新订阅删除了该节点，刷新会因引用校验失败而回滚。

### 节点测速

- 测速调用内核 `OutboundDelay`，使用稳定 outbound tag 而不是显示名称。
- 结果写入 `test_results`，URL、延迟、错误和测试时间均可查询。
- `URL Test` 通过 sing-box URLTest 实际发起请求；内核未运行或 outbound 不存在时返回稳定错误，不会伪造成功结果。
- `TCP Ping` 直接连接节点服务器端口，`ICMP Ping` 使用主机网络发送 ICMP Echo；两者不依赖代理内核运行。
- 单次请求可测试最多 100 个节点，按节点返回延迟或错误，单个节点失败不会中断整批结果。
- `GET /api/v1/nodes/{id}` 返回完整编辑数据，`PUT /api/v1/nodes/{id}` 保存名称、协议、服务器、端口、UDP 能力和协议参数。

### 内核运行时

- `Observability().Connections/CloseConnection/CloseConnections` 直接读取和关闭 sing-box 连接管理器中的连接。
- `Observability().ClosedConnections` 读取 sing-box 有界关闭连接归档，用于补齐采样间隔内结束的短连接。
- 节点流量按最终 outbound 对应的稳定节点聚合，入口流量按 sing-box 入站 tag 聚合；只累计连接计数器真实增量，不使用随机数或历史值推算。
- 路由命中数通过 sing-box `metadata.Rule` 与编译后规则对象的真实序号关联到控制面规则 ID，每条连接只计一次。
- `DNS().Flush` 同时清理 sing-box 运行态 DNS 缓存和持久化 DNS 缓存。
- `DNS().Test` 由控制面主机向已启用槽位发起真实 UDP、DoH 或 DoT 查询，记录完整网络往返、跳过原因或真实错误；结果只保留在当前进程。
- `OutboundDelay` 使用 sing-box URLTest 进行真实测速，并写入 urltest 历史。
- Clash 兼容模式通过 sing-box clashmode 管理器读取和切换，不暴露 Clash HTTP API。

### 节点分享链接

- `NodeCodec` 端口把分享链接与引擎无关的 `control.Node` 互转，适配器位于 `internal/adapters/outbound/nodelink`。
- 支持 Shadowsocks、VMess、VLESS、Trojan、Hysteria、Hysteria2、TUIC、AnyTLS、SOCKS5 和 HTTP 链接。
- 导入链接与对象导入复用同一套 ID 稳定化、领域校验和原子落库流程。

### 订阅调度

- `SchedulerService` 按订阅的 `interval_seconds` 扫描到期订阅，并复用 `SubscriptionAPI.Refresh` 的条件请求与原子替换。
- 全局 `autoRefresh` 设置控制后台自动同步；关闭后仍可手动刷新单个订阅或同步全部。
- `subscriptionMaxAttempts` 控制一次调度内单个订阅的最大拉取尝试次数，失败后按指数退避重试。
- `subscriptionConflictPolicy` 控制远端节点集变化时的删除行为，未配置时默认 `follow_remote`：`keep_local` 保留远端已移除节点的本地副本，并持久化本地删除的节点排除项；`follow_remote` 跟随远端删除，并在刷新时清除这些排除项。
- 调度器由组合根随应用启动，在关闭应用时先停止；`RunOnce` 可触发一次手动扫描。
- 扫描间隔、运行状态、最近一次执行时间和错误通过 `SchedulerAPI` 查询。

### 规则集

- `RuleSetDefinition` 属于期望状态，因为路由规则按名称引用它。
- `RuleSetStatus` 属于独立状态数据，刷新不会触发配置重载。
- 默认内置规则集不可修改或删除；预置自定义规则集首次安装时写入，之后可编辑、刷新或删除；自定义规则集使用同一编译和校验路径。
- 中国直连和广告拦截预设会校验其依赖规则集存在且启用。
- 当前由 sing-box remote rule-set 在引擎内维护下载缓存；控制面保存 ETag、Last-Modified、SHA-256、实际响应体字节数、刷新时间和错误。缺少体积的旧状态会强制完整下载一次，避免条件请求返回 304 后一直无法显示体积。

## 8. Web 认证边界

- 管理员认证位于 `internal/webauth`，由 `internal/adapters/inbound/httpapi` 构造和调用；`control.Application` 不再暴露 `Security()`。
- SQLite 的 `security_credential` 表只保存随机盐、PBKDF2-HMAC-SHA256 摘要、迭代次数和更新时间，适配器为 `sqlite.WebAuthRepository`。
- 未初始化时模式为 `local`；初始化后模式为 `password`。首个口令由管理员在浏览器首次访问时设置。
- 设置页只能执行服务端随机轮换：服务端生成 32 位无歧义随机口令，不接受用户提交的新口令，并在成功后撤销全部旧会话。
- 新口令只在轮换响应和一次性弹窗中展示；前端不得写入状态管理、`localStorage`、`sessionStorage` 或日志。
- 会话只保存在进程内，默认 24 小时过期；进程重启后需要重新登录。登出立即撤销当前会话。
- 未授权统一返回 `kernel_unauthorized`；错误信息不区分口令长度、摘要或存储细节。
- 审计事件默认操作者为 `local`、来源为 `control-plane`；Web 入站适配器在认证后通过 `control.WithAuditIdentity` 注入 `web-admin`/`http`。

## 9. HTTP / SSE 入站适配器

实现位于 `internal/adapters/inbound/httpapi`，静态 Web 资源由根包 `webfiles.go` 嵌入。适配器只做协议转换、认证、安全响应头和视图脱敏，所有业务操作仍调用 `control.Application`。

- 默认监听地址为 `[::]:7662`，通过 `boxd -web -listen <address>` 启用；同源静态控制台由同一进程提供。
- `GET /api/v1/health`、`/api/v1/auth/status`、`POST /api/v1/auth/initialize` 和 `POST /api/v1/auth/login` 允许匿名访问，其余 API 必须认证。
- `POST /api/v1/auth/rotate-password` 必须携带有效管理员会话，不接受请求体；响应中的随机口令只显示一次，同时返回当前请求的新会话。
- 初始化与登录返回短期会话令牌，同时设置 `HttpOnly; SameSite=Strict` Cookie；API 客户端可使用 `Authorization: Bearer <token>`。
- Cookie 认证的写请求执行同源校验；跨站 `Origin` 或 `Sec-Fetch-Site: cross-site` 返回 `request_forbidden`。
- 未认证请求统一返回 `401 kernel_unauthorized`；错误体包含稳定的 `code`、`op`、`message` 和 `hint`。
- `GET /api/v1/snapshot` 返回控制面首屏所需的完整一致快照，不包含 Web 认证状态；认证状态由 `/api/v1/auth/status` 单独提供；各资源同时提供细粒度 REST 查询和变更接口。
- `GET /api/v1/events` 用 SSE 推送 `app.log`、`kernel.log`、`kernel.state`、`traffic` 和 `snapshot.invalidated`；应用日志与内核日志共用日志页，不单独建设审计 UI。
- 登录与初始化按客户端地址限速；列表和快照不返回协议凭据、节点 `options`、订阅查询参数值或原始敏感 URL。
- 节点编辑器仅在已认证管理员显式请求 `GET /api/v1/nodes/{id}` 时返回完整协议参数，用于编辑 UUID、密码、Reality 等字段。
- `GET /api/v1/terminal` 返回首个启用 Mixed 入口的终端代理地址和四种 Shell 命令模板；`POST /api/v1/terminal/refresh` 绕过缓存重新检测。`0.0.0.0` 使用 IPv4 默认路由出口，`::` 双栈同时返回 IPv4 与 IPv6，显式监听地址直接使用配置值；链路本地 IPv6 不生成命令。成功结果缓存 1 分钟，失败结果缓存 5 秒。
- Web 入口支持原生 HTTPS：`-tls-cert` 与 `-tls-key` 必须同时提供，最低 TLS 1.2；HTTPS 响应增加 HSTS，会话 Cookie 自动使用 `Secure`。未启用 TLS 时仍应放在可信内网或 TLS 反向代理之后。
- 安全响应头包含严格 CSP、`X-Frame-Options: DENY`、`nosniff`、`no-referrer`，HTTPS 下额外包含 `Strict-Transport-Security`。
- 不提供 Web 终端执行、Shell、任意命令执行、备份或恢复入口；终端页只生成并复制代理命令。

## 10. 当前未覆盖

控制面及以下能力已经闭环，以下项目属于明确的范围外或引擎内实现，不应由入站适配器自行补业务：

- MyGo 原生桌面接入已经完成；移动应用、WebView 包装层、Wails 和更上层的真实应用仍留待后续实施。
- 多用户、角色权限和多租户；当前设计是单本地管理员，符合第一阶段非目标。
- 规则集本地预取；当前由 sing-box remote rule-set 在引擎内自动下载并缓存，控制面只维护刷新元数据。
- 持久化令牌撤销列表；当前会话为进程内短期令牌，登出和进程重启都会使令牌失效。
- 备份与恢复能力；当前明确不做，不提供隐藏入口或预留伪操作。

新增模块必须沿用同样的边界：公开接口放在 `control`，用例放在 `internal/controlplane`，外部能力通过端口注入，存储和引擎实现放在 outbound adapter。
