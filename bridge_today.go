package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// What 今天's parts ask of the bridge (bridge.go): the looks and the
// events that were read of the frame before 1.0.

// overLook gives el look while a value of type T is dragged over it that
// ok takes (all, with ok nil). Nothing is made anew while the pointer is
// held, so the look follows a signal of its own.
func overLook[T any](el ui.Element, ok func(T) bool, look ...style.Attr) ui.Element {
	over := ui.NewSignal(false)
	el.OnDragOver(func(v T, in bool) { over.Set(in && (ok == nil || ok(v))) })
	return el.Style(style.When(over, look...))
}

// onDrop runs fn with a value of type T dropped on el, then has the views
// made anew.
func onDrop[T any](el ui.Element, fn func(v T, at ui.Point)) ui.Element {
	return el.OnDrop(func(v T, at ui.Point) {
		fn(v, at)
		touch()
	})
}

// onDouble runs fn as el is clicked twice with the primary button.
func onDouble(el ui.Element, fn func()) ui.Element {
	key := "double:" + siteID() // the same from build to build
	return onPointer(el, func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 0 && clicksOf(key, ev.Clicks, ev.Window) == 2 {
			fn()
			touch()
		}
	})
}

// onPressed runs fn as a press on el begins, as Pressed() read once was.
func onPressed(el ui.Element, fn func()) ui.Element {
	return el.OnPress(func(down bool) {
		if down {
			fn()
			touch()
		}
	})
}

// faded fades el while what it stands for is dragged.
func faded(el ui.Element, by float32) ui.Element {
	dragging := ui.NewSignal(false)
	el.OnDragging(func(on bool) { dragging.Set(on) })
	return el.Style(ui.LiveOpacity(func() float32 {
		if dragging.Get() {
			return by
		}
		return 1
	}))
}

// fieldEnds ends what is written in a field as 0.11's polls did: esc on
// Escape, submit on Return, outside on a press outside it, each then
// having the views made anew. A nil one is not listened for.
func fieldEnds(in ui.Element, esc, submit, outside func()) {
	// Each given straight to its handler: so the parts a region follows
	// (tools/declwrites) are not what they do, run later.
	if esc != nil {
		in.OnShortcut(0, ui.KeyEscape, func() { esc(); touch() })
	}
	if submit != nil {
		in.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods == 0 && ev.Key == ui.KeyEnter {
				submit()
				touch()
				return true
			}
			return false
		})
	}
	if outside != nil {
		in.OnPressOutside(func() { outside(); touch() })
	}
}

// fieldFocused tells whether the field of the app's string *v has the
// focus, as Focused() read of it did: a field made anew as the view is
// has it given back only after (bridge.go).
func fieldFocused(v *string) bool {
	st := fields[v]
	return st != nil && st.focused && focusField == v
}

// areaFace gives a field of many lines area's look (design.go), for one
// that sets its lines or words to show before it is styled, as 1.0 asks.
func areaFace(in ui.Element) ui.Element {
	t := themeNow(ui.Current())
	in.Style(style.Padding(10, 12), style.Radius(radiusRow+2), style.Width(style.Fill), style.LineHeight(1.5), style.FontSize(textBody), style.Background(cardColor(t)), style.BorderWidth(1), style.BorderColor(style.Palette.Text.Alpha(0.13)))
	hoverLook(in)
	return in.Style(style.Hover(style.BorderColor(style.Palette.Text.Alpha(0.24))), style.Focused(style.Background(cardColor(t)), style.BorderWidth(1.5), style.BorderColor(t.Accent)))
}

// hoverPaint follows the pointer over el for what el draws itself
// (Draw): the function it returns tells whether the pointer is over el,
// which is painted again as it comes and goes, and nothing made anew.
func hoverPaint(el ui.Element) func() bool {
	over := false
	el.OnHover(func(in bool) {
		over = in
		el.Repaint()
	})
	return func() bool { return over }
}
