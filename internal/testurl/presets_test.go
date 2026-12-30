package testurl

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestPresetsMatchApprovedInternationalList(t *testing.T) {
	want := []Preset{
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
	if len(Presets) != 10 {
		t.Fatalf("preset count = %d, want 10", len(Presets))
	}
	if !reflect.DeepEqual(Presets, want) {
		t.Fatalf("presets = %+v, want %+v", Presets, want)
	}
}

func TestPresetsAreUniqueValidHTTPURLs(t *testing.T) {
	ids := make(map[string]struct{}, len(Presets))
	urls := make(map[string]struct{}, len(Presets))
	for _, preset := range Presets {
		if preset.ID == "" || preset.Label == "" {
			t.Fatalf("preset = %+v, want non-empty ID and label", preset)
		}
		if _, exists := ids[preset.ID]; exists {
			t.Fatalf("duplicate preset ID %q", preset.ID)
		}
		if _, exists := urls[preset.URL]; exists {
			t.Fatalf("duplicate preset URL %q", preset.URL)
		}
		if !Valid(preset.URL) {
			t.Fatalf("preset URL %q is not an absolute HTTP(S) URL", preset.URL)
		}
		ids[preset.ID] = struct{}{}
		urls[preset.URL] = struct{}{}
	}
	if Presets[0].URL != Default {
		t.Fatalf("first preset URL = %q, want default %q", Presets[0].URL, Default)
	}
}

func TestChoiceMapsDefaultPresetAndCustomURLs(t *testing.T) {
	if got := Choice("", false); got != Presets[0].ID {
		t.Fatalf("Choice(empty) = %q, want %q", got, Presets[0].ID)
	}
	if got := Choice(Default, false); got != Presets[0].ID {
		t.Fatalf("Choice(default) = %q, want %q", got, Presets[0].ID)
	}
	if got := Choice(" https://probe.example/generate_204 ", false); got != CustomOption {
		t.Fatalf("Choice(custom) = %q, want %q", got, CustomOption)
	}
	if got := Choice(Default, true); got != CustomOption {
		t.Fatalf("Choice(custom mode) = %q, want %q", got, CustomOption)
	}
}

func TestByURLTreatsEmptyAsDefaultAndRejectsUnknown(t *testing.T) {
	preset, ok := ByURL("")
	if !ok || preset.ID != Presets[0].ID {
		t.Fatalf("ByURL(empty) = %+v, %v", preset, ok)
	}
	if _, ok := ByURL("https://probe.example/generate_204"); ok {
		t.Fatal("ByURL accepted an unknown URL as a preset")
	}
	if got := Effective(""); got != Default {
		t.Fatalf("Effective(empty) = %q, want %q", got, Default)
	}
	if got := Effective(" https://probe.example/generate_204 "); got != "https://probe.example/generate_204" {
		t.Fatalf("Effective(custom) = %q", got)
	}
}

func TestOptionIDsAndLabelsMatchPresets(t *testing.T) {
	ids := OptionIDs()
	if len(ids) != len(Presets) {
		t.Fatalf("OptionIDs() length = %d, want %d", len(ids), len(Presets))
	}
	for i, preset := range Presets {
		if ids[i] != preset.ID {
			t.Fatalf("OptionIDs()[%d] = %q, want %q", i, ids[i], preset.ID)
		}
		if got := OptionLabel(preset.ID); got != preset.Label {
			t.Fatalf("OptionLabel(%q) = %q, want %q", preset.ID, got, preset.Label)
		}
	}
	if got := OptionLabel(CustomOption); got != "自定义 URL" {
		t.Fatalf("OptionLabel(custom) = %q", got)
	}
}

func TestValidRequiresAbsoluteHTTPURL(t *testing.T) {
	for _, raw := range []string{Default, "http://www.msftconnecttest.com/connecttest.txt", "https://probe.example/generate_204"} {
		if !Valid(raw) {
			t.Fatalf("Valid(%q) = false", raw)
		}
	}
	for _, raw := range []string{"", "probe.example/generate_204", "ftp://probe.example/test", "https://", "http:///missing-host"} {
		if Valid(raw) {
			t.Fatalf("Valid(%q) = true", raw)
		}
	}
}

func TestWebConsolePresetsMatchGoPresets(t *testing.T) {
	body, err := os.ReadFile("../../webui/app.js")
	if err != nil {
		t.Fatalf("read web console presets: %v", err)
	}
	source := string(body)
	start := strings.Index(source, "const NODE_TEST_URL_PRESETS = [")
	if start < 0 {
		t.Fatal("web console preset list was not found")
	}
	end := strings.Index(source[start:], "];")
	if end < 0 {
		t.Fatal("web console preset list was not terminated")
	}
	block := source[start : start+end+2]
	for _, preset := range Presets {
		for _, field := range []string{
			fmt.Sprintf("id: '%s'", preset.ID),
			fmt.Sprintf("label: '%s'", preset.Label),
			fmt.Sprintf("url: '%s'", preset.URL),
		} {
			if !strings.Contains(block, field) {
				t.Fatalf("web console preset list is missing %q", field)
			}
		}
	}
	if strings.Contains(block, "baidu") {
		t.Fatal("web console still contains the removed domestic preset")
	}
}
