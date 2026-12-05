package connectionview

import (
	"strings"
	"testing"

	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/kernel"
)

func testRouteProfile() control.RouteProfile {
	return control.RouteProfile{
		Mode:          control.RouteModeRules,
		DefaultEgress: control.EgressRef{Kind: control.EgressKindGroup, ID: "auto"},
		Layers: []control.RouteLayer{
			{ID: control.RouteLayerLANDirect, Enabled: true, Action: control.RouteActionDirect},
			{ID: control.RouteLayerAdsReject, Enabled: true, Action: control.RouteActionReject},
			{ID: control.RouteLayerCNDomainDirect, Enabled: true, Action: control.RouteActionDirect},
			{ID: control.RouteLayerCNIPDirect, Enabled: true, Action: control.RouteActionDirect},
		},
		Rules: []control.RouteRule{{
			ID: "rule-video", Name: "视频分流", Action: control.RouteActionEgress,
		}},
	}
}

func testInbounds() []control.InboundProfile {
	return []control.InboundProfile{{
		ID: "mixed", Enabled: true, Egress: &control.EgressRef{Kind: control.EgressKindDirect},
	}}
}

func testCatalog() control.EgressCatalog {
	return control.EgressCatalog{
		Nodes: []control.Node{{ID: "hk", Name: "香港 01"}},
		Groups: []control.Group{{
			ID: "auto", Name: "自动选择", Selected: "hk",
		}},
		Chains: []control.ProxyChain{{ID: "chain-1", Name: "前置链"}},
	}
}

func layerName(id string) string {
	definition, _ := control.RouteLayerDefinitionByID(id)
	return definition.Name
}

func TestDescribeMatchedLayers(t *testing.T) {
	tests := []struct {
		name     string
		conn     kernel.Connection
		rule     string
		decision string
		outbound string
	}{
		{
			name:     "lan direct",
			conn:     kernel.Connection{RuleIndex: 2, Rule: "ip_is_private=true", Outbound: "direct"},
			rule:     layerName(control.RouteLayerLANDirect),
			decision: DecisionDirect,
			outbound: "直连",
		},
		{
			name:     "ads reject",
			conn:     kernel.Connection{RuleIndex: 3, Rule: "rule_set=[geosite-ads]", Outbound: "reject"},
			rule:     layerName(control.RouteLayerAdsReject),
			decision: DecisionReject,
			outbound: "拒绝",
		},
		{
			name:     "cn domain direct",
			conn:     kernel.Connection{RuleIndex: 4, Rule: "rule_set=[geosite-cn]", Outbound: "direct"},
			rule:     layerName(control.RouteLayerCNDomainDirect),
			decision: DecisionDirect,
			outbound: "直连",
		},
		{
			name:     "cn ip direct",
			conn:     kernel.Connection{RuleIndex: 5, Rule: "rule_set=[geoip-cn]", Outbound: "direct"},
			rule:     layerName(control.RouteLayerCNIPDirect),
			decision: DecisionDirect,
			outbound: "直连",
		},
		{
			name:     "custom rule",
			conn:     kernel.Connection{RuleIndex: 6, Rule: "domain_suffix=[example.com]", Outbound: "node-hk"},
			rule:     "视频分流",
			decision: DecisionProxy,
			outbound: "香港 01",
		},
		{
			name:     "inbound override",
			conn:     kernel.Connection{RuleIndex: 1, Rule: "inbound=[inbound-mixed]", Outbound: "direct"},
			rule:     "入口指定出口",
			decision: DecisionDirect,
			outbound: "直连",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			labels := Describe(test.conn, testRouteProfile(), testInbounds(), testCatalog())
			if labels.Rule != test.rule {
				t.Fatalf("rule = %q, want %q", labels.Rule, test.rule)
			}
			if labels.Decision != test.decision {
				t.Fatalf("decision = %q, want %q", labels.Decision, test.decision)
			}
			if labels.Outbound != test.outbound {
				t.Fatalf("outbound = %q, want %q", labels.Outbound, test.outbound)
			}
		})
	}
}

func TestDescribeFinalConnectionUsesDefaultEgress(t *testing.T) {
	labels := Describe(kernel.Connection{
		RuleIndex: -1, Rule: "final", Outbound: "group-auto",
	}, testRouteProfile(), testInbounds(), testCatalog())
	if labels.Rule != "默认出口" {
		t.Fatalf("rule = %q, want 默认出口", labels.Rule)
	}
	if !strings.Contains(labels.RuleHint, "自动选择 / 香港 01") {
		t.Fatalf("rule hint = %q, want default egress name", labels.RuleHint)
	}
	if labels.Decision != DecisionProxy || labels.Outbound != "自动选择 / 香港 01" {
		t.Fatalf("outbound = %q, decision = %q", labels.Outbound, labels.Decision)
	}
}

func TestDescribeChainOutbound(t *testing.T) {
	labels := Describe(kernel.Connection{
		RuleIndex: 6, Rule: "domain_suffix=[example.com]", Outbound: "chain-chain-1",
	}, testRouteProfile(), testInbounds(), testCatalog())
	if labels.Decision != DecisionProxy || labels.Outbound != "前置链" {
		t.Fatalf("outbound = %q, decision = %q", labels.Outbound, labels.Decision)
	}
}
