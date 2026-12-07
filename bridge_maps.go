package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// handleInput gives el what 0.11's HandleInput gave fn: the keys pressed
// while it or what is in it has the focus, which fn may take (OnKey), and
// the menus' commands and the text typed in it, which it sees and cannot
// keep from what has the focus (ObserveInput). What fn took makes the
// views anew.
func handleInput(el ui.Element, fn func(ui.InputEvent) bool) ui.Element {
	el.OnKey(func(ev ui.KeyEvent) bool {
		took := fn(ui.InputEvent{Kind: ui.InputKeyDown, Key: ev.Key, Code: ev.Code, Physical: ev.Physical, Mods: ev.Mods, Repeat: ev.Repeat})
		if took {
			touch()
		}
		return took
	})
	el.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputCommand, ui.InputText:
			if fn(ev) {
				touch()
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
