package controlplane

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/xuthus5/boxd/control"
)

const (
	defaultTerminalCacheTTL        = time.Minute
	defaultTerminalFailureCacheTTL = 5 * time.Second
	defaultTerminalRouteTimeout    = 2 * time.Second
)

// TerminalRouteResolver looks up the local egress address for one IP family.
type TerminalRouteResolver interface {
	Resolve(ctx context.Context, family control.TerminalFamily) (net.IP, error)
}

// TerminalOptions customizes address discovery and cache timing.
type TerminalOptions struct {
	Resolver        TerminalRouteResolver
	Now             func() time.Time
	CacheTTL        time.Duration
	FailureCacheTTL time.Duration
}

// TerminalService resolves the first enabled Mixed inbound through the local
// default route. Results are cached because terminal setup is an occasional task.
type TerminalService struct {
	inbounds control.InboundAPI
	resolver TerminalRouteResolver
	now      func() time.Time

	cacheTTL        time.Duration
	failureCacheTTL time.Duration

	mu     sync.Mutex
	cached terminalCacheEntry
}

type terminalCacheEntry struct {
	valid     bool
	key       string
	access    control.TerminalAccess
	expiresAt time.Time
}

var _ control.TerminalAPI = (*TerminalService)(nil)

// NewTerminalService constructs the production terminal access service.
func NewTerminalService(inbounds control.InboundAPI) *TerminalService {
	return NewTerminalServiceWithOptions(inbounds, TerminalOptions{})
}

// NewTerminalServiceWithOptions constructs a terminal service with injectable
// route discovery and clock behavior for focused tests.
func NewTerminalServiceWithOptions(inbounds control.InboundAPI, options TerminalOptions) *TerminalService {
	resolver := options.Resolver
	if resolver == nil {
		resolver = defaultTerminalRouteResolver{}
	}
	now := options.Now
	if now == nil {
		now = time.Now
	}
	cacheTTL := options.CacheTTL
	if cacheTTL <= 0 {
		cacheTTL = defaultTerminalCacheTTL
	}
	failureCacheTTL := options.FailureCacheTTL
	if failureCacheTTL <= 0 {
		failureCacheTTL = defaultTerminalFailureCacheTTL
	}
	return &TerminalService{
		inbounds:        inbounds,
		resolver:        resolver,
		now:             now,
		cacheTTL:        cacheTTL,
		failureCacheTTL: failureCacheTTL,
	}
}

// Access returns copy-ready terminal proxy commands for the first enabled Mixed
// inbound. refresh bypasses a still-valid cache entry.
func (s *TerminalService) Access(ctx context.Context, refresh bool) (control.TerminalAccess, error) {
	if s == nil || s.inbounds == nil {
		return control.TerminalAccess{}, errors.New("terminal service is unavailable")
	}
	inbounds, err := s.inbounds.List(ctx)
	if err != nil {
		return control.TerminalAccess{}, err
	}
	now := s.now().UTC()
	inbound, ok := firstEnabledMixed(inbounds)
	if !ok {
		return control.TerminalAccess{
			Configured: false,
			Endpoints:  []control.TerminalEndpoint{},
			CheckedAt:  now,
			Error:      "未找到已启用的 Mixed 入口",
		}, nil
	}
	key := terminalCacheKey(inbound)

	s.mu.Lock()
	defer s.mu.Unlock()
	if !refresh && s.cached.valid && s.cached.key == key && now.Before(s.cached.expiresAt) {
		return cloneTerminalAccess(s.cached.access), nil
	}

	access := s.resolve(ctx, inbound, now)
	ttl := s.cacheTTL
	if !terminalAccessHasAvailableEndpoint(access) {
		ttl = s.failureCacheTTL
	}
	access.CacheExpiresAt = now.Add(ttl)
	s.cached = terminalCacheEntry{
		valid:     true,
		key:       key,
		access:    cloneTerminalAccess(access),
		expiresAt: access.CacheExpiresAt,
	}
	return access, nil
}

func firstEnabledMixed(inbounds []control.InboundProfile) (control.InboundProfile, bool) {
	for _, inbound := range inbounds {
		if inbound.Enabled && inbound.Kind == control.InboundKindMixed {
			return inbound, true
		}
	}
	return control.InboundProfile{}, false
}

func terminalCacheKey(inbound control.InboundProfile) string {
	return strings.Join([]string{
		inbound.ID,
		inbound.Name,
		strings.TrimSpace(inbound.Listen.Host),
		strconv.Itoa(int(inbound.Listen.Port)),
	}, "|")
}

func (s *TerminalService) resolve(ctx context.Context, inbound control.InboundProfile, now time.Time) control.TerminalAccess {
	access := control.TerminalAccess{
		Configured: true,
		Source: &control.TerminalSource{
			ID:     inbound.ID,
			Name:   inbound.Name,
			Listen: inbound.Listen,
		},
		Endpoints: []control.TerminalEndpoint{},
		CheckedAt: now,
	}
	if inbound.Listen.Port == 0 {
		access.Error = "Mixed 入口端口未配置"
		return access
	}

	host := normalizeTerminalListenHost(inbound.Listen.Host)
	ip := parseTerminalListenIP(host)
	if ip == nil {
		access.Error = fmt.Sprintf("Mixed 监听地址 %q 不是有效的 IP 地址", inbound.Listen.Host)
		return access
	}
	if ip.IsUnspecified() {
		if ip.To4() != nil {
			access.Endpoints = append(access.Endpoints, s.resolveDefaultRouteEndpoint(ctx, control.TerminalFamilyIPv4, inbound.Listen.Port))
		} else {
			access.Endpoints = append(access.Endpoints,
				s.resolveDefaultRouteEndpoint(ctx, control.TerminalFamilyIPv4, inbound.Listen.Port),
				s.resolveDefaultRouteEndpoint(ctx, control.TerminalFamilyIPv6, inbound.Listen.Port),
			)
		}
		return access
	}

	family := control.TerminalFamilyIPv4
	if ip.To4() == nil {
		family = control.TerminalFamilyIPv6
	}
	access.Endpoints = append(access.Endpoints, terminalEndpoint(family, ip.String(), inbound.Listen.Port, ip))
	return access
}

