package main

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// A mouse's notch glides the canvas to where it sends it, most of the way
// in motionQuick; a trackpad's scroll moves it at once.
func TestWheelNotchGlides(t *testing.T) {
	a, tt := newTestApp(t)
	now := testNow
	a.now = func() time.Time { return now }
	a.noMotion = false
	tt.Frame()
	cam := a.cam()
	y := cam.Y
	// TODO(mygo 1.0): this ui.InputKind is gone: use OnPointer (ui.PointerEvent), OnPointerMove, OnKey (ui.KeyEvent), OnScroll, OnPinch and OnTouch
	a.canvasInput(ui.InputEvent{Kind: ui.InputScroll, DY: 40, Precise: true})
	if cam.Y != y-40 {
		t.Fatalf("a trackpad's scroll did not move at once: %v", cam.Y-y)
	}
	y = cam.Y
	a.canvasInput(ui.InputEvent{Kind: ui.InputScroll, DY: 40})
	if cam.Y != y {
		t.Fatal("a notch jumped")
	}
	now = now.Add(16 * time.Millisecond)
	tt.Frame()
	if moved := y - cam.Y; moved <= 0 || moved >= 40 {
		t.Fatalf("a frame on, moved %v of 40", moved)
	}
	now = now.Add(motionQuick)
	tt.Frame()
	if moved := y - cam.Y; math.Abs(float64(moved-40)) > 2 {
		t.Fatalf("after motionQuick, moved %v of 40", moved)
	}
	now = now.Add(motionQuick)
	tt.Frame()
	if math.Abs(float64(y-cam.Y-40)) > 0.01 || a.wheelLeft != [2]float32{} {
		t.Fatalf("not where the notch sent it: %v", y-cam.Y)
	}
}
