package main

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// treeShown tells whether the maps' directory is beside the page: in 项目
// only, by its cards and by a map opened, unless put away. 今天 and 收集
// have the window's whole width.
func (a *app) treeShown() bool { return a.sideShown() && a.place() == placeMaps }

// mapTree is the maps' directory, at the left in 项目: the folders, which
// open and close, and their maps, those starred first. A click on a map
// opens it, so that going from one map to another is one click; a click
// on a folder shows its maps as cards, on the page of cards. At its foot,
// the folder the maps are all kept in and how the sync goes.
func (a *app) mapTree(c *ui.Context) {
	t := c.Theme()
	side := ui.Column(c.Key("map-tree")).Width(sideWidthNow()).Shrink(0).FillHeight().BorderWidth(0, 1, 0, 0).BorderColor(hairline(t))
	side.Children(func() {
		a.sideDrawn, a.sideItems = a.sideItems, nil // the keys go by the list drawn
		ui.Scroll(c.Key("tree-scroll")).Grow(1).Children(func() {
			// The keys on a column in the scroll, which takes the arrows first.
			list := ui.Column(c.Key("tree-list")).Padding(0, 8, 12).Gap(1).FillWidth().Label("目录").FocusBind(&a.sideFocus, "side")
			a.sideKeys(list)
			list.Children(func() {
				// 快捷访问: the maps starred, first and in a part of their own,
				// wherever they are kept (they stay in their folders below
				// too): what is gone to most is not looked for in a folder.
				var quick []model.FileInfo
				for _, f := range a.recentFiles() {
					if a.starred(f.Path) {
						quick = append(quick, f)
					}
				}
				if len(quick) > 0 {
					ui.Row(c.Key("quick-head")).Height(36).Padding(6, 0, 0, 10).AlignItems(ui.Center).Shrink(0).Children(func() {
						ui.Text(c, "快捷访问").FontSize(textCaption).FontWeight(700).LetterSpacing(0.4).TextColor(faint(t)).PassThrough()
					})
					a.treeQuick = true
					for _, f := range quick {
						path := f.Path
						a.treeRow(c.Key("quick:"+path), 0, f.Name, "", path, path == a.path && !a.libOpen, iconMap, a.mapColor(path),
							func() {
								_ = a.open(path)
								a.sideFocus = "side"
							}, func(m *ui.Menu) { a.mapMenu(m, path) })
					}
					a.treeQuick = false
					sideLine(c)
				}
				ui.Row(c.Key("tree-head")).Height(36).Padding(2, 0, 0, 10).Gap(2).AlignItems(ui.Center).Shrink(0).Children(func() {
					ui.Text(c, "目录").FontSize(textCaption).FontWeight(700).LetterSpacing(0.4).TextColor(faint(t)).Grow(1).PassThrough()
					iconButton(c, iconPlus, "目录新建", "新建导图、文件夹", 28, true).Menu(func(m *ui.Menu) {
						if m.Item("新建导图").Chosen() {
							a.later(func() { a.newMapIn(a.treeFolder()) })
						}
						if m.Item("新建文件夹").Chosen() {
							a.later(func() { a.newFolder(a.treeFolder()) })
						}
					})
				})
				if a.libOpen { // every map, as the cards' 全部
					a.treeRow(c.Key("all"), 0, "全部导图", fmt.Sprint(len(a.files)), "", a.projFolder == "", iconLevels, t.TextMuted, func() { a.projFolder = "" }, nil)
				}
				a.treeFolderRows(c, a.tree, 0)
			})
		})
		ui.Column(c.Key("tree-foot")).Padding(6, 8, 8).Gap(2).Shrink(0).Children(func() {
			a.folderSwitch(c, true)
			a.syncFoot(c)
		})
	})
}

// treeFolder is the folder new things of the directory go into: the one
// whose cards show, or the open map's.
func (a *app) treeFolder() string {
	switch {
	case a.libOpen && a.projFolder != "":
		return a.projFolder
	case a.libOpen:
		return a.dir
	}
	return a.currentFolder()
}

// treeRow is a row of the directory: indented by its depth, an icon, a
// name, a count at its end, lit when it is the one shown.
func (a *app) treeRow(c *ui.Context, depth int, name, count, path string, on bool, ic icon, col ui.Color, click func(), menu func(m *ui.Menu)) ui.Element {
	t := c.Theme()
	row := ui.Row(c).Height(34).Padding(0, 4, 0, 10+float32(depth)*14).Gap(8).Radius(radiusRow).AlignItems(ui.Center).FillWidth().
		Cursor(ui.CursorPointer).Label(name).Background(t.Text.Alpha(0))
	hoverLook(row)
	hover := row.Hovered()
	switch {
	case on:
		row.Background(t.Text.Alpha(0.07))
	case hover:
		row.Background(t.Text.Alpha(0.04))
	}
	if row.Clicked() && (path == "" || a.renaming != path) { // not on a press, which may start dragging it
		a.later(click)
	}
	if menu != nil {
		row.ContextMenu(menu)
	}
	row.Children(func() {
		if ic == iconMap { // a map is told by its color: a dot of it
			ui.Box(c).Size(16, 16).Center().Shrink(0).PassThrough().Children(func() { mapDot(c, col, 9) })
		} else {
			switch {
			case ic == iconFolder && path != "" && a.folderOpen(path):
				kubaiIcon(c, "folder-open", sideIconSize, on || hover)
			case ic == iconFolder:
				kubaiIcon(c, "folder", sideIconSize, on || hover)
			case ic == iconLevels:
				kubaiIcon(c, "sitemap", sideIconSize, on || hover)
			default:
				sideTile(c, ic, col)
			}
		}
		if path != "" && a.renaming == path {
			a.renameInput(c)
			return
		}
		txt := ui.Text(c, midEllipsis(name, sideWidthNow()-96-float32(depth)*14)).FontSize(textSmall + 0.5).Grow(1).Shrink(1).MinWidth(0).SingleLine().PassThrough()
		if on {
			txt.FontWeight(700)
		}
		if path != "" && a.starred(path) && !hover && !a.treeQuick { // under 快捷访问 the star says nothing
			ui.Text(c, "★").FontSize(11).TextColor(ui.Hex("#D4A836")).Margin(0, 6, 0, 0).PassThrough()
		}
		// Its count as every count of the left column (sideCount); none
		// for a folder that holds nothing.
		if count != "" && count != "0" && !(hover && menu != nil) {
			ui.Box(c).Margin(0, 6, 0, 0).Shrink(0).PassThrough().Children(func() { sideCount(c, count, on, false) })
		}
		if menu != nil {
			a.rowMore(c, hover, "目录菜单", menu)
		}
	})
	return row
}

