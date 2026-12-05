package controlplane

import "github.com/xuthus5/boxd/control"

// reconcileRouteLayers rebuilds the persisted layer state from the built-in
// catalog, preserving user toggles and targets for layers that still exist.
func reconcileRouteLayers(state *control.DesiredState) bool {
	definitions := control.RouteLayerDefinitions()
	existing := make(map[string]control.RouteLayer, len(state.Routes.Layers))
	for _, layer := range state.Routes.Layers {
		existing[layer.ID] = layer
	}
	layers := make([]control.RouteLayer, 0, len(definitions))
	for _, definition := range definitions {
		layer, ok := existing[definition.ID]
		if !ok {
			layer = control.RouteLayer{
				ID:      definition.ID,
				Enabled: definition.DefaultEnabled,
				Action:  definition.DefaultAction,
				Egress:  definition.DefaultEgress,
			}
		}
		if layer.Action == "" {
			layer.Action = definition.DefaultAction
		}
		normalizeRouteLayer(&layer)
		layers = append(layers, layer)
	}
	if sameRouteLayers(state.Routes.Layers, layers) {
		return false
	}
	state.Routes.Layers = layers
	return true
}

func sameRouteLayers(left, right []control.RouteLayer) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func normalizeRouteLayer(layer *control.RouteLayer) {
	switch layer.Action {
	case control.RouteActionDirect:
		layer.Egress = control.EgressRef{Kind: control.EgressKindDirect}
	case control.RouteActionReject:
		layer.Egress = control.EgressRef{Kind: control.EgressKindReject}
	}
}

// ensureLayerRuleSets materializes every rule set required by an enabled
// policy layer. Service layer sources stay absent until the layer is enabled.
func ensureLayerRuleSets(state *control.DesiredState) bool {
	existing := make(map[string]int, len(state.RuleSets))
	for index, ruleSet := range state.RuleSets {
		existing[ruleSet.Name] = index
	}
	changed := false
	for _, layer := range state.Routes.Layers {
		if !layer.Enabled {
			continue
		}
		definition, ok := control.RouteLayerDefinitionByID(layer.ID)
		if !ok {
			continue
		}
		for _, name := range definition.Match.RuleSets {
			if index, exists := existing[name]; exists {
				if !state.RuleSets[index].Enabled {
					state.RuleSets[index].Enabled = true
					changed = true
				}
				continue
			}
			catalog, ok := control.RuleSetDefinitionByCatalogName(name)
			if !ok {
				continue
			}
			state.RuleSets = append(state.RuleSets, catalog)
			existing[name] = len(state.RuleSets) - 1
			changed = true
		}
	}
	return changed
}
