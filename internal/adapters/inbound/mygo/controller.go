package mygo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/internal/updatecheck"
	"github.com/xuthus5/boxd/kernel"
)

const (
	pageOverview      = "overview"
	pageSubscriptions = "subscriptions"
	pageNodes         = "nodes"
	pageEgress        = "egress"
	pageRoutes        = "routes"
	pageDNS           = "dns"
	pageRuleSets      = "rulesets"
	pageLogs          = "logs"
	pageConnections   = "connections"
	pageTerminal      = "terminal"
	pageSettings      = "settings"
	pageAbout         = "about"

	sidebarWidth       = 216
	sidebarNarrowWidth = 82
	contentMaxWidth    = 1180
)

type navItem struct {
	ID    string
	Label string
	Title string
	Icon  string
	Hint  string
}

var navigation = []navItem{
	{pageOverview, "总览", "运行总览", "overview", "运行状态与关键指标"},
	{pageSubscriptions, "订阅", "订阅管理", "subscriptions", "远程节点来源与统一同步策略"},
	{pageNodes, "节点", "节点管理", "nodes", "节点编辑、分组归属与连通性测试"},
	{pageEgress, "出口编排", "出口编排", "egress", "策略组负责选择，链路负责串联出口路径"},
	{pageRoutes, "路由", "路由策略", "routes", "运行模式、默认出口与有序自定义规则"},
	{pageDNS, "DNS", "DNS 解析", "dns", "固定三个解析槽位，按场景选择国内、国外与默认解析"},
	{pageRuleSets, "规则集", "规则集", "rulesets", "规则资源的下载、启用与刷新状态"},
	{pageLogs, "日志", "运行日志", "logs", "应用事件与内核输出统一按时间排列，点击任意行即可复制"},
	{pageConnections, "连接", "活动连接", "connections", "实时数据来自当前内核连接表"},
	{pageTerminal, "终端", "应用到终端", "terminal", "复制 Mixed 入口的 HTTP / HTTPS 代理命令"},
	{pageSettings, "设置", "设置", "settings", "同步、入口、日志、界面与本地数据"},
	{pageAbout, "关于", "关于 BOXD", "about", "产品版本、开源仓库与更新信息"},
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
type Controller struct {
	loader  Loader
	window  *mygo.Window
	uiCtx   *ui.Context
	options ControllerOptions

	runtime  *Runtime
	snapshot snapshot
	project  updatecheck.Project
	update   updateStatus

	page            string
	revision        *ui.Signal[int]
	editorOpenSig   *ui.Signal[bool]
	deleteOpenSig   *ui.Signal[bool]
	loading         bool
	busy            bool
	refreshing      bool
	notice          string
	noticeErr       bool
	noticeUntil     time.Time
	noticePending   atomic.Bool
	narrow          bool
	dark            bool
	closeBehavior   string
	launchAtLogin   bool
	gpuAcceleration bool

	editorOpen bool
	editor     editorState
	editorErr  string
	deleteOpen bool
	deleteKind string
	deleteID   string
	deleteName string

	logFilter      int
	logLevel       string
	logQuery       string
	nodeTests      map[string]string
	nodeTesting    bool
	nodeTestKind   control.NodeTestKind
	nodeTestURL    string
	terminalFamily control.TerminalFamily

	settingsDraft map[string]string
	dnsResults    []control.DNSProbeResult

	ctx    context.Context
	cancel context.CancelFunc
	close  sync.Once
}

// ControllerOptions contains host-owned presentation preferences. They are
// deliberately separate from control-plane settings because theme choice is a
// client concern shared by no other ingress.
type ControllerOptions struct {
	Dark                    bool
	CloseBehavior           string
	LaunchAtLogin           bool
	GPUAcceleration         bool
	OnThemeChange           func(bool) error
	OnCloseBehaviorChange   func(string) error
	OnLaunchAtLoginChange   func(bool) error
	OnGPUAccelerationChange func(bool) error
	OnOpenPath              func(string) error
	Project                 updatecheck.Project
	UpdateChecker           updatecheck.Checker
}

type editorKind int

const (
	editorNone editorKind = iota
	editorInbound
	editorSubscription
	editorNode
	editorImportLinks
	editorGroup
	editorChain
	editorRouteRule
	editorRouteLayer
	editorDNS
	editorDNSRule
	editorRuleSet
)

type editorState struct {
	kind editorKind
	id   string

	name     string
	url      string
	interval string
	enabled  bool

	protocol       string
	server         string
	port           string
	options        string
	udp            bool
	subscriptionID string

	group groupDraft
	chain chainDraft

	rule                 control.RouteRule
	layer                control.RouteLayer
	matchDomains         string
	matchSuffixes        string
	matchKeywords        string
	matchIPCIDRs         string
	matchSourceCIDRs     string
	matchRuleSets        string
	matchProcessNames    string
	matchProcessPaths    string
	matchNetworks        string
	matchPorts           string
	matchPrivateIP       bool
	matchSourcePrivateIP bool
	action               string
	egressKind           string
	egressID             string

	dnsSlot   string
	dnsServer control.DNSServerConfig
	dnsRule   control.DNSRule

	matchQueryTypes string
	matchInboundIDs string

	format   string
	builtin  bool
	optional bool

	inboundKind    control.InboundKind
	listenHost     string
	listenPort     string
	tunInterface   string
	tunAddresses   string
	tunMTU         string
	tunStack       string
	tunAutoRoute   bool
	tunStrictRoute bool

	links   string
	groupID string
}

func NewController(loader Loader, options ControllerOptions) *Controller {
	ctx, cancel := context.WithCancel(context.Background())
	project := options.Project.WithDefaults()
	return &Controller{
		loader:          loader,
		options:         options,
		project:         project,
		update:          updateStatus{state: updateIdle},
		page:            pageOverview,
		revision:        ui.NewSignal(0),
		editorOpenSig:   ui.NewSignal(false),
		deleteOpenSig:   ui.NewSignal(false),
		logLevel:        "all",
		nodeTests:       make(map[string]string),
		nodeTestKind:    control.NodeTestKindURL,
		nodeTestURL:     "https://www.gstatic.com/generate_204",
		terminalFamily:  control.TerminalFamilyIPv4,
		settingsDraft:   make(map[string]string),
		ctx:             ctx,
		cancel:          cancel,
		dark:            options.Dark,
		closeBehavior:   NormalizeCloseBehavior(options.CloseBehavior),
		launchAtLogin:   options.LaunchAtLogin,
		gpuAcceleration: options.GPUAcceleration,
	}
}

func (c *Controller) invalidate() {
	if c.revision != nil {
		c.revision.Set(c.revision.Peek() + 1)
	}
	if c.window != nil && !c.window.IsDestroyed() {
		c.window.Invalidate()
	}
}

func (c *Controller) completeUpdate(release updatecheck.Release, err error) {
	c.update.checkedAt = time.Now()
	switch {
	case err == nil:
		comparison, compareErr := updatecheck.CompareVersions(c.version(), release.Tag)
		c.update.release = release
		if compareErr != nil {
			c.update.state = updateUnknown
			c.update.err = "当前构建版本不是有效的语义化版本"
		} else if comparison > 0 {
			c.update.state = updateAvailable
		} else {
			c.update.state = updateCurrent
		}
	case errors.Is(err, updatecheck.ErrNoRelease):
		c.update.state = updateNoRelease
		c.update.err = ""
	default:
		c.update.state = updateFailed
		c.update.err = err.Error()
	}
	c.runOnUI(c.invalidate)
}

func (c *Controller) checkForUpdates() {
	if c.options.UpdateChecker == nil || c.update.state == updateChecking {
		return
	}
	c.update = updateStatus{state: updateChecking}
	c.invalidate()
	checker := c.options.UpdateChecker
	go func() {
		ctx, cancel := context.WithTimeout(c.ctx, 15*time.Second)
		defer cancel()
		release, err := checker.LatestRelease(ctx)
		c.runOnUI(func() { c.completeUpdate(release, err) })
	}()
}

// runOnUI runs fn on the UI thread. Handlers and tests already run there;
// background goroutines post through the window or, without one, the
// context captured by the view.
func (c *Controller) runOnUI(fn func()) {
	if c.window != nil && !c.window.IsDestroyed() {
		c.window.Update(fn)
		return
	}
	if c.uiCtx != nil {
		c.uiCtx.Post(fn)
		return
	}
	fn()
}

func (c *Controller) Attach(window *mygo.Window) {
	c.window = window
}

func (c *Controller) Boot() {
	if c.loader == nil {
		c.setLoadingError(fmt.Errorf("control plane loader is unavailable"))
		return
	}
	c.loading = true
	go func() {
		ctx, cancel := context.WithTimeout(c.ctx, 45*time.Second)
		defer cancel()
		runtime, err := c.loader(ctx)
		c.window.Update(func() {
			if err != nil {
				c.loading = false
				c.setStickyNotice("控制面初始化失败："+err.Error(), true)
				c.snapshot = snapshot{}
				return
			}
			c.runtime = runtime
			c.loading = false
			c.setNotice("控制面已就绪", false)
			c.refresh(true)
			go c.watch()
		})
	}()
}

func (c *Controller) setLoadingError(err error) {
	c.loading = false
	c.setStickyNotice(err.Error(), true)
	c.invalidate()
}

const autoRefreshInterval = 5 * time.Second

func (c *Controller) watch() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	ticks := 0
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-ticker.C:
			ticks++
			refreshDue := ticks%int(autoRefreshInterval/time.Second) == 0
			noticeDue := c.noticePending.Load()
			if !refreshDue && !noticeDue {
				continue
			}
			// RunOnMain does not request a frame by itself: handlers only
			// invalidate when something on screen actually changed, so an
			// unchanged poll can leave MyGo idle.
			mygo.RunOnMain(func() {
				if noticeDue {
					c.expireNotice()
				}
				if refreshDue {
					c.autoRefresh()
				}
			})
		}
	}
}

