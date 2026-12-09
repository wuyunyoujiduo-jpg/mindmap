package main

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// pre is what is done each time the app's state may have changed, before
// any part of the window looks at it (bridgedApp): the clock's work, and
// what the parts read of the window (its size, its theme, a phone's).
func (a *app) pre(c *ui.Context) {
	defer wrote(inMap | inWindows)
	was := aside
	aside = 0 // the tick's own changes are a handler's, shown (changedAside), wherever the frame is made from
	a.tick()
	aside = was
	// What the tick changes (a file changed outside read, the day come,
	// a save) is done as the views are asked for, after the nudge looked
	// at the handlers' changes: it is looked at here, or the parts made
	// next take the change for theirs and show what was before
	// (MINDMAP_WHOLE's check, TestTasksGatheredWhenAMapChanges).
	changedAside()
	safetyNet(c, a.now())
	// The rest is the frame's own (where the map was gone to, a field's
	// focus counted down): no change of a handler's.
	aside++
	defer func() {
		aside--
		settleBuilt()
	}()
	a.navTick()
	a.frameN++
	a.sweepVideos()
	if a.tagFocus > 0 {
		a.tagFocus--
	}
	if a.tagCaretTTL > 0 {
		if a.tagCaretTTL--; a.tagCaretTTL == 0 {
			a.tagCaret = "" // its field went: not put on another one's later
		}
	}
	motionOff = a.noMotion
	if a.noMotion {
		c.DisableAnimations()
	}
	groundKey = a.cfg.Ground
	narrowLayout = a.narrow() // a phone's (phone.go)
	a.checkMeasured()
	sideBeside = 0
	if a.sideShown() {
		sideBeside = sideWidthOf
	}
	a.coverTick()
	if onPhone { // the menus drawn in the app's look, not Android's gray list with its check boxes (the user's, 0.108.9)
		c.SetMenuPresentation(ui.PopoverMenus)
	}
	a.lastTheme = quietThemes(c)
	a.winW, a.winH = winSize(c)
	if a.second { // a map's own window: what is not of the map goes to the main window
		a.secondKeep()
		if a.settingsOpen || a.mcpOpen {
			settings, mcp := a.settingsOpen, a.mcpOpen
			a.settingsOpen, a.mcpOpen = false, false
			a.toMain(func(m *app) {
				defer wrote(inWindows)
				if settings {
					m.openSettings()
				}
				m.mcpOpen = m.mcpOpen || mcp
			})
		}
	}
}

// frame is what the window's frame is made of: the regions in it are made
// anew by themselves (region), the frame only as this changes.
type frame struct {
	presenting, narrow, second bool
	ground                     string
}

func (a *app) frameKey() any {
	return frame{a.presenting && a.doc != nil, narrowLayout, a.second, groundKey}
}

// afterBuild is what follows a region made: what was asked while it was
// made (later). A video's pictures were taken here too, a step at each
// region made, and each step remade all; they have a loop of the frames
// of their own now (grabsGo).
func (a *app) afterBuild() {
	if len(a.pending) > 0 {
		a.runPending()
		touch()
	}
}

