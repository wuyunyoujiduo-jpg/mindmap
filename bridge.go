package main

import (
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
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
	redrawCtx    atomic.Pointer[ui.Context] // the window of the last input, or the last made
	// The windows open, each of which is asked to make the views anew: the
	// first that comes to it does, for all. One window alone (the last
	// made, as it was) may be hidden, as the quick capture's, or closed,
	// and never come to it.
	windowsMu   sync.Mutex
	windowsLive = map[*ui.Context]bool{}
)

// liveWindows are the windows open.
func liveWindows() []*ui.Context {
	windowsMu.Lock()
	defer windowsMu.Unlock()
	out := make([]*ui.Context, 0, len(windowsLive))
	for c := range windowsLive {
		out = append(out, c)
	}
	return out
}

// While the pointer is held down, nothing is made anew: the element
// pressed would go, and with it the click, or the drag it began. What asks
// for it then is done as the pointer is let go (pressDeferred). A press
// not seen to end is taken as ended as the pointer moves with nothing
// pressed (movedFree), or after a while.
var (
	pointerDown   bool
	pressAt       time.Time
	pressDeferred bool
)

// held tells whether the pointer is held down, or a phone's menu shows.
func held() bool {
	return pointerDown && time.Since(pressAt) < 20*time.Second || menuShows()
}

// menuTakesPress is build as a menu opens: on a desktop the system's
// menu takes the press that opened it into a loop of its own. MyGo 1.0
// opens a menu button's menu, and a context menu, as the pointer goes
// down, takes the press from the element (no click follows), and tells a
// press canceled only while it holds one: no release came to observed,
// and the views waited for it (held), up to 20 s. An item chosen showed
// nothing till the next click: 移到废纸篓 on 项目 trashed the map, and
// neither the card going nor its 撤销 showed (0.119.1). On a phone the
// menus are drawn in the window, the release comes, and menuShows holds
// the views while one shows.
func menuTakesPress(build func(m *ui.Menu)) func(m *ui.Menu) {
	return func(m *ui.Menu) {
		if !onPhone {
			pressTaken()
		}
		build(m)
	}
}

// pressTaken ends the press that something of the system's took, whose
// release observed will not see: a system's menu (menuTakesPress), a drag
// out of the window (dragOut). What waited for it is made.
func pressTaken() {
	pointerDown = false
	if pressDeferred {
		pressDeferred = false
		touch()
	}
}

// movedFree is told of the pointer moving with nothing pressed, as MyGo
// 1.0 tells an OnPointerMove (never while it holds a press): a press held
// is over, its release seen or not. A release outside the window goes to
// the element pressed, not over the window's root, where observed would
// see it; a press on a bar that moves the window (DragWindow) is the
// window server's, which takes its release. The views waited for either
// till the next click, or 20 s (0.119.3). observed's roots hear the
// moves, and the canvas, which hears its own: the innermost alone does.
func movedFree() {
	if pointerDown {
		pressTaken()
	}
}

// dragOut is the options of a drag of data to other apps and windows:
// the system's drag takes the release in a loop of its own, as a
// system's menu does, and the press ends as the drag does.
func dragOut() transfer.DragOptions {
	return transfer.DragOptions{Done: func(transfer.Result) { pressTaken() }}
}

// contextMenu gives el a context menu that build fills, the press it
// opens on taken (menuTakesPress): every context menu of the app's.
func contextMenu(el ui.Element, build func(m *ui.Menu)) ui.Element {
	return el.ContextMenu(menuTakesPress(build))
}

// menuShows tells whether a menu drawn in the window shows (withMenu,
// phoneMenuLook): a press in it is not seen (ObserveInput sees nothing
// of what an element opens), and a finger's tap on its row was lost to
// the views made anew under it, the row made anew with them: every item
// of a phone's menus did nothing but to a click of one frame (0.117.3).
// The views wait till it is gone (menuGone), a while at most.
var menuSince time.Time

func menuShows() bool {
	open := false
	for _, sig := range menusOpen {
		open = open || sig.Peek()
	}
	switch {
	case !open:
		menuSince = time.Time{}
	case menuSince.IsZero():
		menuSince = time.Now()
	}
	return open && time.Since(menuSince) < 20*time.Second
}