func (c *Controller) autoRefresh() {
	if c.runtime == nil || c.busy || c.refreshing {
		return
	}
	if c.window != nil && !c.window.IsDestroyed() && (!c.window.IsVisible() || c.window.IsMinimized()) {
		return
	}
	c.refresh(false)
}

func (c *Controller) closeRuntime() {
	c.close.Do(func() {
		c.cancel()
		if c.runtime != nil && c.runtime.Close != nil {
			_ = c.runtime.Close()
		}
	})
}

// Close releases the host-owned control plane. It is safe to call more than
// once and from the application shutdown callback.
func (c *Controller) Close() {
	c.closeRuntime()
}

func (c *Controller) show(page string) {
	c.page = page
	c.clearNotice()
	c.invalidate()
}

func (c *Controller) refresh(showLoading bool) {
	if c.runtime == nil {
		return
	}
	if c.refreshing {
		return
	}
	c.refreshing = true
	if showLoading {
		if len(c.snapshot.Subscriptions) == 0 {
			c.loading = true
		}
		c.invalidate()
	}
	app := c.runtime.Control
	go func() {
		ctx, cancel := context.WithTimeout(c.ctx, 20*time.Second)
		defer cancel()
		next, err := loadSnapshot(ctx, app)
		if c.ctx.Err() != nil {
			return
		}
		c.runOnUIQuiet(func() {
			wasLoading := c.loading
			c.refreshing = false
			c.loading = false
			if err != nil {
				previousNotice, previousErr := c.notice, c.noticeErr
				c.setNotice("刷新失败："+err.Error(), true)
				if wasLoading || c.notice != previousNotice || c.noticeErr != previousErr {
					c.invalidate()
				}
				return
			}
			changed := snapshotChangedForPage(c.page, c.snapshot, next)
			c.snapshot = next
			c.syncDrafts()
			if showLoading {
				c.clearNotice()
			} else if changed {
				c.invalidate()
			}
		})
	}()
}

