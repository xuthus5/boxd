package singboxconfig_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/internal/adapters/outbound/singboxconfig"
)

func TestCompilerRendersStableManagedConfig(t *testing.T) {
	state := control.DefaultDesiredState()
	state.Nodes = []control.Node{{
		ID:       "hk-01",
		Name:     "Hong Kong",
		Protocol: "shadowsocks",
		Server:   "127.0.0.1",
		Port:     8388,
		Options: map[string]any{
			"method":   "aes-128-gcm",
			"password": "secret",
		},
	}}
	state.Groups = []control.Group{{
		ID:       "smart",
		Name:     "Smart",
		Kind:     control.GroupKindURLTest,
		Members:  []string{"hk-01"},
		Selected: "hk-01",
	}}
	state.Chains = []control.ProxyChain{{
		ID:   "relay",
		Name: "Relay",
		Hops: []control.ProxyHop{
			{Kind: control.EgressKindNode, ID: "hk-01"},
			{Kind: control.EgressKindGroup, ID: "smart"},
		},
	}}
	state.Routes.DefaultEgress = control.EgressRef{Kind: control.EgressKindChain, ID: "relay"}
	for index := range state.Routes.Layers {
		if state.Routes.Layers[index].ID == control.RouteLayerAdsReject {
			state.Routes.Layers[index].Enabled = true
		}
	}
	state.Routes.Rules = []control.RouteRule{{
		ID:     "media",
		Name:   "Media",
		Action: control.RouteActionEgress,
		Egress: control.EgressRef{Kind: control.EgressKindGroup, ID: "smart"},
		Match: control.RouteMatch{
			DomainSuffixes: []string{".netflix.com"},
			ProcessNames:   []string{"chrome.exe"},
		},
	}}

	compiler := singboxconfig.New()
	first, err := compiler.Compile(context.Background(), state)
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	second, err := compiler.Compile(context.Background(), state)
	if err != nil {
		t.Fatalf("Compile() second error = %v", err)
	}
	if first.Revision == "" || first.Revision != second.Revision {
		t.Fatalf("revision = %q and %q, want stable non-empty revision", first.Revision, second.Revision)
	}

	var document map[string]any
	if err := json.Unmarshal(first.Body, &document); err != nil {
		t.Fatalf("generated config is not JSON: %v", err)
	}
	outbounds := document["outbounds"].([]any)
	if !hasOutboundTag(outbounds, control.NodeTag("hk-01")) || !hasOutboundTag(outbounds, control.GroupTag("smart")) || !hasOutboundTag(outbounds, control.ChainTag("relay")) {
		t.Fatalf("outbounds = %#v, want node, group, and chain tags", outbounds)
	}
	route := document["route"].(map[string]any)
	if route["final"] != control.ChainTag("relay") {
		t.Fatalf("route.final = %v, want chain tag", route["final"])
	}
	if route["find_process"] != true {
		t.Fatalf("route.find_process = %v, want true", route["find_process"])
	}
	if len(route["rule_set"].([]any)) != 5 {
		t.Fatalf("route.rule_set = %#v, want 3 definitions", route["rule_set"])
	}
	dns := document["dns"].(map[string]any)
	if dns["final"] != "dns-foreign" {
		t.Fatalf("dns.final = %v, want dns-foreign", dns["final"])
	}
}

func TestCompilerUsesRuntimeLogLevelFromContext(t *testing.T) {
	state := control.DefaultDesiredState()
	for _, test := range []struct {
		name  string
		ctx   context.Context
		level string
	}{
		{name: "default", ctx: context.Background(), level: control.RuntimeLogLevelInfo},
		{name: "debug", ctx: control.WithRuntimeLogLevel(context.Background(), control.RuntimeLogLevelDebug), level: control.RuntimeLogLevelDebug},
		{name: "warning", ctx: control.WithRuntimeLogLevel(context.Background(), "WARNING"), level: control.RuntimeLogLevelWarn},
		{name: "invalid", ctx: control.WithRuntimeLogLevel(context.Background(), "verbose"), level: control.RuntimeLogLevelInfo},
	} {
		t.Run(test.name, func(t *testing.T) {
			document, err := singboxconfig.New().Compile(test.ctx, state)
			if err != nil {
				t.Fatalf("Compile() error = %v", err)
			}
			var compiled map[string]any
			if err := json.Unmarshal(document.Body, &compiled); err != nil {
				t.Fatalf("generated config is not JSON: %v", err)
			}
			got := compiled["log"].(map[string]any)["level"]
			if got != test.level {
				t.Fatalf("log.level = %v, want %q", got, test.level)
			}
		})
	}
}

