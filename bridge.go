package main

import (
	"runtime"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The bridge from MyGo's frames to its signals (docs/notes/mygo1.md): the
// app's state is its fields, and each window's view is made anew, whole,
// when redraw changes, as every frame made it before 1.0. touch asks for
// that, once, after what is being handled: what changed the fields (a
// click, a key, a menu's item, a result come back) is done by then, and
// the element handling it is not made anew under it.

// redraw counts the times the app's state changed.
var redraw = ui.NewSignal(0)

var (
	redrawPosted atomic.Bool
	redrawCtx    atomic.Pointer[ui.Context] // a window's, to post the change on its thread
)

// While the pointer is held down, nothing is made anew: the element
// pressed would go, and with it the click, or the drag it began. What asks
// for it then is done as the pointer is let go (pressDeferred). A press
// not seen to end is taken as ended after a while.
var (
	pointerDown   bool
	pressAt       time.Time
	pressDeferred bool
)

// held tells whether the pointer is held down.
func held() bool { return pointerDown && time.Since(pressAt) < 20*time.Second }

// touch asks for the views to be made anew, after what runs now.
func touch() {
	if held() {
		pressDeferred = true
		return
	}
	c := redrawCtx.Load()
	if c == nil {
		redrawNow()
		return
	}
	if redrawPosted.Swap(true) {
		return
	}
	c.Post(func() {
		if fieldsBefore() { // not while an input method composes: again soon
			c.After(60*time.Millisecond, func() {
				redrawPosted.Store(false)
				touch()
			})
			return
		}
		redrawPosted.Store(false)
		redrawNow()
	})
}

// redrawNow makes the views anew at once (a test's frame, a posted touch).
func redrawNow() { redraw.Update(func(n int) int { return n + 1 }) }

// building is true while a view is being made: what is asked then of
// the app (later) waits till it is made.
var building bool

// windows counts the windows made, to tell their sites apart.
var windows int

// bridged makes view in a region made anew as redraw changes; the root's
// input asks for that after each release of the pointer and each key.
func bridged(view func()) func() {
	return func() {
		c := ui.Current()
		redrawCtx.Store(c)
		windows++
		win := strconv.Itoa(windows)
		ui.Box().Style(fillBox).ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerDown:
				pointerDown, pressAt = true, time.Now()
			case ui.InputPointerUp:
				pointerDown = false
				pressDeferred = false
				touch()
			case ui.InputKeyDown, ui.InputCommand:
				touch()
			}
		}).Children(func() {
			ui.Dynamic(func() {
				redraw.Get()
				c.Size().Get() // and as the window is resized
				clear(siteCount)
				siteWin = win
				building = true
				defer func() { building = false }()
				// Made as redraw alone asks: a signal the view reads as it is
				// made, and sets (a field's words, a live pan), would make it
				// anew again and again. What follows a signal between builds
				// says so in a function of its own (a style's, Pose).
				ui.Untrack(func() struct{} { view(); return struct{}{} })
			})
		})
	}
}

// siteCount counts the calls of each place in the code as a view is made,
// and siteWin is its window's: what a place makes keeps its id (siteID)
// from one making to the next.
var (
	siteCount = map[uintptr]int{}
	siteWin   string
)

// siteID is an id of what the caller of its caller makes, the same each
// time the view is made: the place in the code, and how many times it was
// called before as the view was made.
func siteID() string {
	pc, _, _, _ := runtime.Caller(2)
	n := siteCount[pc]
	siteCount[pc] = n + 1
	return siteWin + ":" + strconv.FormatUint(uint64(pc), 36) + "#" + strconv.Itoa(n)
}

// hovered tells whether the pointer is over el, as Hovered did: the view
// is made anew as it comes or goes. For what shows or changes under the
// pointer beyond el's own look, which s.Hover gives without that.
func hovered(el ui.Element) bool { return hoverOf(el, siteID()) }

// scrolls are where each scroll container was scrolled to, kept as the
// view is made anew.
var scrolls = map[string]*ui.ScrollState{}

// keptScroll binds a scroll container to where it was scrolled the last
// time the view was made, as a container kept by its key did before 1.0.
func keptScroll(el ui.Element) ui.Element {
	id := siteID()
	st := scrolls[id]
	if st == nil {
		st = ui.NewScrollState()
		scrolls[id] = st
	}
	return el.TrackScroll(st)
}

// scrollView is ui.ScrollView, where it was scrolled kept (keptScroll).
func scrollView() ui.Element {
	id := siteID()
	st := scrolls[id]
	if st == nil {
		st = ui.NewScrollState()
		scrolls[id] = st
	}
	return ui.ScrollView().TrackScroll(st)
}