// runOnUIQuiet runs fn on the UI thread without requesting a frame afterwards.
// Callers invalidate when state changed; an unchanged background poll then
// leaves the window idle instead of rebuilding the whole view every cycle.
func (c *Controller) runOnUIQuiet(fn func()) {
	if c.window != nil && !c.window.IsDestroyed() {
		mygo.RunOnMain(fn)
		return
	}
	c.runOnUI(fn)
}

// snapshotChangedForPage reports whether the current page shows anything that
// changed. Volatile data used only by other pages must not trigger a full
// native view rebuild.
func snapshotChangedForPage(page string, previous, next snapshot) bool {
	return !reflect.DeepEqual(pageViewState(page, previous), pageViewState(page, next))
}

// pageViewState keeps only the snapshot fields a page renders. Times shown
// with minute precision are truncated so a fresh sample timestamp alone does
// not keep rebuilding an otherwise unchanged view.
func pageViewState(page string, s snapshot) snapshot {
	switch page {
	case pageOverview:
		if s.Kernel.State != kernel.StateRunning {
			s.Connections = nil
			s.Traffic = kernel.TrafficSnapshot{}
		} else {
			s.Traffic.At = s.Traffic.At.Truncate(time.Minute)
		}
		s.Kernel.StartedAt = time.Time{}
		s.Kernel.Revision = ""
		s.Capabilities = kernel.EngineDescriptor{Kind: s.Capabilities.Kind, Version: s.Capabilities.Version}
		s.Scheduler.IntervalSeconds = 0
		s.Scheduler.LastRunAt = time.Time{}
		s.Scheduler.LastError = ""
		s.Scheduler.NextRunAt = s.Scheduler.NextRunAt.Truncate(time.Minute)
		s.Inbounds = nil
		s.Settings = nil
		s.Terminal = control.TerminalAccess{}
		s.SubscriptionsByID = nil
		s.NodesByID = nil
		s.GroupsByID = nil
		s.ChainsByID = nil
		s.SettingsByKey = nil
		return s
	case pageAbout:
		return snapshot{}
	case pageSubscriptions:
		return snapshot{
			Subscriptions: s.Subscriptions,
			Catalog:       control.EgressCatalog{Nodes: s.Catalog.Nodes},
		}
	case pageNodes:
		return snapshot{Catalog: control.EgressCatalog{Nodes: s.Catalog.Nodes, Groups: s.Catalog.Groups}}
	case pageEgress:
		return snapshot{Catalog: s.Catalog}
	case pageRoutes:
		return snapshot{Routes: s.Routes, Catalog: s.Catalog}
	case pageDNS:
		return snapshot{DNS: s.DNS}
	case pageRuleSets:
		return snapshot{RuleSets: s.RuleSets}
	case pageLogs:
		return snapshot{Activity: s.Activity, KernelLogs: s.KernelLogs}
	case pageConnections:
		return snapshot{
			Kernel:      kernel.Status{State: s.Kernel.State},
			Connections: s.Connections,
			Routes:      s.Routes,
			Inbounds:    s.Inbounds,
			Catalog:     s.Catalog,
		}
	case pageTerminal:
		return snapshot{Terminal: s.Terminal}
	case pageSettings:
		s.Scheduler = control.SchedulerStatus{Running: s.Scheduler.Running}
		return snapshot{
			Scheduler:     s.Scheduler,
			Inbounds:      s.Inbounds,
			Settings:      s.Settings,
			SettingsByKey: s.SettingsByKey,
		}
	default:
		return s
	}
}