func TestCompilerEmitsEnabledPolicyLayersInOrder(t *testing.T) {
	state := control.DefaultDesiredState()
	for index := range state.Routes.Layers {
		state.Routes.Layers[index].Enabled = false
	}
	for index := range state.Routes.Layers {
		switch state.Routes.Layers[index].ID {
		case control.RouteLayerAdsReject, control.RouteLayerCNDomainDirect:
			state.Routes.Layers[index].Enabled = true
		}
	}
	document, err := singboxconfig.New().Compile(context.Background(), state)
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	var compiled map[string]any
	if err := json.Unmarshal(document.Body, &compiled); err != nil {
		t.Fatalf("generated config is not JSON: %v", err)
	}
	rules := compiled["route"].(map[string]any)["rules"].([]any)
	if len(rules) != 3 {
		t.Fatalf("rules = %#v, want sniff plus two policy layers", rules)
	}
	ads := rules[1].(map[string]any)
	if ads["action"] != "reject" {
		t.Fatalf("ads layer action = %v, want reject", ads["action"])
	}
	if sets := ads["rule_set"].([]any); len(sets) != 1 || sets[0] != "geosite-ads" {
		t.Fatalf("ads layer rule_set = %#v", ads["rule_set"])
	}
	china := rules[2].(map[string]any)
	if china["action"] != "route" || china["outbound"] != "direct" {
		t.Fatalf("china layer = %#v, want direct route", china)
	}
	if sets := china["rule_set"].([]any); len(sets) != 1 || sets[0] != "geosite-cn" {
		t.Fatalf("china layer rule_set = %#v", china["rule_set"])
	}
}
func TestCompilerPlacesSpecificServiceLayersBeforeProxyCore(t *testing.T) {
	state := control.DefaultDesiredState()
	for index := range state.Routes.Layers {
		state.Routes.Layers[index].Enabled = false
	}
	for index := range state.Routes.Layers {
		switch state.Routes.Layers[index].ID {
		case control.RouteLayerAIServices, control.RouteLayerProxyCore:
			state.Routes.Layers[index].Enabled = true
		}
	}
	for _, name := range []string{"geosite-openai", "geosite-anthropic", "geosite-google-gemini", "geosite-github-copilot"} {
		definition, ok := control.RuleSetDefinitionByCatalogName(name)
		if !ok {
			t.Fatalf("rule set %q is missing from the catalog", name)
		}
		state.RuleSets = append(state.RuleSets, definition)
	}
	document, err := singboxconfig.New().Compile(context.Background(), state)
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	var compiled map[string]any
	if err := json.Unmarshal(document.Body, &compiled); err != nil {
		t.Fatalf("generated config is not JSON: %v", err)
	}
	rules := compiled["route"].(map[string]any)["rules"].([]any)
	if len(rules) != 3 {
		t.Fatalf("rules = %#v, want sniff plus AI and proxy layers", rules)
	}
	ai := rules[1].(map[string]any)
	if !containsString(ai["rule_set"], "geosite-openai") {
		t.Fatalf("first policy rule = %#v, want AI services", ai)
	}
	proxy := rules[2].(map[string]any)
	if !containsString(proxy["rule_set"], "geosite-gfw") {
		t.Fatalf("second policy rule = %#v, want proxy core", proxy)
	}
}

func TestCompilerUsesRouteLayerMatchOverride(t *testing.T) {
	state := control.DefaultDesiredState()
	for index := range state.Routes.Layers {
		state.Routes.Layers[index].Enabled = state.Routes.Layers[index].ID == control.RouteLayerProxyCore
	}
	match := control.RouteMatch{Domains: []string{"api.example.com"}}
	for index := range state.Routes.Layers {
		if state.Routes.Layers[index].ID == control.RouteLayerProxyCore {
			state.Routes.Layers[index].Match = &match
		}
	}
	document, err := singboxconfig.New().Compile(context.Background(), state)
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	var compiled map[string]any
	if err := json.Unmarshal(document.Body, &compiled); err != nil {
		t.Fatalf("generated config is not JSON: %v", err)
	}
	rules := compiled["route"].(map[string]any)["rules"].([]any)
	if len(rules) != 2 {
		t.Fatalf("rules = %#v, want sniff plus proxy layer", rules)
	}
	proxy := rules[1].(map[string]any)
	if !containsString(proxy["domain"], "api.example.com") {
		t.Fatalf("proxy rule = %#v, want custom domain match", proxy)
	}
	if _, exists := proxy["rule_set"]; exists {
		t.Fatalf("proxy rule = %#v, want rule_set removed by match override", proxy)
	}
}