// menuGone makes what waited for the menu of open as it goes.
func menuGone(open *ui.Signal[bool]) {
	ui.Effect(func() {
		if !open.Get() && pressDeferred && !held() {
			pressDeferred = false
			touch()
		}
	})
}

// touch asks for the views to be made anew, after what runs now: what
// may have changed anything (epoch), every part made anew.
func touch() {
	if touchTrace != nil {
		touchTrace()
	}
	ask()
}

// nudge asks for the views to follow a change that the parts with keys
// of their own (region, the canvas's topics) tell by their keys: they
// are made anew only if theirs changed. The pointer's and the keys'
// catch-all (observed), a topic chosen, a letter typed.
func nudge() { ask() }

// touchTrace, set by a test, hears each touch.
var touchTrace func()

// wholeAsked is whether a touch, not only nudges, waits to be made.
var wholeAsked bool

// epoch counts the touches: a part with a key of its own is made anew at
// each, whatever its key says (what is not yet told by keys). Read with
// redraw, which changes with it: one signal, one flush.
var epoch int

func ask() {
	if held() {
		pressDeferred = true
		return
	}
	cs := liveWindows()
	if len(cs) == 0 {
		flushAsked()
		return
	}
	if redrawPosted.Swap(true) {
		return
	}
	for _, c := range cs {
		c.Post(func() {
			if !redrawPosted.Load() {
				return // another window made them
			}
			if held() { // a press came after it was asked: after the press
				redrawPosted.Store(false)
				pressDeferred = true
				return
			}
			if fieldsBefore() { // not while an input method composes: again soon
				c.After(60*time.Millisecond, func() {
					redrawPosted.Store(false)
					ask()
				})
				return
			}
			redrawPosted.Store(false)
			flushAsked()
		})
	}
}

// flushAsked makes what was asked: all at a touch, the keys looked at
// again at a nudge.
func flushAsked() {
	if wholeAsked {
		redrawNow()
		return
	}
	settleWrites() // the parts of the state written (state.go): the parts made that follow them, if they changed
	focusFns = map[ui.Element]*[]func(bool){}
	pointerFns = map[ui.Element]*[]func(ui.PointerEvent){}
	asViews(func() {
		redraw.Update(func(n int) int { return n + 1 })
		ui.Flush() // the views made now, what they write theirs
	})
}

// redrawNow makes the views anew at once (a test's frame, a posted touch).
func redrawNow() {
	wholeAsked = false
	focusFns = map[ui.Element]*[]func(bool){}
	pointerFns = map[ui.Element]*[]func(ui.PointerEvent){}
	epoch++
	settleWrites()
	asViews(func() {
		redraw.Update(func(n int) int { return n + 1 })
		ui.Flush()
	})
}

// An element has one OnFocus in 1.0, the last given: onFocus gives it
// each, as 0.11 ran them all (a field followed for its caret and for the
// line it is, focusAs). focusFns holds those of the elements of the views
// being made, each element's own kept by its handler.
var focusFns = map[ui.Element]*[]func(bool){}

func onFocus(el ui.Element, fn func(bool)) {
	fns := focusFns[el]
	if fns == nil {
		fns = new([]func(bool))
		focusFns[el] = fns
		el.OnFocus(func(in bool) {
			for _, f := range *fns {
				f(in)
			}
		})
	}
	*fns = append(*fns, fn)
}

// onPointer is el's OnPointer, run with the others given it, as onFocus:
// a topic's press, and a phone's finger carrying it (carryTopic).
var pointerFns = map[ui.Element]*[]func(ui.PointerEvent){}

func onPointer(el ui.Element, fn func(ui.PointerEvent)) ui.Element {
	fns := pointerFns[el]
	if fns == nil {
		fns = new([]func(ui.PointerEvent))
		pointerFns[el] = fns
		el.OnPointer(func(ev ui.PointerEvent) {
			for _, f := range *fns {
				f(ev)
			}
		})
	}
	*fns = append(*fns, fn)
	return el
}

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
		windowsMu.Lock()
		windowsLive[c] = true
		windowsMu.Unlock()
		ui.OnCleanup(func() {
			windowsMu.Lock()
			delete(windowsLive, c)
			windowsMu.Unlock()
			redrawCtx.CompareAndSwap(c, nil)
		})
		windows++
		win := strconv.Itoa(windows)
		observed(ui.Box().Style(fillBox)).Children(func() {
			ui.Dynamic(func() {
				redraw.Get()
				c.Size().Get() // and as the window is resized
				c.Theme()      // and as it turns light or dark (themeNow)
				// Made as redraw alone asks: a signal the view reads as it is
				// made, and sets (a field's words, a live pan), would make it
				// anew again and again. What follows a signal between builds
				// says so in a function of its own (a style's, Pose).
				inRegion(win, view)
			})
		})
	}
}

