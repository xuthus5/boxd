package singbox

import (
	"context"
	"testing"

	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/internal/adapters/outbound/singboxconfig"
)

func TestGeneratedManagedConfigParsesWithSingBox(t *testing.T) {
	state := control.DefaultDesiredState()
	state.Nodes = []control.Node{
		{
			ID:       "hk-01",
			Name:     "Hong Kong",
			Protocol: "shadowsocks",
			Server:   "127.0.0.1",
			Port:     8388,
			Options: map[string]any{
				"method":   "aes-128-gcm",
				"password": "secret",
			},
		},
		{
			ID:       "jp-02",
			Name:     "Japan",
			Protocol: "shadowsocks",
			Server:   "127.0.0.2",
			Port:     8389,
			Options: map[string]any{
				"method":   "aes-128-gcm",
				"password": "secret",
			},
		},
		{
			ID:       "anytls-01",
			Name:     "AnyTLS",
			Protocol: "anytls",
			Server:   "anytls.example.com",
			Port:     443,
			Options: map[string]any{
				"password": "secret",
				"tls":      map[string]any{"enabled": true, "server_name": "anytls.example.com"},
			},
		},
		{
			ID:       "tuic-01",
			Name:     "TUIC",
			Protocol: "tuic",
			Server:   "tuic.example.com",
			Port:     443,
			Options: map[string]any{
				"uuid":               "9b1c4d6e-0000-0000-0000-000000000003",
				"password":           "secret",
				"congestion_control": "bbr",
				"udp_relay_mode":     "native",
				"tls":                map[string]any{"enabled": true, "server_name": "tuic.example.com", "alpn": []string{"h3"}},
			},
		},
		{
			ID:       "hysteria-01",
			Name:     "Hysteria",
			Protocol: "hysteria",
			Server:   "hysteria.example.com",
			Port:     443,
			Options: map[string]any{
				"auth_str":  "secret",
				"up_mbps":   20,
				"down_mbps": 100,
				"obfs":      "obfs",
				"tls":       map[string]any{"enabled": true, "server_name": "hysteria.example.com", "alpn": []string{"hysteria"}},
			},
		},
	}
	state.Groups = []control.Group{{
		ID:      "smart",
		Name:    "Smart",
		Kind:    control.GroupKindSelector,
		Members: []string{"hk-01", "jp-02"},
	}}
	state.Chains = []control.ProxyChain{{
		ID:   "relay",
		Name: "Relay",
		Hops: []control.ProxyHop{
			{Kind: control.EgressKindNode, ID: "hk-01"},
			{Kind: control.EgressKindGroup, ID: "smart"},
		},
	}}
	state.Routes.DefaultEgress = control.EgressRef{Kind: control.EgressKindChain, ID: "relay"}
	for index := range state.Routes.Layers {
		if state.Routes.Layers[index].ID == control.RouteLayerAdsReject {
			state.Routes.Layers[index].Enabled = true
		}
	}
	state.Routes.Rules = []control.RouteRule{{
		ID:     "media",
		Name:   "Media",
		Action: control.RouteActionEgress,
		Egress: control.EgressRef{Kind: control.EgressKindGroup, ID: "smart"},
		Match: control.RouteMatch{
			DomainSuffixes: []string{".example.com"},
			ProcessNames:   []string{"chrome.exe"},
			Ports:          []uint16{80, 443},
		},
	}}

	document, err := singboxconfig.New().Compile(context.Background(), state)
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	if _, err := parseOptions(context.Background(), document, t.TempDir()); err != nil {
		t.Fatalf("generated config does not parse with sing-box %s: %v\n%s", SupportedSeries, err, document.Body)
	}
}
