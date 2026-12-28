package mygo

import (
	"image/color"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/kernel"
)

func TestDesktopTablesUseAlternatingRowBackgrounds(t *testing.T) {
	tests := []struct {
		name     string
		page     string
		rowTexts []string
		setup    func(*Controller)
	}{
		{
			name:     "subscriptions",
			page:     pageSubscriptions,
			rowTexts: []string{"Primary subscription", "Zulu subscription"},
			setup: func(controller *Controller) {
				controller.snapshot.Subscriptions = append(controller.snapshot.Subscriptions, control.Subscription{
					ID: "sub-2", Name: "Zulu subscription", URL: "https://subscription.example/backup", Enabled: true, IntervalSeconds: 3600,
				})
			},
		},
		{
			name:     "nodes",
			page:     pageNodes,
			rowTexts: []string{"Tokyo Edge", "Zulu Node"},
			setup: func(controller *Controller) {
				controller.snapshot.Catalog.Nodes = append(controller.snapshot.Catalog.Nodes, control.Node{
					ID: "node-2", Name: "Zulu Node", Protocol: "trojan", Server: "zulu.example", Port: 443,
				})
				controller.snapshot.NodesByID["node-2"] = controller.snapshot.Catalog.Nodes[1]
			},
		},
		{
			name:     "strategy groups",
			page:     pageEgress,
			rowTexts: []string{"Auto Select", "Zulu Group"},
			setup: func(controller *Controller) {
				controller.snapshot.Catalog.Groups = append(controller.snapshot.Catalog.Groups, control.Group{
					ID: "group-2", Name: "Zulu Group", Kind: control.GroupKindSelector, Members: []string{"node-1"}, Selected: "node-1", IntervalSeconds: 300,
				})
				controller.snapshot.GroupsByID["group-2"] = controller.snapshot.Catalog.Groups[1]
			},
		},
		{
			name:     "proxy chains",
			page:     pageEgress,
			rowTexts: []string{"Two hop", "Zulu Chain"},
			setup: func(controller *Controller) {
				controller.snapshot.Catalog.Chains = append(controller.snapshot.Catalog.Chains, control.ProxyChain{
					ID: "chain-2", Name: "Zulu Chain", Hops: []control.ProxyHop{{Kind: control.EgressKindNode, ID: "node-1"}},
				})
				controller.snapshot.ChainsByID["chain-2"] = controller.snapshot.Catalog.Chains[1]
			},
		},
		{
			name:     "built-in rule sets",
			page:     pageRuleSets,
			rowTexts: []string{"geoip-cn", "zulu-geoip"},
			setup: func(controller *Controller) {
				controller.snapshot.RuleSets = append(controller.snapshot.RuleSets, control.RuleSet{
					Name: "zulu-geoip", URL: "https://rules.example/zulu-geoip.srs",
					Format: control.RuleSetFormatBinary, Enabled: true, Builtin: true,
				})
			},
		},
		{
			name:     "custom rule sets",
			page:     pageRuleSets,
			rowTexts: []string{"custom-a", "custom-b"},
			setup: func(controller *Controller) {
				controller.snapshot.RuleSets = append(controller.snapshot.RuleSets,
					control.RuleSet{
						Name: "custom-a", URL: "https://rules.example/custom-a.srs",
						Format: control.RuleSetFormatBinary, Enabled: true,
					},
					control.RuleSet{
						Name: "custom-b", URL: "https://rules.example/custom-b.srs",
						Format: control.RuleSetFormatSource, Enabled: true,
					},
				)
			},
		},
		{
			name:     "active connections",
			page:     pageConnections,
			rowTexts: []string{"api.github.com:443", "example.com:443"},
			setup: func(controller *Controller) {
				base := time.Date(2026, 12, 27, 6, 0, 0, 0, time.UTC)
				controller.snapshot.Kernel.State = kernel.StateRunning
				controller.snapshot.Connections = []kernel.Connection{
					{
						ID: 1, Network: "tcp", Source: "127.0.0.1:51622", Target: "api.github.com:443",
						Outbound: "Auto Select", Rule: "GitHub", Process: "Code", StartedAt: base.Add(-time.Second),
					},
					{
						ID: 2, Network: "tcp", Source: "127.0.0.1:51623", Target: "example.com:443",
						Outbound: "Auto Select", Rule: "默认出口", Process: "Browser", StartedAt: base.Add(-time.Minute),
					},
				}
			},
		},
		{
			name:     "route rules",
			page:     pageRoutes,
			rowTexts: []string{"Private domains", "Zulu rule"},
			setup: func(controller *Controller) {
				controller.snapshot.Routes.Rules = append(controller.snapshot.Routes.Rules, control.RouteRule{
					ID: "rule-2", Name: "Zulu rule", Action: control.RouteActionReject,
				})
			},
		},
		{
			name:     "route layers",
			page:     pageRoutes,
			rowTexts: []string{"私网直连", "广告与追踪拦截"},
			setup: func(controller *Controller) {
				controller.snapshot.Routes.Layers = control.DefaultRouteLayers()
			},
		},
		{
			name:     "DNS rules",
			page:     pageDNS,
			rowTexts: []string{"Domestic queries", "Zulu DNS"},
			setup: func(controller *Controller) {
				controller.snapshot.DNS.Rules = append(controller.snapshot.DNS.Rules, control.DNSRule{
					ID: "dns-rule-2", Name: "Zulu DNS", Action: control.DNSRuleActionReject,
				})
			},
		},
		{
			name:     "inbound management",
			page:     pageSettings,
			rowTexts: []string{"Mixed", "TUN"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			controller := newViewTestController(ControllerOptions{})
			controller.page = test.page
			if test.setup != nil {
				test.setup(controller)
			}
			tester := ui.NewTester(controller.View, 1320, 1600)
			access := tester.AccessAll()
			img := tester.Image()
			p := controller.colors()
			surface := opaqueRGBA(p.Surface)
			surfaceAlt := opaqueRGBA(p.SurfaceAlt)
			border := opaqueRGBA(p.Border)
			for index, rowText := range test.rowTexts {
				var row ui.AccessInfo
				for _, item := range access {
					if item.Role == ui.RoleRow && strings.Contains(item.Name, rowText) {
						row = item
						break
					}
				}
				if row.Bounds.Empty() {
					t.Fatalf("row containing %q was not exposed", rowText)
				}
				x := int(row.Bounds.X + 4)
				y := int(row.Bounds.Y + row.Bounds.H/2)
				want := surface
				if index%2 == 1 {
					want = surfaceAlt
				}
				if got := img.RGBAAt(x, y); got != want {
					t.Fatalf("row %d (%q) background = %v, want %v", index, rowText, got, want)
				}
				bottom := int(row.Bounds.Y + row.Bounds.H)
				for sampleY := bottom - 2; sampleY <= bottom+1; sampleY++ {
					if img.RGBAAt(x, sampleY) == border {
						t.Fatalf("row %d (%q) still renders a bottom border at y=%d", index, rowText, sampleY)
					}
				}
			}
		})
	}
}

func opaqueRGBA(value s.Color) color.RGBA {
	return color.RGBA{R: value.R, G: value.G, B: value.B, A: 255}
}
