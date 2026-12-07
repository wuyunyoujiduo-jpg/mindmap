package main

import (
	"slices"
	"strconv"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// sheetTabs shows the canvases of the file as tabs: a click shows one, a
// double click renames it, and its context menu copies, moves or deletes it.
func (a *app) sheetTabs() {
	c := ui.Current()
	if narrowLayout && len(a.file.Sheets) < 2 {
		return // a phone's: no row for one canvas (a new one is 视图's, and the search's)
	}
	t := c.Theme()
	ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Background(s.Palette.Background), s.BorderColor(hairline(t)), s.BorderWidth(1, 0, 0, 0)).Key("sheets").Children(func() {
		ui.Row().Style(s.Padding(5, 10), s.Gap(2), s.Align(s.Center)).Children(func() {
			for _, d := range a.file.Sheets {
				// TODO(mygo 1.0): sheetTab no longer takes a context: give the key to the element it makes with .Key
				a.sheetTab(d)
			}
			iconButton(iconPlus, "新建画布", "新建画布", 26, true).OnClick(func() {
				a.addSheet()
			})
		})
	})
}

// removeSheet deletes a canvas at once and says so, with the way back
// (DESIGN.md's States: what is deleted goes at once and the toast offers
// 撤销; it was asked about first). 撤销 puts that canvas back where it was
// among the others, by its ID, whatever was done meanwhile.
func (a *app) removeSheet(id string) {
	d, at := a.file.Sheet(id)
	if d == nil || len(a.file.Sheets) <= 1 {
		return
	}
	kept := a.pathHere()
	a.deleteSheet(id)
	a.tellUndo("已删除画布「"+d.Name()+"」", func() {
		path := kept.now(a)
		f := a.mapFile(path)
		if f == nil {
			return
		}
		if back, _ := f.Sheet(id); back != nil {
			return // there again, by an undo
		}
		_ = a.editMapAt(path, "撤销删除画布", func(f *model.File) error {
			f.Sheets = slices.Insert(f.Sheets, min(at, len(f.Sheets)), d.Clone())
			return nil
		})
		if a.path == path {
			a.showSheet(id)
		}
	})
}

func (a *app) sheetName(id string) string {
	if d, _ := a.file.Sheet(id); d != nil {
		return d.Name()
	}
	return ""
}

// sheetTabWidth is the most a canvas's tab gives its name, some twelve
// characters of 13 points; sheetTabRunes the length that may pass it.
const (
	sheetTabWidth = 168
	sheetTabRunes = 12
)

func (a *app) sheetTab(d *model.Document) {
	c := ui.Current()
	t := c.Theme()
	active := d == a.doc
	// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	tab := ui.Row().Style(s.Padding(5, 14), s.Radius(radiusPill), s.Cursor(s.CursorPointer), s.Background(s.Palette.
		Text.Alpha(0))).Label(d.Name())

	hoverLook(tab)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if active {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		tab.Style(s.Background(chosen(t)))
	} else {
		tab.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.045))))
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.renamingSheet == d.ID {
		tab.Children(func() {
			// TODO(mygo 1.0): ui.TextInputBase takes a signal in 1.0, not a pointer: keep a.sheetTitle in a *ui.Signal and pass it
			in := ui.TextInputBase(&a.sheetTitle).Key("rename").Style(s.Width(120)).AutoFocus()
			// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
			// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
			// TODO(mygo 1.0): PressedOutside() is gone: run the code in .OnPressOutside(func() { … })
			switch {
			case in.Shortcut(0, ui.KeyEscape):
				a.renamingSheet = ""
			case in.Submitted():
				a.renameSheet(d.ID, a.sheetTitle)
				a.renamingSheet = ""
			case in.PressedOutside():
				a.renameSheet(d.ID, a.sheetTitle)
				a.renamingSheet = ""
			}
		})
		return
	}
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	if tab.Pressed() && !active {
		a.showSheet(d.ID)
	}
	// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
	if tab.DoubleClicked() {
		a.renamingSheet, a.sheetTitle = d.ID, d.Name()
	}
	_, i := a.file.Sheet(d.ID)
	id := d.ID
	if !narrowLayout {
		// A phone's finger held on a tab drags whatever drags before it
		// opens a menu: there the menu (and its 左移, 右移) is the way.
		a.sheetTabDrag(tab, s.Palette.Accent, id, i)
	}
	tab.ContextMenu(func(m *ui.Menu) {
		if m.Item("重命名").Chosen() {
			a.renamingSheet, a.sheetTitle = id, a.sheetName(id)
		}
		if m.Item("复制画布").Chosen() {
			a.later(func() { a.duplicateSheet(id) })
		}
		m.Separator()
		if m.Item("左移").Disabled(i == 0).Chosen() {
			a.later(func() { a.moveSheet(id, -1) })
		}
		if m.Item("右移").Disabled(i == len(a.file.Sheets)-1).Chosen() {
			a.later(func() { a.moveSheet(id, 1) })
		}
		m.Separator()
		if m.Item("删除画布").Disabled(len(a.file.Sheets) == 1).Chosen() {
			a.later(func() { a.removeSheet(id) })
		}

	})
	name := d.Name()
	if utf8.RuneCountInString(name) > sheetTabRunes {
		tab.Tooltip(name) // cut short on the tab (below): whole here
	}
	tab.Children(func() {
		// A canvas named after a long central topic is cut short, the
		// row of tabs staying a row of names to tell apart.
		text := ui.Text(name).Style(s.FontSize(13), s.SingleLine(true), s.MaxWidth(sheetTabWidth), s.Ellipsis("…"))
		if !active {
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			text.Style(s.TextColor(s.Palette.TextMuted))
		}
	})
}

// sheetDrag is a canvas's tab dragged along the row.
type sheetDrag struct{ id string }

// sheetTabDrag lets a tab be dragged to another place in the row (the
// user's, 0.108.16: 左移 and 右移 of its menu went a step a time): let go
// on a tab, it takes that tab's place, the line on the tab's side saying
// so beforehand; the tab dragged is faint where it was, and the move is
// said with its 撤销.
func (a *app) sheetTabDrag(tab ui.Element, accent s.Color, id string, at int) {
	tab.Drag(sheetDrag{id})
	if tab.Dragging() {
		tab.Style(ui.LiveOpacity(0.4))
	}
	// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
	if d, over := ui.DragOver[sheetDrag](tab); over && d.id != id {
		if _, from := a.file.Sheet(d.id); from > at {
			tab.InsetShadow(2, 0, 0, 0, accent) // goes before it
		} else {
			tab.InsetShadow(-2, 0, 0, 0, accent) // goes after it
		}
	}
	// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
	if d, ok := ui.Drop[sheetDrag](tab); ok && d.id != id {
		a.later(func() { a.dropSheet(d.id, id) })
	}
}

// dropSheet puts the canvas dragged in the place of the one it was let go
// on, the others moving along one.
func (a *app) dropSheet(id, onto string) {
	d, from := a.file.Sheet(id)
	_, to := a.file.Sheet(onto)
	if d == nil || to < 0 || from == to {
		return
	}
	a.mutate("", func() { a.file.MoveSheet(from, to) })
	back := a.stepBack()
	a.tellUndo("已把「"+d.Name()+"」移到第 "+strconv.Itoa(to+1)+" 个", back)
}