// bridgedApp is the app's window, made as MyGo 1.0 asks (0.119): its
// frame once, and in it regions (region), each made anew only as what it
// shows changes. What was done at each build before (tick, the window's
// size and theme) is done as the app's state may have changed (pre),
// before any region looks at it: a Watch at the window's depth runs
// before those in it.
func bridgedApp(a *app) func() {
	return func() {
		c := ui.Current()
		redrawCtx.Store(c)
		windowsMu.Lock()
		windowsLive[c] = true
		windowsMu.Unlock()
		ui.OnCleanup(func() {
			windowsMu.Lock()
			delete(windowsLive, c)
			windowsMu.Unlock()
			redrawCtx.CompareAndSwap(c, nil)
		})
		windows++
		win := strconv.Itoa(windows)
		// Its size and theme, read here once a change, are the frame's key's.
		follow(a) // its state followed by its parts (state.go)
		ui.OnCleanup(func() { delete(printed, a) })
		pre := func() { ui.Untrack(func() struct{} { a.pre(c); return struct{}{} }) }
		pre()
		ui.Watch(func() int { return redraw.Get() }, func(int, int) { pre() })
		a.grabLoopMade()
		observed(ui.Box().Style(fillBox)).Children(func() {
			ui.DynamicOn(func() shellKey {
				redraw.Get()
				size := c.Size().Get()
				return shellKey{size.Width, size.Height, c.Theme(), ui.Untrack(a.frameKey)}
			}, func(shellKey) {
				inRegion(win, func() { a.view() })
				settleBuilt()
				a.afterBuild()
			})
		})
	}
}

// shellKey is what makes the window's frame anew: its size, its theme,
// and what the app's frame is (frameKey).
type shellKey struct {
	w, h  float32
	theme *ui.Theme
	frame any
}

// regionWin is the window whose views are being made, for the regions in
// it to name their sites by.
var regionWin string

// inRegion makes view as the views of the part name, its sites counted
// from the start (siteID).
func inRegion(name string, view func()) {
	was, wasBuilding, wasWin := siteWin, building, regionWin
	siteWin, building = name, true
	regionWin, _, _ = strings.Cut(name, "/") // its window's, made anew later by itself too
	siteCount[name] = map[uintptr]int{}
	wordsAnew(name)
	builds[name]++
	defer func() { siteWin, building, regionWin = was, wasBuilding, wasWin }()
	ui.Untrack(func() struct{} { view(); return struct{}{} })
}

// rowSites makes a row of a list that MyGo builds as it comes into view,
// after the region that made the list is done: its sites are counted
// under the row's own key, the same whichever rows were built before it.
// base is siteWin as the list was made (listSites); what it returns puts
// back what was: defer rowSites(base, key)().
func rowSites(base, key string) func() {
	was, wasBuilding, wasWin := siteWin, building, regionWin
	siteWin, building = base+"/row:"+key, true
	// A region in the row (a card of 收集's wall) is named in its window,
	// as it would be made with the list.
	regionWin, _, _ = strings.Cut(base, "/")
	siteCount[siteWin] = map[uintptr]int{}
	wordsAnew(siteWin)
	builds[siteWin]++
	return func() { siteWin, building, regionWin = was, wasBuilding, wasWin }
}

// builds counts the makings of each region and row (by siteWin).
var builds = map[string]int{}

// madeAnew tells, of what is being made, whether its region has been made
// anew since: a field's focus lost as it was is no leaving of it. It took
// the redraw's count before 0.119, when every input made all anew.
func madeAnew() func() bool {
	w := siteWin
	n := builds[w]
	return func() bool { return builds[w] != n }
}

// listSites is the siteWin under which a list's rows are counted.
func listSites() string { return siteWin }