// view builds the window's frame: the files and tags on the left, the map
// or the tasks in the middle, and the selected node's details on the
// right, each a region made anew by itself.
func (a *app) view() {
	afterBuilds[regionWin] = a.afterBuild
	t := a.lastTheme
	if a.presenting && a.doc != nil {
		region(inServices|inMap|inDia|inLib|inViews, "present", a.mapViewKey, a.presentView)
		return
	}
	// Selected text shows in the accent color, strong enough on the
	// panels' gray: the system's highlight (a pale orange, say) hardly did.
	root := ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.SelectionColor(t.Accent.Alpha(0.32)))
	root.Style(s.Background(ground(t)))
	if narrowLayout {
		root.Style(s.Background(cardColor(t))) // a phone's page is the screen, white to its edges (phone.go)
	}
	root.Children(func() {
		// The window is a quiet gray: the top row on it, and under it the one
		// white leaf everything else is on, cut into columns by thin lines:
		// what of the place shows, the page, what is chosen.
		ui.Column().Key("main").Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
			region(allParts&^(inSync|inPlugins|inMeasure), "bar", focusKey, func() { // of the hot fields, the focus: its editor's offers show while it has it
				switch {
				case a.second:
					a.secondBar()
				case !narrowLayout:
					a.topBar()
				case a.libOpen && !a.phoneCovered(): // a place's page, under its row of keys; a map has its own bar
					a.phoneTop()
				}
			})
			page := leaf("leaf")
			if narrowLayout {
				page.Style(s.Radius(0))
			} else {
				page.Style(s.Margin(0, 6, 6))
			}
			page.Style(s.Grow(1)).Style(s.Basis(0)).Style(s.MinHeight(0)).Children(func() {
				ui.Row().Key("columns").Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
					region(allParts&^(inDia|inAI|inPlugins|inWindows|inMeasure), "side", a.sideKey, func() {
						if a.sideShown() {
							a.sideColumn()
						}
					})
					region(allParts&^(inTasks|inAI|inSync|inPlugins|inWindows|inMeasure), "page", a.pageKey, a.pageView)
				})
			})
			if narrowLayout {
				region(allParts&^(inSync|inPlugins|inMeasure), "phone-foot", func() any { return nil }, func() { // what it shows is fields the net follows, and its field's words
					if !a.presenting && a.libOpen && !a.phoneCovered() {
						// At the foot on a phone: the bar to write in, and the places.
						a.phoneBar()
						if !a.barOpen { // the keyboard is under the bar while it is open
							a.phoneTabs()
						}
					}
				})
			}
		})
		// Of the hot fields, the focus (its editor's offers) and the
		// notice, shown once as a toast (toasts); and a phone's drawer's
		// row of what the page shows, tapped, which puts it away (it was
		// made anew by the row's hover till 0.119.3, the row's look now
		// a style of its).
		region(allParts&^inMeasure, "over", func() any { return [3]any{focusKey(), a.noticeAt, drawerChosenAgain} }, func() {
			defer wrote(inPlace)
			if narrowLayout {
				a.phoneDrawer()
				a.phoneBack()
			} else {
				a.drawer = false
			}
			if a.aiOpen && !a.presenting {
				a.aiFloat()
			}
			a.jobsView()
			a.toasts()
			toastLook()
			if a.lightbox != "" && a.doc != nil {
				a.lightboxView()
			}
			if a.videoBig != "" {
				a.videoBigView()
			}
			a.deleteConfirm()
			a.restoreConfirm()
			a.paletteView()
			a.cheatSheet()
			a.historyView()
			a.mcpView()
			a.settingsView()
			a.vaultView()
			a.syncSwitchView()
			a.fromTextView()
			a.mergeView()
			a.templatesView()
			a.tourView()
			a.shotAlertView()
			a.apkUpdateView()
			a.cardWindow()
			a.wrapView()
		})
	})
}

// placeKey makes a place's page anew: 收集's as its clips change (its
// column and the clip chosen are parts of their own), 项目's as the maps
// and their tasks do, 技能's as the fields the net follows do (it shows
// no hot one). 项目 and 技能 were made anew at each redraw, a hover or a
// key anywhere: some 76 elements a nudge (0.119.3).
func (a *app) placeKey() any {
	switch {
	case a.projOpen:
		return a.projectsKey()
	case a.skillsOpen:
		return [2]any{a.winW, a.winH}
	case a.tasks.open:
		return a.todayKey()
	}
	return [7]any{a.lib, a.lib.Version, len(a.lib.Clips), a.winW, a.winH, a.edits, a.filesSaved}
}

// projectsKey is what of the hot fields 项目 shows: the maps' list
// (filesSaved, the list read anew being the net's), their tasks gathered
// (serial) as of the day (what is late), the open map's face (edits),
// the window's size. The other maps' faces are read by the index, which
// the net follows (memo).
func (a *app) projectsKey() any {
	a.taskItems()
	return [6]any{a.tasks.serial, today(a.now()), a.winW, a.winH, a.edits, a.filesSaved}
}

// mapViewKey is what of the hot fields a map's other views show (看板,
// 时间线, 概览, 图解, and the map presented): the map and its edits, the
// topic chosen and the one written in, the maps' list (图解's), and the
// day (what is late, what was drawn 今天). They were made anew at each
// redraw: a hover or a key anywhere remade the board's 74 elements
// (0.119.3). The rest they show is fields the net follows (statemark).
func (a *app) mapViewKey() any {
	return [9]any{a.doc, a.edits, a.selected, len(a.multi), a.editing, a.reveal, a.lensRoot, a.filesSaved, today(a.now())}
}

// todayKey makes 今天's page anew of what changes at a nudge: the tasks
// gathered (their serial: a map's edits, a file read again), the minute
// (what is late, the hours' line of now), the window's size; the line
// to add a task is a part of its own, which follows the focus.
// The rest it shows is fields the net follows (statemark).
func (a *app) todayKey() any {
	a.taskItems()
	return [5]any{a.tasks.serial, a.now().Truncate(time.Minute), a.winW, a.winH, a.edits}
}

