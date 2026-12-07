package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/layout"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// The app has four places: 今天 (what is to do and what was written
// down), 项目 (the maps, by folder; one opened takes the page), 收集 (what
// was collected) and 技能 (the AI agents' skills, skillsview.go: the user
// had it after 收集, not on 今天, 0.99.2). A switch in the top row goes
// between them (topBar), and each has its own left column (side.go).
const (
	placeToday = iota
	placeMaps
	placeCollect
	placeSkills
)

// place is the place shown: a map opened is of 项目.
func (a *app) place() int {
	switch {
	case !a.libOpen || a.projOpen:
		return placeMaps
	case a.skillsOpen:
		return placeSkills
	case a.tasks.open:
		return placeToday
	}
	return placeCollect
}

// showProjects shows 项目, the maps by folder.
// projectFiles are the maps of a folder and its folders as 项目's cards
// stand: the one changed last first, in whichever folder it is, starred
// or not (the user's: a star keeps a map at the head of 快捷访问, not
// here). Gathered folder by folder, a map of a subfolder edited today
// stood after every map of the folder above it.
func (a *app) projectFiles(at model.Folder) []model.FileInfo {
	files := at.AllFiles()
	slices.SortStableFunc(files, func(x, y model.FileInfo) int { return y.Modified.Compare(x.Modified) })
	return files
}

func (a *app) showProjects() {
	a.showLibrary()
	a.projOpen = true
}

// sideWidth is the room the left column takes.
func (a *app) sideWidth() float32 {
	if a.sideShown() {
		return sideWidthOf
	}
	return 0
}

// topBar is the top of the window, on every page: the left column's
// key, the switch of the places, the one bar, which takes the room,
// then the AI's key, the screenshot's, the search of everything and the
// settings. It is the window's title bar, and drags it.
func (a *app) topBar(c *ui.Context) {
	bar := c.TitleBar()
	now := a.place()
	ui.Row(c.Key("top-bar")).Height(toolbarHeight).Padding(0, max(10, bar.Right), 0, max(12, bar.Left+6)).Gap(10).AlignItems(ui.Center).
		Shrink(0).FillWidth().DragWindow().ZIndex(20).Children(func() {
		side := "收起侧栏"
		if a.cfg.HideTree {
			side = "显示侧栏"
		}
		switch {
		case narrowLayout: // on a phone, over the page (phoneDrawer)
			if kubaiKey(c, "sidebar", "侧栏", "侧栏", a.drawer, true).Clicked() {
				a.drawer = !a.drawer
			}
		case kubaiKey(c, "sidebar", side, side, false, true).Clicked():
			a.cfg.HideTree = !a.cfg.HideTree
			a.cfg.save()
		}
		// On a phone the places are at the window's foot (phoneTabs).
		if !narrowLayout {
			a.placesTrack(c, now)
			// Back and forward (⌘[ ⌘], nav.go), by the places: faint
			// where there is nowhere to go (0.114, the draft).
			ui.Row(c.Key("nav")).Gap(0).Shrink(0).Children(func() {
				if iconButton(c, iconBack, "后退", "后退（"+keyLabel("CmdOrCtrl+[")+"）", 28, a.canBack()).Clicked() && a.canBack() {
					a.later(a.goBack)
				}
				if iconButton(c, iconForward, "前进", "前进（"+keyLabel("CmdOrCtrl+]")+"）", 28, a.canForward()).Clicked() && a.canForward() {
					a.later(a.goForward)
				}
			})
		}
		// The places and the bar by the keyboard, from every page (the
		// menu 前往 has them too, and takes the keys first where there is
		// one). ⌘1–3 are the views of a map and ⌘K the commands: these are
		// beside them.
		switch {
		case c.Shortcut(ui.Cmd|ui.Alt, ui.Key1):
			a.later(a.goToday)
		case c.Shortcut(ui.Cmd|ui.Alt, ui.Key2):
			a.later(a.showProjects)
		case c.Shortcut(ui.Cmd|ui.Alt, ui.Key3):
			a.later(a.goCollect)
		case c.Shortcut(ui.Cmd|ui.Alt, ui.Key4):
			a.later(a.showSkills)
		case c.Shortcut(ui.Cmd, ui.KeyJ):
			a.openBar()
		}
		a.oneBar(c)
		// The AI's panel, from every page.
		if kubaiKey(c, "sparkles", "AI 助手", "问 AI：问问导图和资料里的内容", a.aiOpen, false).Clicked() {
			a.aiOpen = !a.aiOpen
		}
		// A screenshot is taken from any page, of any app: its key is here
		// (not on a phone, whose system takes them).
		if !onPhone && kubaiKey(c, "scan", "截图", "截图：框选屏幕、标注后存到收集（"+keyLabel(a.shotKey())+"）", false, true).Clicked() {
			a.later(a.screenshot)
		}
		if kubaiKey(c, "search", "搜索全部", "搜索导图、主题、随记和资料，#标签 按标签找", false, true).Clicked() {
			a.later(func() { a.openPalette(paletteAll) })
		}
		if kubaiKey(c, "settings", "设置", "设置", false, true).Clicked() {
			a.later(a.openSettings)
		}
	})
}

