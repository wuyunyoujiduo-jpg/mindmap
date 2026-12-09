package main

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Each map has a color of its own, which marks what is its: its card on
// 项目, its tasks in the lists, what was put on it. It is the map's
// own (File.Color) or, until one is chosen, one of the palette by its
// name, the same each time.

// mapColors are the maps' colors (mapPalette), read once: a frame asks
// for a map's color at every dot of it.
var mapColors = func() []s.Color {
	var cols []s.Color
	for _, hex := range mapPalette {
		cols = append(cols, s.Hex(hex))
	}
	return cols
}()

// mapColor is the color of the map at path. It looks at no file: a map
// not open is as it was last read (indexed), which a tick brings up to
// date.
func (a *app) mapColor(path string) s.Color {
	defer wrote(inMap)
	f := a.file
	if path != a.path {
		f = a.indexed(path)
	}
	if f != nil && f.Color != "" {
		if i := slices.Index(mapPalette, f.Color); i >= 0 {
			return mapColors[i]
		}
		return s.Hex(f.Color)
	}
	var h uint32 = 2166136261
	for _, b := range []byte(mapName(path)) {
		h = (h ^ uint32(b)) * 16777619
	}
	return mapColors[h%uint32(len(mapColors))]
}

// setMapColor gives the open map a color.
func (a *app) setMapColor(hex string) {
	if a.file == nil {
		return
	}
	a.mutate("", func() { a.file.Color = hex })
}

// mapColorMenu offers the colors for the open map.
func (a *app) mapColorMenu(m *ui.Menu) {
	names := []string{"珊瑚", "琥珀", "青绿", "天蓝", "紫", "玫红"}
	for i, hex := range mapPalette {
		m.Item(names[i]).Checked(a.file != nil && a.file.Color == hex).OnClick(func() {
			defer touch()
			a.later(func() { a.setMapColor(hex) })
		})
	}
}

// mapDot is a small dot of a map's color.
func mapDot(col s.Color, size float32) ui.Element {
	return ui.Box().Style(s.Width(size), s.Height(size)).Style(s.Radius(size/2), s.Background(col), s.NoShrink(true)).PassThrough(true)
}

// mapSwitchMenu is the menu of the map's name: the maps opened last, to
// go to; 项目, where all of them are; the search of all; a new map.
func (a *app) mapSwitchMenu(m *ui.Menu) {
	files := a.recentFiles() // those starred first, then the last opened
	slices.SortStableFunc(files, func(x, y model.FileInfo) int { return b2i(a.starred(y.Path)) - b2i(a.starred(x.Path)) })
	for i, f := range files {
		if i == 12 {
			break
		}
		path, name := f.Path, mapName(f.Path)
		if a.starred(path) {
			name = "★ " + name
		}
		m.Item(name).Checked(path == a.path).OnClick(func() {
			defer touch()
			if path != a.path {
				_ = a.open(path)
			}
		})
	}
	m.Separator()
	if !onPhone && !a.second {
		m.Item("在新窗口打开这张导图").OnClick(func() {
			defer touch()
			path := a.path
			a.later(func() { defer wrote(inServices); a.plat.OpenMapWindow(path) })
		})
	}
	m.Item("所有项目").OnClick(func() {
		defer touch()
		a.later(a.showProjects)
	})
	m.Item("搜索导图…").Shortcut(ui.Cmd, ui.KeyP).OnClick(func() {
		defer touch()
		a.later(func() { a.openPalette(paletteMaps) })
	})
	m.Item("新建导图").Shortcut(ui.Cmd, ui.KeyN).OnClick(func() {
		defer touch()
		a.later(a.newMap)
	})
}
