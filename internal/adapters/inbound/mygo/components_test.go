package mygo

import "testing"

func TestTableActionColumnWidthFitsIconActions(t *testing.T) {
	const icon, gap, cellPadding, margin = 32, 4, 20, 4
	for _, buttons := range []int{1, 2, 3} {
		need := float32(buttons*icon + (buttons-1)*gap + cellPadding + margin)
		if got := tableActionColumnWidth(buttons); got < need {
			t.Fatalf("tableActionColumnWidth(%d) = %.0f, want at least %.0f", buttons, got, need)
		}
	}
	if got := tableActionColumnWidth(0); got != 0 {
		t.Fatalf("tableActionColumnWidth(0) = %.0f, want 0", got)
	}
}
