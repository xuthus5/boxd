package controlplane

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/kernel"
)

type SetupService struct {
	profile *ProfileService
	manager kernel.Manager
}

var _ control.SetupAPI = (*SetupService)(nil)

func NewSetupService(profile *ProfileService, manager kernel.Manager) *SetupService {
	return &SetupService{profile: profile, manager: manager}
}

func (s *SetupService) EnsureDefaults(ctx context.Context) (control.DesiredState, error) {
	if s.profile == nil {
		return control.DesiredState{}, kernel.NewError(kernel.ErrCodeInternal, "setup.ensure_defaults", "profile service is unavailable")
	}
	return s.profile.EnsureDefaults(ctx)
}

func (s *SetupService) Capabilities(context.Context) (kernel.EngineDescriptor, error) {
	return kernel.EngineDescriptor{
		Kind:         s.manager.Kind(),
		Version:      s.manager.Version(),
		Capabilities: s.manager.Capabilities(),
	}, nil
}

type InboundService struct {
	profile *ProfileService
}

var _ control.InboundAPI = (*InboundService)(nil)

func NewInboundService(profile *ProfileService) *InboundService {
	return &InboundService{profile: profile}
}

func (s *InboundService) List(ctx context.Context) ([]control.InboundProfile, error) {
	state, err := s.profile.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	return append([]control.InboundProfile(nil), state.Inbounds...), nil
}

func (s *InboundService) Get(ctx context.Context, id string) (control.InboundProfile, error) {
	state, err := s.profile.Snapshot(ctx)
	if err != nil {
		return control.InboundProfile{}, err
	}
	for _, inbound := range state.Inbounds {
		if inbound.ID == id {
			return inbound, nil
		}
	}
	return control.InboundProfile{}, notFound("inbound", id)
}

func (s *InboundService) Save(ctx context.Context, profile control.InboundProfile) (control.InboundProfile, error) {
	if profile.ID == "" {
		id, err := s.profile.nextID("inbound")
		if err != nil {
			return control.InboundProfile{}, kernel.WrapError(kernel.ErrCodeInternal, "inbound.save", "generate inbound ID", err)
		}
		profile.ID = id
	}
	state, err := s.profile.update(ctx, "inbounds.save", func(state *control.DesiredState) error {
		for index := range state.Inbounds {
			if state.Inbounds[index].ID == profile.ID {
				state.Inbounds[index] = profile
				return nil
			}
		}
		state.Inbounds = append(state.Inbounds, profile)
		return nil
	})
	if err != nil {
		return control.InboundProfile{}, err
	}
	for _, saved := range state.Inbounds {
		if saved.ID == profile.ID {
			return saved, nil
		}
	}
	return control.InboundProfile{}, notFound("inbound", profile.ID)
}

func (s *InboundService) Patch(ctx context.Context, id string, patch control.InboundPatch) (control.InboundProfile, error) {
	state, err := s.profile.update(ctx, "inbounds.patch", func(state *control.DesiredState) error {
		for index := range state.Inbounds {
			if state.Inbounds[index].ID != id {
				continue
			}
			profile := &state.Inbounds[index]
			if patch.Name != nil {
				profile.Name = *patch.Name
			}
			if patch.Enabled != nil {
				profile.Enabled = *patch.Enabled
			}
			if patch.Listen != nil {
				profile.Listen = *patch.Listen
			}
			if patch.UDP != nil {
				profile.UDP = *patch.UDP
			}
			return nil
		}
		return notFound("inbound", id)
	})
	if err != nil {
		return control.InboundProfile{}, err
	}
	for _, profile := range state.Inbounds {
		if profile.ID == id {
			return profile, nil
		}
	}
	return control.InboundProfile{}, notFound("inbound", id)
}

func (s *InboundService) Delete(ctx context.Context, id string) error {
	_, err := s.profile.update(ctx, "inbounds.delete", func(state *control.DesiredState) error {
		for index := range state.Inbounds {
			if state.Inbounds[index].ID != id {
				continue
			}
			state.Inbounds = append(state.Inbounds[:index], state.Inbounds[index+1:]...)
			return nil
		}
		return notFound("inbound", id)
	})
	return err
}