// pageView is the page beside the directory: a place's, or a map's.
func (a *app) pageView() {
	// Every page is on the leaf's white.
	page := ui.Row().Key("page").Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(0), s.Align(s.Stretch))
	page.Children(func() {
		if a.libOpen {
			region(allParts&^(inAI|inPlugins|inMeasure), "place", a.placeKey, func() {
				if a.projOpen {
					a.projectsView()
				} else if a.skillsOpen {
					a.skillsPage() // 技能: the AI agents' skills
				} else if a.tasks.open {
					a.tasksView() // 今天: what is to do, and what was written down
				} else {
					a.libraryView()
				}
			})
			return
		}
		// No wider than its share of the leaf, whatever is on it: a bar
		// of a long name is to cut the name short, not to push its keys
		// over the right column.
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			// The map's undo, wherever the focus is not taken by what has
			// it (a field's own words, the canvas's keys): after Escape on
			// the canvas nothing has it, and ⌘Z did nothing (0.119).
			if a.doc != nil {
				ui.Shortcut(ui.Cmd, ui.KeyZ, func() { a.undo(); touch() })
				ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyZ, func() { a.redo(); touch() })
			}
			region(allParts&^(inTasks|inSkills|inSync|inPlugins|inWindows|inMeasure), "map-head", a.mapHeadKey, func() {
				a.toolbar()
				if a.doc == nil || a.mode != viewMap && a.mode != viewOutline && a.mode != viewDiagram {
					ui.Divider() // the map and the outline are the page itself
				}
				a.conflictBar()
				a.brokenBar()
			})
			switch {
			case a.doc == nil:
				region(0, "empty", func() any { return nil }, a.empty)
			case a.mode == viewOutline:
				// Its lines follow the map by their items (outlineItem).
				region(inServices|inCfg|inMap|inLib|inPlace|inViews, "outline", func() any { return a.doc }, func() {
					ui.Column().Style(s.Grow(1)).Children(func() {
						a.outlineView()
						region(inMap|inLib|inViews, "sheet-tabs", func() any { return a.fileLook() }, a.sheetTabs)
					})
				})
			case a.mode == viewBoard:
				region(inServices|inCfg|inMap|inLib|inPlace|inViews, "board", a.mapViewKey, a.boardView)
			case a.mode == viewTimeline:
				region(inServices|inCfg|inMap|inPlace|inViews, "timeline", a.mapViewKey, a.timelineView)
			case a.mode == viewOverview:
				region(inServices|inCfg|inMap|inLib|inViews, "overview", a.mapViewKey, a.overviewView)
			case a.mode == viewDiagram:
				region(inServices|inCfg|inMaps|inMap|inDia|inLib|inPlace|inViews, "diagram", a.mapViewKey, a.diagramView)
			default:
				a.canvasView()
			}
		})
		if narrowLayout {
			// From the foot, over the canvas, which a finger pulls away (phone.go).
			if a.panelShown() {
				region(allParts&^(inTasks|inSync|inPlugins|inMeasure), "panel", a.panelKey, func() {
					defer wrote(inPlace)
					mobile.Sheet(bind(&a.panelSheet), mobile.SheetOptions{Detents: []float32{0.6, 0.92}, Label: "主题面板"}, func() {
						col := observed(ui.Column().Key("panel-sheet").Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill)).Focusable().FocusRing(false))
						keepFocus(col, "panel-sheet")
						col.Children(func() { a.panel() })
					})
				})
			}
		} else if a.panelShown() {
			region(allParts&^(inTasks|inSync|inPlugins|inMeasure), "panel", a.panelKey, func() {
				a.panelResizer()
				a.panel()
			})
		}
	})
}

// pageKey is what makes the page anew: which place, which view of a map,
// and whether the topic's column shows. Each part of it is a region of
// its own (MyGo 1.0's way, 0.119): the canvas follows what changes by its
// topics' rows, the rest at each change, as yet.
type pageKey struct {
	lib, proj, skills, tasks bool
	noDoc, panel             bool
	mode                     int
}

// fileLook is the open map's look beyond its topics (model.File.Look).
func (a *app) fileLook() uint64 {
	if a.file == nil {
		return 0
	}
	return a.file.Look()
}

// mapHeadKey is what of the hot fields the map's head shows (statemark.go):
// unsaved, the undo's keys, its canvases' names.
func (a *app) mapHeadKey() any {
	if a.hist == nil {
		return [5]any{a.dirty, false, false, a.fileLook(), a.savedAt}
	}
	return [5]any{a.dirty, a.hist.CanUndo(), a.hist.CanRedo(), a.fileLook(), a.savedAt}
}

