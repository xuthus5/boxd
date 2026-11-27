package controlplane

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/xuthus5/boxd/control"
)

type terminalInboundStub struct {
	profiles []control.InboundProfile
	err      error
	calls    int
}

func (s *terminalInboundStub) List(context.Context) ([]control.InboundProfile, error) {
	s.calls++
	return append([]control.InboundProfile(nil), s.profiles...), s.err
}

func (s *terminalInboundStub) Get(context.Context, string) (control.InboundProfile, error) {
	return control.InboundProfile{}, errors.New("not implemented")
}

func (s *terminalInboundStub) Save(context.Context, control.InboundProfile) (control.InboundProfile, error) {
	return control.InboundProfile{}, errors.New("not implemented")
}

func (s *terminalInboundStub) Patch(context.Context, string, control.InboundPatch) (control.InboundProfile, error) {
	return control.InboundProfile{}, errors.New("not implemented")
}

func (s *terminalInboundStub) Delete(context.Context, string) error {
	return errors.New("not implemented")
}

type terminalResolverStub struct {
	ips   map[control.TerminalFamily]net.IP
	errs  map[control.TerminalFamily]error
	calls map[control.TerminalFamily]int
}

func newTerminalResolverStub() *terminalResolverStub {
	return &terminalResolverStub{
		ips:   make(map[control.TerminalFamily]net.IP),
		errs:  make(map[control.TerminalFamily]error),
		calls: make(map[control.TerminalFamily]int),
	}
}

func (s *terminalResolverStub) Resolve(_ context.Context, family control.TerminalFamily) (net.IP, error) {
	s.calls[family]++
	if err := s.errs[family]; err != nil {
		return nil, err
	}
	return s.ips[family], nil
}

func (s *terminalResolverStub) totalCalls() int {
	return s.calls[control.TerminalFamilyIPv4] + s.calls[control.TerminalFamilyIPv6]
}

func terminalMixed(host string, port uint16) control.InboundProfile {
	return control.InboundProfile{
		ID: "mixed", Name: "Mixed", Kind: control.InboundKindMixed, Enabled: true,
		Listen: control.ListenAddress{Host: host, Port: port},
	}
}

func terminalTestService(t *testing.T, profile control.InboundProfile, resolver *terminalResolverStub) *TerminalService {
	t.Helper()
	return NewTerminalServiceWithOptions(&terminalInboundStub{profiles: []control.InboundProfile{profile}}, TerminalOptions{Resolver: resolver})
}

func TestTerminalAccessExplicitAddresses(t *testing.T) {
	tests := []struct {
		name      string
		host      string
		family    control.TerminalFamily
		url       string
		wantCalls int
	}{
		{name: "ipv4", host: "127.0.0.1", family: control.TerminalFamilyIPv4, url: "http://127.0.0.1:1080"},
		{name: "ipv6", host: "2001:db8::10", family: control.TerminalFamilyIPv6, url: "http://[2001:db8::10]:1080"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			resolver := newTerminalResolverStub()
			access, err := terminalTestService(t, terminalMixed(test.host, 1080), resolver).Access(context.Background(), false)
			if err != nil {
				t.Fatalf("Access() error = %v", err)
			}
			if !access.Configured || access.Source == nil || access.Error != "" {
				t.Fatalf("access = %+v", access)
			}
			if len(access.Endpoints) != 1 {
				t.Fatalf("endpoints = %+v", access.Endpoints)
			}
			endpoint := access.Endpoints[0]
			if endpoint.Family != test.family || !endpoint.Available || endpoint.URL != test.url || len(endpoint.Commands) != 4 {
				t.Fatalf("endpoint = %+v", endpoint)
			}
			if resolver.totalCalls() != 0 {
				t.Fatalf("explicit address unexpectedly probed routes: %+v", resolver.calls)
			}
		})
	}
}

