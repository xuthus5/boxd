// Package connectionview turns engine connection metadata into labels the
// desktop and web UIs can show without exposing raw rule-set strings.
package connectionview

import (
	"strings"

	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/kernel"
)

// Connection decisions shown beside the resolved outbound.
const (
	DecisionDirect  = "直连"
	DecisionProxy   = "代理"
	DecisionReject  = "拒绝"
	DecisionUnknown = "未知"
)

// Labels describes one connection for display.
type Labels struct {
	Rule         string
	RuleHint     string
	Outbound     string
	OutboundHint string
	Decision     string
}

// Describe resolves the matched route rule and outbound tag of a connection.
// The engine reports the raw rule text and a "final" placeholder when no rule
// matched; both are hard to read in a list, so this maps them back to boxd's
// presets, custom rule names, and egress names.
func Describe(conn kernel.Connection, routes control.RouteProfile, inbounds []control.InboundProfile, catalog control.EgressCatalog) Labels {
	labels := Labels{
		Rule:         "未知规则",
		Outbound:     conn.Outbound,
		OutboundHint: conn.Outbound,
		Decision:     DecisionUnknown,
	}
	describeOutbound(conn.Outbound, catalog, &labels)
	if conn.RuleIndex >= 0 {
		describeMatchedRule(conn, routes, inbounds, &labels)
	} else {
		labels.Rule = "默认出口"
		hint := "未命中路由规则，使用默认出口"
		if name := egressName(routes.DefaultEgress, catalog); name != "" {
			hint += "：" + name
		}
		if conn.Rule != "" && conn.Rule != "final" {
			hint += "\n引擎规则：" + conn.Rule
		}
		labels.RuleHint = hint
	}
	if labels.Outbound == "" {
		labels.Outbound = "未知"
	}
	return labels
}

func describeMatchedRule(conn kernel.Connection, routes control.RouteProfile, inbounds []control.InboundProfile, labels *Labels) {
	compiled, ok := compiledRouteRuleAt(routes, inbounds, conn.RuleIndex)
	if !ok {
		labels.Rule = "命中规则"
		labels.RuleHint = "引擎规则：" + conn.Rule
		return
	}
	switch compiled.Kind {
	case control.CompiledRouteRuleInbound:
		labels.Rule = "入口指定出口"
	case control.CompiledRouteRulePresetBypassLAN:
		labels.Rule = "绕过局域网"
	case control.CompiledRouteRulePresetChinaDirect:
		labels.Rule = "国内直连"
	case control.CompiledRouteRulePresetAdBlock:
		labels.Rule = "广告拦截"
	case control.CompiledRouteRuleCustom:
		labels.Rule = customRuleName(routes.Rules, compiled.ID)
	default:
		labels.Rule = "命中规则"
	}
	hint := "命中规则：" + labels.Rule
	if conn.Rule != "" {
		hint += "\n引擎规则：" + conn.Rule
	}
	labels.RuleHint = hint
}

func compiledRouteRuleAt(routes control.RouteProfile, inbounds []control.InboundProfile, index int) (control.CompiledRouteRule, bool) {
	for _, rule := range control.CompiledRouteRules(routes, inbounds) {
		if rule.Index == index {
			return rule, true
		}
	}
	return control.CompiledRouteRule{}, false
}

func customRuleName(rules []control.RouteRule, id string) string {
	for _, rule := range rules {
		if rule.ID != id {
			continue
		}
		if rule.Name != "" {
			return rule.Name
		}
		if rule.ID != "" {
			return rule.ID
		}
	}
	return "自定义规则"
}

func describeOutbound(raw string, catalog control.EgressCatalog, labels *Labels) {
	switch {
	case raw == "direct":
		labels.Outbound = "直连"
		labels.Decision = DecisionDirect
	case raw == "reject":
		labels.Outbound = "拒绝"
		labels.Decision = DecisionReject
	case strings.HasPrefix(raw, "node-"):
		labels.Decision = DecisionProxy
		labels.Outbound = nodeName(catalog.Nodes, strings.TrimPrefix(raw, "node-"))
	case strings.HasPrefix(raw, "group-"):
		labels.Decision = DecisionProxy
		labels.Outbound = groupName(catalog, strings.TrimPrefix(raw, "group-"))
	case strings.HasPrefix(raw, "chain-"):
		labels.Decision = DecisionProxy
		labels.Outbound = chainName(catalog.Chains, strings.TrimPrefix(raw, "chain-"))
	default:
		labels.Decision = DecisionUnknown
		return
	}
	if labels.Outbound == "" {
		labels.Outbound = raw
	}
	if labels.Outbound != raw {
		labels.OutboundHint = "决策：" + labels.Decision + "\n出口：" + labels.Outbound + "\n引擎标签：" + raw
	}
}

func egressName(ref control.EgressRef, catalog control.EgressCatalog) string {
	switch ref.Kind {
	case control.EgressKindDirect:
		return "直连"
	case control.EgressKindReject:
		return "拒绝"
	case control.EgressKindNode:
		return nodeName(catalog.Nodes, ref.ID)
	case control.EgressKindGroup:
		return groupName(catalog, ref.ID)
	case control.EgressKindChain:
		return chainName(catalog.Chains, ref.ID)
	default:
		return ""
	}
}

func nodeName(nodes []control.Node, id string) string {
	if id == "" {
		return ""
	}
	for _, node := range nodes {
		if node.ID == id {
			if node.Name != "" {
				return node.Name
			}
			return node.ID
		}
	}
	return id
}

func groupName(catalog control.EgressCatalog, id string) string {
	if id == "" {
		return ""
	}
	for _, group := range catalog.Groups {
		if group.ID != id {
			continue
		}
		name := group.Name
		if name == "" {
			name = group.ID
		}
		member := group.Selected
		if member == "" && len(group.Members) > 0 {
			member = group.Members[0]
		}
		if member != "" {
			name += " / " + nodeName(catalog.Nodes, member)
		}
		return name
	}
	return id
}

func chainName(chains []control.ProxyChain, id string) string {
	if id == "" {
		return ""
	}
	for _, chain := range chains {
		if chain.ID == id {
			if chain.Name != "" {
				return chain.Name
			}
			return chain.ID
		}
	}
	return id
}