// panelKey is what of the hot fields the topic's column shows: the topic
// chosen, as it looks, the map's edits, its note's editor.
func (a *app) panelKey() any {
	k := panelKey{selected: a.selected, multi: len(a.multi), editing: a.editing, noteEditing: a.noteEditing,
		file: a.fileLook(), lensRoot: a.lensRoot, selImage: a.selImage, selRel: a.selRel, noteIn: focusIn["note:panel"],
		note: a.noteDocKey("panel")}
	if n, _ := a.selectedNode(); n != nil {
		k.look, k.progress = n.Look(), a.progress[n.ID]
	}
	k.edits = a.edits // what links to it, what it counts of the map: edits of other topics too
	return k
}

type panelKey struct {
	selected, editing, noteEditing, selImage, selRel string
	multi, edits                                     int
	look                                             uint64
	progress                                         [2]int
	file                                             uint64
	lensRoot, noteIn                                 bool
	note                                             [3]any
}

// sideKey is what the left column shows by: the maps' (fileLook), and
// 收集's kinds and their counts (the library's version).
func (a *app) sideKey() any {
	var tasks [2]any
	if a.libOpen && a.place() == placeToday { // its counts: the tasks gathered, and the minute (what is late, what is today)
		a.taskItems()
		tasks = [2]any{a.tasks.serial, a.now().Truncate(time.Minute)}
	}
	return [7]any{a.dirty, a.fileLook(), a.lib, a.lib.Version, a.typedLook(), tasks, a.filesSaved}
}

// typedLook is what the left column shows of the clips being typed in
// and not yet kept (collecttyped.go): their tags, and whether each has a
// secret (含密钥 at its first letter); not each letter, which made the
// column anew at each.
func (a *app) typedLook() string {
	defer wrote(inLib | inMemo)
	var b strings.Builder
	for _, id := range slices.Sorted(maps.Keys(a.clipTyping.ids)) {
		if cl := a.lib.Find(id); cl != nil && (cl.Secret() || len(cl.Tags) > 0) { // none: as the column has it
			fmt.Fprintf(&b, "%s %v %q;", id, cl.Secret(), cl.Tags)
		}
	}
	return b.String()
}

func (a *app) pageKey() any {
	return pageKey{a.libOpen, a.projOpen, a.skillsOpen, a.tasks.open, a.doc == nil, a.panelShown(), a.mode}
}

// aiFloat is the AI's window, floating at the window's foot on the right,
// over whatever page shows: it is called from the spark of the top row,
// takes no room from the page, and stays as the places change. It floats
// with a flat edge, as all that floats (lifted).
func (a *app) aiFloat() {
	c := ui.Current()
	t := themeNow(c)
	if narrowLayout { // a phone's: the whole screen, risen from its foot (the draft's), back closing it
		ui.Shortcut(0, ui.KeyEscape, func() {
			defer wrote(inAI)
			a.aiOpen = false
			touch()
		})
		ui.Column().Key("ai-float").Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.ZIndex(40), s.Background(cardColor(t))).Label("AI 窗口").
			Children(func() { a.aiPanel() })
		return
	}
	w, h := winSize(c)
	lifted(ui.Column().Key("ai-float").Style(s.Position(s.Absolute), s.Right(16), s.Bottom(16), s.Width(min(392, w-32)), s.Height(min(580, (h-toolbarHeight)*0.78)), s.Radius(16), s.Overflow(s.Clip), s.ZIndex(25), s.Background(cardColor(t))).Label("AI 窗口"), t).
		Children(func() { a.aiPanel() })
}

// panelResizer is the line left of the panel, which the pointer drags to
// make the panel wider or narrower.
func (a *app) panelResizer() {
	c := ui.Current()
	line := ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(s.Palette.Border))
	line.Children(func() {
		edge := ui.Box().Key("panel-resizer").Style(s.Position(s.Absolute), s.Left(-3), s.Top(0), s.Width(7), s.Height(s.Fill), s.Cursor(s.CursorResizeEW)).Label("调整面板宽度")
		// Under the pointer and while it drags (the element pressed is
		// hovered on): the panel's width follows it (panelLive), and the
		// views are made anew as it lets go.
		edge.Style(s.Hover(s.Background(s.Palette.Accent.Alpha(0.35))))
		w, _ := winSize(c)
		var last float32
		onPointer(edge, func(ev ui.PointerEvent) {
			defer wrote(inCfg | inPlace)
			switch ev.Kind {
			case ui.PointerPress:
				a.resizingPanel, last = true, ev.Window.X
			case ui.PointerMove:
				dx := ev.Window.X - last
				last = ev.Window.X
				a.panelWidth = max(min(a.panelWidth-dx, 720, w-a.sideWidth()-panelMinCanvas), panelMin)
				panelLive.Set(a.panelWidth)
			case ui.PointerRelease, ui.PointerCancel:
				a.resizingPanel = false
				a.cfg.PanelWidth = a.panelWidth
				a.cfg.save()
				touch()
			}
		})
	})
}