// placesTrack is the switch of the places in the top row: a track with
// a pill under the one shown.
func (a *app) placesTrack(c *ui.Context, now int) {
	t := c.Theme()
	well(ui.Row(c.Key("places")).Padding(2).Gap(2).Radius(radiusPill).Shrink(0).Label("位置"), t).Children(func() {
		part := func(p int, name, tip string, click func()) {
			on := p == now
			b := ui.Box(c.Key("place:"+name)).Height(30).Padding(0, 16).Radius(radiusPill - 2).Center().Cursor(ui.CursorPointer).
				Label(name).Tooltip(tip).Background(t.Text.Alpha(0))
			hoverLook(b)
			if !on && b.Hovered() {
				b.Background(t.Text.Alpha(0.05))
			}
			if b.Clicked() {
				a.later(click)
			}
			press(b, 0.97)
			b.Children(func() {
				if on {
					slidePill(c, "places", radiusPill-2)
					b.ZIndex(-1) // under the others, which the pill slides behind
				}
				txt := ui.Text(c, name).FontSize(textBody).PassThrough()
				if on {
					txt.FontWeight(700)
				} else {
					txt.TextColor(t.TextMuted)
				}
			})
		}
		part(placeToday, "今天", "今天要做的，和刚记下的（"+keyLabel("CmdOrCtrl+Alt+1")+"）", a.goToday)
		part(placeMaps, "项目", "导图：一张就是一个项目（"+keyLabel("CmdOrCtrl+Alt+2")+"）", a.showProjects)
		part(placeCollect, "收集", "随记、链接、文档和图片（"+keyLabel("CmdOrCtrl+Alt+3")+"）", a.goCollect)
		part(placeSkills, "技能", "各个 AI 编程工具的技能：在哪、收进来、链接、同步（"+keyLabel("CmdOrCtrl+Alt+4")+"）", a.showSkills)
	})
}

