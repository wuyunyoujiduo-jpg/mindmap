package main

import (
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A map in a window of its own (the user's, 0.111: a map worked on beside
// 今天 or 收集 in the main window). It is a second app of the same folder
// in the same process, of the map alone: no places, no bar, no settings,
// none of the work the main window does for the whole folder (the sync,
// the reminders, the backups, 收集's queue, the menu bar's icon). Its
// settings are a copy that is never written (config.readOnly), its views
// the main window's. Both may have the same map open: each takes what the
// other wrote as it takes what came from outside, merged topic by topic,
// but quietly, for it is no news (windowWrote).

// windowWrote is when a window of the app last wrote each map.
var windowWrote = map[string]time.Time{}

// byWindow tells whether the map's file is as a window of the app wrote
// it last.
func byWindow(path string) bool {
	at, ok := windowWrote[path]
	return ok && at.Equal(modTime(path))
}

// mapWindowFor makes the app of a map's own window, beside main: of its
// folder and its views, its settings a copy not written, its library
// main's.
func mapWindowFor(main *app, plat platform, path string) *app {
	cfg := main.cfg
	cfg.readOnly = true
	cfg.File = path
	cfg.HideTree = true // the map alone; its directory a key away
	cfg.TourDone = true
	b := newApp(plat, cfg)
	b.second, b.main = true, main
	b.views = main.views
	b.lib = main.lib
	b.measured = main.measured
	if b.path != path {
		_ = b.open(path)
	}
	return b
}

// toMain does what a map's own window cannot, in the main window, shown:
// a place, the settings, what is kept in 收集.
func (a *app) toMain(fn func(m *app)) {
	m := a.main
	if m == nil {
		fn(a)
		return
	}
	a.plat.ShowMain()
	m.post(func() { fn(m) })
}

// secondBar is the top row of a map's own window: the directory's key,
// and the search of everything, which opens a map here.
func (a *app) secondBar() {
	c := ui.Current()
	// TODO(mygo 1.0): c.TitleBar() returns a ui.Reader[ui.TitleBar] in 1.0: read it with Get in a binding to follow it
	bar := c.TitleBar()
	// TODO(mygo 1.0): .Padding(max(10, bar.Right)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Key("top-bar").Style(s.Height(toolbarHeight), s.Padding(0, max(10, bar.Right), 0, max(12, bar.Left+6)), s.Gap(10), s.Align(s.Center), s.NoShrink(true), s.Width(s.Fill), s.ZIndex(20)).DragWindow().Children(func() {
		side := "收起侧栏"
		if a.cfg.HideTree {
			side = "显示侧栏"
		}
		// TODO(mygo 1.0): this handler changes a.cfg.HideTree, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		kubaiKey("sidebar", side, side, false, true).OnClick(func() {
			a.cfg.HideTree = !a.cfg.HideTree
		})
		ui.Spacer()
		kubaiKey("search", "搜索全部", "搜索导图和主题", false, true).OnClick(func() {
			a.later(func() { a.openPalette(paletteAll) })
		})
	})
}

// secondKeep keeps a map's own window on its map: what would show a place
// shows it in the main window instead, and the map stays here.
func (a *app) secondKeep() {
	if !a.libOpen {
		return
	}
	place, view, clip := a.place(), a.tasks.view, a.libSel
	a.libOpen = false
	a.toMain(func(m *app) {
		switch place {
		case placeToday:
			m.goToday()
			m.tasks.view = view
		case placeCollect:
			m.goCollect()
			m.libSel = clip
		case placeSkills:
			m.showSkills()
		default:
			m.showProjects()
		}
	})
	if a.doc == nil && a.main != nil && a.main.path != "" {
		_ = a.open(a.main.path)
	}
}

// mapWindow is the platform of a map's own window: the desktop's, its
// dialogs over this window and what they answer told to it.
type mapWindow struct {
	*desktop
	w *mygo.Window
}

func (m *mapWindow) PickFolder(done func(string)) { m.desktop.pickFolderOn(m.w, done) }
func (m *mapWindow) SaveFile(name, ext string, done func(string)) {
	m.desktop.saveFileOn(m.w, name, ext, done)
}
func (m *mapWindow) OpenFile(title string, exts []string, done func(string)) {
	m.desktop.openFileOn(m.w, title, exts, done)
}
func (m *mapWindow) PickImage(done func(string)) { m.desktop.pickImageOn(m.w, done) }
func (m *mapWindow) SetFullScreen(on bool) {
	if m.w.IsFullScreen() != on {
		m.w.SetFullScreen(on)
	}
}
func (m *mapWindow) OpenMapWindow(path string) { m.desktop.OpenMapWindow(path) }

// OpenMapWindow opens a map in a window of its own, or brings forward the
// one it is in.
func (d *desktop) OpenMapWindow(path string) {
	for w, b := range d.maps {
		if b.path == path && !w.IsDestroyed() {
			w.Show()
			w.Focus()
			return
		}
	}
	d.app.flush() // what the main window has of it, written first
	plat := &mapWindow{desktop: d}
	b := mapWindowFor(d.app, plat, path)
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:         mapName(path),
		Width:         1100,
		Height:        760,
		MinWidth:      640,
		MinHeight:     480,
		TitleBarStyle: mygo.TitleBarHiddenInset,
		Vibrancy:      mygo.VibrancySidebar,
		Content:       ui.View(b.view),
	})
	plat.w = w
	b.post = func(fn func()) { w.Update(fn) }
	b.async = func(work func() (any, error), done func(any, error)) {
		go func() {
			v, err := guarded(work)
			w.Update(func() {
				b.panicked(err)
				done(v, err)
			})
		}()
	}
	b.windowUp = true
	if d.maps == nil {
		d.maps = map[*mygo.Window]*app{}
	}
	d.maps[w] = b
	w.OnClosed(func() {
		b.flush()
		delete(d.maps, w)
		d.win.Update(func() {}) // the main window reads what it wrote
	})
	w.Style(s.Align(s.Center), s.Justify(s.Center))
	w.Show()
	w.Focus()
}

// appOf is the app of a window: a map's own, else the main window's.
func (d *desktop) appOf(w *mygo.Window) *app {
	if b, ok := d.maps[w]; ok && w != nil {
		return b
	}
	return d.app
}

// flushMaps writes what the maps' own windows have unsaved, as the app
// quits.
func (d *desktop) flushMaps() {
	for _, b := range d.maps {
		b.flush()
	}
}