func mapName(path string) string {
	return strings.TrimSuffix(filepath.Base(path), model.Ext)
}

func (a *app) empty() {
	ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
		ui.Text("没有打开的导图").Style(s.FontSize(16), s.TextColor(s.Palette.TextMuted))
		inkButton("新建导图", true).OnClick(func() {
			a.newMap()
		})
	})
}

// tagChip draws a tag as a small pill, colored by its name.
func tagChip(tag, label string, active bool, size float32) ui.Element {
	// Quietly: a gray pill with a dot of the tag's color, which says which
	// tag it is without a patch of color.
	c := ui.Current()
	t := themeNow(c)
	col := tagColor(tag)
	// A pale gray pill, no line round it, its color the dot alone; the
	// one chosen ink at 600 on a deeper gray (0.118.3: a ring of its color
	// round each set a row of tags in six colors).
	chip := ui.Row().Style(s.Padding(size*0.15, size*0.6, size*0.15, size*0.5), s.Gap(size*0.35), s.Radius(4), s.Align(s.Center), s.Cursor(s.CursorPointer))
	bg, ink := t.Text.Alpha(0.045), t.Text.MixOklab(t.TextMuted, 0.6)
	if t.Dark {
		bg = t.Text.Alpha(0.07)
	}
	if active {
		bg, ink = pickedFill(t), t.Text
		if !t.Dark {
			bg = t.Text.Alpha(0.085)
		}
	}
	chip.Style(s.Background(bg)).Children(func() {
		ui.Box().Style(s.Width(size*0.45), s.Height(size*0.45)).Style(s.Radius(999), s.Background(col), s.NoShrink(true)).PassThrough(true)
		txt := ui.Text(label).Style(s.FontSize(size), s.TextColor(ink), s.NoWrap(true)).PassThrough(true)
		if active {
			txt.Style(s.FontWeight(600))
		}
	})
	return chip
}

var tagPalette = []string{"#4F74B8", "#4F9668", "#B7843F", "#B3618A", "#7A68BD", "#3F8C9C", "#B95A54", "#6E8A45"}

func tagColor(tag string) s.Color {
	if hex, ok := tagColors[tag]; ok {
		return s.Hex(hex)
	}
	var h uint32 = 2166136261
	for _, b := range []byte(tag) {
		h = (h ^ uint32(b)) * 16777619
	}
	return s.Hex(tagPalette[h%uint32(len(tagPalette))])
}

