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
	different := 0
	for y := 0; y < logs.Bounds().Dy(); y++ {
		for x := 0; x < logs.Bounds().Dx(); x++ {
			if logs.RGBAAt(x, y) != terminal.RGBAAt(x, y) {
				different++
			}
		}
	}
	if different < 80 {
		t.Fatalf("logs navigation icon is too similar to terminal icon (%d differing pixels)", different)
	}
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
