package main

import (
	"path/filepath"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// view builds the window: the files and tags on the left, the map or the
// tasks in the middle, and the selected node's details on the right.
func (a *app) view() {
	c := ui.Current()
	a.tick()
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
	t := quietTheme(c.Theme())
	c.SetTheme(t)
	a.lastTheme = t
	if a.second { // a map's own window: what is not of the map goes to the main window
		a.secondKeep()
		if a.settingsOpen || a.mcpOpen {
			settings, mcp := a.settingsOpen, a.mcpOpen
			a.settingsOpen, a.mcpOpen = false, false
			a.toMain(func(m *app) {
				if settings {
					m.openSettings()
				}
				m.mcpOpen = m.mcpOpen || mcp
			})
		}
	}
	if a.presenting && a.doc != nil {
		a.presentView()
		a.runPending()
		return
	}
	// Selected text shows in the accent color, strong enough on the
	// panels' gray: the system's highlight (a pale orange, say) hardly did.
	// TODO(mygo 1.0): .SelectionColor(t.Accent.Alpha(0.32)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.SelectionColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.SelectionColor(t.Accent.Alpha(0.32)))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	root.Style(s.Background(ground(t)))
	if narrowLayout {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		root.Style(s.Background(cardColor(t))) // a phone's page is the screen, white to its edges (phone.go)
	}
	root.Children(func() {
		// The window is a quiet gray: the top row on it, and under it the one
		// white leaf everything else is on, cut into columns by thin lines:
		// what of the place shows, the page, what is chosen.
		ui.Column().Key("main").Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
			switch {
			case a.second:
				a.secondBar()
			case !narrowLayout:
				a.topBar()
			case a.libOpen && !a.phoneCovered(): // a place's page, under its row of keys; a map has its own bar
				a.phoneTop()
			}
			page := leaf("leaf")
			if narrowLayout {
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				page.Style(s.Radius(0))
			} else {
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				page.Style(s.Margin(0, 6, 6))
			}
			// TODO(mygo 1.0): .MinHeight is an attribute now: put s.MinHeight(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Basis is an attribute now: put s.Basis(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
			page.Style(s.Grow(1)).Style(s.Basis(0)).Style(s.MinHeight(0)).Children(func() {
				ui.Row().Key("columns").Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
					if a.sideShown() {
						a.sideColumn()
					}
					a.pageView()
				})
			})
			if narrowLayout && !a.presenting && a.libOpen && !a.phoneCovered() {
				// At the foot on a phone: the bar to write in, and the places.
				a.phoneBar()
				if !a.barOpen { // the keyboard is under the bar while it is open
					a.phoneTabs()
				}
			}
		})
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
		a.fromTextView()
		a.mergeView()
		a.templatesView()
		a.tourView()
		a.shotAlertView()
		a.apkUpdateView()
		a.cardWindow()
		a.wrapView()
	})
	if len(a.pending) > 0 {
		a.runPending()
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate()
	}
	if len(a.grabs) > 0 { // a video's pictures being taken: a step a frame
		a.stepGrab()
		c.Invalidate()
	}
}

// pageView is the page beside the directory: a place's, or a map's.
func (a *app) pageView() {
	// Every page is on the leaf's white.
	page := ui.Row().Key("page").Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(0), s.Align(s.Stretch))
	func() {
		page.Children(func() {
			if a.libOpen {
				if a.projOpen {
					a.projectsView()
				} else if a.skillsOpen {
					a.skillsPage() // 技能: the AI agents' skills
				} else if a.tasks.open {
					a.tasksView() // 今天: what is to do, and what was written down
				} else {
					a.libraryView()
				}
				return
			}
			// No wider than its share of the leaf, whatever is on it: a bar
			// of a long name is to cut the name short, not to push its keys
			// over the right column.
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				a.toolbar()
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if a.doc == nil || a.mode != viewMap && a.mode != viewOutline && a.mode != viewDiagram {
					ui.Divider() // the map and the outline are the page itself
				}
				a.conflictBar()
				a.brokenBar()
				// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				switch {
				case a.doc == nil:
					a.empty()
				case a.mode == viewOutline:
					ui.Column().Style(s.Grow(1)).Children(func() {
						a.outlineView()
						a.sheetTabs()
					})
				case a.mode == viewBoard:
					a.boardView()
				case a.mode == viewTimeline:
					a.timelineView()
				case a.mode == viewOverview:
					a.overviewView()
				case a.mode == viewDiagram:
					a.diagramView()
				default:
					a.canvasView()
				}
			})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if narrowLayout {
				// From the foot, over the canvas, which a finger pulls away (phone.go).
				if a.panelShown() {
					mobile.Sheet(&a.panelSheet, mobile.SheetOptions{Detents: []float32{0.6, 0.92}, Label: "主题面板"}, func() {
						ui.Column().Key("panel-sheet").Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill)).Focusable().FocusRing(false).Children(func() { a.panel() })
					})
				}
			} else if a.panelShown() {
				a.panelResizer()
				a.panel()
			}
		})
	}()
}