// projectsView is 项目: the folders as a row of pills at the top, as the
// kinds of a wall are chosen (全部 is every map); under them the maps of
// the one chosen, as cards, those starred first; a folder's own folders
// are a row of pills under it. The folder the maps are all kept in, and
// how the sync goes, are at the page's foot.
func (a *app) projectsView(c *ui.Context) {
	t := c.Theme()
	// What each map has to do, and how much of it is done.
	type count struct{ done, total int }
	counts := map[string]count{}
	for _, it := range a.taskItems() { // as 今天's left column counts a project (countsAsTask)
		n := counts[it.path]
		switch {
		case it.done():
			n.done++
			n.total++
		case countsAsTask(it):
			n.total++
		}
		counts[it.path] = n
	}
	// The folder chosen, and the way to it from the top.
	var chain []model.Folder
	at := a.tree
	for {
		i := slices.IndexFunc(at.Folders, func(f model.Folder) bool {
			return f.Path == a.projFolder || inside(a.projFolder, f.Path)
		})
		if a.projFolder == "" || i < 0 {
			break
		}
		at = at.Folders[i]
		chain = append(chain, at)
	}
	if a.projFolder != "" && (len(chain) == 0 || chain[len(chain)-1].Path != a.projFolder) {
		a.projFolder, chain, at = "", nil, a.tree // it is gone
	}
	if a.renaming != "" && a.renaming != a.projFolder && !strings.HasSuffix(a.renaming, model.Ext) {
		a.projFolder = filepath.Dir(a.renaming) // a folder just made shows among its like
		if a.projFolder == a.dir {
			a.projFolder = ""
		}
	}
	w, _ := c.Size()
	if a.treeShown() {
		w -= sideWidthOf // the directory's
	}
	// A wide window has a second column, of what goes on in the projects
	// (projectsRail); the cards take the rest, as many across as fit.
	rail := w >= projRailRoom
	if rail {
		w -= projRailWidth
	}
	cols := max(int((w-56+16)/256), 1)

	card := func(f model.FileInfo) {
		path, col := f.Path, a.mapColor(f.Path)
		el := wallCard(ui.Column(c.Key("map:"+path)).Padding(8, 8, 12).Gap(10).Radius(radiusCard).MinWidth(0).Cursor(ui.CursorPointer).
			Label(f.Name).Drag(fileDrag{Path: path}), t)
		// Another map dropped on a map goes under its center.
		if d, ok := ui.Drop[fileDrag](el); ok && d.Path != path {
			a.later(func() { a.dropOnMap(path, d) })
		}
		if _, over := ui.DragOver[fileDrag](el); over {
			chosenCard(el, t)
		}
		if el.Clicked() && a.renaming != path { // not on a press, which may start dragging it
			a.later(func() { _ = a.open(path) })
		}
		hover := el.Hovered()
		el.ContextMenu(func(m *ui.Menu) { a.mapMenu(m, path) })
		n := counts[path]
		// The map itself, small: its face, by which it is told from the others.
		face := a.mapFaceOf(path)
		topics := face.topics
		el.Children(func() {
			ui.Box(c.Key("face")).Height(116).FillWidth().Radius(radiusCard - 4).Background(t.Text.Alpha(0.028)).PassThrough().
				Draw(func(pt *ui.Painter, r ui.Rect) {
					pt.Clip(r, radiusCard-4, func() { face.draw(pt, r, col) })
				})
			ui.Row(c).Padding(0, 4, 0, 8).Gap(6).AlignItems(ui.Center).FillWidth().Children(func() {
				ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(2).Children(func() {
					if a.renaming == path {
						a.renameInput(c)
					} else {
						ui.Text(c, f.Name).FontSize(15).FontWeight(700).SingleLine().FillWidth().PassThrough()
					}
					// A word on it: where it is, when not in the folder shown; how
					// much it holds; how its tasks stand.
					var says []string
					if dir := filepath.Dir(path); dir != at.Path && dir != a.dir {
						says = append(says, filepath.Base(dir))
					}
					if n.total > 0 {
						says = append(says, fmt.Sprintf("任务 %d / %d", n.done, n.total))
					} else {
						says = append(says, fmt.Sprintf("%d 个主题", max(topics, 0)))
					}
					ui.Text(c, strings.Join(says, " · ")).FontSize(textCaption).TextColor(t.TextMuted).SingleLine().FillWidth().PassThrough()
				})
				if a.starred(path) && !hover {
					ui.Text(c, "★").FontSize(textSmall).TextColor(ui.Hex("#D4A836")).PassThrough()
				}
				if n.total > 0 && !hover { // how far its tasks are, as a ring
					done := float32(n.done) / float32(n.total)
					ui.Box(c).Size(18, 18).Shrink(0).PassThrough().Draw(func(pt *ui.Painter, r ui.Rect) {
						cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, float32(7)
						pt.StrokePath(new(ui.Path).Circle(cx, cy, rad), 2.5, t.Text.Alpha(0.09))
						if done > 0 {
							pt.StrokePath(new(ui.Path).Circle(cx, cy, rad).Trim(0, done).Cap(ui.RoundCap), 2.5, col)
						}
					})
				}
				a.rowMore(c, hover, "导图菜单", func(m *ui.Menu) { a.mapMenu(m, path) })
			})
		})
	}
	// A folder's pill: a click shows its maps, a map dropped on it goes
	// into it, and its menu renames, moves and deletes it.
	pill := func(key, name, count, path string, on bool) {
		b := ui.Row(c.Key(key)).Height(32).Padding(0, 14).Gap(6).Radius(radiusPill).AlignItems(ui.Center).Cursor(ui.CursorPointer).
			Label(name).Shrink(0)
		hoverLook(b)
		switch {
		case path != "" && draggedOver(b):
			b.Background(t.Accent.Alpha(0.18))
		case on: // chosen: the accent's breath and line (0.114)
			b.Background(t.Accent.Alpha(0.1)).InsetShadow(0, 0, 0, 1, t.Accent.Alpha(0.45))
		default:
			keyFace(b, t, b.Hovered(), b.Pressed())
		}
		press(b, 0.96)
		if path != "" {
			a.dropOnFolder(b, path)
			b.ContextMenu(func(m *ui.Menu) { a.folderMenu(m, path) })
		} else if d, ok := ui.Drop[fileDrag](b); ok && d.Path != "" { // onto 全部: out of its folder
			a.later(func() { a.moveMap(d.Path, a.dir) })
		}
		if b.Clicked() && a.renaming != path {
			if on && path != "" { // again: back to the folder it is in
				path = filepath.Dir(path)
				if path == a.dir {
					path = ""
				}
			}
			a.projFolder = path
		}
		b.Children(func() {
			if path != "" && a.renaming == path {
				ui.Box(c).Width(120).Children(func() { a.renameInput(c) })
				return
			}
			txt := ui.Text(c, name).FontSize(textBody).NoWrap().PassThrough()
			if on {
				txt.FontWeight(700)
			}
			ui.Text(c, count).FontSize(textSmall).TextColor(t.TextMuted).PassThrough()
		})
	}

	ui.Row(c.Key("projects")).Grow(1).AlignItems(ui.Stretch).Label("项目").Children(func() {
		if rail {
			defer a.projectsRail(c)
		}
		pageColumn(c, "projects-column", true).MaxWidth(100000).Grow(1).Basis(0).MinWidth(0).Children(func() {
			title, sub, shown := "项目", "一张导图就是一个项目", a.files
			if a.projFolder != "" && a.treeShown() {
				title, sub, shown = at.Name, "", at.AllFiles()
			}
			open, done := 0, 0
			for _, fi := range shown {
				n := counts[fi.Path]
				open, done = open+n.total-n.done, done+n.done
			}
			figs := []figure{{len(shown), "张导图"}, {open, "件要做"}, {done, "件做完"}}
			if rail && a.projFolder == "" {
				figs = nil // the column beside says them, larger
			}
			pageHead(c, "projects-head", title, sub, figs, func() {
				if a.cfg.HideTree {
					if iconButton(c, iconSidebar, "显示目录", "显示目录：文件夹和导图的列表", 32, true).Clicked() {
						a.cfg.HideTree = false
						a.cfg.save()
					}
				}
				if a.projFolder != "" { // the folder shown: rename, move, delete
					path := a.projFolder
					iconButton(c, iconMore, "文件夹菜单", "这个文件夹：重命名、移动、删除…", 32, true).Menu(func(m *ui.Menu) { a.folderMenu(m, path) })
				}
				if narrowLayout { // a phone's is the ＋ of its top row (phoneTop)
					return
				}
				accentButton(c, "＋ 新建", "新建导图、文件夹，或导入").Label("新建").Menu(func(m *ui.Menu) {
					if m.Item("新建导图").Shortcut(ui.Cmd, ui.KeyN).Chosen() {
						a.later(func() { a.newMapIn(at.Path) })
					}
					if m.Item("从模板新建…").Chosen() {
						a.templatesOpen = true
					}
					if m.Item("新建文件夹").Chosen() {
						a.later(func() { a.newFolder(at.Path) })
					}
					m.Separator()
					if m.Item("导入 XMind…").Chosen() {
						a.askImportXMind()
					}
					if m.Item("导入 Markdown / OPML…").Chosen() {
						a.askImportOutline()
					}
					if m.Item("导入文件夹里的文档…").Chosen() {
						a.askImportFolder()
					}
				})
			})
			// The folders, where the directory is put away: those of the top,
			// then those of each one chosen.
			if len(a.tree.Folders) > 0 && !a.treeShown() {
				ui.Column(c.Key("folders")).Gap(8).Padding(2, 0, 14).FillWidth().Shrink(0).Children(func() {
					for depth := 0; depth <= len(chain); depth++ {
						parent := a.tree
						if depth > 0 {
							parent = chain[depth-1]
						}
						if len(parent.Folders) == 0 {
							break
						}
						ui.Row(c.Key(fmt.Sprint("row", depth))).Gap(6).Wrap().GapY(6).AlignItems(ui.Center).FillWidth().Children(func() {
							if depth == 0 {
								pill("all", "全部", fmt.Sprint(len(a.files)), "", a.projFolder == "")
							} else {
								ui.Text(c, parent.Name+" ›").FontSize(textSmall).TextColor(t.TextMuted).Margin(0, 4, 0, 8)
							}
							for _, f := range parent.Folders {
								on := depth < len(chain) && chain[depth].Path == f.Path
								pill("folder:"+f.Path, f.Name, fmt.Sprint(len(f.AllFiles())), f.Path, on)
							}
						})
					}
				})
			}
			ui.Scroll(c.Key("projects-scroll:"+a.projFolder)).Grow(1).Margin(0, -12).Children(func() {
				ui.Column(c.Key("projects-list")).Padding(6, 12, 32).FillWidth().Children(func() {
					files := a.projectFiles(at)
					if len(files) == 0 {
						says := "还没有导图"
						if a.projFolder != "" {
							says = "这个文件夹里还没有导图"
						}
						emptyState(c, "maps", "folder-open", says, "一张导图就是一个项目：把要做的事拆开，任务、资料都挂在上面。", func() {
							if inkButton(c, "新建导图", true).Clicked() {
								a.later(func() { a.newMapIn(at.Path) })
							}
						})
						return
					}
					ui.Grid(c.Key("maps")).Columns(cols).Gap(16).FillWidth().Children(func() {
						for _, f := range files {
							card(f)
						}
					})
				})
			})
			if a.treeShown() {
				return // the directory has them at its foot
			}
			// Where the maps are kept, and how the sync goes (a phone's
			// keeps its maps in the app, and says the sync in the drawer).
			if narrowLayout {
				return
			}
			ui.Row(c.Key("projects-foot")).Height(36).Gap(8).AlignItems(ui.Center).Shrink(0).FillWidth().Children(func() {
				where := ui.Row(c.Key("folder-switch")).Height(30).Padding(0, 10).Gap(8).Radius(radiusPill).AlignItems(ui.Center).Shrink(1).MinWidth(0).
					Cursor(ui.CursorPointer).Label("切换文件夹").Tooltip("导图所在的文件夹：" + a.dir).Background(t.Text.Alpha(0))
				hoverLook(where)
				if where.Hovered() {
					where.Background(t.Text.Alpha(0.06))
				}
				where.Menu(func(m *ui.Menu) {
					if m.Item("打开其他文件夹…").Shortcut(ui.Cmd, ui.KeyO).Chosen() {
						a.pickWorkspace()
					}
					if !onPhone && m.Item(revealWord()).Chosen() {
						a.plat.ShowInFolder(a.dir)
					}
				})
				where.Children(func() {
					glyph(c, iconFolder, 15, t.TextMuted)
					ui.Text(c, filepath.Base(a.dir)).FontSize(textSmall).TextColor(t.TextMuted).SingleLine().Shrink(1).MinWidth(0).PassThrough()
				})
				ui.Spacer(c)
				ui.Box(c.Key("sync")).Shrink(0).Children(func() { a.syncFoot(c) })
			})
		})
	})
}

