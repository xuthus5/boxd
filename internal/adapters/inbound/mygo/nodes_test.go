package mygo

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/xuthus5/boxd/control"
)

func TestTestAllNodesButtonShowsLoadingUntilResultsComplete(t *testing.T) {
	nodes := &blockingNodeTestAPI{
		started: make(chan struct{}),
		release: make(chan struct{}),
		outcomes: []control.NodeTestOutcome{{
			NodeID:  "node-1",
			Latency: 23 * time.Millisecond,
		}},
	}
	controller := newViewTestController(ControllerOptions{})
	controller.page = pageNodes
	controller.refreshing = true
	controller.runtime.Control = &nodeTestControlApplication{nodes: nodes}
	tester := ui.NewTester(controller.View, 1320, 860)

	if err := tester.Click("测试全部节点"); err != nil {
		t.Fatalf("click test all nodes: %v", err)
	}
	select {
	case <-nodes.started:
	case <-time.After(2 * time.Second):
		t.Fatal("node test request was not started")
	}
	tester.Frame()

	button, ok := tester.AccessByRole(ui.RoleButton, "正在测速…")
	if !ok {
		t.Fatalf("loading button was not exposed; texts=%q", tester.Texts())
	}
	if !button.Disabled {
		t.Fatal("test all nodes button is not disabled while loading")
	}
	before := tester.Image()
	tester.Advance(120 * time.Millisecond)
	after := tester.Image()
	x0 := max(int(button.Bounds.X), 0)
	y0 := max(int(button.Bounds.Y), 0)
	x1 := min(int(button.Bounds.X+button.Bounds.W+0.5), after.Bounds().Dx())
	y1 := min(int(button.Bounds.Y+button.Bounds.H+0.5), after.Bounds().Dy())
	animated := false
	for y := y0; y < y1 && !animated; y++ {
		for x := x0; x < x1; x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				animated = true
				break
			}
		}
	}
	if !animated {
		t.Fatal("test all nodes loading indicator did not animate")
	}

	close(nodes.release)
	deadline := time.Now().Add(2 * time.Second)
	for {
		tester.Frame()
		button, ok = tester.AccessByRole(ui.RoleButton, "测试全部节点")
		if ok && !button.Disabled {
			if !tester.HasText("23 ms") {
				t.Fatalf("node test result was not rendered; texts=%q", tester.Texts())
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("test all nodes button did not return to its default state; texts=%q", tester.Texts())
		}
		time.Sleep(time.Millisecond)
	}
}

type nodeTestControlApplication struct {
	control.Application
	nodes control.NodeAPI
}

func (a *nodeTestControlApplication) Nodes() control.NodeAPI {
	return a.nodes
}

type blockingNodeTestAPI struct {
	control.NodeAPI
	started  chan struct{}
	release  chan struct{}
	outcomes []control.NodeTestOutcome
}

func (a *blockingNodeTestAPI) Test(ctx context.Context, _ control.NodeTestRequest) ([]control.NodeTestOutcome, error) {
	close(a.started)
	select {
	case <-a.release:
		return append([]control.NodeTestOutcome(nil), a.outcomes...), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
