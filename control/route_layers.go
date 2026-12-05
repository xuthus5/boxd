package control

// Built-in route layer identifiers. Layers are the product-facing routing
// policy: they compile to ordered route rules, but users configure intent and
// target rather than raw match JSON.
const (
	RouteLayerLANDirect         = "lan_direct"
	RouteLayerAdsReject         = "ads_reject"
	RouteLayerCNDomainDirect    = "cn_domain_direct"
	RouteLayerCNIPDirect        = "cn_ip_direct"
	RouteLayerCNServicesDirect  = "cn_services_direct"
	RouteLayerProxyCore         = "proxy_core"
	RouteLayerAIServices        = "ai_services"
	RouteLayerStreamingServices = "streaming_services"
)

// RouteLayer is the persisted user state of one built-in policy layer. Match
// conditions and rule set dependencies live in RouteLayerDefinition so catalog
// upgrades do not require rewriting every profile.
type RouteLayer struct {
	ID      string      `json:"id"`
	Enabled bool        `json:"enabled"`
	Action  RouteAction `json:"action"`
	Egress  EgressRef   `json:"egress,omitempty"`
	Match   *RouteMatch `json:"match,omitempty"`
}

// EffectiveMatch returns the user override when present, otherwise the
// built-in definition's match conditions.
func (layer RouteLayer) EffectiveMatch(definition RouteLayerDefinition) RouteMatch {
	if layer.Match != nil {
		return *layer.Match
	}
	return definition.Match
}

// RouteLayerPatch is a partial update of a policy layer. ResetMatch removes a
// custom match override and restores the built-in definition.
type RouteLayerPatch struct {
	Enabled    *bool        `json:"enabled,omitempty"`
	Action     *RouteAction `json:"action,omitempty"`
	Egress     *EgressRef   `json:"egress,omitempty"`
	Match      *RouteMatch  `json:"match,omitempty"`
	ResetMatch bool         `json:"reset_match,omitempty"`
}

// RouteLayerDefinition is the install-time definition of a policy layer.
// An empty DefaultEgress on an egress layer means "follow the profile default
// egress"; it lets proxy layers track the user's selected proxy group.
type RouteLayerDefinition struct {
	ID             string
	Name           string
	Description    string
	Band           int
	DefaultEnabled bool
	DefaultAction  RouteAction
	DefaultEgress  EgressRef
	Match          RouteMatch
}

// RouteLayerDefinitions returns the built-in policy stack in evaluation order.
func RouteLayerDefinitions() []RouteLayerDefinition {
	return []RouteLayerDefinition{
		{
			ID:             RouteLayerLANDirect,
			Name:           "私网直连",
			Description:    "局域网、回环、链路本地与 CGNAT 流量直连",
			Band:           100,
			DefaultEnabled: true,
			DefaultAction:  RouteActionDirect,
			Match: RouteMatch{
				PrivateIP: true,
				IPCIDRs:   []string{"100.64.0.0/10", "169.254.0.0/16", "fe80::/10", "fc00::/7"},
			},
		},
		{
			ID:             RouteLayerAdsReject,
			Name:           "广告与追踪拦截",
			Description:    "拦截广告、追踪与遥测域名",
			Band:           200,
			DefaultEnabled: false,
			DefaultAction:  RouteActionReject,
			Match: RouteMatch{
				RuleSets: []string{"geosite-ads"},
			},
		},
		{
			ID:             RouteLayerCNServicesDirect,
			Name:           "国内服务直连",
			Description:    "Apple、微软等国内可直连服务",
			Band:           250,
			DefaultEnabled: false,
			DefaultAction:  RouteActionDirect,
			Match: RouteMatch{
				RuleSets: []string{"geosite-apple-cn", "geosite-microsoft"},
			},
		},
		{
			ID:             RouteLayerCNDomainDirect,
			Name:           "国内域名直连",
			Description:    "中国大陆域名直接访问，避免绕行代理",
			Band:           300,
			DefaultEnabled: true,
			DefaultAction:  RouteActionDirect,
			Match: RouteMatch{
				RuleSets: []string{"geosite-cn"},
			},
		},
		{
			ID:             RouteLayerCNIPDirect,
			Name:           "国内 IP 直连",
			Description:    "中国大陆 IP 段直接访问",
			Band:           400,
			DefaultEnabled: true,
			DefaultAction:  RouteActionDirect,
			Match: RouteMatch{
				RuleSets: []string{"geoip-cn"},
			},
		},
		{
			ID:             RouteLayerAIServices,
			Name:           "AI 服务代理",
			Description:    "OpenAI、Anthropic、Gemini、Copilot 走默认代理出口",
			Band:           550,
			DefaultEnabled: false,
			DefaultAction:  RouteActionEgress,
			Match: RouteMatch{
				RuleSets: []string{"geosite-openai", "geosite-anthropic", "geosite-google-gemini", "geosite-github-copilot"},
			},
		},
		{
			ID:             RouteLayerStreamingServices,
			Name:           "流媒体代理",
			Description:    "Netflix、YouTube、Disney+、HBO、Prime Video、Spotify、TikTok 走默认代理出口",
			Band:           560,
			DefaultEnabled: false,
			DefaultAction:  RouteActionEgress,
			Match: RouteMatch{
				RuleSets: []string{"geosite-netflix", "geosite-youtube", "geosite-disney", "geosite-hbo", "geosite-primevideo", "geosite-spotify", "geosite-tiktok"},
			},
		},
		{
			ID:             RouteLayerProxyCore,
			Name:           "海外基础代理",
			Description:    "GFW 与 geolocation-!cn 规则集走默认代理出口",
			Band:           600,
			DefaultEnabled: true,
			DefaultAction:  RouteActionEgress,
			Match: RouteMatch{
				RuleSets: []string{"geosite-gfw", "geosite-geolocation-!cn"},
			},
		},
	}
}