// aiFloat is the AI's window, floating at the window's foot on the right,
// over whatever page shows: it is called from the spark of the top row,
// takes no room from the page, and stays as the places change. It floats
// with a flat edge, as all that floats (lifted).
func (a *app) aiFloat() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if narrowLayout { // a phone's: the whole screen, risen from its foot (the draft's), back closing it
		// TODO(mygo 1.0): this handler changes a.aiOpen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		ui.Shortcut(0, ui.KeyEscape, func() {
			a.aiOpen = false
		})
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		ui.Column().Key("ai-float").Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.ZIndex(40), s.Background(cardColor(t))).Label("AI 窗口").
			Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{Y: 40}}).
			Children(func() { a.aiPanel() })
		return
	}
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, h := c.Size()
	// TODO(mygo 1.0): .Width(min(392, w-32)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(min(580, (h-toolbarHeight)*0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	lifted(ui.Column().Key("ai-float").Style(s.Position(s.Absolute), s.Right(16), s.Bottom(16), s.Width(min(392, w-32)), s.Height(min(580, (h-toolbarHeight)*0.78)), s.Radius(16), s.Overflow(s.Clip), s.ZIndex(25), s.Background(cardColor(t))).Label("AI 窗口"), t).
		Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{Y: 16, Scale: 0.96},
			Exit: &ui.Motion{Y: 12, Scale: 0.96}, ExitDuration: motionQuick}).
		Children(func() { a.aiPanel() })
}