// region makes view in a part of the window that is made anew only as
// what key returns changes, or a part of the state it follows (0.120:
// what view reads, as tools/declwrites works it out and writes it in),
// MyGo 1.0's DynamicOn: key runs at each change of the app's state, and
// is to be cheap. A nil key makes it anew at each (the bridge's way, for
// a part not yet given one).
func region(follows part, name string, key func() any, view func()) {
	win := regionWin
	ui.DynamicOn(func() any {
		n := redraw.Get()
		if key == nil {
			return n // a part without a key of its own: anew at each redraw
		}
		var k any
		asViews(func() { k = ui.Untrack(key) }) // what a key works out (caches) is the views'
		return keyed{epoch, gens(follows), woken[win+"/"+name], k, hoversOf(win + "/" + name), wordsOf(win + "/" + name)}
	}, func(any) {
		inRegion(win+"/"+name, view)
		settleBuilt() // what the making itself wrote (caches) is no change of a handler's
		if after := afterBuilds[win]; after != nil {
			after()
		}
	})
}

// regionOn is a region made anew only as key changes, key's reads
// followed as they are (a signal of what the canvas shows), not at each
// change of the app's.
func regionOn(name string, key func() any, view func()) {
	win := regionWin
	ui.DynamicOn(key, func(any) {
		inRegion(win+"/"+name, view)
		settleBuilt() // what the making itself wrote (caches) is no change of a handler's
		if after := afterBuilds[win]; after != nil {
			after()
		}
	})
}

// keyed is a region's key with the epoch (a whole remake, a test's), and
// the changes of the parts it follows (gens).
type keyed struct {
	epoch int
	gen   int
	woke  int // the waits it asked for that are over (wake)
	key   any
	hover string // what of its own is under the pointer (hoversOf)
	words string // the words of the fields it made (wordsOf)
}

// wordsIn are the strings bound to the fields each region and row made
// (bound), by siteWin: a field's words are its part's (wordsOf), so a
// letter typed makes anew the part it is in, no more. owned counts the
// parts each is in now, which the net under the keys leaves them to
// (statemark): a string shown otherwise, with no field (the bar closed
// over the words kept), is the net's again.
var (
	wordsIn = map[string][]*string{}
	owned   = map[*string]int{}
)

// wordsAnew forgets the fields of the part named, as it is made anew.
// A string no field owns now is printed with its part again (statemark's
// printValue leaves an owned one out), which is said as the part's
// (wroteAt), made: else the 今天 page made anew as 收集 found the task's
// title "written and not said".
func wordsAnew(name string) {
	for _, v := range wordsIn[name] {
		if owned[v]--; owned[v] <= 0 {
			delete(owned, v)
			wroteAt(v)
		}
	}
	wordsIn[name] = nil
}

// wordsOf is the words of the fields the part named made, one string.
func wordsOf(name string) string {
	vs := wordsIn[name]
	switch len(vs) {
	case 0:
		return ""
	case 1:
		return *vs[0]
	}
	var b strings.Builder
	for _, v := range vs {
		b.WriteString(*v)
		b.WriteByte(0)
	}
	return b.String()
}

// hoversOf is what is under the pointer of what the region or row named
// made itself (hovered), not of the regions and rows in it: a key of
// its, so that a hover makes anew no more than the part it shows in.
func hoversOf(name string) string {
	var in []string
	for id, on := range hoverIn {
		if on && id[:max(strings.LastIndexByte(id, ':'), 0)] == name {
			in = append(in, id)
		}
	}
	slices.Sort(in)
	return strings.Join(in, " ")
}

// afterBuilds are what follows a region made, by its window (afterBuild).
var afterBuilds = map[string]func(){}

// themeNow is the window's theme for the views being made: read once on
// purpose, the region being made anew as it changes (bridged), as mygo vet
// asks of a view's body since beta.5.
func themeNow(c *ui.Context) *ui.Theme { return ui.Untrack(c.Theme) }

// readOnce is r's value for the views being made, which are made anew
// when it changes (the title bar's room, as the window goes full screen):
// read in a view, a signal is read once, as the views are made, and not
// followed (mygo vet).
func readOnce[T comparable](r ui.Reader[T]) T {
	v := r.Peek()
	again := partAnew() // the part that read it
	ui.Watch(r.Get, func(now, _ T) {
		if now != v {
			v = now
			again()
		}
	})
	return v
}