func (c *Controller) syncDrafts() {
	for key, value := range c.snapshot.SettingsByKey {
		if _, edited := c.settingsDraft[key]; !edited {
			c.settingsDraft[key] = value
		}
	}
	defaults := map[string]string{
		control.SettingAutoRefresh:                "true",
		control.SettingSubscriptionMaxAttempts:    "3",
		control.SettingSubscriptionConflictPolicy: control.SubscriptionConflictFollowRemote,
		control.SettingKernelAutoStart:            "false",
		control.SettingRuntimeLogLevel:            control.DefaultRuntimeLogLevel,
	}
	for key, fallback := range defaults {
		if _, exists := c.settingsDraft[key]; !exists {
			c.settingsDraft[key] = fallback
		}
	}
}

func (c *Controller) run(label string, fn func(context.Context, control.Application) error) {
	if c.runtime == nil || c.busy {
		return
	}
	c.busy = true
	c.setNotice(label+"中…", false)
	c.invalidate()
	app := c.runtime.Control
	go func() {
		ctx, cancel := context.WithTimeout(c.ctx, 45*time.Second)
		defer cancel()
		err := fn(ctx, app)
		c.runOnUI(func() {
			c.busy = false
			if err != nil {
				c.setNotice(label+"失败："+err.Error(), true)
			} else {
				c.setNotice(label+"完成", false)
			}
			c.invalidate()
			c.refresh(false)
		})
	}()
}

const (
	noticeSuccessTTL = 4 * time.Second
	noticeErrorTTL   = 8 * time.Second
)

// setNotice publishes a transient result. Messages shown while an operation is
// running stay visible until that operation publishes its final result.
func (c *Controller) setNotice(message string, isError bool) {
	c.notice = message
	c.noticeErr = isError
	c.noticeUntil = time.Time{}
	if message == "" || c.busy {
		c.noticePending.Store(false)
		return
	}
	ttl := noticeSuccessTTL
	if isError {
		ttl = noticeErrorTTL
	}
	c.noticeUntil = time.Now().Add(ttl)
	c.noticePending.Store(true)
}

// setStickyNotice is for failures that explain an unavailable screen. They
// remain until the user retries or dismisses them.
func (c *Controller) setStickyNotice(message string, isError bool) {
	c.notice = message
	c.noticeErr = isError
	c.noticeUntil = time.Time{}
	c.noticePending.Store(false)
}

func (c *Controller) clearNotice() {
	c.notice = ""
	c.noticeErr = false
	c.noticeUntil = time.Time{}
	c.noticePending.Store(false)
	c.invalidate()
}

func (c *Controller) expireNotice() {
	if c.notice == "" || c.noticeUntil.IsZero() || time.Now().Before(c.noticeUntil) {
		return
	}
	c.clearNotice()
}

func (c *Controller) toggleTheme() {
	c.dark = !c.dark
	if c.options.OnThemeChange != nil {
		if err := c.options.OnThemeChange(c.dark); err != nil {
			c.setNotice("主题偏好保存失败："+err.Error(), true)
		}
	}
	c.invalidate()
}

func (c *Controller) CloseBehavior() string {
	return c.closeBehavior
}

func (c *Controller) setCloseBehavior(behavior string) {
	behavior = NormalizeCloseBehavior(behavior)
	if behavior == c.closeBehavior {
		return
	}
	c.closeBehavior = behavior
	if c.options.OnCloseBehaviorChange != nil {
		if err := c.options.OnCloseBehaviorChange(behavior); err != nil {
			c.setNotice("关闭行为偏好保存失败："+err.Error(), true)
		}
	}
	c.invalidate()
}

func (c *Controller) LaunchAtLogin() bool {
	return c.launchAtLogin
}

func (c *Controller) setLaunchAtLogin(enabled bool) {
	if enabled == c.launchAtLogin {
		return
	}
	previous := c.launchAtLogin
	c.launchAtLogin = enabled
	if c.options.OnLaunchAtLoginChange != nil {
		if err := c.options.OnLaunchAtLoginChange(enabled); err != nil {
			c.launchAtLogin = previous
			c.setNotice("开机自启动设置失败："+err.Error(), true)
		}
	}
	c.invalidate()
}

func (c *Controller) GPUAcceleration() bool {
	return c.gpuAcceleration
}

func (c *Controller) setGPUAcceleration(enabled bool) {
	if enabled == c.gpuAcceleration {
		return
	}
	previous := c.gpuAcceleration
	c.gpuAcceleration = enabled
	if c.options.OnGPUAccelerationChange != nil {
		if err := c.options.OnGPUAccelerationChange(enabled); err != nil {
			c.gpuAcceleration = previous
			c.setNotice("GPU 加速设置失败："+err.Error(), true)
		} else {
			c.setNotice("GPU 加速设置已保存，重启 BOXD 后生效", false)
		}
	}
	c.invalidate()
}

func (c *Controller) setNarrow(narrow bool) {
	if c.narrow == narrow {
		return
	}
	c.narrow = narrow
	if c.window != nil {
		c.window.Invalidate()
	}
}

func (c *Controller) pageTitle() (string, string) {
	for _, item := range navigation {
		if item.ID == c.page {
			return item.Title, item.Hint
		}
	}
	return "BOXD", ""
}

