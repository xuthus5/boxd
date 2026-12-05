package controlplane

import "github.com/xuthus5/boxd/control"

// pruneDanglingEgressReferences removes references to egresses that no longer
// exist after nodes are removed or replaced by a subscription refresh. Without
// this reconciliation a single stale group member or route target makes the
// whole desired state invalid, so the entire refresh rolls back.
func pruneDanglingEgressReferences(state *control.DesiredState) {
	if state == nil {
		return
	}

	nodes := make(map[string]struct{}, len(state.Nodes))
	for _, node := range state.Nodes {
		nodes[node.ID] = struct{}{}
	}

	groups := make([]control.Group, 0, len(state.Groups))
	for _, group := range state.Groups {
		members := make([]string, 0, len(group.Members))
		seen := make(map[string]struct{}, len(group.Members))
		for _, memberID := range group.Members {
			if _, exists := nodes[memberID]; !exists {
				continue
			}
			if _, duplicate := seen[memberID]; duplicate {
				continue
			}
			seen[memberID] = struct{}{}
			members = append(members, memberID)
		}
		if len(members) == 0 {
			continue
		}
		group.Members = members
		if group.Selected != "" {
			if _, exists := seen[group.Selected]; !exists {
				group.Selected = ""
			}
		}
		groups = append(groups, group)
	}
	state.Groups = groups

	groupIDs := make(map[string]struct{}, len(state.Groups))
	for _, group := range state.Groups {
		groupIDs[group.ID] = struct{}{}
	}

	chains := make([]control.ProxyChain, 0, len(state.Chains))
	for _, chain := range state.Chains {
		hops := make([]control.ProxyHop, 0, len(chain.Hops))
		for _, hop := range chain.Hops {
			switch hop.Kind {
			case control.EgressKindNode:
				if _, exists := nodes[hop.ID]; !exists {
					continue
				}
			case control.EgressKindGroup:
				if _, exists := groupIDs[hop.ID]; !exists {
					continue
				}
			}
			hops = append(hops, hop)
		}
		if len(hops) == 0 {
			continue
		}
		chain.Hops = hops
		chains = append(chains, chain)
	}
	state.Chains = chains

	chainIDs := make(map[string]struct{}, len(state.Chains))
	for _, chain := range state.Chains {
		chainIDs[chain.ID] = struct{}{}
	}

	refExists := func(ref control.EgressRef) bool {
		switch ref.Kind {
		case control.EgressKindNode:
			_, exists := nodes[ref.ID]
			return exists
		case control.EgressKindGroup:
			_, exists := groupIDs[ref.ID]
			return exists
		case control.EgressKindChain:
			_, exists := chainIDs[ref.ID]
			return exists
		case control.EgressKindDirect, control.EgressKindReject:
			return true
		default:
			return false
		}
	}

	if !refExists(state.Routes.DefaultEgress) {
		state.Routes.DefaultEgress = fallbackEgress(state)
	}
	if state.Routes.Mode == control.RouteModeGlobal && state.Routes.DefaultEgress.Kind == control.EgressKindDirect {
		state.Routes.Mode = control.RouteModeRules
	}

	for index := range state.Routes.Rules {
		rule := &state.Routes.Rules[index]
		if rule.Action == control.RouteActionEgress && !refExists(rule.Egress) {
			rule.Disabled = true
		}
	}

	for index := range state.Inbounds {
		inbound := &state.Inbounds[index]
		if inbound.Egress != nil && !refExists(*inbound.Egress) {
			inbound.Egress = nil
		}
	}

	for _, server := range []*control.DNSServerConfig{&state.DNS.Domestic, &state.DNS.Foreign, &state.DNS.Default} {
		if server.Detour != control.DNSDetourEgress {
			continue
		}
		if server.Egress == nil || !refExists(*server.Egress) {
			server.Detour = control.DNSDetourRouteDefault
			server.Egress = nil
		}
	}
}

// fallbackEgress chooses a stable proxy exit after the previous default was
// removed. Groups are preferred because they usually carry the user's policy
// intent; a concrete node is the next best choice.
func fallbackEgress(state *control.DesiredState) control.EgressRef {
	if len(state.Groups) > 0 {
		return control.EgressRef{Kind: control.EgressKindGroup, ID: state.Groups[0].ID}
	}
	if len(state.Nodes) > 0 {
		return control.EgressRef{Kind: control.EgressKindNode, ID: state.Nodes[0].ID}
	}
	return control.EgressRef{Kind: control.EgressKindDirect}
}