// A field's words are the app's *string, as before 1.0: bound gives the
// field a signal kept for that string while the app runs, so that what is
// typed stays as the views are made anew, and what the app sets the string
// to shows. The field focused is focused again, its caret where it was,
// and no view is made anew while an input method composes in it.

// textEl is what a field of either kind can do that the bridge needs.
type textEl interface {
	TextSelection() (int, int)
	Composing() bool
	Valid() bool
}

type fieldState struct {
	sig      *ui.Signal[string]
	el       textEl
	focused  bool
	from, to int
}

var (
	fields     = map[*string]*fieldState{}
	focusField *string // the field with the focus, or nil
)

// bound is the signal of the field of *v.
func bound(v *string) *ui.Signal[string] {
	st := fields[v]
	if st == nil {
		st = &fieldState{sig: ui.NewSignal(*v)}
		fields[v] = st
	}
	if st.sig.Peek() != *v { // set by the app since
		st.sig.Set(*v)
	}
	sig := st.sig
	ui.Effect(func() {
		if s := sig.Get(); s != *v {
			*v = s
			touch() // what shows of the words (a key enabled, what is found)
		}
	})
	return sig
}

// keepField follows the focus of a field of *v, to give it back as the
// field is made anew.
func keepField(v *string, el textEl, base ui.Element) {
	st := fields[v]
	if st == nil {
		return
	}
	st.el = el
	setSel := func(from, to int) {
		switch t := el.(type) {
		case *ui.TextInputElement:
			t.SetTextSelection(from, to)
		case *ui.TextAreaElement:
			t.SetTextSelection(from, to)
		}
	}
	gen := redraw.Peek()
	base.OnFocus(func(in bool) {
		if redraw.Peek() != gen {
			return // the field left as it was made anew
		}
		st.focused = in
		switch {
		case in:
			focusField = v
		case focusField == v:
			focusField = nil
		}
	})
	if st.focused && focusField == v {
		base.AutoFocus()
		from, to := st.from, st.to
		if c := redrawCtx.Load(); c != nil {
			c.Post(func() {
				if el.Valid() {
					setSel(from, to)
				}
			})
		}
	}
}

// textInput is ui.TextInput of the app's string.
func textInput(v *string) *ui.TextInputElement {
	t := ui.TextInput(bound(v))
	keepField(v, t, t.Element)
	return t
}

// textInputBase is ui.TextInputBase of the app's string.
func textInputBase(v *string) *ui.TextInputElement {
	t := ui.TextInputBase(bound(v))
	keepField(v, t, t.Element)
	return t
}

// textArea is ui.TextArea of the app's string.
func textArea(v *string) *ui.TextAreaElement {
	t := ui.TextArea(bound(v))
	keepField(v, t, t.Element)
	return t
}

// textAreaBase is ui.TextAreaBase of the app's string.
func textAreaBase(v *string) *ui.TextAreaElement {
	t := ui.TextAreaBase(bound(v))
	keepField(v, t, t.Element)
	return t
}

// leaveField has no field take the focus back as the views are made anew:
// the focus went elsewhere on purpose (Escape).
func leaveField() {
	if st := fields[focusField]; st != nil {
		st.focused = false
	}
	focusField = nil
}

// fieldsBefore keeps the focused field's caret before the views are made
// anew, and tells whether an input method composes in it: then they wait.
func fieldsBefore() (composing bool) {
	if focusField == nil {
		return false
	}
	st := fields[focusField]
	if st == nil || st.el == nil || !st.el.Valid() {
		return false
	}
	if st.el.Composing() {
		return true
	}
	st.from, st.to = st.el.TextSelection()
	return false
}

// fillBox fills what it is in.
var fillBox = style.Of(style.Width(style.Fill), style.Height(style.Fill))

// winSize is the window's size, followed: a view reading it is made anew
// as the window changes size.
func winSize(c *ui.Context) (float32, float32) {
	s := c.Size().Get()
	return s.Width, s.Height
}

// wakeAt is when the views are to be made anew by a wait asked of them.
var wakeAt time.Time

// wake makes the views anew in d, as c.After(d) asked a frame then: one
// wait for the soonest asked, not one more at every time they are made.
func wake(c *ui.Context, d time.Duration) {
	at := time.Now().Add(d)
	if !wakeAt.IsZero() && !wakeAt.After(at) && wakeAt.After(time.Now()) {
		return
	}
	wakeAt = at
	c.After(d, func() {
		if !wakeAt.After(time.Now().Add(time.Millisecond)) {
			wakeAt = time.Time{}
		}
		touch()
	})
}