func containsString(value any, target string) bool {
	values, ok := value.([]any)
	if !ok {
		return false
	}
	for _, item := range values {
		if item == target {
			return true
		}
	}
	return false
}
func hasOutboundTag(outbounds []any, tag string) bool {
	for _, item := range outbounds {
		outbound, ok := item.(map[string]any)
		if ok && outbound["tag"] == tag {
			return true
		}
	}
	return false
}

func TestCompilerUsesManagedRuleSetDefinitions(t *testing.T) {
	state := control.DefaultDesiredState()
	for index := range state.Routes.Layers {
		state.Routes.Layers[index].Enabled = false
	}
	state.RuleSets = append(state.RuleSets, control.RuleSetDefinition{
		Name: "custom-ads", URL: "https://example.com/custom-ads.srs", Format: control.RuleSetFormatSource, Enabled: true,
	})
	state.Routes.Rules = []control.RouteRule{{
		ID: "ads", Name: "Ads", Action: control.RouteActionReject,
		Match: control.RouteMatch{RuleSets: []string{"custom-ads"}},
	}}
	document, err := singboxconfig.New().Compile(context.Background(), state)
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	var compiled map[string]any
	if err := json.Unmarshal(document.Body, &compiled); err != nil {
		t.Fatalf("generated config is not JSON: %v", err)
	}
	route := compiled["route"].(map[string]any)
	ruleSets := route["rule_set"].([]any)
	var custom map[string]any
	for _, item := range ruleSets {
		definition := item.(map[string]any)
		if definition["tag"] == "custom-ads" {
			custom = definition
			break
		}
	}
	if custom == nil || custom["url"] != "https://example.com/custom-ads.srs" || custom["format"] != "source" {
		t.Fatalf("custom rule set = %#v, all definitions = %#v", custom, ruleSets)
	}
}

func TestCompilerRendersOrderedDNSRules(t *testing.T) {
	state := control.DefaultDesiredState()
	state.RuleSets = append(state.RuleSets, control.RuleSetDefinition{
		Name: "geosite-openai", URL: "https://example.com/openai.srs", Format: control.RuleSetFormatBinary, Enabled: true,
	})
	state.DNS.Rules = []control.DNSRule{
		{
			ID:     "dns-rule-ai",
			Name:   "AI services",
			Match:  control.DNSRuleMatch{RuleSets: []string{"geosite-openai"}, QueryTypes: []string{"A", "AAAA"}, InboundIDs: []string{"mixed"}, SourceIPCIDRs: []string{"192.168.0.0/16"}},
			Action: control.DNSRuleActionRoute,
			Target: control.DNSRouteTargetForeign,
		},
		{
			ID:     "dns-rule-ads",
			Name:   "Ads",
			Match:  control.DNSRuleMatch{Domains: []string{"ads.example.com"}},
			Action: control.DNSRuleActionPredefined,
			RCode:  "NOERROR",
		},
		{
			ID:     "dns-rule-bad",
			Name:   "Reject bad domains",
			Match:  control.DNSRuleMatch{DomainSuffixes: []string{".bad.example"}},
			Action: control.DNSRuleActionReject,
		},
	}
	document, err := singboxconfig.New().Compile(context.Background(), state)
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	var compiled map[string]any
	if err := json.Unmarshal(document.Body, &compiled); err != nil {
		t.Fatalf("generated config is not JSON: %v", err)
	}
	dns := compiled["dns"].(map[string]any)
	rules := dns["rules"].([]any)
	if len(rules) != 3 {
		t.Fatalf("dns.rules = %#v, want three rules", rules)
	}
	ai := rules[0].(map[string]any)
	if ai["action"] != "route" || ai["server"] != "dns-foreign" || !containsString(ai["query_type"], "AAAA") {
		t.Fatalf("AI DNS rule = %#v", ai)
	}
	if inbounds := ai["inbound"].([]any); len(inbounds) != 1 || inbounds[0] != control.InboundTag("mixed") {
		t.Fatalf("AI DNS inbound = %#v", ai["inbound"])
	}
	ads := rules[1].(map[string]any)
	if ads["action"] != "predefined" || ads["rcode"] != "NOERROR" {
		t.Fatalf("ads DNS rule = %#v", ads)
	}
	reject := rules[2].(map[string]any)
	if reject["action"] != "reject" {
		t.Fatalf("reject DNS rule = %#v", reject)
	}
	route := compiled["route"].(map[string]any)
	if !containsRuleSetTag(route["rule_set"], "geosite-openai") {
		t.Fatalf("route.rule_set = %#v, want DNS rule set", route["rule_set"])
	}
}

func containsRuleSetTag(value any, target string) bool {
	items, ok := value.([]any)
	if !ok {
		return false
	}
	for _, item := range items {
		definition, ok := item.(map[string]any)
		if ok && definition["tag"] == target {
			return true
		}
	}
	return false
}
