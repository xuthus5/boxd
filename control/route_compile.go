package control

// Compiled route rule kinds identify the source of a route rule in the
// sing-box configuration produced by the compiler.
const (
	CompiledRouteRuleInbound           = "inbound"
	CompiledRouteRulePresetBypassLAN   = "preset_bypass_lan"
	CompiledRouteRulePresetChinaDirect = "preset_china_direct"
	CompiledRouteRulePresetAdBlock     = "preset_ad_block"
	CompiledRouteRuleCustom            = "custom"
)

// CompiledRouteRule is one route rule at its index in the compiled sing-box
// route.rules list. The compiler emits a leading sniff action at index 0,
// then inbound overrides, presets, and finally custom rules, in that order.
type CompiledRouteRule struct {
	Index int
	Kind  string
	ID    string
}

// CompiledRouteRules returns the route rules the compiler emits for a profile,
// in engine order. It mirrors compiler.go; keep both in sync.
func CompiledRouteRules(routes RouteProfile, inbounds []InboundProfile) []CompiledRouteRule {
	if routes.Mode != RouteModeRules {
		return nil
	}
	result := make([]CompiledRouteRule, 0, len(inbounds)+len(routes.Rules)+3)
	index := 1 // sing-box always starts with the automatic sniff action.
	for _, inbound := range inbounds {
		if !inbound.Enabled || inbound.Egress == nil {
			continue
		}
		result = append(result, CompiledRouteRule{Index: index, Kind: CompiledRouteRuleInbound, ID: inbound.ID})
		index++
	}
	if routes.Presets.BypassLAN {
		result = append(result, CompiledRouteRule{Index: index, Kind: CompiledRouteRulePresetBypassLAN})
		index++
	}
	if routes.Presets.ChinaDirect {
		result = append(result, CompiledRouteRule{Index: index, Kind: CompiledRouteRulePresetChinaDirect})
		index++
	}
	if routes.Presets.AdBlock {
		result = append(result, CompiledRouteRule{Index: index, Kind: CompiledRouteRulePresetAdBlock})
		index++
	}
	for _, rule := range routes.Rules {
		if rule.Disabled {
			continue
		}
		result = append(result, CompiledRouteRule{Index: index, Kind: CompiledRouteRuleCustom, ID: rule.ID})
		index++
	}
	return result
}