func (a *app) toolbar() {
	c := ui.Current()
	t := themeNow(c)
	// The room between the sidebar and the panel: the status gives way
	// first, then the search narrows, and the buttons keep their size.
	w, _ := winSize(c)
	room := w - a.sideWidth() - a.panelWidth
	// The toolbar is the window's title bar: it drags the window, and its
	// title is the map's, with how saving goes below it.
	gap := float32(10)
	if room < 820 { // the six views take what room there is
		gap = 4
	}
	ui.Row().Key("toolbar").Style(s.Height(toolbarHeight), s.Padding(0, 10, 0, 16), s.Gap(gap), s.Align(s.Center)).Children(func() {
		if a.doc == nil {
			ui.Spacer()
			return
		}
		// The views' tabs are in the bar's middle whatever stands at its
		// two ends: with the room, each end takes half of what the tabs
		// leave. Laid one after another, the tabs moved as the view was
		// changed, the map's own keys at the right coming and going: the
		// user saw them jump on a click of one, which a thing under the
		// pointer must not do.
		ends := float32(230) // the right end at its widest: the structure, the two keys
		if a.searchOpen || a.search != "" {
			ends += searchWidth(room) + gap
		}
		centered := room >= 360+2*(ends+gap)
		// The right column put away, the bar is longer by it at its right:
		// that length is the right end's to begin with, so that the tabs
		// are where they are with the column shown. A set of 图解 shows
		// the column though it is put away, and the tabs moved by half of
		// it on the click.
		var away float32
		if w-a.sideWidth()-a.panelWidth >= panelMinCanvas && !a.panelShown() {
			away = a.panelWidth + 1 // and its line
		}
		end := func(k string) ui.Element {
			r := ui.Row().Key(k).Style(s.Gap(gap), s.Align(s.Center))
			if centered {
				return r.Style(s.Grow(1)).Style(s.Basis(0)).Style(s.MinWidth(0))
			}
			return r.Style(s.Shrink(1)).Style(s.MinWidth(40))
		}
		end("bar-left").Children(func() {
			// On a phone a map is a page of its own, with no row over it:
			// the way back to 项目 is at its bar's start (phone.go).
			if narrowLayout {
				iconButton(iconBack, "返回项目", "回到项目", 34, true).OnClick(func() {
					defer touch()
					a.later(a.showProjects)
				})
			}
			// The name gives way to the tabs and the keys, cut short with
			// an ellipsis: unshrinking, a long one lay over the tabs in a
			// narrow bar and pushed the keys out of it.
			ui.Column().Style(s.Gap(1), s.Shrink(1), s.MinWidth(40)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Shrink(1), s.MinWidth(0)).Children(func() {
					// The map's color, which a click changes.
					dot := ui.Box().Key("map-color").Style(s.Width(14), s.Height(14)).Style(s.Radius(5), s.Background(a.mapColor(a.path)), s.NoShrink(true), s.Cursor(s.CursorPointer)).Label("导图颜色").Tooltip("这张导图的颜色：它的任务、从它来的东西都带这个颜色")
					withMenu(dot, "map-color", a.mapColorMenu)
					// The map's name switches maps: those opened last, the list,
					// a new one.
					name := ui.Row().Key("map-switch").Style(s.Gap(4), s.Align(s.Center), s.Radius(6), s.Padding(1, 4), s.Margin(0, 0, 0, -4), s.Shrink(1), s.MinWidth(0), s.Cursor(s.CursorPointer)).Label("切换导图").Tooltip("切换到其他导图")
					name.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.06))))
					withMenu(name, "map-switch", a.mapSwitchMenu)
					name.Children(func() {
						ui.Text(mapName(a.path)).Style(s.FontWeight(700), s.LetterSpacing(-0.3), s.FontSize(textTitle), s.SingleLine(true), s.MaxWidth(220), s.Shrink(1), s.MinWidth(0)).PassThrough(true)
						chevron(s.Palette.TextMuted)
					})
				})
				status, col := "已自动保存", s.Palette.TextMuted
				switch {
				case a.saveErr != "":
					status, col = a.saveErr, s.Palette.Danger
				case a.dirty:
					status = "编辑中…"
				case !a.savedAt.IsZero():
					status = "已保存 " + a.savedAt.Format("15:04")
				}
				if room >= 700 || a.saveErr != "" {
					ui.Row().Key("under-name").Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						// Where the map is kept, when in a folder: its folder, which a
						// click shows the maps of. The directory opens to it too
						// (app.open), but put away it says nothing.
						if dir := filepath.Dir(a.path); room >= 700 && dir != a.dir && inside(a.path, a.dir) {
							where := ui.Row().Key("map-folder").Style(s.Gap(4), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Shrink(1), s.MinWidth(0)).
								Label("所在文件夹 " + a.relDir(a.path)).Tooltip("这张导图在文件夹「" + a.relDir(a.path) + "」里：去看这个文件夹的导图")
							where.Group() // read first under the pointer, by styles (GroupHover)
							where.OnClick(func() {
								a.later(func() {
									defer wrote(inPlace)
									a.showProjects()
									a.projFolder = dir
								})
							})
							where.Children(func() {
								hoverGlyph(iconFolder, 11, s.Palette.TextMuted, s.Palette.Text)
								ui.Text(strings.ReplaceAll(a.relDir(a.path), string(filepath.Separator), " › ")).Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted), s.GroupHover(s.TextColor(s.Palette.Text)), s.NoWrap(true), s.MaxWidth(150), s.Ellipsis("…")).PassThrough(true)
								ui.Text("·").Style(s.FontSize(textCaption), s.TextColor(faint(t))).PassThrough(true)
							})
						}
						// A click on how saving goes shows the versions kept.
						st := ui.Box().Key("save-status").Style(s.Cursor(s.CursorPointer)).Label("历史版本").
							Tooltip("自动保存，无需手动保存 · 查看历史版本")
						lit := s.Attr{}
						if col == s.Palette.TextMuted {
							st.Group()
							lit = s.GroupHover(s.TextColor(s.Palette.Text))
						}
						st.OnClick(func() {
							a.later(a.openHistory)
						})
						st.Children(func() {
							ui.Text(status).Style(s.FontSize(textCaption), s.TextColor(col), lit, s.NoWrap(true), s.MaxWidth(240), s.Ellipsis("…")).PassThrough(true)
						})
					})
				}
			})
		})
		if !centered {
			ui.Spacer()
		}
		a.viewTabs(room)
		if !centered {
			ui.Spacer().Style(s.Basis(away), s.NoShrink(true))
		}
		right := end("bar-right").Style(s.NoShrink(true))
		if centered {
			right.Style(s.Basis(away)).Style(s.Justify(s.End))
		}
		right.Children(func() {
			if a.searchOpen || a.search != "" {
				a.searchField(searchWidth(room))
			}
			if a.mode == viewMap && room >= 560 {
				a.structurePicker(room)
			} else if room >= 560 {
				a.structureRoom(room)
			}
			if room >= 450 {
				iconButton(iconPlay, "开始演说", "开始演说", 30, true).OnClick(func() {
					defer touch()
					a.later(func() { a.startPresenting("") })
				})
			}
			// The panel of the topic chosen, put away or shown.
			tip := "显示主题面板：备注、任务、标签、链接"
			if !a.panelOff {
				tip = "收起主题面板"
			}
			// Not on a phone: the topic's bar at the canvas's foot has 详情.
			if !narrowLayout {
				iconButton(iconPanel, "主题面板", tip, 30, true).OnClick(func() {
					defer touch()
					a.togglePanel()
				})
			}
			if narrowLayout { // a phone has no keys to undo with: two arrows, the user's (0.108.9)
				iconButton(iconUndo, "撤销", "撤销", 34, a.hist.CanUndo()).OnClick(func() {
					a.later(a.undo)
				})
				iconButton(iconRedo, "恢复", "恢复刚才撤销的", 34, a.hist.CanRedo()).OnClick(func() {
					a.later(a.redo)
				})
			}
			if narrowLayout {
				kubaiKey("sparkles", "AI 助手", "问 AI：问问这张导图", a.aiOpen, false).OnClick(func() {
					defer wrote(inAI)
					defer touch()
					a.aiOpen = !a.aiOpen // a phone's map has no top row, whose spark this is
				})
			}
		})
	})
}