func normalizeTerminalListenHost(host string) string {
	host = strings.TrimSpace(host)
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	}
	return host
}

func parseTerminalListenIP(host string) net.IP {
	if host == "" {
		return nil
	}
	if index := strings.LastIndexByte(host, '%'); index >= 0 {
		host = host[:index]
	}
	return net.ParseIP(host)
}

func (s *TerminalService) resolveDefaultRouteEndpoint(ctx context.Context, family control.TerminalFamily, port uint16) control.TerminalEndpoint {
	ip, err := s.resolver.Resolve(ctx, family)
	if err != nil {
		return unavailableTerminalEndpoint(family, port, fmt.Sprintf("无法检测默认 %s 出口地址：%v", terminalFamilyLabel(family), err))
	}
	if err := validateTerminalRouteIP(ip, family); err != nil {
		return unavailableTerminalEndpoint(family, port, err.Error())
	}
	return terminalEndpoint(family, ip.String(), port, ip)
}

func terminalEndpoint(family control.TerminalFamily, host string, port uint16, ip net.IP) control.TerminalEndpoint {
	endpoint := control.TerminalEndpoint{
		Family: family,
		Host:   host,
		Port:   port,
	}
	if ip != nil && ip.To4() == nil && ip.IsLinkLocalUnicast() {
		return unavailableTerminalEndpoint(family, port, "链路本地 IPv6 地址不能用于终端代理")
	}
	endpoint.Available = true
	endpoint.URL = "http://" + net.JoinHostPort(host, strconv.Itoa(int(port)))
	endpoint.Commands = terminalCommands(endpoint.URL)
	return endpoint
}

func unavailableTerminalEndpoint(family control.TerminalFamily, port uint16, reason string) control.TerminalEndpoint {
	return control.TerminalEndpoint{Family: family, Port: port, Available: false, Reason: reason}
}

func validateTerminalRouteIP(ip net.IP, family control.TerminalFamily) error {
	if ip == nil {
		return errors.New("路由探测未返回本地地址")
	}
	if family == control.TerminalFamilyIPv4 && ip.To4() == nil {
		return errors.New("路由探测返回了非 IPv4 地址")
	}
	if family == control.TerminalFamilyIPv6 && (ip.To4() != nil || ip.To16() == nil) {
		return errors.New("路由探测返回了非 IPv6 地址")
	}
	if ip.IsUnspecified() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsMulticast() {
		return fmt.Errorf("路由探测返回了不可用的 %s 地址 %s", terminalFamilyLabel(family), ip.String())
	}
	return nil
}

func terminalFamilyLabel(family control.TerminalFamily) string {
	if family == control.TerminalFamilyIPv6 {
		return "IPv6"
	}
	return "IPv4"
}

func terminalAccessHasAvailableEndpoint(access control.TerminalAccess) bool {
	for _, endpoint := range access.Endpoints {
		if endpoint.Available {
			return true
		}
	}
	return false
}

func terminalCommands(url string) []control.TerminalCommand {
	return []control.TerminalCommand{
		{ID: "bash", Label: "Bash / Zsh", Command: `export http_proxy="` + url + `" https_proxy="` + url + `" HTTP_PROXY="` + url + `" HTTPS_PROXY="` + url + `"`},
		{ID: "fish", Label: "Fish", Command: `set -x http_proxy "` + url + `"; set -x https_proxy "` + url + `"; set -x HTTP_PROXY "` + url + `"; set -x HTTPS_PROXY "` + url + `"`},
		{ID: "powershell", Label: "PowerShell", Command: `$env:HTTP_PROXY="` + url + `"; $env:HTTPS_PROXY="` + url + `"`},
		{ID: "cmd", Label: "Command Prompt", Command: `set "http_proxy=` + url + `" && set "https_proxy=` + url + `"`},
	}
}

func cloneTerminalAccess(access control.TerminalAccess) control.TerminalAccess {
	clone := access
	if access.Source != nil {
		source := *access.Source
		clone.Source = &source
	}
	clone.Endpoints = make([]control.TerminalEndpoint, len(access.Endpoints))
	for index, endpoint := range access.Endpoints {
		clone.Endpoints[index] = endpoint
		clone.Endpoints[index].Commands = append([]control.TerminalCommand(nil), endpoint.Commands...)
	}
	return clone
}

type defaultTerminalRouteResolver struct{}

func (defaultTerminalRouteResolver) Resolve(ctx context.Context, family control.TerminalFamily) (net.IP, error) {
	network, target := "udp4", "1.1.1.1:53"
	if family == control.TerminalFamilyIPv6 {
		network, target = "udp6", "[2606:4700:4700::1111]:53"
	} else if family != control.TerminalFamilyIPv4 {
		return nil, fmt.Errorf("unsupported address family %q", family)
	}
	dialCtx, cancel := context.WithTimeout(ctx, defaultTerminalRouteTimeout)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(dialCtx, network, target)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	address, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok {
		return nil, fmt.Errorf("unexpected local address type %T", conn.LocalAddr())
	}
	return address.IP, nil
}