type EgressService struct {
	profile *ProfileService
	manager kernel.Manager
}

var _ control.EgressAPI = (*EgressService)(nil)

func NewEgressService(profile *ProfileService, manager kernel.Manager) *EgressService {
	return &EgressService{profile: profile, manager: manager}
}

func (s *EgressService) Catalog(ctx context.Context) (control.EgressCatalog, error) {
	state, err := s.profile.Snapshot(ctx)
	if err != nil {
		return control.EgressCatalog{}, err
	}
	return control.EgressCatalog{
		Nodes:  append([]control.Node(nil), state.Nodes...),
		Groups: append([]control.Group(nil), state.Groups...),
		Chains: append([]control.ProxyChain(nil), state.Chains...),
	}, nil
}

func (s *EgressService) SaveNode(ctx context.Context, node control.Node) (control.Node, error) {
	if node.ID == "" {
		id, err := s.profile.nextID("node")
		if err != nil {
			return control.Node{}, kernel.WrapError(kernel.ErrCodeInternal, "egress.save_node", "generate node ID", err)
		}
		node.ID = id
	}
	state, err := s.profile.update(ctx, "egress.save_node", func(state *control.DesiredState) error {
		for index := range state.Nodes {
			if state.Nodes[index].ID == node.ID {
				state.Nodes[index] = node
				return nil
			}
		}
		state.Nodes = append(state.Nodes, node)
		return nil
	})
	if err != nil {
		return control.Node{}, err
	}
	for _, saved := range state.Nodes {
		if saved.ID == node.ID {
			return saved, nil
		}
	}
	return control.Node{}, notFound("node", node.ID)
}

func (s *EgressService) DeleteNode(ctx context.Context, id string) error {
	_, err := s.profile.update(ctx, "egress.delete_node", func(state *control.DesiredState) error {
		for index := range state.Nodes {
			if state.Nodes[index].ID != id {
				continue
			}
			state.Nodes = append(state.Nodes[:index], state.Nodes[index+1:]...)
			return nil
		}
		return notFound("node", id)
	})
	return err
}

func (s *EgressService) SaveGroup(ctx context.Context, group control.Group) (control.Group, error) {
	if group.ID == "" {
		id, err := s.profile.nextID("group")
		if err != nil {
			return control.Group{}, kernel.WrapError(kernel.ErrCodeInternal, "egress.save_group", "generate group ID", err)
		}
		group.ID = id
	}
	state, err := s.profile.update(ctx, "egress.save_group", func(state *control.DesiredState) error {
		for index := range state.Groups {
			if state.Groups[index].ID == group.ID {
				state.Groups[index] = group
				return nil
			}
		}
		state.Groups = append(state.Groups, group)
		return nil
	})
	if err != nil {
		return control.Group{}, err
	}
	for _, saved := range state.Groups {
		if saved.ID == group.ID {
			return saved, nil
		}
	}
	return control.Group{}, notFound("group", group.ID)
}

// ValidateGroup runs the same desired-state validation as SaveGroup without
// persisting or applying anything. Adapters use it to show actionable errors
// before closing an editor.
func (s *EgressService) ValidateGroup(ctx context.Context, group control.Group) ([]kernel.Diagnostic, error) {
	state, err := s.profile.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	originalID := group.ID
	if group.ID == "" {
		group.ID = draftID("group", func(id string) bool {
			for _, existing := range state.Groups {
				if existing.ID == id {
					return true
				}
			}
			return false
		})
	}
	index := len(state.Groups)
	for current := range state.Groups {
		if state.Groups[current].ID == group.ID {
			index = current
			state.Groups[current] = group
			break
		}
	}
	if index == len(state.Groups) {
		state.Groups = append(state.Groups, group)
	}
	return validateStateItem(state, fmt.Sprintf("groups[%d]", index), originalID == "", "invalid_id", "duplicate_id"), nil
}

