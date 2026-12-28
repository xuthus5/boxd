package mygo

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestLogsNavigationIconIsDistinctFromTerminal(t *testing.T) {
	logs := renderNavigationIcon(t, navIcon(pageLogs))
	terminal := renderNavigationIcon(t, navIcon(pageTerminal))
	if different := differentPixels(logs, terminal); different < 80 {
		t.Fatalf("logs navigation icon is too similar to terminal icon (%d differing pixels)", different)
	}
}

func TestSettingsNavigationIconUsesStandardGear(t *testing.T) {
	current := renderNavigationIcon(t, navIcon(pageSettings))
	previousMalformed := renderNavigationIcon(t, mustIcon("M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6Zm8 3-2-.7.7-2-1.4-1.4-2 .7L14.6 6H9.4L8.7 8.6l-2-.7L5.3 9.3l.7 2L4 12l.7 2-1.4 1.4 2 .7.7 2.6h5.2l.7-2.6 2 .7 1.4-1.4-.7-2L20 12Z"))
	if different := differentPixels(current, previousMalformed); different < 80 {
		t.Fatalf("settings navigation icon still resembles the previous malformed icon (%d differing pixels)", different)
	}
}

func TestSidebarIconsAreCompleteConsistentAndDistinct(t *testing.T) {
	seenIcons := make(map[*ui.SVG]string, len(navigation))
	rendered := make(map[string]*image.RGBA, len(navigation))
	for _, item := range navigation {
		icon := navIcon(item.ID)
		if icon == nil {
			t.Fatalf("sidebar item %q has no icon", item.ID)
		}
		if previous, ok := seenIcons[icon]; ok {
			t.Errorf("sidebar items %q and %q share the same icon", previous, item.ID)
		}
		seenIcons[icon] = item.ID

		image := renderSidebarIcon(t, icon)
		rendered[item.ID] = image
		minX, minY, maxX, maxY := inkBounds(image)
		width, height := maxX-minX+1, maxY-minY+1
		if width < 14 || height < 14 {
			t.Errorf("sidebar icon %q is too small (%dx%d)", item.ID, width, height)
		}
		if minX < 1 || minY < 1 || maxX > 22 || maxY > 22 {
			t.Errorf("sidebar icon %q is clipped or off-grid: bounds (%d,%d)-(%d,%d)", item.ID, minX, minY, maxX, maxY)
		}
	}

	for _, left := range navigation {
		for _, right := range navigation {
			if left.ID >= right.ID {
				continue
			}
			if different := differentPixels(rendered[left.ID], rendered[right.ID]); different < 40 {
				t.Errorf("sidebar icons %q and %q are too similar (%d differing pixels)", left.ID, right.ID, different)
			}
		}
	}
}

func differentPixels(a, b *image.RGBA) int {
	different := 0
	for y := 0; y < a.Bounds().Dy(); y++ {
		for x := 0; x < a.Bounds().Dx(); x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				different++
			}
		}
	}
	return different
}

func renderSidebarIcon(t *testing.T, svg *ui.SVG) *image.RGBA {
	t.Helper()
	tester := ui.NewTester(func() {
		ui.Box().Style(s.Width(24), s.Height(24), s.Background(s.RGB(255, 255, 255))).Children(func() {
			ui.Icon(svg).Style(s.Width(24), s.Height(24), s.TextColor(s.RGB(0, 0, 0)))
		})
	}, 24, 24)
	tester.Frame()
	return tester.Image()
}

func inkBounds(img *image.RGBA) (minX, minY, maxX, maxY int) {
	minX, minY = img.Bounds().Dx(), img.Bounds().Dy()
	maxX, maxY = -1, -1
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			r, g, b, _ := img.RGBAAt(x, y).RGBA()
			if r > 0xf000 && g > 0xf000 && b > 0xf000 {
				continue
			}
			minX, minY = min(minX, x), min(minY, y)
			maxX, maxY = max(maxX, x), max(maxY, y)
		}
	}
	return minX, minY, maxX, maxY
}

func renderNavigationIcon(t *testing.T, svg *ui.SVG) *image.RGBA {
	t.Helper()
	tester := ui.NewTester(func() {
		ui.Box().Style(s.Width(32), s.Height(32), s.Background(s.RGB(255, 255, 255))).Children(func() {
			ui.Icon(svg).Style(s.Width(24), s.Height(24), s.TextColor(s.RGB(0, 0, 0)))
		})
	}, 32, 32)
	tester.Frame()
	return tester.Image()
}
