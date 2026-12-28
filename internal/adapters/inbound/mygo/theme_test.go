package mygo

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestThemePaletteContrast(t *testing.T) {
	for name, p := range map[string]palette{
		"light": lightPalette(),
		"dark":  darkPalette(),
	} {
		t.Run(name, func(t *testing.T) {
			checks := []struct {
				name       string
				fore, back s.Color
				min        float64
			}{
				{"text on surface", p.Text, p.Surface, 7},
				{"muted text on surface", p.TextMuted, p.Surface, 4.5},
				{"muted text on alternate surface", p.TextMuted, p.SurfaceAlt, 4.5},
				{"faint text on surface", p.TextFaint, p.Surface, 3.5},
				{"faint text on background", p.TextFaint, p.Background, 3.5},
				{"accent pill", p.Accent, p.AccentSoft, 4.5},
				{"sky pill", p.SkyText, p.SkySoft, 4.5},
				{"violet pill", p.VioletText, p.VioletSoft, 4.5},
				{"success pill", p.Success, p.SuccessSoft, 4.5},
				{"warning pill", p.Warning, p.WarningSoft, 4.5},
				{"danger pill", p.Danger, p.DangerSoft, 4.5},
			}
			for _, check := range checks {
				if got := colorContrast(check.fore, check.back); got < check.min {
					t.Errorf("%s contrast = %.2f, want at least %.2f", check.name, got, check.min)
				}
			}
		})
	}
}

func TestWindowBackgroundFollowsTheme(t *testing.T) {
	if got := windowBackgroundColor(false); got != lightWindowBackground {
		t.Fatalf("light window background = %q, want %q", got, lightWindowBackground)
	}
	if got := windowBackgroundColor(true); got != darkWindowBackground {
		t.Fatalf("dark window background = %q, want %q", got, darkWindowBackground)
	}
	if lightWindowBackground == darkWindowBackground {
		t.Fatal("light and dark window backgrounds must differ")
	}
}

func TestGroupPickerUsesDialogSurface(t *testing.T) {
	for _, dark := range []bool{false, true} {
		controller := newViewTestController(ControllerOptions{Dark: dark})
		node := controller.snapshot.Catalog.Nodes[0]
		node.ID, node.Name = "node-2", "Edge 2"
		controller.snapshot.Catalog.Nodes = append(controller.snapshot.Catalog.Nodes, node)
		controller.snapshot.NodesByID[node.ID] = node
		controller.page = pageEgress
		controller.openEditor(editorGroup, "group-1")
		tester := ui.NewTester(controller.View, 1320, 1000)
		text, ok := tester.Find("Edge 2")
		if !ok {
			t.Fatalf("dark=%v: group picker row was not rendered", dark)
		}
		img := tester.Image()
		got := img.RGBAAt(int(text.X+160), int(text.Y+text.H/2))
		want := opaqueRGBA(controller.colors().Surface)
		if got != want {
			t.Fatalf("dark=%v: group picker row background = %v, want dialog surface %v", dark, got, want)
		}
	}
}

func colorContrast(a, b s.Color) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func relativeLuminance(c s.Color) float64 {
	channel := func(value uint8) float64 {
		v := float64(value) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
}