// observed has what el is given (a press, a key) make the views anew
// once the handlers have run, as 0.11's frame after each input did. The
// window's root has it; a layer over the window (a dialog, a sheet) is
// not inside the root, and has it of its own: the tour's 下一步 was not
// seen till the next input.
func observed(el ui.Element) ui.Element {
	c := ui.Current()
	el.OnPointerMove(func(float32, float32) { movedFree() })
	return el.ObserveInput(func(ev ui.InputEvent) {
		redrawCtx.Store(c)
		switch ev.Kind {
		case ui.InputPointerDown:
			pointerDown, pressAt = true, time.Now()
		case ui.InputPointerUp:
			pointerDown = false
			pressDeferred = false
			nudge()
		case ui.InputKeyDown, ui.InputCommand:
			nudge()
		}
	})
}

// siteCount counts the calls of each place in the code as a view is made,
// by its window's or its region's name, siteWin: what a place makes keeps
// its id (siteID) from one making to the next.
var (
	siteCount = map[string]map[uintptr]int{}
	siteWin   string
)

// siteID is an id of what the caller of its caller makes, the same each
// time the view is made: the place in the code, and how many times it was
// called before as the view was made.
func siteID() string {
	pc, _, _, _ := runtime.Caller(2)
	counts := siteCount[siteWin]
	if counts == nil {
		counts = map[uintptr]int{}
		siteCount[siteWin] = counts
	}
	n := counts[pc]
	counts[pc] = n + 1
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
// A ScrollState hears where its container is only as the frame is shown:
// a view made anew in the frame the wheel turned in (a hover's, a
// click's) would put the new container where the state last was, and
// that turn is lost. So what the wheel asks of it is counted here too,
// and asked of the new one (scrollPends).
func scrollView() ui.Element {
	id := siteID()
	st := scrolls[id]
	if st == nil {
		st = ui.NewScrollState()
		scrolls[id] = st
	}
	if p, ok := scrollPends[id]; ok {
		delete(scrollPends, id)
		if time.Since(p.at) < 250*time.Millisecond && st.X() == p.x0 && st.Y() == p.y0 {
			st.ScrollTo(p.x, p.y)
		}
	}
	el := ui.ScrollView()
	el.OnScroll(func(ev ui.ScrollEvent) bool {
		wheelTurned(id, st, ev)
		return false // the container scrolls
	})
	return el.TrackScroll(st)
}

// scrollPend is where a turn of the wheel asks a scroll container to go,
// from where its state last was.
type scrollPend struct {
	at           time.Time
	x0, y0, x, y float32
}

var (
	scrollPends = map[string]scrollPend{}
	// wheelTaken is the turn a container around another already counted
	// as its own: the innermost that can move takes it.
	wheelTaken struct {
		at     time.Time
		dx, dy float32
	}
)

func wheelTurned(id string, st *ui.ScrollState, ev ui.ScrollEvent) {
	now := time.Now()
	if wheelTaken.dx == ev.DX && wheelTaken.dy == ev.DY && now.Sub(wheelTaken.at) < 5*time.Millisecond {
		return
	}
	dx, dy := ev.DX, ev.DY
	if ev.Mods&ui.Shift != 0 && dx == 0 {
		dx, dy = dy, 0
	}
	p, ok := scrollPends[id]
	if !ok || now.Sub(p.at) > 250*time.Millisecond || st.X() != p.x0 || st.Y() != p.y0 {
		p = scrollPend{x0: st.X(), y0: st.Y(), x: st.X(), y: st.Y()}
	}
	x, y := min(max(p.x+dx, 0), st.MaxX()), min(max(p.y+dy, 0), st.MaxY())
	if x == p.x && y == p.y {
		return // it cannot move this way: the one around it may
	}
	p.at, p.x, p.y = now, x, y
	scrollPends[id] = p
	wheelTaken.at, wheelTaken.dx, wheelTaken.dy = now, ev.DX, ev.DY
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
	defer wrote(inLib)
	st := fields[v]
	if st == nil {
		// A mirror of the app's words, set as the field is made when the
		// app changed them (MyGo's editor's mirror): what writes it is
		// the bridge's, not a handler's, so it says it may be written there.
		st = &fieldState{sig: ui.NewSignal(*v).OwnedWrite()}
		fields[v] = st
	}
	if st.sig.Peek() != *v { // set by the app since
		st.sig.Set(*v)
	}
	if building && !slices.Contains(wordsIn[siteWin], v) {
		wordsIn[siteWin] = append(wordsIn[siteWin], v)
		if owned[v]++; owned[v] == 1 {
			wroteAt(v) // left out of its part's print from now (wordsAnew)
		}
	}
	sig := st.sig
	ui.Effect(func() {
		defer wrote(inLib)
		defer wroteAt(v)
		if s := sig.Get(); s != *v {
			*v = s
			nudge() // what shows of the words (a key enabled, what is found)
		}
	})
	return sig
}

// sendFocus has the field of *v take the focus, el being it as made now:
// it is the field's from now, given back as it is made anew (keepField),
// and what else had it does not take it back (keepFocus). The focus's
// own word that it came may come after the field was made anew, which
// keepField leaves (madeAnew): ⌘J over the canvas opened the bar with no
// focus, and the words typed came to nothing.
func sendFocus(v *string, el ui.Element) {
	defer wrote(inLib)
	clear(focusIn)
	if st := fields[v]; st != nil {
		st.focused = true
		focusField = v
	}
	el.AutoFocus()
}

// keepField follows the focus of a field of *v, to give it back as the
// field is made anew.
func keepField(v *string, el textEl, base ui.Element) {
	defer wrote(inLib)
	st := fields[v]
	if st == nil {
		return
	}
	st.el = el
	// The words typed are the app's at once, before its own OnChange
	// reads them (both run, this one first): the effect of bound sets
	// *v only after what handles the typing.
	sig := st.sig
	base.OnChange(func() {
		defer wrote(inLib)
		defer wroteAt(v)
		if w := sig.Peek(); w != *v {
			*v = w
			nudge()
		}
	})
	setSel := func(from, to int) {
		switch t := el.(type) {
		case *ui.TextInputElement:
			t.SetTextSelection(from, to)
		case *ui.TextAreaElement:
			t.SetTextSelection(from, to)
		}
	}
	stale := madeAnew()
	onFocus(base, func(in bool) {
		defer wrote(inLib)
		if stale() {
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
		// Given back, not moved here: what the user scrolled to stays.
		base.AutoFocus(ui.FocusOptions{PreventScroll: true})
		from, to := st.from, st.to
		was := sig.Peek()
		if c := redrawCtx.Load(); c != nil {
			c.Post(func() {
				defer wrote(inLib)
				// Not over what was typed since: its caret is the one.
				if el.Valid() && sig.Peek() == was {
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

// asTyped is a field of a key, an address or an account, taken as it is
// typed: no suggestions and no capitals of an on-screen keyboard. A
// keyboard that suggests holds the word being typed as a composition,
// and Android's give all of a key with no space in it so; MyGo drops a
// composition as the field loses the focus (textEdit.blur), and an
// AccessKey typed on a phone was gone with a tap elsewhere (0.117.2).
// Without suggestions the keyboard gives each letter as it is typed.
func asTyped(t *ui.TextInputElement) *ui.TextInputElement {
	return t.Autocorrect(false).Capitalize(ui.CapitalizeNone)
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
	defer wrote(inLib)
	if st := fields[focusField]; st != nil {
		st.focused = false
	}
	focusField = nil
}

// fieldsBefore keeps the focused field's caret before the views are made
// anew, and tells whether an input method composes in it: then they wait.
func fieldsBefore() (composing bool) {
	defer wrote(inLib)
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

// typing tells whether a keyboard composes in the field of *v, its words
// not yet given: a key that acts on them keeps the focus (KeepFocus) and
// takes them with commitTyping, as MyGo drops a composition with the
// focus (asTyped).
func typing(v *string) bool {
	defer wrote(inLib)
	st := fields[v]
	return st != nil && focusField == v && st.el != nil && st.el.Valid() && st.el.Composing()
}

// commitTyping makes what a keyboard composes in the field of *v its
// words, the caret after them: an English word Gboard holds until a
// space, as the phone's 记下 is tapped (0.117.2).
func commitTyping(v *string) {
	defer wrote(inLib)
	defer wroteAt(v)
	if !typing(v) {
		return
	}
	st := fields[v]
	from, to := st.el.TextSelection()
	n := len([]rune(*v))
	setSel := func(from, to int) {
		switch t := st.el.(type) {
		case *ui.TextInputElement:
			t.SetTextSelection(from, to)
		case *ui.TextAreaElement:
			t.SetTextSelection(from, to)
		}
	}
	setSel(from, to) // a selection set ends the composition, keeping it
	if w := st.sig.Peek(); w != *v {
		*v = w
	}
	d := len([]rune(*v)) - n
	setSel(from+d, to+d)
}

// fillBox fills what it is in.
var fillBox = style.Of(style.Width(style.Fill), style.Height(style.Fill))

// winSize is the window's size: a view reading it is made anew as the
// window changes size, by the frame's key (bridgedApp), which follows it.
func winSize(c *ui.Context) (float32, float32) {
	s := c.Size().Peek()
	return s.Width, s.Height
}

// wakeAt is when the parts are to be made anew by a wait asked of them.
var wakeAt time.Time

// wakeFor are the parts that asked for a wait not yet over (wake), and
// woken counts the waits over of each, and the boxes it read that
// changed (boxOf): its key's (keyed), so that the part that looked at the
// time or the box is made anew as it changes, no more.
var (
	wakeFor = map[string]bool{}
	woken   = map[string]int{}
)

// wake makes the part being made anew in d, as c.After(d) asked a frame
// then: one wait for the soonest asked, not one more at every time they
// are made. A part made by a list's row is its list's region's.
func wake(c *ui.Context, d time.Duration) {
	name, _, _ := strings.Cut(siteWin, "/row:")
	if name == "" {
		wholeAsked = true // asked outside the parts: all
	} else {
		wakeFor[name] = true
	}
	at := time.Now().Add(d)
	if !wakeAt.IsZero() && !wakeAt.After(at) && wakeAt.After(time.Now()) {
		return
	}
	wakeAt = at
	c.After(d, func() {
		if !wakeAt.After(time.Now().Add(time.Millisecond)) {
			wakeAt = time.Time{}
		}
		for name := range wakeFor { // one made anew early asks again
			woken[name]++
		}
		clear(wakeFor)
		touch()
	})
}

// lookAt is when the app is to look again at what may have changed by
// itself (a file changed outside), by a nudge (lookIn).
var lookAt time.Time

// lookIn nudges in d, one wait at a time as wake's: the app's tick then
// looks at what may have changed, and only what changed by it is made
// anew (statemark), not all at every look, as wake did every 2 s.
func lookIn(c *ui.Context, d time.Duration) {
	at := time.Now().Add(d)
	if !lookAt.IsZero() && !lookAt.After(at) && lookAt.After(time.Now()) {
		return
	}
	lookAt = at
	c.After(d, func() {
		if !lookAt.After(time.Now().Add(time.Millisecond)) {
			lookAt = time.Time{}
		}
		nudge()
	})
}

// nudgeIn nudges in d, as wake touches: what moves at paint (the
// canvas's glide) asks no part to be made anew.
func nudgeIn(c *ui.Context, d time.Duration) {
	c.After(d, nudge)
}

// hoverIn is whether the pointer is over each element followed by id, and
// hoverMade the times each was made, for the check of hoverOf.
var (
	hoverIn   = map[string]bool{}
	hoverMade = map[string]int{}
)

// hoverSure is how long an element made anew as under the pointer waits
// to be told so by MyGo: it is, at the end of the frame it is first shown
// in, if the pointer is still on it.
const hoverSure = 250 * time.Millisecond

// hoverOf tells whether the pointer is over el, as it was over the
// element of the same id as the views were made last; it changing, they
// are made anew. For what shows only under the pointer and is no look of
// el's own, which s.Hover gives.
//
// The element before is gone as el is made, and MyGo tells nothing of one
// gone: el is entered after its first frame if the pointer is on it, and
// not if it left meanwhile, of which nothing then tells. So el, made as
// under the pointer, is so only if it is entered within hoverSure; else
// the pointer left it. Before, a leave that came while a redraw was asked
// and not made was dropped, and nothing said the pointer had gone: rows
// of the directory stayed lit, their ⋯ shown, one after another as the
// pointer went down it (0.116.1).
func hoverOf(el ui.Element, id string) bool {
	hoverMade[id]++
	made, entered := hoverMade[id], false
	el.OnHover(func(in bool) {
		entered = entered || in
		if hoverIn[id] != in {
			hoverIn[id] = in
			nudge() // in the key of the part it was made in (hoversOf)
		}
	})
	if hoverIn[id] {
		ui.Current().After(hoverSure, func() {
			if !entered && hoverMade[id] == made && hoverIn[id] {
				hoverIn[id] = false
				nudge()
			}
		})
	}
	return hoverIn[id]
}

// winUpdate runs fn on the window's thread, as w.Update, and then has the
// views made anew: what fn changed is the app's fields.
func winUpdate(w *mygo.Window, fn func()) {
	defer wrote(inServices | inLib)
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
		sig = ui.NewSignal(*v).OwnedWrite() // a mirror of *v, as bound's
		binds[v] = sig
	}
	if sig.Peek() != *v {
		sig.Set(*v)
	}
	ui.Effect(func() {
		defer wroteAt(v)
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
			for part := range boxReaders[name] { // the parts laid out by it
				woken[part]++
			}
			touch()
		}
	})
	return el
}

// boxOf is the box kept of name, zero before it was laid out. The part
// being made that reads it is made anew as it changes (keepBox).
func boxOf(name string) ui.Rect {
	if building {
		part, _, _ := strings.Cut(siteWin, "/row:")
		if boxReaders[name] == nil {
			boxReaders[name] = map[string]bool{}
		}
		boxReaders[name][part] = true
	}
	return boxes[name]
}

// boxReaders are the parts that read each box kept (boxOf).
var boxReaders = map[string]map[string]bool{}

// partAnew is what makes the part being made anew later, as what it was
// made by and finds only once laid out changes (an editor's height by its
// words, fitTo): MyGo 1.0 makes a part once, where 0.11 made it each frame.
func partAnew() func() {
	name, _, _ := strings.Cut(siteWin, "/row:")
	if name == "" {
		return func() { wholeAsked = true; touch() }
	}
	return func() {
		woken[name]++
		nudge()
	}
}

// fitTo makes the part being made anew once el is laid out, if measure
// then says other than used: a height the part set by what was known
// before (the first frame's guess), mended at once.
func fitTo(el ui.Element, used float32, measure func() (float32, bool)) {
	again := partAnew()
	size := el.Size()
	ui.Effect(func() {
		if sz := size.Get(); sz.Width <= 0 && sz.Height <= 0 {
			return
		}
		var h float32
		var ok bool
		ui.Untrack(func() struct{} { h, ok = measure(); return struct{}{} })
		if ok && h != used {
			again()
		}
	})
}

// resetBridge forgets what the bridge keeps of the windows made so far,
// for a test's new one: what it keeps of a window lasts as the app does,
// and an old test's app would last with it.
func resetBridge() {
	for _, m := range []func(){
		func() { clear(siteCount) }, func() { clear(afterBuilds) }, func() { clear(scrolls) }, func() { clear(fields) },
		func() { clear(hoverIn) }, func() { clear(binds) }, func() { clear(boxes) }, func() { clear(boxReaders) }, func() { clear(woken) }, func() { clear(wakeFor) },
		func() { clear(focusIn) }, func() { clear(stableText) }, func() { defer wrote(inViews); clear(picks) },
		func() { clear(themesSet) }, func() { clear(chains) }, func() { clear(scrollPends) }, func() { defer wrote(inViews); clear(windowFlags) }, func() { clear(menusOpen) }, func() { clear(focusHad) },
	} {
		m()
	}
	focusField = nil
	wakeAt, wholeAsked = time.Time{}, false
	liveFrom.at = time.Time{}
	// The signals the windows share, which hold what reads them: an old
	// test's views would last as long as they.
	redraw = ui.NewSignal(0)
	canvasPan, floatLive = ui.NewSignal(ui.Point{}), ui.NewSignal(floatShift{})
	carryLive, panelLive = ui.NewSignal(0), ui.NewSignal(float32(300))
	outlineLive = ui.NewSignal(outlineSpan{})
	redrawCtx.Store(nil)
	windowsMu.Lock()
	clear(windowsLive)
	windowsMu.Unlock()
	redrawPosted.Store(false)
	pointerDown, pressDeferred = false, false
	clear(printed)
	dirtyParts.Store(0)
	builtParts.Store(0)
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