func (s *EgressService) DeleteGroup(ctx context.Context, id string) error {
	_, err := s.profile.update(ctx, "egress.delete_group", func(state *control.DesiredState) error {
		for index := range state.Groups {
			if state.Groups[index].ID != id {
				continue
			}
			state.Groups = append(state.Groups[:index], state.Groups[index+1:]...)
			return nil
		}
		return notFound("group", id)
	})
	return err
}

func (s *EgressService) SaveChain(ctx context.Context, chain control.ProxyChain) (control.ProxyChain, error) {
	if chain.ID == "" {
		id, err := s.profile.nextID("chain")
		if err != nil {
			return control.ProxyChain{}, kernel.WrapError(kernel.ErrCodeInternal, "egress.save_chain", "generate chain ID", err)
		}
		chain.ID = id
	}
	state, err := s.profile.update(ctx, "egress.save_chain", func(state *control.DesiredState) error {
		for index := range state.Chains {
			if state.Chains[index].ID == chain.ID {
				state.Chains[index] = chain
				return nil
			}
		}
		state.Chains = append(state.Chains, chain)
		return nil
	})
	if err != nil {
		return control.ProxyChain{}, err
	}
	for _, saved := range state.Chains {
		if saved.ID == chain.ID {
			return saved, nil
		}
	}
	return control.ProxyChain{}, notFound("chain", chain.ID)
}

// ValidateChain validates a candidate chain against the current desired state
// without saving it.
func (s *EgressService) ValidateChain(ctx context.Context, chain control.ProxyChain) ([]kernel.Diagnostic, error) {
	state, err := s.profile.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	originalID := chain.ID
	if chain.ID == "" {
		chain.ID = draftID("chain", func(id string) bool {
			for _, existing := range state.Chains {
				if existing.ID == id {
					return true
				}
			}
			return false
		})
	}
	index := len(state.Chains)
	for current := range state.Chains {
		if state.Chains[current].ID == chain.ID {
			index = current
			state.Chains[current] = chain
			break
		}
	}
	if index == len(state.Chains) {
		state.Chains = append(state.Chains, chain)
	}
	return validateStateItem(state, fmt.Sprintf("chains[%d]", index), originalID == "", "invalid_id", "duplicate_id"), nil
}

func validateStateItem(state control.DesiredState, prefix string, generatedID bool, idCodes ...string) []kernel.Diagnostic {
	normalizeState(&state)
	validator := &stateValidator{state: state}
	validator.validate()
	result := make([]kernel.Diagnostic, 0)
	ignoredIDCode := make(map[string]struct{}, len(idCodes))
	if generatedID {
		for _, code := range idCodes {
			ignoredIDCode[code] = struct{}{}
		}
	}
	for _, diagnostic := range validator.diags {
		if diagnostic.Path != prefix && !strings.HasPrefix(diagnostic.Path, prefix+".") {
			continue
		}
		if _, ignored := ignoredIDCode[diagnostic.Code]; ignored && diagnostic.Path == prefix+".id" {
			continue
		}
		result = append(result, diagnostic)
	}
	return result
}

func draftID(prefix string, exists func(string) bool) string {
	for suffix := 0; ; suffix++ {
		id := fmt.Sprintf("draft_%s_%d", prefix, suffix)
		if !exists(id) {
			return id
		}
	}
}

func (s *EgressService) DeleteChain(ctx context.Context, id string) error {
	_, err := s.profile.update(ctx, "egress.delete_chain", func(state *control.DesiredState) error {
		for index := range state.Chains {
			if state.Chains[index].ID != id {
				continue
			}
			state.Chains = append(state.Chains[:index], state.Chains[index+1:]...)
			return nil
		}
		return notFound("chain", id)
	})
	return err
}