// hoverIn is whether the pointer is over each element followed by id.
var hoverIn = map[string]bool{}

// hoverOf tells whether the pointer is over el, as it was over the
// element of the same id as the views were made last; it changing, they
// are made anew. For what shows only under the pointer and is no look of
// el's own, which s.Hover gives.
func hoverOf(el ui.Element, id string) bool {
	gen := redraw.Peek()
	el.OnHover(func(in bool) {
		if redraw.Peek() != gen {
			return // the element left as it was made anew
		}
		if hoverIn[id] != in {
			hoverIn[id] = in
			touch()
		}
	})
	return hoverIn[id]
}

// winUpdate runs fn on the window's thread, as w.Update, and then has the
// views made anew: what fn changed is the app's fields.
func winUpdate(w *mygo.Window, fn func()) {
	w.Update(func() {
		fn()
		touch()
	})
}

// binds are the signals of the app's flags and choices (bind), each kept
// for its field while the app runs.
var binds = map[any]any{}

// bind is a signal of *v, as bound is of a field's words: what the widget
// sets, *v is set to, and the views made anew; what the app sets *v to,
// the widget shows.
func bind[T comparable](v *T) *ui.Signal[T] {
	sig, _ := binds[v].(*ui.Signal[T])
	if sig == nil {
		sig = ui.NewSignal(*v)
		binds[v] = sig
	}
	if sig.Peek() != *v {
		sig.Set(*v)
	}
	ui.Effect(func() {
		if x := sig.Get(); x != *v {
			*v = x
			touch()
		}
	})
	return sig
}

// boxes are the boxes of elements kept by keepBox, in the window, as last
// laid out.
var boxes = map[string]ui.Rect{}

// keepBox keeps el's box under name for the builds after to read
// (boxOf): an element is made anew at each build, and the new one has no
// box until it is laid out, where 0.11's kept element had the last one.
// A box that changes makes the view anew, as a size it was made by.
func keepBox(name string, el ui.Element) ui.Element {
	size := el.Size()
	ui.Effect(func() {
		if sz := size.Get(); sz.Width <= 0 && sz.Height <= 0 {
			return
		}
		if b := el.Bounds(); b != boxes[name] {
			boxes[name] = b
			touch()
		}
	})
	return el
}

// boxOf is the box kept of name, zero before it was laid out.
func boxOf(name string) ui.Rect { return boxes[name] }

// resetBridge forgets what the bridge keeps of the windows made so far,
// for a test's new one: what it keeps of a window lasts as the app does,
// and an old test's app would last with it.
func resetBridge() {
	for _, m := range []func(){
		func() { clear(siteCount) }, func() { clear(scrolls) }, func() { clear(fields) },
		func() { clear(hoverIn) }, func() { clear(binds) }, func() { clear(boxes) },
		func() { clear(focusIn) }, func() { clear(stableText) }, func() { clear(picks) },
		func() { clear(themesSet) }, func() { clear(chains) },
	} {
		m()
	}
	focusField = nil
	// The signals the windows share, which hold what reads them: an old
	// test's views would last as long as they.
	redraw = ui.NewSignal(0)
	canvasPan, floatLive = ui.NewSignal(ui.Point{}), ui.NewSignal(floatShift{})
	carryLive, panelLive = ui.NewSignal(0), ui.NewSignal(float32(300))
	outlineLive = ui.NewSignal(outlineSpan{})
	redrawCtx.Store(nil)
	redrawPosted.Store(false)
	pointerDown, pressDeferred = false, false
}

// A double click is counted here, by what is clicked: MyGo counts the
// presses of one element, and the first click, making the views anew,
// gives the second a new one, which it counts from one again. Each key
// its own count: a press goes to a topic and to the canvas under it.
type clickChain struct {
	at time.Time
	p  ui.Point
	n  int
}

var chains = map[string]clickChain{}

// doubleClickTime is how soon a second press makes a double click.
const doubleClickTime = 500 * time.Millisecond

// clicksOf is the count of a press on what key names, at p (in any one
// frame of reference), MyGo counting clicks: 2 for the second of a double
// click. Called once a press.
func clicksOf(key string, clicks int, p ui.Point) int {
	now := time.Now()
	c := chains[key]
	dx, dy := p.X-c.p.X, p.Y-c.p.Y
	switch {
	case clicks >= 2:
		c.n = clicks
	case c.n > 0 && now.Sub(c.at) < doubleClickTime && dx*dx+dy*dy < 36:
		c.n++
	default:
		c.n = 1
	}
	c.at, c.p = now, p
	if len(chains) > 256 {
		clear(chains)
	}
	chains[key] = c
	return c.n
}
