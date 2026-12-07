package main

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// What the shell's parts share of the bridge (bridge.go): a value dragged
// over an element and dropped on it. Nothing is made anew while the
// pointer is held (held), so what shows under a drag is a signal of the
// element's own style.

// dropped runs fn with what of type T is dropped on el, and has the views
// made anew.
func dropped[T any](el ui.Element, fn func(v T)) ui.Element {
	return el.OnDrop(func(v T, _ ui.Point) {
		fn(v)
		touch()
	})
}

// dropLook gives el attrs while a value of type T is dragged over it
// that ok, if not nil, takes. el takes T with dropped.
func dropLook[T any](el ui.Element, ok func(v T) bool, attrs ...s.Attr) ui.Element {
	over := ui.NewSignal(false)
	el.OnDragOver(func(v T, in bool) { over.Set(in && (ok == nil || ok(v))) })
	return el.Style(s.When(over, attrs...))
}

// reveal scrolls el into sight once it is laid out, as ScrollIntoView in
// a frame did before 1.0.
func reveal(el ui.Element, o ui.ScrollIntoViewOptions) {
	c := redrawCtx.Load()
	if c == nil {
		return
	}
	c.After(16*time.Millisecond, func() {
		if el.Valid() {
			el.ScrollIntoView(o)
		}
	})
}

// pointer is whether the pointer is over an element and presses it, for
// what its Draw paints so: kept by the element's OnHover and OnPress,
// which repaint it, and make nothing anew. Not with hovered on the same
// element, which takes its OnHover.
type pointer struct{ hot, down bool }

// pointedAt follows the pointer over el and pressing it.
func pointedAt(el ui.Element) *pointer {
	pt := &pointer{}
	el.OnHover(func(in bool) {
		pt.hot = in
		el.Repaint()
	})
	el.OnPress(func(down bool) {
		pt.down = down
		el.Repaint()
	})
	return pt
}

// fieldOf is the bridge's state of the field in, made by textInput or the
// like: its element, whether it has the focus, and, when it has, its
// selection as the view was made anew. Nil for another element.
func fieldOf(in ui.Element) *fieldState {
	id := in.ID()
	for _, st := range fields {
		switch el := st.el.(type) {
		case *ui.TextInputElement:
			if el.ID() == id {
				return st
			}
		case *ui.TextAreaElement:
			if el.ID() == id {
				return st
			}
		}
	}
	return nil
}

// fieldSelection is the selection of the field in, as runes from start
// to end: as it was before the view was made anew, while the new field
// is given it back.
func fieldSelection(in ui.Element) (int, int) {
	st := fieldOf(in)
	switch {
	case st == nil:
		return 0, 0
	case st.focused:
		return st.from, st.to
	case st.el.Valid():
		return st.el.TextSelection()
	}
	return 0, 0
}

// setTextRanges gives the field in its ranges of text in a look of their
// own (TextRanges, of the field's own type).
func setTextRanges(in ui.Element, rs []ui.TextRange) {
	st := fieldOf(in)
	if st == nil {
		return
	}
	switch el := st.el.(type) {
	case *ui.TextInputElement:
		el.TextRanges(rs)
	case *ui.TextAreaElement:
		el.TextRanges(rs)
	}
}

// carryLive changes as a topic a finger carries on a phone moves, is
// taken up or let go (carryTopic): what shows of it (its ghost, the topic
// it would go under) reads it, as nothing is made anew while it is held.
var carryLive = ui.NewSignal(0)

// carryMoved tells what reads carryLive that the carry moved.
func carryMoved() { carryLive.Update(func(n int) int { return n + 1 }) }

// panelLive is the right column's width as the line left of it drags
// (panelResizer): the column follows it, nothing being made anew while
// the pointer is held.
var panelLive = ui.NewSignal(float32(300))

// onBusyClick runs fn when b, a key that may be busy, is clicked while it
// is neither busy nor disabled, as busyClicked asked of it before 1.0.
func onBusyClick(b ui.Element, busy, enabled bool, fn func()) ui.Element {
	return b.OnClick(func() {
		if !busy && enabled {
			fn()
			touch()
		}
	})
}