func (s *EgressService) SelectGroupMember(ctx context.Context, groupID, nodeID string) error {
	_, err := s.profile.update(ctx, "egress.select_group_member", func(state *control.DesiredState) error {
		for index := range state.Groups {
			group := &state.Groups[index]
			if group.ID != groupID {
				continue
			}
			if group.Kind != control.GroupKindSelector {
				return kernel.NewError(kernel.ErrCodeInvalidConfig, "egress.select_group_member", fmt.Sprintf("group %q is not a selector", groupID))
			}
			for _, id := range group.Members {
				if id == nodeID {
					group.Selected = nodeID
					return nil
				}
			}
			return kernel.NewError(kernel.ErrCodeNotFound, "egress.select_group_member", fmt.Sprintf("node %q is not a member of group %q", nodeID, groupID))
		}
		return notFound("group", groupID)
	})
	return err
}

type RouteService struct {
	profile *ProfileService
}

var _ control.RouteAPI = (*RouteService)(nil)

func NewRouteService(profile *ProfileService) *RouteService {
	return &RouteService{profile: profile}
}

func (s *RouteService) Get(ctx context.Context) (control.RouteProfile, error) {
	state, err := s.profile.Snapshot(ctx)
	if err != nil {
		return control.RouteProfile{}, err
	}
	return state.Routes, nil
}

func (s *RouteService) SetMode(ctx context.Context, mode control.RouteMode) (control.RouteProfile, error) {
	state, err := s.profile.update(ctx, "routes.set_mode", func(state *control.DesiredState) error {
		state.Routes.Mode = mode
		return nil
	})
	if err != nil {
		return control.RouteProfile{}, err
	}
	return state.Routes, nil
}

func (s *RouteService) SetDefaultEgress(ctx context.Context, egress control.EgressRef) (control.RouteProfile, error) {
	state, err := s.profile.update(ctx, "routes.set_default_egress", func(state *control.DesiredState) error {
		state.Routes.DefaultEgress = egress
		return nil
	})
	if err != nil {
		return control.RouteProfile{}, err
	}
	return state.Routes, nil
}

func (s *RouteService) PatchLayer(ctx context.Context, id string, patch control.RouteLayerPatch) (control.RouteProfile, error) {
	id = strings.TrimSpace(id)
	state, err := s.profile.update(ctx, "routes.patch_layer", func(state *control.DesiredState) error {
		for index := range state.Routes.Layers {
			layer := &state.Routes.Layers[index]
			if layer.ID != id {
				continue
			}
			if patch.Enabled != nil {
				layer.Enabled = *patch.Enabled
			}
			if patch.Action != nil {
				layer.Action = *patch.Action
			}
			if patch.Egress != nil {
				layer.Egress = *patch.Egress
			}
			if patch.Match != nil {
				match := *patch.Match
				layer.Match = &match
			}
			if patch.ResetMatch {
				layer.Match = nil
			}
			normalizeRouteLayer(layer)
			return nil
		}
		return notFound("route layer", id)
	})
	if err != nil {
		return control.RouteProfile{}, err
	}
	return state.Routes, nil
}

// normalizeRouteRuleEgress keeps direct and reject actions self-consistent:
// their target egress is the action itself, never a proxy selection.
func normalizeRouteRuleEgress(rule *control.RouteRule) {
	switch rule.Action {
	case control.RouteActionDirect:
		rule.Egress = control.EgressRef{Kind: control.EgressKindDirect}
	case control.RouteActionReject:
		rule.Egress = control.EgressRef{Kind: control.EgressKindReject}
	}
}

// enableRuleSetsReferencedByRules makes an explicit route reference win over a
// rule set's default disabled state. Referencing a rule set in an enabled route
// rule is an explicit request to use it.
func enableRuleSetsReferencedByRules(state *control.DesiredState, rules []control.RouteRule) {
	for _, rule := range rules {
		if rule.Disabled {
			continue
		}
		for _, name := range rule.Match.RuleSets {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			for index := range state.RuleSets {
				if state.RuleSets[index].Name == name && !state.RuleSets[index].Enabled {
					state.RuleSets[index].Enabled = true
				}
			}
		}
	}
}