// deleteConfirm asks before a map or a folder goes to the trash.
func (a *app) deleteConfirm(c *ui.Context) {
	trash := trashWord()
	title, says := "把「"+mapName(a.deletePath)+"」移到"+trash+"？", "可以在"+trash+"中找回。"
	folder := a.deletePath != "" && !strings.HasSuffix(a.deletePath, model.Ext)
	if folder {
		title = "把文件夹「" + filepath.Base(a.deletePath) + "」移到" + trash + "？"
		if n := len(a.mapsIn(a.deletePath)); n > 0 {
			says = fmt.Sprintf("里面的 %d 张导图会一起移走，可以在%s中找回。", n, trash)
		}
	}
	if ui.AlertDialog(c, &a.confirmDelete, title, says, "取消", "移到"+trash) == 1 {
		if folder {
			a.deleteFolder(a.deletePath)
		} else {
			a.deleteMap(a.deletePath)
		}
	}
}

// countTopics is how many topics a topic and those under it are.
func countTopics(n *model.Node) int {
	if n == nil {
		return 0
	}
	k := 1
	for _, ch := range n.Children {
		k += countTopics(ch)
	}
	return k
}

// mapFace is a map's face on its card: its center and its first two
// levels, laid out as the map itself is (a mind map, a logic chart, an org
// chart, a timeline…) by the canvas's own layout, each branch in a color,
// so that a map is told at a glance from another by its shape; and how
// many topics it holds. It is worked out once for the map as read (file:
// a map read anew is another; of the open map, as edited, edits), not
// as each card is drawn: every card of 项目 counted its map's topics and
// laid its face out at each frame.
type mapFace struct {
	file   *model.File
	edits  int
	topics int
	// What is drawn: the layout of its first levels, how deep and of which
	// branch each box is; none of a map with no canvas.
	laid          bool
	structure     model.Structure
	lr            layout.Result
	depth, branch map[string]int
}