func (c *Controller) openEditor(kind editorKind, id string) {
	e := editorState{kind: kind, id: id}
	c.editorErr = ""
	switch kind {
	case editorInbound:
		for _, inbound := range c.snapshot.Inbounds {
			if inbound.ID != id {
				continue
			}
			e.inboundKind = inbound.Kind
			e.name = inbound.Name
			e.enabled = inbound.Enabled
			e.udp = inbound.UDP
			e.listenHost = inbound.Listen.Host
			e.listenPort = strconv.Itoa(int(inbound.Listen.Port))
			e.tunInterface = inbound.Tun.InterfaceName
			e.tunAddresses = strings.Join(inbound.Tun.Addresses, "\n")
			e.tunMTU = strconv.Itoa(inbound.Tun.MTU)
			e.tunStack = inbound.Tun.Stack
			e.tunAutoRoute = inbound.Tun.AutoRoute
			e.tunStrictRoute = inbound.Tun.StrictRoute
			break
		}
	case editorSubscription:
		if subscription, exists := c.snapshot.SubscriptionsByID[id]; exists {
			e.name, e.url, e.enabled = subscription.Name, subscription.URL, subscription.Enabled
			e.interval = strconv.Itoa(subscription.IntervalSeconds)
		} else {
			e.interval = "3600"
			e.enabled = true
		}
	case editorNode:
		if node, exists := c.snapshot.NodesByID[id]; exists {
			e.name, e.protocol, e.server = node.Name, node.Protocol, node.Server
			e.port = strconv.Itoa(int(node.Port))
			e.udp = node.NodeSupportsUDP()
			e.subscriptionID = node.SubscriptionID
			if node.Options != nil {
				body, _ := json.MarshalIndent(node.Options, "", "  ")
				e.options = string(body)
			} else {
				e.options = "{}"
			}
		} else {
			e.protocol, e.port, e.udp, e.options = "shadowsocks", "443", true, "{}"
		}
	case editorImportLinks:
		if len(c.snapshot.Catalog.Groups) > 0 {
			e.groupID = c.snapshot.Catalog.Groups[0].ID
		}
	case editorGroup:
		if group, exists := c.snapshot.GroupsByID[id]; exists {
			e.group = groupDraft{
				ID: group.ID, Name: group.Name, Kind: group.Kind,
				Members: append([]string(nil), group.Members...), Selected: group.Selected,
				URL: group.URL, Interval: strconv.Itoa(group.IntervalSeconds),
			}
		} else {
			e.group = groupDraft{Kind: control.GroupKindSelector, Interval: "300"}
		}
	case editorChain:
		if chain, exists := c.snapshot.ChainsByID[id]; exists {
			e.chain = chainDraft{ID: chain.ID, Name: chain.Name, Hops: append([]control.ProxyHop(nil), chain.Hops...)}
		}
	case editorRouteRule:
		for _, rule := range c.snapshot.Routes.Rules {
			if rule.ID != id {
				continue
			}
			e.rule = rule
			e.name, e.action = rule.Name, string(rule.Action)
			e.matchDomains = strings.Join(rule.Match.Domains, "\n")
			e.matchSuffixes = strings.Join(rule.Match.DomainSuffixes, "\n")
			e.matchRuleSets = strings.Join(rule.Match.RuleSets, "\n")
			ports := make([]string, 0, len(rule.Match.Ports))
			for _, port := range rule.Match.Ports {
				ports = append(ports, strconv.Itoa(int(port)))
			}
			e.matchPorts = strings.Join(ports, ",")
			e.egressKind, e.egressID = string(rule.Egress.Kind), rule.Egress.ID
			break
		}
		if e.action == "" {
			e.action, e.egressKind = string(control.RouteActionEgress), string(control.EgressKindGroup)
			if len(c.snapshot.Catalog.Groups) > 0 {
				e.egressID = c.snapshot.Catalog.Groups[0].ID
			}
		}
		switch control.RouteAction(e.action) {
		case control.RouteActionDirect:
			e.egressKind, e.egressID = string(control.EgressKindDirect), ""
		case control.RouteActionReject:
			e.egressKind, e.egressID = string(control.EgressKindReject), ""
		}
	case editorRouteLayer:
		for _, layer := range c.snapshot.Routes.Layers {
			if layer.ID != id {
				continue
			}
			definition, ok := control.RouteLayerDefinitionByID(layer.ID)
			if !ok {
				break
			}
			e.layer = layer
			e.name, e.action = definition.Name, string(layer.Action)
			e.egressKind, e.egressID = string(layer.Egress.Kind), layer.Egress.ID
			match := layer.EffectiveMatch(definition)
			e.matchDomains = strings.Join(match.Domains, "\n")
			e.matchSuffixes = strings.Join(match.DomainSuffixes, "\n")
			e.matchKeywords = strings.Join(match.DomainKeywords, "\n")
			e.matchIPCIDRs = strings.Join(match.IPCIDRs, "\n")
			e.matchSourceCIDRs = strings.Join(match.SourceIPCIDRs, "\n")
			e.matchRuleSets = strings.Join(match.RuleSets, "\n")
			e.matchProcessNames = strings.Join(match.ProcessNames, "\n")
			e.matchProcessPaths = strings.Join(match.ProcessPaths, "\n")
			e.matchNetworks = strings.Join(match.Networks, ",")
			ports := make([]string, 0, len(match.Ports))
			for _, port := range match.Ports {
				ports = append(ports, strconv.Itoa(int(port)))
			}
			e.matchPorts = strings.Join(ports, ",")
			e.matchPrivateIP = match.PrivateIP
			e.matchSourcePrivateIP = match.SourcePrivateIP
			break
		}
	case editorDNS:
		e.dnsSlot = id
		switch id {
		case "domestic":
			e.dnsServer = c.snapshot.DNS.Domestic
		case "foreign":
			e.dnsServer = c.snapshot.DNS.Foreign
		default:
			e.dnsServer = c.snapshot.DNS.Default
		}
	case editorDNSRule:
		for _, rule := range c.snapshot.DNS.Rules {
			if rule.ID != id {
				continue
			}
			e.dnsRule = rule
			e.name = rule.Name
			e.matchDomains = strings.Join(rule.Match.Domains, "\n")
			e.matchSuffixes = strings.Join(rule.Match.DomainSuffixes, "\n")
			e.matchKeywords = strings.Join(rule.Match.DomainKeywords, "\n")
			e.matchRuleSets = strings.Join(rule.Match.RuleSets, "\n")
			e.matchSourceCIDRs = strings.Join(rule.Match.SourceIPCIDRs, "\n")
			e.matchQueryTypes = strings.Join(rule.Match.QueryTypes, ", ")
			e.matchInboundIDs = strings.Join(rule.Match.InboundIDs, ", ")
			break
		}
		if e.dnsRule.Action == "" {
			e.dnsRule.Action = control.DNSRuleActionRoute
			e.dnsRule.Target = control.DNSRouteTargetDomestic
			e.dnsRule.RCode = "NOERROR"
		}
	case editorRuleSet:
		for _, ruleSet := range c.snapshot.RuleSets {
			if ruleSet.Name != id {
				continue
			}
			e.name, e.url, e.enabled, e.builtin, e.optional = ruleSet.Name, ruleSet.URL, ruleSet.Enabled, ruleSet.Builtin, ruleSet.Optional
			e.format = string(ruleSet.Format)
			break
		}
	}
	c.editor = e
	c.editorOpen = true
	c.editorOpenSig.Set(true)
	c.invalidate()
}