func (s *RouteService) SaveRule(ctx context.Context, rule control.RouteRule) (control.RouteRule, error) {
	if rule.ID == "" {
		id, err := s.profile.nextID("rule")
		if err != nil {
			return control.RouteRule{}, kernel.WrapError(kernel.ErrCodeInternal, "routes.save_rule", "generate rule ID", err)
		}
		rule.ID = id
	}
	normalizeRouteRuleEgress(&rule)
	state, err := s.profile.update(ctx, "routes.save_rule", func(state *control.DesiredState) error {
		enableRuleSetsReferencedByRules(state, []control.RouteRule{rule})
		for index := range state.Routes.Rules {
			if state.Routes.Rules[index].ID == rule.ID {
				state.Routes.Rules[index] = rule
				return nil
			}
		}
		state.Routes.Rules = append(state.Routes.Rules, rule)
		return nil
	})
	if err != nil {
		return control.RouteRule{}, err
	}
	for _, saved := range state.Routes.Rules {
		if saved.ID == rule.ID {
			return saved, nil
		}
	}
	return control.RouteRule{}, notFound("route rule", rule.ID)
}

func (s *RouteService) PatchRule(ctx context.Context, id string, patch control.RouteRulePatch) (control.RouteRule, error) {
	var saved control.RouteRule
	_, err := s.profile.update(ctx, "routes.patch_rule", func(state *control.DesiredState) error {
		for index := range state.Routes.Rules {
			rule := &state.Routes.Rules[index]
			if rule.ID != id {
				continue
			}
			if patch.Name != nil {
				rule.Name = *patch.Name
			}
			if patch.Disabled != nil {
				rule.Disabled = *patch.Disabled
			}
			if patch.Match != nil {
				rule.Match = *patch.Match
			}
			if patch.Action != nil {
				rule.Action = *patch.Action
			}
			if patch.Egress != nil {
				rule.Egress = *patch.Egress
			}
			normalizeRouteRuleEgress(rule)
			enableRuleSetsReferencedByRules(state, []control.RouteRule{*rule})
			saved = *rule
			return nil
		}
		return notFound("route rule", id)
	})
	if err != nil {
		return control.RouteRule{}, err
	}
	return saved, nil
}

func (s *RouteService) DeleteRule(ctx context.Context, id string) error {
	_, err := s.profile.update(ctx, "routes.delete_rule", func(state *control.DesiredState) error {
		for index := range state.Routes.Rules {
			if state.Routes.Rules[index].ID != id {
				continue
			}
			state.Routes.Rules = append(state.Routes.Rules[:index], state.Routes.Rules[index+1:]...)
			return nil
		}
		return notFound("route rule", id)
	})
	return err
}