func TestTerminalAccessWildcardUsesDefaultRoutes(t *testing.T) {
	resolver := newTerminalResolverStub()
	resolver.ips[control.TerminalFamilyIPv4] = net.ParseIP("192.0.2.10")
	resolver.ips[control.TerminalFamilyIPv6] = net.ParseIP("2001:db8::20")
	access, err := terminalTestService(t, terminalMixed("::", 1080), resolver).Access(context.Background(), false)
	if err != nil {
		t.Fatalf("Access() error = %v", err)
	}
	if len(access.Endpoints) != 2 {
		t.Fatalf("endpoints = %+v", access.Endpoints)
	}
	if access.Endpoints[0].Family != control.TerminalFamilyIPv4 || access.Endpoints[0].URL != "http://192.0.2.10:1080" {
		t.Fatalf("IPv4 endpoint = %+v", access.Endpoints[0])
	}
	if access.Endpoints[1].Family != control.TerminalFamilyIPv6 || access.Endpoints[1].URL != "http://[2001:db8::20]:1080" {
		t.Fatalf("IPv6 endpoint = %+v", access.Endpoints[1])
	}
	if resolver.calls[control.TerminalFamilyIPv4] != 1 || resolver.calls[control.TerminalFamilyIPv6] != 1 {
		t.Fatalf("resolver calls = %+v", resolver.calls)
	}
}

func TestTerminalAccessIPv4WildcardOnlyProbesIPv4(t *testing.T) {
	resolver := newTerminalResolverStub()
	resolver.ips[control.TerminalFamilyIPv4] = net.ParseIP("198.51.100.7")
	access, err := terminalTestService(t, terminalMixed("0.0.0.0", 7890), resolver).Access(context.Background(), false)
	if err != nil {
		t.Fatalf("Access() error = %v", err)
	}
	if len(access.Endpoints) != 1 || access.Endpoints[0].URL != "http://198.51.100.7:7890" {
		t.Fatalf("endpoints = %+v", access.Endpoints)
	}
	if resolver.calls[control.TerminalFamilyIPv6] != 0 {
		t.Fatalf("IPv6 route was unexpectedly probed: %+v", resolver.calls)
	}
}

func TestTerminalAccessDualStackKeepsPartialFailure(t *testing.T) {
	resolver := newTerminalResolverStub()
	resolver.ips[control.TerminalFamilyIPv4] = net.ParseIP("192.0.2.11")
	resolver.errs[control.TerminalFamilyIPv6] = errors.New("no IPv6 route")
	access, err := terminalTestService(t, terminalMixed("::", 1080), resolver).Access(context.Background(), false)
	if err != nil {
		t.Fatalf("Access() error = %v", err)
	}
	if len(access.Endpoints) != 2 || !access.Endpoints[0].Available || access.Endpoints[1].Available {
		t.Fatalf("endpoints = %+v", access.Endpoints)
	}
	if !strings.Contains(access.Endpoints[1].Reason, "no IPv6 route") {
		t.Fatalf("reason = %q", access.Endpoints[1].Reason)
	}
}

func TestTerminalAccessConfigurationErrors(t *testing.T) {
	t.Run("no mixed", func(t *testing.T) {
		service := NewTerminalServiceWithOptions(&terminalInboundStub{profiles: []control.InboundProfile{{
			ID: "tun", Kind: control.InboundKindTun, Enabled: true,
		}}}, TerminalOptions{Resolver: newTerminalResolverStub()})
		access, err := service.Access(context.Background(), false)
		if err != nil {
			t.Fatalf("Access() error = %v", err)
		}
		if access.Configured || !strings.Contains(access.Error, "Mixed") {
			t.Fatalf("access = %+v", access)
		}
	})
	t.Run("missing port", func(t *testing.T) {
		resolver := newTerminalResolverStub()
		access, err := terminalTestService(t, terminalMixed("127.0.0.1", 0), resolver).Access(context.Background(), false)
		if err != nil {
			t.Fatalf("Access() error = %v", err)
		}
		if !access.Configured || access.Error == "" || resolver.totalCalls() != 0 {
			t.Fatalf("access = %+v calls = %+v", access, resolver.calls)
		}
	})
}

func TestTerminalAccessRejectsLinkLocalIPv6(t *testing.T) {
	access, err := terminalTestService(t, terminalMixed("fe80::1", 1080), newTerminalResolverStub()).Access(context.Background(), false)
	if err != nil {
		t.Fatalf("Access() error = %v", err)
	}
	if len(access.Endpoints) != 1 || access.Endpoints[0].Available || !strings.Contains(access.Endpoints[0].Reason, "IPv6") {
		t.Fatalf("endpoints = %+v", access.Endpoints)
	}
}