// togglePanel shows the panel of the topic chosen, or puts it away, and
// keeps which.
func (a *app) togglePanel() {
	defer wrote(inPlace)
	if narrowLayout { // on a phone, over the canvas for a while, not kept
		a.panelSheet = !a.panelSheet
		return
	}
	a.setPanelOff(!a.panelOff)
}

// panelOn shows the panel on a tab of it, and keeps that it is open, as
// togglePanel does: a key that opened it left it to close at the next start.
func (a *app) panelOn(tab int) {
	defer wrote(inMap)
	a.panelTab = tab
	a.setPanelOff(false)
}

func (a *app) setPanelOff(off bool) {
	defer wrote(inCfg | inPlace)
	a.panelOff = off
	if a.cfg.PanelOpen != !off {
		a.cfg.PanelOpen = !off
		a.cfg.save()
	}
}

// The views a map's toolbar shows, the others in its 更多 menu.
var (
	mainViews = []struct {
		mode int
		name string
	}{{viewMap, "导图"}, {viewOutline, "大纲"}, {viewBoard, "看板"}, {viewDiagram, "图解"}}
	moreViews = []struct {
		mode int
		name string
	}{{viewTimeline, "时间线"}, {viewOverview, "总览"}}
)

// viewTabs switch the map's view: four as tabs, the rest in a menu; in a
// narrow window, all in a menu.
func (a *app) viewTabs(room float32) {
	c := ui.Current()
	t := themeNow(c)
	if room < 560 {
		name := "导图"
		for _, v := range append(slices.Clone(mainViews), moreViews...) {
			if v.mode == a.mode {
				name = v.name
			}
		}
		views := func(m *ui.Menu) {
			for _, v := range append(slices.Clone(mainViews), moreViews...) {
				m.Item(v.name).Checked(a.mode == v.mode).OnClick(func() {
					defer touch()
					a.showView(v.mode)
				})
			}
			if narrowLayout && a.file != nil && len(a.file.Sheets) < 2 {
				// A phone shows no canvases' row for one: the second is made here.
				m.Separator()
				m.Item("新建画布").OnClick(func() {
					defer touch()
					// On the map, where the new canvas's topic is written:
					// from 大纲 or 看板 it was written in no field, and
					// back went nowhere while it was.
					a.later(func() { a.showView(viewMap); a.addSheet() })
				})
			}
		}
		if narrowLayout {
			// A phone's: the app's key with a chevron, its menu drawn in the
			// app's look, rows a finger's height: the system's button and
			// Android's gray list of check boxes the user found ugly (0.108.9).
			dropButton("view-pick", name, "视图", "切换视图").PopoverMenuButton(views, phoneMenuLook("view-pick"))
			return
		}
		ui.MenuButton(name, menuTakesPress(views)).Label("视图").Style(s.NoShrink(true))
		return
	}
	well(ui.Row().Key("view-tabs").Style(s.Padding(2), s.Gap(2), s.Radius(radiusPill), s.NoShrink(true)), t).Children(func() {
		opens := false // the tab being built opens a menu: it ends in a chevron
		pad := float32(14)
		if room < 700 { // a narrow bar: the tabs closer, that its keys stay in it
			pad = 9
		}
		tab := func(key, name string, on bool) ui.Element {
			more := opens
			b := ui.Row().Key("view:"+key).Style(s.Height(28), s.Padding(0, pad), s.Gap(5), s.Radius(radiusPill), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Background(s.Palette.
				Text.Alpha(0))).Label(name)

			hoverLook(b)
			if !on {
				b.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.05))))
			}
			b.Children(func() {
				if on {
					slidePill("view-tabs", radiusPill)
					b.Style(s.ZIndex(-1)) // under the others, which the pill slides behind
				}
				txt := ui.Text(name).Style(s.FontSize(textSmall)).PassThrough(true)
				col := s.Palette.Text
				if on {
					txt.Style(s.FontWeight(700))
				} else {
					col = t.Text.MixOklab(t.TextMuted, 0.6)
					txt.Style(s.TextColor(col))
				}
				if more {
					chevron(col)
				}
			})
			return b
		}
		for _, v := range mainViews {
			tab(v.name, v.name, a.mode == v.mode).OnClick(func() {
				defer touch()
				a.showView(v.mode)
			})
		}
		more, on := "更多", false
		for _, v := range moreViews {
			if a.mode == v.mode {
				more, on = v.name, true
			}
		}
		opens = true
		// As wide whichever of its views it names, so that the tabs before
		// it stay where they are: as its longest name in bold, measured,
		// for a width in figures is one font's.
		var widest float32
		for _, v := range moreViews {
			w, _ := a.measureText(0, ui.Span{Text: v.name, Style: s.Of(s.FontSize(textSmall), s.FontWeight(700))})
			widest = max(widest, w)
		}
		withMenu(tab("more", more, on).Style(s.MinWidth(2*pad+widest+5+10)).Style(s.Justify(s.Center)).Label("更多视图"), "view-more", func(m *ui.Menu) {
			for _, v := range moreViews {
				m.Item(v.name).Checked(a.mode == v.mode).OnClick(func() {
					defer touch()
					a.showView(v.mode) // what is being written is kept first
				})
			}
		})
	})
}

