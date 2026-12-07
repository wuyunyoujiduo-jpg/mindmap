package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestWindowHoldsWhatItShows: a window is as wide as what it holds asks,
// within the app's window. MyGo 1.0's dialog is at most 560 wide, and the
// settings ran past its side over the page (0.115).
func TestWindowHoldsWhatItShows(t *testing.T) {
	a, tt := newTestApp(t)
	a.openSettings()
	tt.Frame()
	var box ui.Rect
	for _, e := range tt.AccessAll() {
		if e.Role == ui.RoleDialog {
			box = e.Bounds
		}
	}
	if box.W <= 0 {
		t.Fatal("no window of the settings")
	}
	// The key as this system writes it: ⌃⌥V on a Mac (CI found it).
	for _, s := range []string{"深色", "米色", keyLabel(defaultClipKey), "周日"} {
		r, ok := tt.Find(s)
		if !ok {
			t.Fatalf("no %q", s)
		}
		if r.X < box.X || r.X+r.W > box.X+box.W {
			t.Errorf("%q at %+v, past the window's side %+v", s, r, box)
		}
	}
}