// mapFaceOf is the face of the map at path (mapFace).
func (a *app) mapFaceOf(path string) *mapFace {
	file, edits := a.file, a.edits
	if path != a.path {
		file, edits = a.indexed(path), 0
	}
	if f := a.memo.faces[path]; f != nil && f.file == file && f.edits == edits {
		return f
	}
	f := &mapFace{file: file, edits: edits}
	if file != nil && len(file.Sheets) > 0 {
		f.topics = countTopics(file.Sheets[0].Root) - 1
		f.lay(file.Sheets[0])
	}
	if a.memo.faces == nil || len(a.memo.faces) > 2*len(a.files)+16 { // those of maps gone go with them
		a.memo.faces = map[string]*mapFace{}
	}
	a.memo.faces[path] = f
	a.memo.faced++
	return f
}

// lay lays out the face of a canvas.
func (f *mapFace) lay(doc *model.Document) {
	if doc == nil || doc.Root == nil {
		return
	}
	// A copy of what shows: seven branches at most, four topics on each.
	small := &model.Document{Structure: doc.Structure, Root: &model.Node{ID: "r"}}
	f.depth, f.branch = map[string]int{"r": 0}, map[string]int{}
	for i, k := range doc.Root.Children {
		if i == 7 {
			break
		}
		kid := &model.Node{ID: fmt.Sprint("b", i), Title: k.Title}
		f.depth[kid.ID], f.branch[kid.ID] = 1, i
		for j := range min(len(k.Children), 4) {
			g := &model.Node{ID: fmt.Sprint("b", i, "-", j)}
			f.depth[g.ID], f.branch[g.ID] = 2, i
			kid.Children = append(kid.Children, g)
		}
		small.Root.Children = append(small.Root.Children, kid)
	}
	measure := func(n *model.Node, d int) (float32, float32) {
		switch d {
		case 0:
			return 46, 20
		case 1:
			return min(max(float32(len([]rune(n.Title)))*4.5+14, 24), 50), 14
		}
		return 16, 6
	}
	o := layoutOptions(doc.Structure)
	o.Margin, o.GapX, o.GapY = 0, 20, 7
	f.laid, f.structure, f.lr = true, doc.Structure, layout.Compute(small, measure, o)
}