// RouteLayerDefinitionByID resolves one built-in layer definition.
func RouteLayerDefinitionByID(id string) (RouteLayerDefinition, bool) {
	for _, definition := range RouteLayerDefinitions() {
		if definition.ID == id {
			return definition, true
		}
	}
	return RouteLayerDefinition{}, false
}

// DefaultRouteLayers builds the initial layer state from the catalog.
func DefaultRouteLayers() []RouteLayer {
	definitions := RouteLayerDefinitions()
	layers := make([]RouteLayer, 0, len(definitions))
	for _, definition := range definitions {
		layers = append(layers, RouteLayer{
			ID:      definition.ID,
			Enabled: definition.DefaultEnabled,
			Action:  definition.DefaultAction,
			Egress:  definition.DefaultEgress,
		})
	}
	return layers
}

// RuleSetCatalog returns every ruleset the built-in policy layers may reference.
func RuleSetCatalog() []RuleSetDefinition {
	const meta = "https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/geosite/"
	const sager = "https://raw.githubusercontent.com/SagerNet/sing-geosite/rule-set/"
	return []RuleSetDefinition{
		{Name: "geosite-cn", URL: sager + "geosite-cn.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geoip-cn", URL: "https://raw.githubusercontent.com/SagerNet/sing-geoip/rule-set/geoip-cn.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geoip-cn-loyalsoldier", URL: "https://raw.githubusercontent.com/Loyalsoldier/geoip/release/srs/cn.srs", Format: RuleSetFormatBinary, Enabled: false, Builtin: false, Optional: true},
		{Name: "geosite-ads", URL: sager + "geosite-category-ads-all.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geosite-gfw", URL: meta + "gfw.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geosite-geolocation-!cn", URL: meta + "geolocation-!cn.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geosite-apple-cn", URL: meta + "apple-cn.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geosite-microsoft", URL: meta + "microsoft.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geosite-openai", URL: meta + "openai.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geosite-anthropic", URL: meta + "anthropic.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geosite-google-gemini", URL: meta + "google-gemini.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geosite-github-copilot", URL: meta + "github-copilot.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geosite-netflix", URL: meta + "netflix.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geosite-youtube", URL: meta + "youtube.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geosite-disney", URL: meta + "disney.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geosite-hbo", URL: meta + "hbo.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geosite-primevideo", URL: meta + "primevideo.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geosite-spotify", URL: meta + "spotify.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
		{Name: "geosite-tiktok", URL: meta + "tiktok.srs", Format: RuleSetFormatBinary, Enabled: true, Builtin: true},
	}
}

// DefaultRuleSetDefinitions returns the rule sets installed on a fresh profile:
// the sources required by default-enabled policy layers, plus the optional
// Loyalsoldier China IP source. Service sources are materialized on demand
// when their policy layer is enabled.
func DefaultRuleSetDefinitions() []RuleSetDefinition {
	names := map[string]struct{}{
		"geosite-cn":              {},
		"geoip-cn":                {},
		"geoip-cn-loyalsoldier":   {},
		"geosite-ads":             {},
		"geosite-gfw":             {},
		"geosite-geolocation-!cn": {},
	}
	definitions := make([]RuleSetDefinition, 0, len(names))
	for _, definition := range RuleSetCatalog() {
		if _, ok := names[definition.Name]; ok {
			definitions = append(definitions, definition)
		}
	}
	return definitions
}

// RuleSetDefinitionByCatalogName resolves a rule set from the built-in catalog.
func RuleSetDefinitionByCatalogName(name string) (RuleSetDefinition, bool) {
	for _, definition := range RuleSetCatalog() {
		if definition.Name == name {
			return definition, true
		}
	}
	return RuleSetDefinition{}, false
}
