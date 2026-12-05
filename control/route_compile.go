package control

// Compiled route rule kinds identify the source of a route rule in the
// sing-box configuration produced by the compiler.
const (
	CompiledRouteRuleInbound = "inbound"
	CompiledRouteRuleLayer   = "layer"
	CompiledRouteRuleCustom  = "custom"
)

// CompiledRouteRule is one route rule at its index in the compiled sing-box
// route.rules list. The compiler emits a leading sniff action at index 0,
// then inbound overrides, policy layers, and finally custom rules.
type CompiledRouteRule struct {
	Index    int
	Kind     string
	ID       string
	Layer    string
	RuleSets []string
}

// CompiledRouteRules returns the route rules the compiler emits for a profile,
// in engine order. It mirrors compiler.go; keep both in sync.
func CompiledRouteRules(routes RouteProfile, inbounds []InboundProfile) []CompiledRouteRule {
	if routes.Mode != RouteModeRules {
		return nil
	}
	result := make([]CompiledRouteRule, 0, len(inbounds)+len(routes.Layers)+len(routes.Rules))
	index := 1 // sing-box always starts with the automatic sniff action.
	for _, inbound := range inbounds {
		if !inbound.Enabled || inbound.Egress == nil {
			continue
		}
		result = append(result, CompiledRouteRule{Index: index, Kind: CompiledRouteRuleInbound, ID: inbound.ID})
		index++
	}
	for _, layer := range routes.Layers {
		if !layer.Enabled {
			continue
		}
		definition, ok := RouteLayerDefinitionByID(layer.ID)
		if !ok {
			continue
		}
		match := layer.EffectiveMatch(definition)
		result = append(result, CompiledRouteRule{
			Index:    index,
			Kind:     CompiledRouteRuleLayer,
			ID:       layer.ID,
			Layer:    definition.Name,
			RuleSets: append([]string(nil), match.RuleSets...),
		})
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