// draw draws the face in r, in the map's color.
func (f *mapFace) draw(p *ui.Painter, r ui.Rect, col ui.Color) {
	if !f.laid {
		rw, rh := float32(52), float32(18)
		p.Fill(ui.Rect{X: r.X + r.W/2 - rw/2, Y: r.Y + r.H/2 - rh/2, W: rw, H: rh}, col, rh/2)
		return
	}
	lr := f.lr
	if lr.Width <= 0 || lr.Height <= 0 {
		return
	}
	// As large as the face takes: a map of three topics is not a thin line.
	z := min((r.W-28)/lr.Width, (r.H-24)/lr.Height, 1.7)
	ox := r.X + (r.W-lr.Width*z)/2
	oy := r.Y + (r.H-lr.Height*z)/2
	first := colorIndex(col)
	tint := func(id string) ui.Color { return mapColors[(first+f.branch[id]+1)%len(mapColors)] }
	drawEdges(p, lr, f.structure, ox, oy, z, 1.4, ui.Rect{}, func(to string) ui.Color { return tint(to).Alpha(0.7) })
	for id, b := range lr.Boxes {
		box := ui.Rect{X: ox + b.X*z, Y: oy + b.Y*z, W: b.W * z, H: b.H * z}
		switch f.depth[id] {
		case 0:
			p.Fill(box, col, box.H/2)
		case 1:
			p.Fill(box, tint(id).Alpha(0.36), box.H/2)
		default:
			p.Fill(box, tint(id).Alpha(0.3), box.H/2)
		}
	}
}

