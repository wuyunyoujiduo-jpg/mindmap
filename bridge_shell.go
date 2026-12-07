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