// treeFolderRows shows a folder's folders, each with what it holds when
// open, then its maps, those starred first.
func (a *app) treeFolderRows(c *ui.Context, f model.Folder, depth int) {
	t := c.Theme()
	for _, sub := range f.Folders {
		path, open := sub.Path, a.folderOpen(sub.Path)
		ic := iconFolder
		row := a.treeRow(c.Key("folder:"+path), depth, sub.Name, fmt.Sprint(len(sub.AllFiles())), path, a.libOpen && a.projFolder == path, ic, t.TextMuted,
			func() {
				if a.libOpen && a.projFolder != path { // its cards, and what it holds
					a.projFolder = path
					a.setFolderOpen(path, true)
					return
				}
				a.setFolderOpen(path, !open)
			}, func(m *ui.Menu) { a.folderMenu(m, path) })
		if draggedOver(row) {
			row.Background(t.Accent.Alpha(0.15))
		}
		a.dropOnFolder(row, path)
		if a.renaming == path {
			row.ScrollIntoView() // a folder just made shows, wherever it sorts
		}
		if open {
			a.treeFolderRows(c, sub, depth+1)
		}
	}
	files := slices.Clone(f.Files)
	slices.SortStableFunc(files, func(x, y model.FileInfo) int { return b2i(a.starred(y.Path)) - b2i(a.starred(x.Path)) })
	for _, file := range files {
		path := file.Path
		a.sideItems = append(a.sideItems, path)
		row := a.treeRow(c.Key("file:"+path), depth, file.Name, "", path, path == a.path && !a.libOpen, iconMap, a.mapColor(path),
			func() {
				_ = a.open(path)
				a.sideFocus = "side" // its keys go to the directory
			}, func(m *ui.Menu) { a.mapMenu(m, path) })
		row.Drag(fileDrag{Path: path})
		if a.treeReveal == path && !a.libOpen { // just opened: seen where it is kept
			row.ScrollIntoView()
			a.treeReveal = ""
		}
		// Another map dropped on a map goes under its center.
		if d, ok := ui.Drop[fileDrag](row); ok && d.Path != path {
			a.later(func() { a.dropOnMap(path, d) })
		}
		if _, over := ui.DragOver[fileDrag](row); over {
			row.Background(t.Accent.Alpha(0.15))
		}
	}
}

// sideKeys are the directory's keys, as Finder's, while it has the focus
// (a click in it gives it): the arrows go to the map above or below,
// Return renames it, Delete moves it to the trash. They act on the list as
// drawn the frame before.
func (a *app) sideKeys(list ui.Element) {
	items := a.sideDrawn
	at := slices.Index(items, a.path)
	open := func(i int) {
		if i < 0 || i >= len(items) {
			return
		}
		path := items[i]
		a.later(func() { _ = a.open(path) })
	}
	switch {
	case a.libOpen: // by the cards, the keys are the page's
	case list.Shortcut(0, ui.KeyDown):
		open(at + 1)
	case list.Shortcut(0, ui.KeyUp):
		if at < 0 {
			at = len(items)
		}
		open(at - 1)
	case at < 0:
	case list.Shortcut(0, ui.KeyEnter):
		if items[at] == a.inboxPath() {
			a.tell("收件箱是默认的导图，改了名就不是收件箱了")
			break
		}
		a.renaming, a.renameText = items[at], mapName(items[at])
	case list.Shortcut(0, ui.KeyBackspace), list.Shortcut(ui.Cmd, ui.KeyBackspace), list.Shortcut(0, ui.KeyDelete):
		if items[at] == a.inboxPath() {
			a.tell("收件箱是兜底的导图，不能删：里面的任务归位后，它就空了")
			break
		}
		a.deletePath, a.confirmDelete = items[at], true
	}
}

// folderSwitch is the key to the folder the maps are kept in, its name on
// it, and a menu to open another or show it: at the left column's foot
// (wide, the row's width) and at 项目's (a pill beside the sync's line).
func (a *app) folderSwitch(c *ui.Context, wide bool) {
	t := c.Theme()
	where := ui.Row(c.Key("folder-switch")).Height(30).Gap(8).AlignItems(ui.Center).
		Cursor(ui.CursorPointer).Label("切换文件夹").Tooltip("导图所在的文件夹：" + a.dir).Background(t.Text.Alpha(0))
	if wide {
		where.Padding(0, 8).Radius(radiusSmall).FillWidth()
	} else {
		where.Padding(0, 10).Radius(radiusPill).Shrink(1).MinWidth(0)
	}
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
		name := ui.Text(c, filepath.Base(a.dir)).FontSize(textSmall).TextColor(t.TextMuted).SingleLine().Shrink(1).MinWidth(0).PassThrough()
		if wide {
			name.Grow(1)
		}
	})
}
