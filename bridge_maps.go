package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// handleInput gives el what 0.11's HandleInput gave fn: the keys pressed
// while it or what is in it has the focus, which fn may take (OnKey), and
// the menus' commands and the text typed in it, which it sees and cannot
// keep from what has the focus (ObserveInput). What fn took makes the
// views anew. An element has one observer in 1.0, the last set: also is
// what else observes el's input, which an ObserveInput of its own would
// put out (the canvas's presses did).
func handleInput(el ui.Element, fn func(ui.InputEvent) bool, also ...func(ui.InputEvent)) ui.Element {
	el.OnKey(func(ev ui.KeyEvent) bool {
		took := fn(ui.InputEvent{Kind: ui.InputKeyDown, Key: ev.Key, Code: ev.Code, Physical: ev.Physical, Mods: ev.Mods, Repeat: ev.Repeat})
		if took {
			nudge() // the net makes all anew for a field no key follows (statemark)
		}
		return took
	})
	el.ObserveInput(func(ev ui.InputEvent) {
		for _, f := range also {
			f(ev)
		}
		switch ev.Kind {
		case ui.InputCommand, ui.InputText:
			if fn(ev) {
				nudge()
			}
		}
	})
	return el
}

// What moves on the canvas under a press, before the views are made anew
// as it is let go (bridge.go's held): the pan of the middle dragged, and
// the floating topic dragged and the topic it is over. The topics are
// posed by them (livePose), the lines drawn by them.
var (
	canvasPan = ui.NewSignal(ui.Point{})
	floatLive = ui.NewSignal(floatShift{})
)

// floatShift is a floating topic dragged: by how far, and over which
// topic, which would take it.
type floatShift struct {
	id, over string
	dx, dy   float32
}

// livePose is where the topic id shows from its place while the pointer
// drags the canvas or it.
func livePose(id string) style.Transform {
	p := canvasPan.Get()
	t := style.Transform{X: p.X, Y: p.Y}
	if f := floatLive.Get(); f.id == id {
		t.X += f.dx
		t.Y += f.dy
	}
	return t
}

// floatPose is where a floating topic id shows from its place while the
// pointer drags it, the canvas's pan being its layer's (canvasLive).
func floatPose(id string) style.Transform {
	if f := floatLive.Get(); f.id == id {
		return style.Transform{X: f.dx, Y: f.dy}
	}
	return style.Transform{}
}

// focusAs is 0.11's FocusBind of an app's string: el has the focus while
// *v is value, as soon as it is made, and it taking the focus sets *v to
// value, and losing it, to none. FocusBind of 1.0 binds a signal, set to
// none as the last of its elements goes, as all go when the views are made
// anew.
// focusHad is, of each *v of focusAs, the value whose element had the focus
// when the views were last made.
var focusHad = map[*string]string{}

func focusAs(el ui.Element, v *string, value string) ui.Element {
	el.Focusable()
	stale := madeAnew()
	onFocus(el, func(in bool) {
		defer wroteAt(v)
		if stale() {
			return // it left as the views were made anew
		}
		switch {
		case in:
			focusHad[v] = value
		case focusHad[v] == value:
			delete(focusHad, v)
		}
		switch {
		case in && *v != value:
			*v = value
			nudge() // a field of the app's: the net makes all anew if no key follows it
		case !in && *v == value:
			*v = ""
			nudge()
		}
	})
	switch {
	case *v == value && focusHad[v] == value:
		// Given back as the views are made anew: what the user scrolled
		// to stays (a line written in, scrolled away from).
		el.AutoFocus(ui.FocusOptions{PreventScroll: true})
	case *v == value:
		el.AutoFocus() // sent here: shown
	}
	return el
}
