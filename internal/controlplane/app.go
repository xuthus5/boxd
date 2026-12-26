// Package controlplane implements the public control application contract.
package controlplane

import (
	"context"
	"log/slog"

	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/kernel"
)

// App composes the initial control-plane use cases. Additional business modules
// are attached here as their public APIs become stable.
type App struct {
	kernel        control.KernelAPI
	config        control.ConfigAPI
	setup         control.SetupAPI
	inbounds      control.InboundAPI
	egress        control.EgressAPI
	subscriptions control.SubscriptionAPI
	scheduler     control.SchedulerAPI
	nodes         control.NodeAPI
	policies      control.PolicyAPI
	routes        control.RouteAPI
	dns           control.DNSAPI
	ruleSets      control.RuleSetAPI
	settings      control.SettingsAPI
	observability control.ObservabilityAPI
	activityLogs  control.ActivityLogAPI
	audit         control.AuditAPI
	terminal      control.TerminalAPI
}

var _ control.Application = (*App)(nil)

// Dependencies contains optional outbound ports used by application modules.
// A missing dependency keeps CRUD available and returns an explicit error only
// for operations that require the missing capability.
type Dependencies struct {
	Downloader           control.Downloader
	SubscriptionParser   control.SubscriptionParser
	NodeCodec            control.NodeCodec
	NodeProber           control.NodeProber
	DNSProber            control.DNSProber
	RuleSetRepository    control.RuleSetRepository
	TestResultRepository control.TestResultRepository
	AuditRepository      control.AuditRepository
	Logger               *slog.Logger
}

// New constructs the application facade through constructor injection.
func New(kernelManager kernel.Manager, configStore kernel.ConfigStore, settingsRepository control.SettingsRepository, profileService *ProfileService) *App {
	return NewWithDependencies(kernelManager, configStore, settingsRepository, profileService, Dependencies{})
}

// NewWithDependencies constructs the full application facade. The composition
// root calls this function; focused tests can use New for a smaller surface.
func NewWithDependencies(kernelManager kernel.Manager, configStore kernel.ConfigStore, settingsRepository control.SettingsRepository, profileService *ProfileService, dependencies Dependencies) *App {
	routes := NewRouteService(profileService)
	dns := NewDNSService(profileService, kernelManager)
	activityLogs := NewActivityService(0)
	operationLogs := NewOperationLogger(activityLogs, dependencies.Logger)
	audit := NewAuditService(dependencies.AuditRepository)
	audit.SetOperationLogger(operationLogs)
	settingsService := NewSettingsService(settingsRepository)
	settingsService.SetAuditor(audit)
	runtimeLogLevel := control.DefaultRuntimeLogLevel
	if settingsRepository != nil {
		if setting, found, err := settingsRepository.Get(context.Background(), control.SettingRuntimeLogLevel); err == nil && found && control.ValidRuntimeLogLevel(setting.Value) {
			runtimeLogLevel = control.NormalizeRuntimeLogLevel(setting.Value)
		}
	}
	activityLogs.SetMinLevel(runtimeLogLevel)
	operationLogs.SetMinLevel(runtimeLogLevel)
	if profileService != nil {
		profileService.SetRuntimeLogLevelProvider(func(ctx context.Context) string {
			if settingsRepository == nil {
				return control.DefaultRuntimeLogLevel
			}
			setting, found, err := settingsRepository.Get(ctx, control.SettingRuntimeLogLevel)
			if err != nil || !found || !control.ValidRuntimeLogLevel(setting.Value) {
				return control.DefaultRuntimeLogLevel
			}
			return control.NormalizeRuntimeLogLevel(setting.Value)
		})
	}
	settingsService.SetRuntimeLogLevelChanged(func(ctx context.Context, level string) error {
		if profileService != nil {
			if _, err := profileService.Reconcile(ctx, kernel.ApplyOptions{
				Source:           "settings",
				RestartIfRunning: true,
			}); err != nil {
				return err
			}
		}
		activityLogs.SetMinLevel(level)
		operationLogs.SetMinLevel(level)
		return nil
	})
	subscriptions := NewSubscriptionService(profileService, dependencies.Downloader, dependencies.SubscriptionParser, settingsService)
	subscriptions.SetOperationLogger(operationLogs)
	if profileService != nil {
		profileService.SetAuditor(audit)
		profileService.SetOperationLogger(operationLogs)
	}
	kernelService := NewKernelService(kernelManager)
	kernelService.SetAuditor(audit)
	kernelService.SetOperationLogger(operationLogs)
	configService := NewConfigService(kernelManager, configStore, profileService)
	configService.SetAuditor(audit)
	ruleSetService := NewRuleSetService(profileService, dependencies.RuleSetRepository, dependencies.Downloader)
	ruleSetService.SetAuditor(audit)
	nodeService := NewNodeService(profileService, kernelManager, dependencies.TestResultRepository, dependencies.NodeCodec, dependencies.NodeProber)
	nodeService.SetAuditor(audit)
	dns.SetAuditor(audit)
	dns.SetProber(dependencies.DNSProber)
	inboundService := NewInboundService(profileService)
	return &App{
		kernel:        kernelService,
		config:        configService,
		setup:         NewSetupService(profileService, kernelManager),
		inbounds:      inboundService,
		egress:        NewEgressService(profileService, kernelManager),
		subscriptions: subscriptions,
		scheduler:     NewSchedulerService(subscriptions, SchedulerOptions{Settings: settingsService}),
		nodes:         nodeService,
		policies:      NewPolicyService(routes, dns),
		routes:        routes,
		dns:           dns,
		ruleSets:      ruleSetService,
		settings:      settingsService,
		observability: NewObservabilityService(kernelManager, profileService),
		activityLogs:  activityLogs,
		audit:         audit,
		terminal:      NewTerminalService(inboundService),
	}
}

func (a *App) Kernel() control.KernelAPI               { return a.kernel }
func (a *App) Config() control.ConfigAPI               { return a.config }
func (a *App) Setup() control.SetupAPI                 { return a.setup }
func (a *App) Inbounds() control.InboundAPI            { return a.inbounds }
func (a *App) Egress() control.EgressAPI               { return a.egress }
func (a *App) Subscriptions() control.SubscriptionAPI  { return a.subscriptions }
func (a *App) Scheduler() control.SchedulerAPI         { return a.scheduler }
func (a *App) Nodes() control.NodeAPI                  { return a.nodes }
func (a *App) Policies() control.PolicyAPI             { return a.policies }
func (a *App) Routes() control.RouteAPI                { return a.routes }
func (a *App) DNS() control.DNSAPI                     { return a.dns }
func (a *App) RuleSets() control.RuleSetAPI            { return a.ruleSets }
func (a *App) Settings() control.SettingsAPI           { return a.settings }
func (a *App) Observability() control.ObservabilityAPI { return a.observability }
func (a *App) ActivityLogs() control.ActivityLogAPI    { return a.activityLogs }
func (a *App) Audit() control.AuditAPI                 { return a.audit }
func (a *App) Terminal() control.TerminalAPI           { return a.terminal }