// searchField is the toolbar's search: a field with a magnifier, which
// Return steps through what it finds and Escape clears.
func (a *app) searchField(width float32) {
	defer wrote(inMap)
	search := searchBox("search", &a.search, "搜索", "搜索导图", "搜索标题、备注、标签", width)
	if a.searchOpen && a.search == "" {
		search.AutoFocus()
	}
	search.OnShortcut(0, ui.KeyEscape, func() {
		defer wrote(inMap)
		defer touch()
		a.search, a.searchOpen = "", false
	})
	search.OnShortcut(0, ui.KeyEnter, func() {
		defer wrote(inPlace)
		defer touch()
		a.mode = viewMap
		a.nextMatch()
	})
}

// searchWidth is the search field's width for the toolbar's room.
func searchWidth(room float32) float32 {
	switch {
	case room >= 900:
		return 160
	case room >= 820:
		return 130
	case room >= 740:
		return 100 // room for the six views
	}
	return 90
}

// panelMinCanvas is the narrowest the map is left beside the panel: a
// window narrower hides the panel, as Finder hides its preview.
const panelMinCanvas = 420

// panelShown tells whether the right panel shows: not turned off (⌥⌘I),
// and with room for the map, unless the AI is asked.
func (a *app) panelShown() bool {
	if narrowLayout { // over the canvas, when asked for (phone.go)
		return a.panelSheet && !a.libOpen && a.doc != nil
	}
	w := a.winW
	if a.mode == viewDiagram && !a.libOpen && a.doc != nil && a.diaOf(a.dia.node) != nil {
		// A diagram says in it where what is chosen comes from: it shows
		// though put away, while there is room.
		return w-a.sideWidth()-a.panelWidth >= panelMinCanvas
	}
	return !a.panelOff && w-a.sideWidth()-a.panelWidth >= panelMinCanvas
}

// showView turns the map to a view. 图解 opens what was drawn of the topic
// chosen when there is a set of it; else its own first page, which lists
// the map's sets and draws one of the topic chosen.
func (a *app) showView(mode int) {
	defer wrote(inDia | inPlace)
	if mode != viewDiagram {
		// What is being written is kept first: left open, a title typed
		// on the canvas was an empty line of the outline.
		if mode != a.mode {
			a.commitEditIfAny()
		}
		a.mode = mode
		return
	}
	if a.mode == viewDiagram {
		return
	}
	if a.diaOf(a.selected) != nil {
		a.openDia(a.selected, "")
		return
	}
	a.commitEditIfAny()
	a.mode, a.dia = viewDiagram, diaState{}
}