func (c *Controller) askDelete(kind, id, name string) {
	c.deleteKind, c.deleteID, c.deleteName = kind, id, name
	c.deleteOpen = true
	c.deleteOpenSig.Set(true)
	c.invalidate()
}

func (c *Controller) application() control.Application {
	if c.runtime == nil {
		return nil
	}
	return c.runtime.Control
}

func (c *Controller) confirmDelete() {
	kind, id := c.deleteKind, c.deleteID
	c.deleteOpen = false
	c.deleteOpenSig.Set(false)
	c.run("删除", func(ctx context.Context, app control.Application) error {
		switch kind {
		case "subscription":
			return app.Subscriptions().Delete(ctx, id)
		case "node":
			return app.Nodes().Delete(ctx, id)
		case "group":
			return app.Egress().DeleteGroup(ctx, id)
		case "chain":
			return app.Egress().DeleteChain(ctx, id)
		case "rule":
			return app.Routes().DeleteRule(ctx, id)
		case "dns-rule":
			return app.DNS().DeleteRule(ctx, id)
		case "ruleset":
			return app.RuleSets().Delete(ctx, id)
		default:
			return fmt.Errorf("unsupported delete target %q", kind)
		}
	})
}

func (c *Controller) saveEditor(ctx context.Context, app control.Application, e editorState) error {
	switch e.kind {
	case editorInbound:
		inbound, err := app.Inbounds().Get(ctx, e.id)
		if err != nil {
			return err
		}
		inbound.Name = strings.TrimSpace(e.name)
		inbound.Enabled = e.enabled
		if inbound.Name == "" {
			return fmt.Errorf("入口名称不能为空")
		}
		if inbound.Kind == control.InboundKindMixed {
			host := strings.TrimSpace(e.listenHost)
			if net.ParseIP(host) == nil {
				return fmt.Errorf("监听地址必须是有效 IP，例如 ::、0.0.0.0 或 127.0.0.1")
			}
			port, err := strconv.Atoi(strings.TrimSpace(e.listenPort))
			if err != nil || port <= 0 || port > 65535 {
				return fmt.Errorf("监听端口必须在 1 到 65535 之间")
			}
			inbound.Listen = control.ListenAddress{Host: host, Port: uint16(port)}
			inbound.UDP = e.udp
		} else {
			mtu, err := strconv.Atoi(strings.TrimSpace(e.tunMTU))
			if err != nil || mtu < 0 || mtu > 65535 {
				return fmt.Errorf("TUN MTU 必须在 0 到 65535 之间")
			}
			inbound.Tun = control.TunOptions{
				InterfaceName: strings.TrimSpace(e.tunInterface),
				Addresses:     splitLines(e.tunAddresses),
				MTU:           mtu,
				Stack:         strings.TrimSpace(e.tunStack),
				AutoRoute:     e.tunAutoRoute,
				StrictRoute:   e.tunStrictRoute,
			}
		}
		_, err = app.Inbounds().Save(ctx, inbound)
		return err
	case editorSubscription:
		interval, err := strconv.Atoi(strings.TrimSpace(e.interval))
		if err != nil || interval < 0 {
			return fmt.Errorf("同步间隔必须是大于或等于 0 的整数")
		}
		patch := control.SubscriptionPatch{Name: &e.name, URL: &e.url, Enabled: &e.enabled, IntervalSeconds: &interval}
		if e.id == "" {
			_, err = app.Subscriptions().Save(ctx, control.Subscription{Name: e.name, URL: e.url, Enabled: e.enabled, IntervalSeconds: interval})
			return err
		}
		_, err = app.Subscriptions().Patch(ctx, e.id, patch)
		return err
	case editorNode:
		port, err := strconv.Atoi(strings.TrimSpace(e.port))
		if err != nil || port <= 0 || port > 65535 {
			return fmt.Errorf("端口必须在 1 到 65535 之间")
		}
		options := map[string]any{}
		if strings.TrimSpace(e.options) != "" {
			if err := json.Unmarshal([]byte(e.options), &options); err != nil {
				return fmt.Errorf("协议参数不是有效 JSON：%w", err)
			}
		}
		node := control.Node{
			ID: e.id, Name: e.name, Protocol: e.protocol, Server: e.server,
			Port: uint16(port), Options: options, SupportsUDP: &e.udp, SubscriptionID: e.subscriptionID,
		}
		_, err = app.Nodes().Save(ctx, node)
		return err
	case editorImportLinks:
		links := splitLines(e.links)
		_, err := app.Nodes().ImportLinksIntoGroup(ctx, links, strings.TrimSpace(e.groupID))
		return err
	case editorGroup:
		group := e.group.controlGroup()
		diagnostics, err := app.Egress().ValidateGroup(ctx, group)
		if err != nil {
			return err
		}
		if len(diagnostics) > 0 {
			return validationDiagnosticsError(diagnostics)
		}
		_, err = app.Egress().SaveGroup(ctx, group)
		return err
	case editorChain:
		chain := e.chain.chain()
		diagnostics, err := app.Egress().ValidateChain(ctx, chain)
		if err != nil {
			return err
		}
		if len(diagnostics) > 0 {
			return validationDiagnosticsError(diagnostics)
		}
		_, err = app.Egress().SaveChain(ctx, chain)
		return err
	case editorRouteRule:
		rule := e.rule
		rule.Name = e.name
		rule.Action = control.RouteAction(e.action)
		rule.Match.Domains = splitLines(e.matchDomains)
		rule.Match.DomainSuffixes = splitLines(e.matchSuffixes)
		rule.Match.RuleSets = splitLines(e.matchRuleSets)
		rule.Match.Ports = parsePorts(e.matchPorts)
		rule.Egress = control.EgressRef{Kind: control.EgressKind(e.egressKind), ID: strings.TrimSpace(e.egressID)}
		if e.id == "" {
			_, err := app.Routes().SaveRule(ctx, rule)
			return err
		}
		name, disabled, match, action, egress := rule.Name, rule.Disabled, rule.Match, rule.Action, rule.Egress
		_, err := app.Routes().PatchRule(ctx, e.id, control.RouteRulePatch{
			Name: &name, Disabled: &disabled, Match: &match, Action: &action, Egress: &egress,
		})
		return err
	case editorRouteLayer:
		if e.id == "" {
			return fmt.Errorf("route layer id is required")
		}
		match := control.RouteMatch{
			Domains:         splitLines(e.matchDomains),
			DomainSuffixes:  splitLines(e.matchSuffixes),
			DomainKeywords:  splitLines(e.matchKeywords),
			IPCIDRs:         splitLines(e.matchIPCIDRs),
			SourceIPCIDRs:   splitLines(e.matchSourceCIDRs),
			RuleSets:        splitLines(e.matchRuleSets),
			ProcessNames:    splitLines(e.matchProcessNames),
			ProcessPaths:    splitLines(e.matchProcessPaths),
			Networks:        splitLines(e.matchNetworks),
			Ports:           parsePorts(e.matchPorts),
			PrivateIP:       e.matchPrivateIP,
			SourcePrivateIP: e.matchSourcePrivateIP,
		}
		action := control.RouteAction(e.action)
		egress := control.EgressRef{Kind: control.EgressKind(e.egressKind), ID: strings.TrimSpace(e.egressID)}
		_, err := app.Routes().PatchLayer(ctx, e.id, control.RouteLayerPatch{
			Action: &action, Egress: &egress, Match: &match,
		})
		return err
	case editorDNS:
		server := e.dnsServer
		server.Address = strings.TrimSpace(server.Address)
		patch := control.DNSProfilePatch{}
		switch e.dnsSlot {
		case "domestic":
			patch.Domestic = &server
		case "foreign":
			patch.Foreign = &server
		default:
			patch.Default = &server
		}
		_, err := app.DNS().Patch(ctx, patch)
		return err
	case editorDNSRule:
		rule := e.dnsRule
		rule.Name = strings.TrimSpace(e.name)
		if rule.Name == "" {
			return fmt.Errorf("DNS 规则名称不能为空")
		}
		rule.Match = control.DNSRuleMatch{
			Domains:        splitLines(e.matchDomains),
			DomainSuffixes: splitLines(e.matchSuffixes),
			DomainKeywords: splitLines(e.matchKeywords),
			RuleSets:       splitLines(e.matchRuleSets),
			QueryTypes:     splitCommaList(e.matchQueryTypes),
			InboundIDs:     splitCommaList(e.matchInboundIDs),
			SourceIPCIDRs:  splitLines(e.matchSourceCIDRs),
		}
		switch rule.Action {
		case control.DNSRuleActionRoute:
			if rule.Target == "" {
				rule.Target = control.DNSRouteTargetDomestic
			}
			rule.RCode = ""
		case control.DNSRuleActionReject:
			rule.Target = ""
			rule.RCode = ""
		case control.DNSRuleActionPredefined:
			rule.Target = ""
			if rule.RCode == "" {
				rule.RCode = "NOERROR"
			}
		}
		if e.id == "" {
			_, err := app.DNS().SaveRule(ctx, rule)
			return err
		}
		name, disabled, match, action, target, rcode := rule.Name, rule.Disabled, rule.Match, rule.Action, rule.Target, rule.RCode
		_, err := app.DNS().PatchRule(ctx, e.id, control.DNSRulePatch{
			Name: &name, Disabled: &disabled, Match: &match, Action: &action, Target: &target, RCode: &rcode,
		})
		return err
	case editorRuleSet:
		if e.id == "" {
			_, err := app.RuleSets().Save(ctx, control.RuleSetDefinition{
				Name: e.name, URL: e.url, Format: control.RuleSetFormat(e.format), Enabled: e.enabled,
			})
			return err
		}
		var err error
		if !e.builtin {
			_, err = app.RuleSets().Save(ctx, control.RuleSetDefinition{
				Name: e.id, URL: e.url, Format: control.RuleSetFormat(e.format), Enabled: e.enabled,
			})
			return err
		}
		_, err = app.RuleSets().Patch(ctx, e.id, control.RuleSetPatch{Enabled: &e.enabled})
		return err
	default:
		return fmt.Errorf("unsupported editor")
	}
}

