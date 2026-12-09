package main

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// tester is MyGo's Tester of a view made through the bridge (bridge.go):
// a frame makes the views anew first, as the frame of 0.11 made them, for
// the tests change the app's fields between frames as its handlers do.
type tester struct {
	*ui.Tester
	// The presses counted as one click of several, as 0.11's tester and a
	// system count them: at one place, with no wait of a double click's
	// time between (Advance). 1.0's counts none.
	lastAt  ui.Point
	presses int
}

// count is the clicks a press at p makes, it among them.
func (t *tester) count(p ui.Point) int {
	if t.presses > 0 && abs32(p.X-t.lastAt.X) <= 4 && abs32(p.Y-t.lastAt.Y) <= 4 {
		t.presses++
	} else {
		t.presses = 1
	}
	t.lastAt = p
	return t.presses
}

// newTester is ui.NewTester of view, bridged.
func newTester(view func(), w, h float32) *tester {
	resetBridge()
	t := &tester{Tester: ui.NewTester(bridged(view), w, h)}
	t.settle() // what its first frame asked for: the boxes laid out
	return t
}

// newAppTester is the tester of the app's window, made as the app makes
// it (bridgedApp).
func newAppTester(a *app, w, h float32) *tester {
	resetBridge()
	t := &tester{Tester: ui.NewTester(bridgedApp(a), w, h)}
	t.settle()
	return t
}

// anotherAppTester is the tester of another window of the app's, as
// anotherTester.
func anotherAppTester(a *app, w, h float32) *tester {
	return &tester{Tester: ui.NewTester(bridgedApp(a), w, h)}
}

// anotherTester is a tester of another window of the same test: the
// bridge's state is the app's, which both windows share.
func anotherTester(view func(), w, h float32) *tester {
	return &tester{Tester: ui.NewTester(bridged(view), w, h)}
}

