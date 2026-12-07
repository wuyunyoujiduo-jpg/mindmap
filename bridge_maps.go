package main

import "github.com/egoist/mygo/ui"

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
