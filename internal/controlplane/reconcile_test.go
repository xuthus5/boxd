package controlplane

import (
	"testing"

	"github.com/xuthus5/boxd/control"
)

func TestPruneDanglingEgressReferencesKeepsValidTargets(t *testing.T) {
	state := &control.DesiredState{
		Nodes: []control.Node{
			{ID: "node-a", Name: "A", Protocol: "shadowsocks", Server: "127.0.0.1", Port: 8388},
		},
		Groups: []control.Group{{
			ID:       "group-ab",
			Name:     "AB",
			Kind:     control.GroupKindSelector,
			Members:  []string{"node-a", "node-b"},
			Selected: "node-b",
		}},
		Chains: []control.ProxyChain{{
			ID:   "chain-ab",
			Name: "AB",
			Hops: []control.ProxyHop{
				{Kind: control.EgressKindNode, ID: "node-a"},
				{Kind: control.EgressKindNode, ID: "node-b"},
				{Kind: control.EgressKindNode, ID: "node-a"},
			},
		}},
		Routes: control.RouteProfile{
			Mode:          control.RouteModeRules,
			DefaultEgress: control.EgressRef{Kind: control.EgressKindChain, ID: "chain-ab"},
			Rules: []control.RouteRule{{
				ID:     "rule-b",
				Name:   "B",
				Action: control.RouteActionEgress,
				Egress: control.EgressRef{Kind: control.EgressKindNode, ID: "node-b"},
				Match:  control.RouteMatch{DomainSuffixes: []string{".example.com"}},
			}},
		},
		Inbounds: []control.InboundProfile{{
			ID:     "mixed",
			Name:   "Mixed",
			Kind:   control.InboundKindMixed,
			Egress: &control.EgressRef{Kind: control.EgressKindNode, ID: "node-b"},
		}},
		DNS: control.DNSProfile{
			Foreign: control.DNSServerConfig{
				Detour: control.DNSDetourEgress,
				Egress: &control.EgressRef{Kind: control.EgressKindNode, ID: "node-b"},
			},
		},
	}

	pruneDanglingEgressReferences(state)

	if len(state.Groups) != 1 || len(state.Groups[0].Members) != 1 || state.Groups[0].Members[0] != "node-a" {
		t.Fatalf("group members = %+v", state.Groups)
	}
	if state.Groups[0].Selected != "" {
		t.Fatalf("group selected = %q, want empty after the selected node was removed", state.Groups[0].Selected)
	}
	if len(state.Chains) != 1 || len(state.Chains[0].Hops) != 2 || state.Chains[0].Hops[1].ID != "node-a" {
		t.Fatalf("chain hops = %+v", state.Chains)
	}
	if state.Routes.DefaultEgress != (control.EgressRef{Kind: control.EgressKindChain, ID: "chain-ab"}) {
		t.Fatalf("default egress = %+v", state.Routes.DefaultEgress)
	}
	if len(state.Routes.Rules) != 1 || !state.Routes.Rules[0].Disabled {
		t.Fatalf("route rule = %+v, want disabled after its egress was removed", state.Routes.Rules)
	}
	if state.Inbounds[0].Egress != nil {
		t.Fatalf("inbound egress = %+v, want nil", state.Inbounds[0].Egress)
	}
	if state.DNS.Foreign.Detour != control.DNSDetourRouteDefault || state.DNS.Foreign.Egress != nil {
		t.Fatalf("DNS foreign = %+v, want route_default without egress", state.DNS.Foreign)
	}
}

func TestPruneDanglingEgressReferencesFallsBackWhenEverythingDisappears(t *testing.T) {
	state := &control.DesiredState{
		Groups: []control.Group{{
			ID:      "group-a",
			Name:    "A",
			Kind:    control.GroupKindSelector,
			Members: []string{"node-a"},
		}},
		Chains: []control.ProxyChain{{
			ID:   "chain-a",
			Name: "A",
			Hops: []control.ProxyHop{{Kind: control.EgressKindGroup, ID: "group-a"}},
		}},
		Routes: control.RouteProfile{
			Mode:          control.RouteModeGlobal,
			DefaultEgress: control.EgressRef{Kind: control.EgressKindChain, ID: "chain-a"},
		},
	}

	pruneDanglingEgressReferences(state)

	if len(state.Groups) != 0 || len(state.Chains) != 0 {
		t.Fatalf("groups = %+v, chains = %+v, want both removed", state.Groups, state.Chains)
	}
	if state.Routes.DefaultEgress.Kind != control.EgressKindDirect {
		t.Fatalf("default egress = %+v, want direct", state.Routes.DefaultEgress)
	}
	if state.Routes.Mode != control.RouteModeRules {
		t.Fatalf("route mode = %q, want rules because global mode requires a proxy egress", state.Routes.Mode)
	}
}