func (s *RouteService) ReplaceRules(ctx context.Context, rules []control.RouteRule) ([]control.RouteRule, error) {
	for index := range rules {
		normalizeRouteRuleEgress(&rules[index])
		if rules[index].ID != "" {
			continue
		}
		id, err := s.profile.nextID("rule")
		if err != nil {
			return nil, kernel.WrapError(kernel.ErrCodeInternal, "routes.replace_rules", "generate rule ID", err)
		}
		rules[index].ID = id
	}
	state, err := s.profile.update(ctx, "routes.replace_rules", func(state *control.DesiredState) error {
		state.Routes.Rules = append([]control.RouteRule(nil), rules...)
		enableRuleSetsReferencedByRules(state, state.Routes.Rules)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return append([]control.RouteRule(nil), state.Routes.Rules...), nil
}

type DNSService struct {
	profile *ProfileService
	manager kernel.Manager
	prober  control.DNSProber
	audit   control.AuditRecorder
	mu      sync.Mutex
	probes  map[string]control.DNSProbeResult
}

func (s *DNSService) SetAuditor(recorder control.AuditRecorder) { s.audit = recorder }

func (s *DNSService) SetProber(prober control.DNSProber) { s.prober = prober }

var _ control.DNSAPI = (*DNSService)(nil)

func NewDNSService(profile *ProfileService, manager kernel.Manager) *DNSService {
	return &DNSService{profile: profile, manager: manager, probes: make(map[string]control.DNSProbeResult)}
}

func (s *DNSService) Get(ctx context.Context) (control.DNSProfile, error) {
	state, err := s.profile.Snapshot(ctx)
	if err != nil {
		return control.DNSProfile{}, err
	}
	return state.DNS, nil
}

func (s *DNSService) Update(ctx context.Context, profile control.DNSProfile) (control.DNSProfile, error) {
	state, err := s.profile.update(ctx, "dns.update", func(state *control.DesiredState) error {
		// A profile replacement that omits rules keeps the independently managed
		// rule list; clearing it requires ReplaceRules with an explicit empty set.
		if profile.Rules == nil {
			profile.Rules = state.DNS.Rules
		}
		state.DNS = profile
		return nil
	})
	if err != nil {
		return control.DNSProfile{}, err
	}
	s.mu.Lock()
	s.probes = make(map[string]control.DNSProbeResult)
	s.mu.Unlock()
	return state.DNS, nil
}

func (s *DNSService) Patch(ctx context.Context, patch control.DNSProfilePatch) (control.DNSProfile, error) {
	state, err := s.profile.update(ctx, "dns.patch", func(state *control.DesiredState) error {
		profile := &state.DNS
		if patch.Strategy != nil {
			profile.Strategy = *patch.Strategy
		}
		if patch.Cache != nil {
			profile.Cache = *patch.Cache
		}
		if patch.Domestic != nil {
			profile.Domestic = *patch.Domestic
		}
		if patch.Foreign != nil {
			profile.Foreign = *patch.Foreign
		}
		if patch.Default != nil {
			profile.Default = *patch.Default
		}
		return nil
	})
	if err != nil {
		return control.DNSProfile{}, err
	}
	s.mu.Lock()
	s.probes = make(map[string]control.DNSProbeResult)
	s.mu.Unlock()
	return state.DNS, nil
}

func (s *DNSService) SaveRule(ctx context.Context, rule control.DNSRule) (control.DNSRule, error) {
	if rule.ID == "" {
		id, err := s.profile.nextID("dns-rule")
		if err != nil {
			return control.DNSRule{}, kernel.WrapError(kernel.ErrCodeInternal, "dns.save_rule", "generate DNS rule ID", err)
		}
		rule.ID = id
	}
	normalizeDNSRule(&rule)
	state, err := s.profile.update(ctx, "dns.save_rule", func(state *control.DesiredState) error {
		for index := range state.DNS.Rules {
			if state.DNS.Rules[index].ID == rule.ID {
				state.DNS.Rules[index] = rule
				enableRuleSetsReferencedByDNSRules(state)
				return nil
			}
		}
		state.DNS.Rules = append(state.DNS.Rules, rule)
		enableRuleSetsReferencedByDNSRules(state)
		return nil
	})
	if err != nil {
		return control.DNSRule{}, err
	}
	for _, saved := range state.DNS.Rules {
		if saved.ID == rule.ID {
			return saved, nil
		}
	}
	return control.DNSRule{}, notFound("DNS rule", rule.ID)
}

func (s *DNSService) PatchRule(ctx context.Context, id string, patch control.DNSRulePatch) (control.DNSRule, error) {
	var saved control.DNSRule
	_, err := s.profile.update(ctx, "dns.patch_rule", func(state *control.DesiredState) error {
		for index := range state.DNS.Rules {
			rule := &state.DNS.Rules[index]
			if rule.ID != id {
				continue
			}
			if patch.Name != nil {
				rule.Name = *patch.Name
			}
			if patch.Disabled != nil {
				rule.Disabled = *patch.Disabled
			}
			if patch.Match != nil {
				rule.Match = *patch.Match
			}
			if patch.Action != nil {
				rule.Action = *patch.Action
			}
			if patch.Target != nil {
				rule.Target = *patch.Target
			}
			if patch.RCode != nil {
				rule.RCode = *patch.RCode
			}
			normalizeDNSRule(rule)
			enableRuleSetsReferencedByDNSRules(state)
			saved = *rule
			return nil
		}
		return notFound("DNS rule", id)
	})
	if err != nil {
		return control.DNSRule{}, err
	}
	return saved, nil
}

func (s *DNSService) DeleteRule(ctx context.Context, id string) error {
	_, err := s.profile.update(ctx, "dns.delete_rule", func(state *control.DesiredState) error {
		for index := range state.DNS.Rules {
			if state.DNS.Rules[index].ID != id {
				continue
			}
			state.DNS.Rules = append(state.DNS.Rules[:index], state.DNS.Rules[index+1:]...)
			return nil
		}
		return notFound("DNS rule", id)
	})
	return err
}

func (s *DNSService) ReplaceRules(ctx context.Context, rules []control.DNSRule) ([]control.DNSRule, error) {
	for index := range rules {
		normalizeDNSRule(&rules[index])
		if rules[index].ID != "" {
			continue
		}
		id, err := s.profile.nextID("dns-rule")
		if err != nil {
			return nil, kernel.WrapError(kernel.ErrCodeInternal, "dns.replace_rules", "generate DNS rule ID", err)
		}
		rules[index].ID = id
	}
	state, err := s.profile.update(ctx, "dns.replace_rules", func(state *control.DesiredState) error {
		state.DNS.Rules = make([]control.DNSRule, len(rules))
		copy(state.DNS.Rules, rules)
		enableRuleSetsReferencedByDNSRules(state)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return append([]control.DNSRule(nil), state.DNS.Rules...), nil
}

func (s *DNSService) Flush(ctx context.Context) error {
	if err := s.manager.FlushDNS(ctx); err != nil {
		return err
	}
	recordAudit(ctx, s.audit, "dns.flush", nil)
	return nil
}

func (s *DNSService) Test(ctx context.Context) ([]control.DNSProbeResult, error) {
	if s.prober == nil {
		return nil, capabilityUnavailable("dns.test", "DNS prober")
	}
	profile, err := s.Get(ctx)
	if err != nil {
		return nil, err
	}
	slots := []struct {
		key    string
		server control.DNSServerConfig
	}{
		{key: "domestic", server: profile.Domestic},
		{key: "foreign", server: profile.Foreign},
		{key: "default", server: profile.Default},
	}
	results := make([]control.DNSProbeResult, len(slots))
	var wait sync.WaitGroup
	for index := range slots {
		index := index
		slot := slots[index]
		results[index] = control.DNSProbeResult{Key: slot.key, TestedAt: time.Now().UTC()}
		switch {
		case !slot.server.Enabled:
			results[index].Skipped = true
			results[index].Reason = "槽位已停用"
		case slot.key == "default" && slot.server.FollowForeign:
			results[index].Skipped = true
			results[index].Reason = "沿用国外 DNS"
		case slot.server.Address == "":
			results[index].Error = "DNS 地址未配置"
		default:
			wait.Add(1)
			go func() {
				defer wait.Done()
				latency, probeErr := s.prober.Probe(ctx, slot.server)
				if probeErr != nil {
					results[index].Error = probeErr.Error()
					return
				}
				results[index].Latency = latency
			}()
		}
	}
	wait.Wait()
	s.mu.Lock()
	s.probes = make(map[string]control.DNSProbeResult, len(results))
	for _, result := range results {
		s.probes[result.Key] = result
	}
	s.mu.Unlock()
	recordAudit(ctx, s.audit, "dns.test", map[string]any{"slots": len(results)})
	return append([]control.DNSProbeResult(nil), results...), nil
}

func (s *DNSService) ProbeResults(context.Context) ([]control.DNSProbeResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	order := []string{"domestic", "foreign", "default"}
	results := make([]control.DNSProbeResult, 0, len(order))
	for _, key := range order {
		if result, exists := s.probes[key]; exists {
			results = append(results, result)
		}
	}
	return results, nil
}

func notFound(kind, id string) error {
	return kernel.NewError(kernel.ErrCodeNotFound, "control."+kind, fmt.Sprintf("%s %q was not found", kind, id)).
		WithHint("reload the current state and retry")
}
