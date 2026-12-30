package testurl

import (
	"net/url"
	"strings"
)

const (
	// Default is used when a caller leaves the test URL empty.
	Default = "https://www.gstatic.com/generate_204"

	// CustomOption is the selector value that reveals the manual URL input.
	CustomOption = "custom"
)

// Preset is a built-in connectivity test endpoint shown in the UI.
type Preset struct {
	ID    string
	Label string
	URL   string
}

// Presets is the ordered list of ten international connectivity test
// endpoints. Keep it in sync with NODE_TEST_URL_PRESETS in webui/app.js.
var Presets = []Preset{
	{ID: "google", Label: "Google gstatic（默认）", URL: Default},
	{ID: "cloudflare", Label: "Cloudflare · cp.cloudflare.com", URL: "https://cp.cloudflare.com/generate_204"},
	{ID: "apple", Label: "Apple · captive.apple.com", URL: "https://captive.apple.com/hotspot-detect.html"},
	{ID: "microsoft", Label: "Microsoft · msftconnecttest.com", URL: "http://www.msftconnecttest.com/connecttest.txt"},
	{ID: "firefox", Label: "Firefox · detectportal.firefox.com", URL: "https://detectportal.firefox.com/success.txt"},
	{ID: "google-204", Label: "Google · www.google.com", URL: "https://www.google.com/generate_204"},
	{ID: "youtube", Label: "YouTube · www.youtube.com", URL: "https://www.youtube.com/generate_204"},
	{ID: "x", Label: "X (Twitter) · x.com", URL: "https://x.com/"},
	{ID: "wikipedia", Label: "Wikipedia · www.wikipedia.org", URL: "https://www.wikipedia.org/"},
	{ID: "chatgpt", Label: "ChatGPT · chatgpt.com", URL: "https://chatgpt.com/"},
}

// OptionIDs returns the selector values for all presets.
func OptionIDs() []string {
	ids := make([]string, 0, len(Presets))
	for _, preset := range Presets {
		ids = append(ids, preset.ID)
	}
	return ids
}

// OptionLabel returns the user-facing label for a selector value.
func OptionLabel(id string) string {
	if id == CustomOption {
		return "自定义 URL"
	}
	preset, ok := ByID(id)
	if !ok {
		return id
	}
	return preset.Label
}

// ByID returns the preset with the given selector value.
func ByID(id string) (Preset, bool) {
	for _, preset := range Presets {
		if preset.ID == id {
			return preset, true
		}
	}
	return Preset{}, false
}

// ByURL returns the preset matching raw, if any. The empty value is treated
// as the default preset because that is how URLTest groups represent it.
func ByURL(raw string) (Preset, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return Presets[0], true
	}
	for _, preset := range Presets {
		if preset.URL == trimmed {
			return preset, true
		}
	}
	return Preset{}, false
}

// Choice maps the current URL and custom-input state to a selector value.
func Choice(raw string, custom bool) string {
	if custom {
		return CustomOption
	}
	if preset, ok := ByURL(raw); ok {
		return preset.ID
	}
	return CustomOption
}

// Effective returns the URL used for a probe, falling back to Default.
func Effective(raw string) string {
	if trimmed := strings.TrimSpace(raw); trimmed != "" {
		return trimmed
	}
	return Default
}

// Valid reports whether raw is an absolute HTTP or HTTPS URL.
func Valid(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" {
		return false
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https"
}
