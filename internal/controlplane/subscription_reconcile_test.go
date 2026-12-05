package controlplane_test

import (
	"context"
	"testing"

	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/internal/controlplane"
)

func TestSubscriptionRefreshPrunesRemovedNodeReferences(t *testing.T) {
	ctx := context.Background()
	downloader := &recordingDownloader{result: control.DownloadResult{Body: []byte(`{"outbounds":[]}`), ETag: `"v1"`}}
	parser := &staticSubscriptionParser{nodes: []control.Node{
		{Name: "HK", Protocol: "shadowsocks", Server: "127.0.0.1", Port: 8388},
		{Name: "JP", Protocol: "trojan", Server: "127.0.0.2", Port: 443},
	}}
	application := newApplicationWithDependencies(t, controlplane.Dependencies{
		Downloader:         downloader,
		SubscriptionParser: parser,
	})
	subscription, err := application.Subscriptions().Save(ctx, control.Subscription{
		Name: "Provider", URL: "https://example.com/subscription", Enabled: true,
	})
	if err != nil {
		t.Fatalf("Subscriptions().Save() error = %v", err)
	}
	if _, err := application.Subscriptions().Refresh(ctx, subscription.ID); err != nil {
		t.Fatalf("first Refresh() error = %v", err)
	}
	nodes, err := application.Nodes().List(ctx, subscription.ID)
	if err != nil || len(nodes) != 2 {
		t.Fatalf("Nodes().List() = %+v, %v", nodes, err)
	}
	var hkID, jpID string
	for _, node := range nodes {
		switch node.Server {
		case "127.0.0.1":
			hkID = node.ID
		case "127.0.0.2":
			jpID = node.ID
		}
	}
	if _, err := application.Egress().SaveGroup(ctx, control.Group{
		ID: "smart", Name: "Smart", Kind: control.GroupKindSelector,
		Members: []string{hkID, jpID}, Selected: jpID,
	}); err != nil {
		t.Fatalf("SaveGroup() error = %v", err)
	}
	if _, err := application.Routes().SetDefaultEgress(ctx, control.EgressRef{Kind: control.EgressKindGroup, ID: "smart"}); err != nil {
		t.Fatalf("SetDefaultEgress() error = %v", err)
	}
	if _, err := application.Routes().SaveRule(ctx, control.RouteRule{
		ID: "to-jp", Name: "To JP", Action: control.RouteActionEgress,
		Egress: control.EgressRef{Kind: control.EgressKindNode, ID: jpID},
		Match:  control.RouteMatch{DomainSuffixes: []string{".example.com"}},
	}); err != nil {
		t.Fatalf("SaveRule() error = %v", err)
	}

	parser.nodes = []control.Node{{Name: "HK", Protocol: "shadowsocks", Server: "127.0.0.1", Port: 8388}}
	downloader.set(control.DownloadResult{Body: []byte(`{"outbounds":[]}`), ETag: `"v2"`})
	refresh, err := application.Subscriptions().Refresh(ctx, subscription.ID)
	if err != nil {
		t.Fatalf("Refresh() with a removed group member error = %v", err)
	}
	if refresh.Removed != 1 {
		t.Fatalf("refresh = %+v, want one removed node", refresh)
	}
	catalog, err := application.Egress().Catalog(ctx)
	if err != nil || len(catalog.Groups) != 1 {
		t.Fatalf("Catalog() = %+v, %v", catalog, err)
	}
	if len(catalog.Groups[0].Members) != 1 || catalog.Groups[0].Members[0] != hkID || catalog.Groups[0].Selected != "" {
		t.Fatalf("group after refresh = %+v", catalog.Groups[0])
	}
	routes, err := application.Routes().Get(ctx)
	if err != nil || len(routes.Rules) != 1 || !routes.Rules[0].Disabled {
		t.Fatalf("routes after refresh = %+v, %v", routes, err)
	}
	if routes.DefaultEgress != (control.EgressRef{Kind: control.EgressKindGroup, ID: "smart"}) {
		t.Fatalf("default egress after refresh = %+v", routes.DefaultEgress)
	}
}