func splitLines(value string) []string {
	raw := strings.FieldsFunc(value, func(r rune) bool { return r == '\n' || r == '\r' })
	result := make([]string, 0, len(raw))
	for _, item := range raw {
		item = strings.TrimSpace(item)
		if item != "" {
			result = append(result, item)
		}
	}
	return result
}

func splitCommaList(value string) []string {
	raw := strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\r' })
	result := make([]string, 0, len(raw))
	for _, item := range raw {
		item = strings.TrimSpace(item)
		if item != "" {
			result = append(result, item)
		}
	}
	return result
}

func parsePorts(value string) []uint16 {
	items := strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' })
	result := make([]uint16, 0, len(items))
	for _, item := range items {
		port, err := strconv.Atoi(strings.TrimSpace(item))
		if err == nil && port > 0 && port <= 65535 {
			result = append(result, uint16(port))
		}
	}
	return result
}

func defaultEgressSelection(s snapshot) (string, string) {
	if len(s.Catalog.Groups) > 0 {
		return string(control.EgressKindGroup), s.Catalog.Groups[0].ID
	}
	if len(s.Catalog.Chains) > 0 {
		return string(control.EgressKindChain), s.Catalog.Chains[0].ID
	}
	if len(s.Catalog.Nodes) > 0 {
		return string(control.EgressKindNode), s.Catalog.Nodes[0].ID
	}
	return string(control.EgressKindDirect), ""
}