// colorIndex is a map's color's place among the maps' colors, or 0.
func colorIndex(col ui.Color) int {
	return max(slices.Index(mapColors, col), 0)
}

// A wide window's second column on 项目: projRailRoom is the room the
// page needs to have it, projRailWidth what it takes.
const (
	projRailRoom  = 1380
	projRailWidth = 380
)

// projectsRail is what goes on in the projects, beside their cards in a
// wide window: how they stand in four figures, those worked on lately with
// how far each is, and the tasks that come next, whatever map they are of.
// It is what the room of a large screen is for: a second thing beside the
// first, not the first stretched.
func (a *app) projectsRail(c *ui.Context) {
	t := c.Theme()
	now := a.now()
	day := today(now)
	type count struct{ done, total int }
	counts := map[string]count{}
	open, done, late := 0, 0, 0
	var next []taskItem
	// What is to do and what is late are 今天's own counts (countsAsTask,
	// late): the figures here said more than its lists held.
	for _, it := range a.taskItems() { // by when, those with a day first
		n := counts[it.path]
		switch {
		case it.done():
			n.done++
			n.total++
			done++
		case countsAsTask(it):
			n.total++
			open++
			if it.late(day) {
				late++
			}
			if it.date() != nil && len(next) < 8 {
				next = append(next, it)
			}
		}
		counts[it.path] = n
	}
	ui.Column(c.Key("projects-rail")).Width(projRailWidth).Shrink(0).FillHeight().BorderWidth(0, 0, 0, 1).BorderColor(hairline(t)).
		Background(t.Text.Alpha(0.018)).Label("项目概况").Children(func() {
		ui.Scroll(c.Key("rail-scroll")).Grow(1).Basis(0).MinHeight(0).Children(func() {
			ui.Column(c).Padding(18, 20, 32).Gap(6).FillWidth().Children(func() {
				// Four figures in a grid of hairlines: the figure large in the
				// monospace, what it counts after it (0.114, as the strip of
				// a page's head; an icon to each before).
				ui.Grid(c.Key("tiles")).Columns(2).FillWidth().Radius(radiusRow+2).Border(1, t.Border).Clip().Margin(0, 0, 6).Children(func() {
					i := 0
					tile := func(icon, name string, n int, col ui.Color) {
						_ = icon
						cell := ui.Row(c.Key(name)).Padding(10, 14).Gap(8).AlignItems(ui.End).MinWidth(0).Label(fmt.Sprintf("%d %s", n, name)).
							BorderColor(hairline(t))
						cell.BorderWidth(0, float32(1-i%2), float32(1-i/2), 0)
						i++
						cell.Children(func() {
							mono(ui.Text(c, fmt.Sprintf("%02d", n)).FontSize(19).FontWeight(600).LineHeight(1.1).TextColor(col))
							ui.Text(c, name).FontSize(textCaption).TextColor(t.TextMuted).Margin(0, 0, 2).NoWrap()
						})
					}
					tile("sitemap", "张导图", len(a.files), t.Text)
					tile("list", "件要做", open, t.Text)
					doneInk := t.Text
					if done > 0 {
						doneInk = t.Success
					}
					tile("circle-check", "件做完", done, doneInk)
					lateInk := t.Text
					if late > 0 {
						lateInk = t.Danger
					}
					tile("calendar", "件逾期", late, lateInk)
				})
				// Those worked on lately, each with how far it is.
				trayHead(c, "head:最近在做", "最近在做", "", nil).Margin(12, 0, 0)
				shown := 0
				for _, fi := range a.recentFiles() {
					n := counts[fi.Path]
					if fi.Path == a.inboxPath() || shown == 5 {
						continue
					}
					shown++
					path, col := fi.Path, a.mapColor(fi.Path)
					row := ui.Row(c.Key("recent:"+path)).MinHeight(44).Padding(6, 8).Gap(10).Radius(radiusRow).AlignItems(ui.Center).FillWidth().
						Cursor(ui.CursorPointer).Label("打开 " + mapName(path)).Background(t.Text.Alpha(0))
					hoverLook(row)
					if row.Hovered() {
						row.Background(t.Text.Alpha(0.05))
					}
					if row.Clicked() {
						a.later(func() { _ = a.open(path) })
					}
					row.Children(func() {
						ui.Box(c).Size(15, 15).Center().Shrink(0).PassThrough().Children(func() { mapDot(c, col, 8) })
						ui.Column(c).Gap(5).Grow(1).Shrink(1).Basis(0).MinWidth(0).PassThrough().Children(func() {
							ui.Text(c, mapName(path)).FontSize(textBody).SingleLine()
							if n.total > 0 {
								ui.Box(c).Height(4).FillWidth().Radius(2).Background(t.Text.Alpha(0.08)).Children(func() {
									ui.Box(c).Height(4).WidthPercent(max(float32(n.done)/float32(n.total), 0.02) * 100).Radius(2).Background(col)
								})
							}
						})
						word := "没有任务"
						if n.total > 0 {
							word = fmt.Sprintf("%d%%", n.done*100/n.total)
						}
						ui.Text(c, word).FontSize(textCaption).TextColor(t.TextMuted).FontFeatures("tnum").NoWrap().Shrink(0).PassThrough()
					})
				}
				// The tasks that come next, of whatever map.
				trayHead(c, "head:接下来的任务", "接下来的任务", "", func() {
					if textLink(c, "全部 ›", "全部任务").Clicked() {
						a.later(func() {
							a.openTasks()
							a.tasks.view, a.tasks.onMap = tasksAll, ""
						})
					}
				}).Margin(12, 0, 0)
				if len(next) == 0 {
					emptyNote(c, "有日期的任务会出现在这里。")
				}
				for _, it := range next {
					row := ui.Row(c.Key("next:"+it.key())).MinHeight(44).Padding(6, 8).Gap(10).Radius(radiusRow).AlignItems(ui.Center).FillWidth().
						Cursor(ui.CursorPointer).Label("任务 " + it.node.Title).Background(t.Text.Alpha(0))
					hoverLook(row)
					if row.Hovered() {
						row.Background(t.Text.Alpha(0.05))
					}
					if row.Clicked() {
						a.later(func() {
							a.openTasks()
							a.showTask(it)
						})
					}
					row.Children(func() {
						a.taskCircle(c, it, 15)
						words, _ := titleAndSite(it.node.Title)
						ui.Column(c).Gap(2).Grow(1).Shrink(1).Basis(0).MinWidth(0).PassThrough().Children(func() {
							ui.Text(c, words).FontSize(textBody).SingleLine()
							ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
								mapDot(c, a.mapColor(it.path), 6)
								ui.Text(c, it.mapName).FontSize(textCaption).TextColor(t.TextMuted).SingleLine()
							})
						})
						d := *it.date()
						col := t.TextMuted
						if d.Before(day) { // late: the danger's ink, no block (0.114)
							col = t.Danger
						}
						mono(ui.Text(c, rowDay(d, now)).FontSize(textCaption).TextColor(col).NoWrap().Shrink(0).PassThrough())
					})
				}
			})
		})
	})
}

// openBar opens the one bar to write in, from wherever.
func (a *app) openBar() { a.barOpen, a.writeRefocus = true, "home-line" }

// goToday, goCollect go to those places (showProjects is 项目's): the
// one way to each, for the switch of the places, its keys and the menu
// 前往. 今天 is the tasks' page (tasksState.open: it had a second flag
// beside, and the two were one page).
func (a *app) goToday() {
	a.showLibrary()
	a.tasks.open = true
}

func (a *app) goCollect() { a.openList(kindAll, "") }
