package main

import "github.com/egoist/mygo/ui"

// tester is MyGo's Tester of a view made through the bridge (bridge.go):
// a frame makes the views anew first, as the frame of 0.11 made them, for
// the tests change the app's fields between frames as its handlers do.
type tester struct{ *ui.Tester }

// newTester is ui.NewTester of view, bridged.
func newTester(view func(), w, h float32) *tester {
	pointerDown, pressDeferred = false, false
	return &tester{ui.NewTester(bridged(view), w, h)}
}

// Frame makes the views anew, then lays out and paints them.
func (t *tester) Frame() {
	redrawNow()
	t.Tester.Frame()
}

// clickWith clicks the text s with mods held, as 0.11's ClickWith.
func clickWith(t *tester, mods ui.Modifiers, s string) error {
	r, ok := t.Find(s)
	if !ok {
		return errNoText(s)
	}
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	t.Press(p, mods)
	t.Release(p)
	return nil
}

type errNoText string

func (e errNoText) Error() string { return "no text " + string(e) }

// Resize is ui.Tester's, in whole DIPs as the tests give them.
func (t *tester) Resize(w, h int) { t.Tester.Resize(float32(w), float32(h)) }