// panelResizer is the line left of the panel, which the pointer drags to
// make the panel wider or narrower.
func (a *app) panelResizer() {
	c := ui.Current()
	line := ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(s.Palette.Border))
	line.Children(func() {
		edge := ui.Box().Key("panel-resizer").Style(s.Position(s.Absolute), s.Left(-3), s.Top(0), s.Width(7), s.Height(s.Fill), s.Cursor(s.CursorResizeEW)).Label("调整面板宽度")
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if edge.Hovered() || a.resizingPanel {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			edge.Style(s.Background(s.Palette.Accent.Alpha(0.35)))
		}
		// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
		if dx, _, ok := edge.Dragged(); ok {
			a.resizingPanel = true
			// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
			w, _ := c.Size()
			a.panelWidth = max(min(a.panelWidth-dx, 720, w-a.sideWidth()-panelMinCanvas), panelMin)
		} else if a.resizingPanel {
			a.resizingPanel = false
			a.cfg.PanelWidth = a.panelWidth
			a.cfg.save()
		}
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
	// tag it is without a patch of color; the one chosen is tinted with it.
	c := ui.Current()
	t := c.Theme()
	col := tagColor(tag)
	// Small corners and a hairline of its color, no fill (0.114's look).
	chip := ui.Row().Style(s.Padding(size*0.15, size*0.6, size*0.15, size*0.5), s.Gap(size*0.35), s.Radius(4), s.Align(s.Center), s.Cursor(s.CursorPointer))
	bg, ink := s.Palette.Text.Alpha(0), t.Text.MixOklab(t.TextMuted, 0.7)
	if active {
		bg, ink = col.Alpha(0.14), col.MixOklab(t.Text, 0.45)
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	chip.Style(s.Background(bg)).Style(s.BorderWidth(1), s.BorderColor(col.Alpha(0.35))).Children(func() {
		// TODO(mygo 1.0): .Background(col) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(size*0.45), s.Height(size*0.45)).Style(s.Radius(999), s.Background(col), s.NoShrink(true)).PassThrough(true)
		// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(size), s.TextColor(ink), s.NoWrap(true)).PassThrough(true)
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
	t := c.Theme()
	// The room between the sidebar and the panel: the status gives way
	// first, then the search narrows, and the buttons keep their size.
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, _ := c.Size()
	room := w - a.sideWidth() - a.panelWidth
	// The toolbar is the window's title bar: it drags the window, and its
	// title is the map's, with how saving goes below it.
	gap := float32(10)
	if room < 820 { // the six views take what room there is
		gap = 4
	}
	ui.Row().Key("toolbar").Style(s.Height(toolbarHeight), s.Padding(0, 10, 0, 16), s.Gap(gap), s.Align(s.Center)).Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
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
				// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Basis is an attribute now: put s.Basis(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
				return r.Style(s.Grow(1)).Style(s.Basis(0)).Style(s.MinWidth(0))
			}
			// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Shrink is an attribute now: put s.Shrink(…) in the element's Style, given a signal or a function of the state
			return r.Style(s.Shrink(1)).Style(s.MinWidth(40))
		}
		end("bar-left").Children(func() {
			// On a phone a map is a page of its own, with no row over it:
			// the way back to 项目 is at its bar's start (phone.go).
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if narrowLayout && iconButton(iconBack, "返回项目", "回到项目", 34, true).Clicked() {
				a.later(a.showProjects)
			}
			// The name gives way to the tabs and the keys, cut short with
			// an ellipsis: unshrinking, a long one lay over the tabs in a
			// narrow bar and pushed the keys out of it.
			ui.Column().Style(s.Gap(1), s.Shrink(1), s.MinWidth(40)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Shrink(1), s.MinWidth(0)).Children(func() {
					// The map's color, which a click changes.
					// TODO(mygo 1.0): .Background(a.mapColor(a.path)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					dot := ui.Box().Key("map-color").Style(s.Width(14), s.Height(14)).Style(s.Radius(5), s.Background(a.mapColor(a.path)), s.NoShrink(true), s.Cursor(s.CursorPointer)).Label("导图颜色").Tooltip("这张导图的颜色：它的任务、从它来的东西都带这个颜色")
					dot.Menu(a.mapColorMenu)
					// The map's name switches maps: those opened last, the list,
					// a new one.
					name := ui.Row().Key("map-switch").Style(s.Gap(4), s.Align(s.Center), s.Radius(6), s.Padding(1, 4), s.Margin(0, 0, 0, -4), s.Shrink(1), s.MinWidth(0), s.Cursor(s.CursorPointer)).Label("切换导图").Tooltip("切换到其他导图")
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					name.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.06))))
					name.Menu(a.mapSwitchMenu)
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
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if room >= 700 || a.saveErr != "" {
					ui.Row().Key("under-name").Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						// Where the map is kept, when in a folder: its folder, which a
						// click shows the maps of. The directory opens to it too
						// (app.open), but put away it says nothing.
						if dir := filepath.Dir(a.path); room >= 700 && dir != a.dir && inside(a.path, a.dir) {
							where := ui.Row().Key("map-folder").Style(s.Gap(4), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Shrink(1), s.MinWidth(0)).
								Label("所在文件夹 " + a.relDir(a.path)).Tooltip("这张导图在文件夹「" + a.relDir(a.path) + "」里：去看这个文件夹的导图")
							ink := s.Palette.TextMuted
							// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
							if where.Hovered() {
								ink = s.Palette.Text
							}
							where.OnClick(func() {
								a.later(func() {
									a.showProjects()
									a.projFolder = dir
								})
							})
							where.Children(func() {
								glyph(iconFolder, 11, ink)
								ui.Text(strings.ReplaceAll(a.relDir(a.path), string(filepath.Separator), " › ")).Style(s.FontSize(textCaption), s.TextColor(ink), s.NoWrap(true), s.MaxWidth(150), s.Ellipsis("…")).PassThrough(true)
								ui.Text("·").Style(s.FontSize(textCaption), s.TextColor(faint(t))).PassThrough(true)
							})
						}
						// A click on how saving goes shows the versions kept.
						st := ui.Box().Key("save-status").Style(s.Cursor(s.CursorPointer)).Label("历史版本").
							Tooltip("自动保存，无需手动保存 · 查看历史版本")
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						if st.Hovered() && col == s.Palette.TextMuted {
							col = s.Palette.Text
						}
						st.OnClick(func() {
							a.later(a.openHistory)
						})
						st.Children(func() {
							ui.Text(status).Style(s.FontSize(textCaption), s.TextColor(col), s.NoWrap(true), s.MaxWidth(240), s.Ellipsis("…")).PassThrough(true)
						})
					})
				}
			})
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if !centered {
			ui.Spacer()
		}
		a.viewTabs(room)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if !centered {
			// TODO(mygo 1.0): .Basis(away) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if room >= 450 && iconButton(iconPlay, "开始演说", "开始演说", 30, true).Clicked() {
				a.later(func() { a.startPresenting("") })
			}
			// The panel of the topic chosen, put away or shown.
			tip := "显示主题面板：备注、任务、标签、链接"
			if !a.panelOff {
				tip = "收起主题面板"
			}
			// Not on a phone: the topic's bar at the canvas's foot has 详情.
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if !narrowLayout && iconButton(iconPanel, "主题面板", tip, 30, true).Clicked() {
				a.togglePanel()
			}
			if narrowLayout { // a phone has no keys to undo with: two arrows, the user's (0.108.9)
				iconButton(iconUndo, "撤销", "撤销", 34, a.hist.CanUndo()).OnClick(func() {
					a.later(a.undo)
				})
				iconButton(iconRedo, "恢复", "恢复刚才撤销的", 34, a.hist.CanRedo()).OnClick(func() {
					a.later(a.redo)
				})
			}
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if narrowLayout && kubaiKey("sparkles", "AI 助手", "问 AI：问问这张导图", a.aiOpen, false).Clicked() {
				a.aiOpen = !a.aiOpen // a phone's map has no top row, whose spark this is
			}
		})
	})
}