func TestTerminalCommandTemplates(t *testing.T) {
	commands := terminalCommands("http://[2001:db8::20]:1080")
	if len(commands) != 4 {
		t.Fatalf("commands = %+v", commands)
	}
	want := map[string]string{
		"bash":       `export http_proxy="http://[2001:db8::20]:1080" https_proxy="http://[2001:db8::20]:1080" HTTP_PROXY="http://[2001:db8::20]:1080" HTTPS_PROXY="http://[2001:db8::20]:1080"`,
		"fish":       `set -x http_proxy "http://[2001:db8::20]:1080"; set -x https_proxy "http://[2001:db8::20]:1080"; set -x HTTP_PROXY "http://[2001:db8::20]:1080"; set -x HTTPS_PROXY "http://[2001:db8::20]:1080"`,
		"powershell": `$env:HTTP_PROXY="http://[2001:db8::20]:1080"; $env:HTTPS_PROXY="http://[2001:db8::20]:1080"`,
		"cmd":        `set "http_proxy=http://[2001:db8::20]:1080" && set "https_proxy=http://[2001:db8::20]:1080"`,
	}
	for _, command := range commands {
		if command.Command != want[command.ID] {
			t.Fatalf("%s command = %q", command.ID, command.Command)
		}
	}
}

func TestTerminalAccessCacheAndRefresh(t *testing.T) {
	resolver := newTerminalResolverStub()
	resolver.ips[control.TerminalFamilyIPv4] = net.ParseIP("192.0.2.12")
	resolver.ips[control.TerminalFamilyIPv6] = net.ParseIP("2001:db8::12")
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	service := NewTerminalServiceWithOptions(&terminalInboundStub{profiles: []control.InboundProfile{terminalMixed("::", 1080)}}, TerminalOptions{
		Resolver: resolver,
		Now:      func() time.Time { return now },
	})
	if _, err := service.Access(context.Background(), false); err != nil {
		t.Fatalf("first Access() error = %v", err)
	}
	if resolver.totalCalls() != 2 {
		t.Fatalf("first calls = %+v", resolver.calls)
	}
	if _, err := service.Access(context.Background(), false); err != nil {
		t.Fatalf("cached Access() error = %v", err)
	}
	if resolver.totalCalls() != 2 {
		t.Fatalf("cache was not used: %+v", resolver.calls)
	}
	now = now.Add(61 * time.Second)
	if _, err := service.Access(context.Background(), false); err != nil {
		t.Fatalf("expired Access() error = %v", err)
	}
	if resolver.totalCalls() != 4 {
		t.Fatalf("expired cache was not refreshed: %+v", resolver.calls)
	}
	if _, err := service.Access(context.Background(), true); err != nil {
		t.Fatalf("refresh Access() error = %v", err)
	}
	if resolver.totalCalls() != 6 {
		t.Fatalf("manual refresh did not bypass cache: %+v", resolver.calls)
	}
}

func TestTerminalAccessCachesFailuresBriefly(t *testing.T) {
	resolver := newTerminalResolverStub()
	resolver.errs[control.TerminalFamilyIPv4] = errors.New("no IPv4 route")
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	service := NewTerminalServiceWithOptions(&terminalInboundStub{profiles: []control.InboundProfile{terminalMixed("0.0.0.0", 1080)}}, TerminalOptions{
		Resolver: resolver,
		Now:      func() time.Time { return now },
	})
	if _, err := service.Access(context.Background(), false); err != nil {
		t.Fatalf("first Access() error = %v", err)
	}
	now = now.Add(4 * time.Second)
	if _, err := service.Access(context.Background(), false); err != nil {
		t.Fatalf("cached failure Access() error = %v", err)
	}
	if resolver.totalCalls() != 1 {
		t.Fatalf("failure cache was not used: %+v", resolver.calls)
	}
	now = now.Add(2 * time.Second)
	if _, err := service.Access(context.Background(), false); err != nil {
		t.Fatalf("expired failure Access() error = %v", err)
	}
	if resolver.totalCalls() != 2 {
		t.Fatalf("failure cache did not expire: %+v", resolver.calls)
	}
}