func egressOptions(s snapshot) []string {
	options := []string{"直连", "拒绝"}
	for _, group := range s.Catalog.Groups {
		options = append(options, "策略组 · "+group.Name)
	}
	for _, chain := range s.Catalog.Chains {
		options = append(options, "链路 · "+chain.Name)
	}
	for _, node := range s.Catalog.Nodes {
		options = append(options, "节点 · "+node.Name)
	}
	return options
}

func egressRefFromLabel(label string, s snapshot) control.EgressRef {
	switch label {
	case "直连":
		return control.EgressRef{Kind: control.EgressKindDirect}
	case "拒绝":
		return control.EgressRef{Kind: control.EgressKindReject}
	}
	kind, name, found := strings.Cut(label, " · ")
	if !found {
		return control.EgressRef{}
	}
	switch kind {
	case "策略组":
		for _, group := range s.Catalog.Groups {
			if group.Name == name {
				return control.EgressRef{Kind: control.EgressKindGroup, ID: group.ID}
			}
		}
	case "链路":
		for _, chain := range s.Catalog.Chains {
			if chain.Name == name {
				return control.EgressRef{Kind: control.EgressKindChain, ID: chain.ID}
			}
		}
	case "节点":
		for _, node := range s.Catalog.Nodes {
			if node.Name == name {
				return control.EgressRef{Kind: control.EgressKindNode, ID: node.ID}
			}
		}
	}
	return control.EgressRef{}
}

func labelForEgress(ref control.EgressRef, s snapshot) string {
	switch ref.Kind {
	case control.EgressKindDirect:
		return "直连"
	case control.EgressKindReject:
		return "拒绝"
	}
	switch ref.Kind {
	case control.EgressKindNode:
		if node, exists := s.NodesByID[ref.ID]; exists {
			return node.Name
		}
	case control.EgressKindGroup:
		if group, exists := s.GroupsByID[ref.ID]; exists {
			return group.Name
		}
	case control.EgressKindChain:
		if chain, exists := s.ChainsByID[ref.ID]; exists {
			return chain.Name
		}
	}
	return ref.ID
}