// togglePanel shows the panel of the topic chosen, or puts it away, and
// keeps which.
func (a *app) togglePanel() {
	if narrowLayout { // on a phone, over the canvas for a while, not kept
		a.panelSheet = !a.panelSheet
		return
	}
	a.setPanelOff(!a.panelOff)
}

// panelOn shows the panel on a tab of it, and keeps that it is open, as
// togglePanel does: a key that opened it left it to close at the next start.
func (a *app) panelOn(tab int) {
	a.panelTab = tab
	a.setPanelOff(false)
}

func (a *app) setPanelOff(off bool) {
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
	t := c.Theme()
	if room < 560 {
		name := "导图"
		for _, v := range append(slices.Clone(mainViews), moreViews...) {
			if v.mode == a.mode {
				name = v.name
			}
		}
		views := func(m *ui.Menu) {
			for _, v := range append(slices.Clone(mainViews), moreViews...) {
				if m.Item(v.name).Checked(a.mode == v.mode).Chosen() {
					a.showView(v.mode)
				}
			}
			if narrowLayout && a.file != nil && len(a.file.Sheets) < 2 {
				// A phone shows no canvases' row for one: the second is made here.
				m.Separator()
				if m.Item("新建画布").Chosen() {
					// On the map, where the new canvas's topic is written:
					// from 大纲 or 看板 it was written in no field, and
					// back went nowhere while it was.
					a.later(func() { a.showView(viewMap); a.addSheet() })
				}
			}
		}
		if narrowLayout {
			// A phone's: the app's key with a chevron, its menu drawn in the
			// app's look, rows a finger's height: the system's button and
			// Android's gray list of check boxes the user found ugly (0.108.9).
			dropButton("view-pick", name, "视图", "切换视图").PopoverMenuButton(views, phoneMenuLook())
			return
		}
		ui.MenuButton(name, views).Label("视图").Style(s.NoShrink(true))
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
			// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.Row().Key("view:"+key).Style(s.Height(28), s.Padding(0, pad), s.Gap(5), s.Radius(radiusPill), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Background(s.Palette.
				Text.Alpha(0))).Label(name)

			hoverLook(b)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if !on && b.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				b.Style(s.Background(s.Palette.Text.Alpha(0.05)))
			}
			b.Children(func() {
				if on {
					slidePill("view-tabs", radiusPill)
					// TODO(mygo 1.0): .ZIndex is an attribute now: put s.ZIndex(…) in the element's Style, given a signal or a function of the state
					b.Style(s.ZIndex(-1)) // under the others, which the pill slides behind
				}
				txt := ui.Text(name).Style(s.FontSize(textSmall)).PassThrough(true)
				col := s.Palette.Text
				if on {
					// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
					txt.Style(s.FontWeight(700))
				} else {
					col = t.Text.MixOklab(t.TextMuted, 0.6)
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					txt.Style(s.TextColor(col))
				}
				if more {
					chevron(col)
				}
			})
			return b
		}
		for _, v := range mainViews {
			if tab(v.name, v.name, a.mode == v.mode).Clicked() {
				a.showView(v.mode)
			}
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
		tab("more", more, on).Style(s.MinWidth(2*pad + widest + 5 + 10)).Style(s.Justify(s.Center)).Label("更多视图").Menu(func(m *ui.Menu) {
			for _, v := range moreViews {
				if m.Item(v.name).Checked(a.mode == v.mode).Chosen() {
					a.showView(v.mode) // what is being written is kept first
				}
			}
		})
	})
}

// searchField is the toolbar's search: a field with a magnifier, which
// Return steps through what it finds and Escape clears.
func (a *app) searchField(width float32) {
	search := searchBox("search", &a.search, "搜索", "搜索导图", "搜索标题、备注、标签", width)
	if a.searchOpen && a.search == "" {
		search.AutoFocus()
	}
	// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
	if search.Shortcut(0, ui.KeyEscape) {
		a.search, a.searchOpen = "", false
	}
	// TODO(mygo 1.0): this handler changes a.mode, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	search.OnSubmit(func() {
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
	c := ui.Current()
	if narrowLayout { // over the canvas, when asked for (phone.go)
		return a.panelSheet && !a.libOpen && a.doc != nil
	}
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, _ := c.Size()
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
