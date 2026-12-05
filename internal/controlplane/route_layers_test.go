package controlplane_test

import (
	"context"
	"testing"

	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/internal/controlplane"
)

func TestRouteLayerPatchMaterializesDependentRuleSets(t *testing.T) {
	ctx := context.Background()
	application := newApplicationWithDependencies(t, controlplane.Dependencies{
		Downloader:        &recordingDownloader{result: control.DownloadResult{Body: []byte("rule-set")}},
		RuleSetRepository: newMemoryRuleSetStatuses(),
	})

	enabled := true
	routes, err := application.Routes().PatchLayer(ctx, control.RouteLayerStreamingServices, control.RouteLayerPatch{Enabled: &enabled})
	if err != nil {
		t.Fatalf("PatchLayer() error = %v", err)
	}
	if !routeLayerEnabled(routes, control.RouteLayerStreamingServices) {
		t.Fatalf("streaming layer was not enabled: %+v", routes.Layers)
	}

	ruleSets, err := application.RuleSets().List(ctx)
	if err != nil {
		t.Fatalf("RuleSets().List() error = %v", err)
	}
	installed := make(map[string]bool, len(ruleSets))
	for _, ruleSet := range ruleSets {
		installed[ruleSet.Name] = ruleSet.Enabled
	}
	for _, name := range []string{
		"geosite-netflix", "geosite-youtube", "geosite-disney", "geosite-hbo",
		"geosite-primevideo", "geosite-spotify", "geosite-tiktok",
	} {
		if !installed[name] {
			t.Fatalf("rule set %q was not materialized and enabled: %+v", name, installed)
		}
	}
}

func TestRouteLayerDirectActionNormalizesEgress(t *testing.T) {
	ctx := context.Background()
	application := newApplicationWithDependencies(t, controlplane.Dependencies{
		Downloader:        &recordingDownloader{result: control.DownloadResult{Body: []byte("rule-set")}},
		RuleSetRepository: newMemoryRuleSetStatuses(),
	})

	direct := control.RouteActionDirect
	routes, err := application.Routes().PatchLayer(ctx, control.RouteLayerProxyCore, control.RouteLayerPatch{Action: &direct})
	if err != nil {
		t.Fatalf("PatchLayer() error = %v", err)
	}
	for _, layer := range routes.Layers {
		if layer.ID != control.RouteLayerProxyCore {
			continue
		}
		if layer.Egress.Kind != control.EgressKindDirect {
			t.Fatalf("proxy layer egress = %+v, want direct", layer.Egress)
		}
		return
	}
	t.Fatal("proxy layer is missing")
}

func TestRouteLayerMatchOverrideAndReset(t *testing.T) {
	ctx := context.Background()
	application := newApplicationWithDependencies(t, controlplane.Dependencies{
		Downloader:        &recordingDownloader{result: control.DownloadResult{Body: []byte("rule-set")}},
		RuleSetRepository: newMemoryRuleSetStatuses(),
	})

	match := control.RouteMatch{Domains: []string{"api.example.com"}}
	routes, err := application.Routes().PatchLayer(ctx, control.RouteLayerProxyCore, control.RouteLayerPatch{Match: &match})
	if err != nil {
		t.Fatalf("PatchLayer(match) error = %v", err)
	}
	layer, ok := routeLayerByID(routes, control.RouteLayerProxyCore)
	if !ok || layer.Match == nil {
		t.Fatalf("proxy layer match override = %+v, want custom match", layer)
	}
	definition, ok := control.RouteLayerDefinitionByID(control.RouteLayerProxyCore)
	if !ok {
		t.Fatal("proxy layer definition is missing")
	}
	if effective := layer.EffectiveMatch(definition); len(effective.RuleSets) != 0 || len(effective.Domains) != 1 {
		t.Fatalf("effective match = %+v, want custom domains only", effective)
	}

	routes, err = application.Routes().PatchLayer(ctx, control.RouteLayerProxyCore, control.RouteLayerPatch{ResetMatch: true})
	if err != nil {
		t.Fatalf("PatchLayer(reset) error = %v", err)
	}
	layer, ok = routeLayerByID(routes, control.RouteLayerProxyCore)
	if !ok || layer.Match != nil {
		t.Fatalf("proxy layer after reset = %+v, want built-in match", layer)
	}
}

func routeLayerByID(routes control.RouteProfile, id string) (control.RouteLayer, bool) {
	for _, layer := range routes.Layers {
		if layer.ID == id {
			return layer, true
		}
	}
	return control.RouteLayer{}, false
}
func routeLayerEnabled(routes control.RouteProfile, id string) bool {
	for _, layer := range routes.Layers {
		if layer.ID == id {
			return layer.Enabled
		}
	}
	return false
}
