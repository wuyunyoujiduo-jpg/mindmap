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
	t := themeNow(c)
	scrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Background(s.Palette.Background), s.BorderColor(hairline(t)), s.BorderWidth(1, 0, 0, 0)).Key("sheets").Children(func() {
		ui.Row().Style(s.Padding(5, 10), s.Gap(2), s.Align(s.Center)).Children(func() {
			for _, d := range a.file.Sheets {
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
	t := themeNow(c)
	active := d == a.doc
	tab := ui.Row().Style(s.Padding(5, 14), s.Radius(radiusPill), s.Cursor(s.CursorPointer), s.Background(s.Palette.
		Text.Alpha(0))).Label(d.Name())

	hoverLook(tab)
	if active {
		tab.Style(s.Background(chosen(t)))
	} else {
		tab.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.045))))
	}
	if a.renamingSheet == d.ID {
		tab.Children(func() {
			defer wrote(inMap)
			id := d.ID
			done := func() {
				defer wrote(inMap)
				if a.renamingSheet == id {
					a.renameSheet(id, a.sheetTitle)
					a.renamingSheet = ""
				}
				touch()
			}
			in := textInputBase(&a.sheetTitle).OnSubmit(done).Key("rename").Style(s.Width(120)).AutoFocus()
			in.OnShortcut(0, ui.KeyEscape, func() {
				defer wrote(inMap)
				a.renamingSheet = ""
				touch()
			})
			in.OnPressOutside(done)
		})
		return
	}
	_, i := a.file.Sheet(d.ID)
	id := d.ID
	onPointer(tab, func(ev ui.PointerEvent) {
		defer wrote(inMap)
		if ev.Kind != ui.PointerPress || ev.Button != 0 {
			return
		}
		if !active {
			a.showSheet(id)
		}
		if clicksOf("sheet:"+id, ev.Clicks, ev.Window) == 2 {
			a.renamingSheet, a.sheetTitle = id, a.sheetName(id)
		}
		touch()
	})
	if !narrowLayout {
		// A phone's finger held on a tab drags whatever drags before it
		// opens a menu: there the menu (and its 左移, 右移) is the way.
		a.sheetTabDrag(tab, s.Palette.Accent, id, i)
	}
	contextMenu(tab, func(m *ui.Menu) {
		m.Item("重命名").OnClick(func() {
			defer wrote(inMap)
			defer touch()
			a.renamingSheet, a.sheetTitle = id, a.sheetName(id)
		})
		m.Item("复制画布").OnClick(func() {
			defer touch()
			a.later(func() { a.duplicateSheet(id) })
		})
		m.Separator()
		m.Item("左移").Disabled(i == 0).OnClick(func() {
			defer touch()
			a.later(func() { a.moveSheet(id, -1) })
		})
		m.Item("右移").Disabled(i == len(a.file.Sheets)-1).OnClick(func() {
			defer touch()
			a.later(func() { a.moveSheet(id, 1) })
		})
		m.Separator()
		m.Item("删除画布").Disabled(len(a.file.Sheets) == 1).OnClick(func() {
			defer touch()
			a.later(func() { a.removeSheet(id) })
		})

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
	dragged := ui.NewSignal(false)
	tab.Drag(sheetDrag{id}).OnDragging(dragged.Set)
	tab.Style(ui.LiveOpacity(func() float32 {
		if dragged.Get() {
			return 0.4
		}
		return 1
	}))
	line := ui.NewSignal(s.BoxShadow{})
	tab.Style(s.Shadow(func() s.BoxShadow { return line.Get() }))
	tab.OnDragOver(func(d sheetDrag, over bool) {
		switch _, from := a.file.Sheet(d.id); {
		case !over || d.id == id:
			line.Set(s.BoxShadow{})
		case from > at:
			line.Set(s.BoxShadow{X: 2, Color: accent, Inset: true}) // goes before it
		default:
			line.Set(s.BoxShadow{X: -2, Color: accent, Inset: true}) // goes after it
		}
	})
	tab.OnDrop(func(d sheetDrag, _ ui.Point) {
		line.Set(s.BoxShadow{})
		if d.id != id {
			a.dropSheet(d.id, id)
			touch()
		}
	})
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
