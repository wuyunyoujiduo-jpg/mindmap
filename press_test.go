package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A press whose release the window does not see ends as the pointer moves
// with nothing pressed: one let go outside the window, and one on the top
// bar, which moves the window and whose release the system takes. The
// views waited for it (held), what was asked meanwhile made only at the
// next click, or 20 s on (0.119.3).
func TestPressEndsUnseen(t *testing.T) {
	a, tt := newTestApp(t)
	a.showProjects()
	touch()
	tt.Frame()
	in := ui.Point{X: 700, Y: 450}
	waits := func(what string) {
		t.Helper()
		if !held() {
			t.Logf("%s: the press is not held", what)
		}
		touch() // something asked meanwhile, as a sync's or the AI's words
		tt.MoveTo(in)
		tt.Frame()
		if held() || pressDeferred {
			t.Fatalf("%s: the views wait for a press that is over (held %v, waiting %v)", what, held(), pressDeferred)
		}
	}

	// Let go outside the window.
	side, ok := tt.Find("收集")
	if !ok {
		t.Fatal("no 收集 in the left column")
	}
	tt.PressButton(side.Center(), 0, 1)
	tt.MoveTo(ui.Point{X: 2000, Y: 300})
	tt.ReleaseButton(ui.Point{X: 2000, Y: 300}, 0)
	tt.Frame()
	waits("let go outside the window")

	// The top bar, which moves the window: its release is the system's.
	var bar ui.Point
	for x := float32(260); x < 1270; x += 10 {
		if p := (ui.Point{X: x, Y: toolbarHeight / 2}); tt.DragRegionAt(p) {
			bar = p
			break
		}
	}
	if bar.X == 0 {
		t.Fatal("no room on the top bar that moves the window")
	}
	tt.PressButton(bar, 0, 1)
	tt.Frame()
	if tt.WindowDrags() != 1 {
		t.Fatalf("the top bar moved the window %d times", tt.WindowDrags())
	}
	waits("the window moved by its top bar")

	// A press held on the page holds the views till it is let go.
	tt.PressButton(side.Center(), 0, 1)
	tt.Frame()
	if !held() {
		t.Fatal("a press held does not hold the views")
	}
	tt.ReleaseButton(side.Center(), 0)
	tt.Frame()
	if held() {
		t.Fatal("a press let go holds the views")
	}
}