// Frame makes the views anew, then lays out and paints them; while the
// pointer is held, or an input method composes, it leaves them be, as the
// app's frame does.
func (t *tester) Frame() {
	t.in()
	switch {
	case held():
		pressDeferred = true
	case fieldsBefore(): // an input method composing: not till it ends
	default:
		flushAsked() // as the app's frame after an input: a nudge, all anew if a field not hot changed (statemark.go)
	}
	t.Tester.Frame()
	t.Tester.Frame() // what the making posted for after it (keepField)
	t.settle()       // and what it asked for: a box laid out that the view reads (keepBox)
	t.checkWhole()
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

// isField tells whether s names a field of text: a rich text's editor,
// whose paragraphs inside it take the press for it.
func (t *tester) isField(s string) bool {
	_, ok := t.AccessByRole(ui.RoleTextField, s)
	return ok
}

// Menu is the items of the menu showing: the system's, or, where menus
// are drawn in the window (a phone's, a popover's), its items there, as
// 0.11's tester told them alike.
func (t *tester) Menu() []string {
	if m := t.Tester.Menu(); m != nil {
		return m
	}
	var out []string
	for _, it := range t.AccessAll() {
		switch it.Role {
		case ui.RoleMenuItem, ui.RoleMenuItemCheckBox, ui.RoleMenuItemRadio:
			out = append(out, it.Name)
		}
	}
	return out
}

// Resize is ui.Tester's, in whole DIPs as the tests give them.
func (t *tester) Resize(w, h int) { t.in(); t.Tester.Resize(float32(w), float32(h)) }

// What else of ui.Tester's makes the views anew: the test's writes before
// it taken first (in).
func (t *tester) SetDark(dark bool) { t.in(); t.Tester.SetDark(dark) }
func (t *tester) SetInsets(top, right, bottom, left float32) {
	t.in()
	t.Tester.SetInsets(top, right, bottom, left)
}
func (t *tester) SetTitleBar(bar ui.TitleBar)  { t.in(); t.Tester.SetTitleBar(bar) }
func (t *tester) CloseMenu()                   { t.in(); t.Tester.CloseMenu() }
func (t *tester) HoldModifiers(m ui.Modifiers) { t.in(); t.Tester.HoldModifiers(m) }
func (t *tester) PressButton(p ui.Point, button, clicks int) {
	t.in()
	t.Tester.PressButton(p, button, clicks)
}
func (t *tester) ReleaseButton(p ui.Point, button int) { t.in(); t.Tester.ReleaseButton(p, button) }
func (t *tester) Pinch(p ui.Point, scale float32)      { t.in(); t.Tester.Pinch(p, scale) }
func (t *tester) Compose(s string, caret int)          { t.in(); t.Tester.Compose(s, caret) }
func (t *tester) CancelPress()                         { t.in(); t.Tester.CancelPress() }

// settle runs the frames the input just given asked for: a handler's
// touch posts the views' making anew, which the frame the input ran has
// passed, as the next frame of an app does.
func (t *tester) settle() {
	for i := 0; i < 4 && redrawPosted.Load(); i++ {
		t.Tester.Frame()
	}
	// And what the making posted for after it (a field's caret given
	// back, keepField), as the app's next frame runs it before the next
	// key: the input may have made the views anew itself.
	t.Tester.Frame()
}

// The inputs of ui.Tester, each settled.

// in takes what the test wrote of the app's state itself, before an
// input or a frame, as said (state.go): only what the app's handlers and
// views write is to say so, and the net fails a test on what they did
// not (newTestApp).
func (t *tester) in() {
	m := allParts &^ part(dirtyParts.Load()) &^ part(builtParts.Load())
	changed, _ := printParts(m, false)
	changedParts(changed)
}

func (t *tester) Click(s string) error {
	t.in()
	r, ok := t.Find(s)
	if ok && t.count(r.Center()) > 1 {
		t.Tester.ClickCount(r.Center(), t.presses)
		t.settle()
		return nil
	}
	err := t.Tester.Click(s)
	if err != nil && ok && strings.Contains(err.Error(), "takes a click at its middle") && t.isField(s) {
		// What is inside it takes the press, as a rich text's paragraph
		// in its editor: a click at its middle, as a hand gives it.
		t.Tester.ClickAt(r.Center())
		err = nil
	}
	t.settle()
	return err
}

func (t *tester) RightClick(s string) error {
	t.in()
	err := t.Tester.RightClick(s)
	t.settle()
	return err
}

func (t *tester) ChooseMenuItem(path ...string) error {
	t.in()
	err := t.Tester.ChooseMenuItem(path...)
	t.settle()
	return err
}

func (t *tester) ClickAt(p ui.Point) {
	t.in()
	if n := t.count(p); n > 1 {
		t.Tester.ClickCount(p, n)
	} else {
		t.Tester.ClickAt(p)
	}
	t.settle()
}
func (t *tester) ClickCount(p ui.Point, n int) { t.in(); t.Tester.ClickCount(p, n); t.settle() }
func (t *tester) RightClickAt(p ui.Point) {
	t.in()
	t.presses = 0
	t.Tester.RightClickAt(p)
	t.settle()
}
func (t *tester) Press(p ui.Point, m ui.Modifiers) {
	t.in()
	if n := t.count(p); n > 1 && m == 0 {
		t.Tester.PressButton(p, 0, n)
	} else {
		t.Tester.Press(p, m)
	}
	t.settle()
}
func (t *tester) Release(p ui.Point)     { t.in(); t.Tester.Release(p); t.settle() }
func (t *tester) MoveTo(p ui.Point)      { t.in(); t.Tester.MoveTo(p); t.settle() }
func (t *tester) Drag(from, to ui.Point) { t.in(); t.Tester.Drag(from, to); t.settle() }
func (t *tester) Scroll(p ui.Point, dx, dy float32) {
	t.in()
	t.Tester.Scroll(p, dx, dy)
	t.settle()
}
func (t *tester) Key(m ui.Modifiers, k ui.Key)        { t.in(); t.Tester.Key(m, k); t.settle() }
func (t *tester) KeyPress(m ui.Modifiers, k ui.Key)   { t.in(); t.Tester.KeyPress(m, k); t.settle() }
func (t *tester) KeyRelease(m ui.Modifiers, k ui.Key) { t.in(); t.Tester.KeyRelease(m, k); t.settle() }
func (t *tester) Type(s string)                       { t.in(); t.Tester.Type(s); t.settle() }
func (t *tester) FingerDown(p ui.Point)               { t.in(); t.Tester.FingerDown(p); t.settle() }
func (t *tester) FingerMove(p ui.Point)               { t.in(); t.Tester.FingerMove(p); t.settle() }
func (t *tester) FingerUp(p ui.Point)                 { t.in(); t.Tester.FingerUp(p); t.settle() }
func (t *tester) Command(name string) bool {
	t.in()
	ok := t.Tester.Command(name)
	t.settle()
	return ok
}
func (t *tester) Advance(d time.Duration) {
	t.in()
	if d >= 500*time.Millisecond {
		t.presses = 0
	}
	t.Tester.Advance(d)
	t.settle()
}
func (t *tester) Hover(s string) error {
	t.in()
	err := t.Tester.Hover(s)
	t.settle()
	return err
}
func (t *tester) Focus(s string) error {
	t.in()
	err := t.Tester.Focus(s)
	t.settle()
	return err
}
