package main

import (
	"fmt"
	"path/filepath"
	"slices"

	s "github.com/egoist/mygo/style"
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
func (a *app) mapTree() {
	c := ui.Current()
	t := c.Theme()
	side := ui.Column().Key("map-tree").Style(s.Width(sideWidthNow()), s.NoShrink(true), s.Height(s.Fill), s.BorderColor(hairline(t)), s.BorderWidth(0, 1, 0, 0))
	side.Children(func() {
		a.sideDrawn, a.sideItems = a.sideItems, nil // the keys go by the list drawn
		ui.ScrollView().Key("tree-scroll").Style(s.Grow(1)).Children(func() {
			// The keys on a column in the scroll, which takes the arrows first.
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			list := ui.Column().Key("tree-list").Style(s.Padding(0, 8, 12)).Style(s.Gap(1), s.Width(s.Fill)).Label("目录").FocusBind(&a.sideFocus, "side")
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
					ui.Row().Key("quick-head").Style(s.Height(36), s.Padding(6, 0, 0, 10), s.Align(s.Center), s.NoShrink(true)).Children(func() {
						ui.Text("快捷访问").Style(s.FontSize(textCaption), s.FontWeight(700), s.LetterSpacing(0.4), s.TextColor(faint(t))).PassThrough(true)
					})
					a.treeQuick = true
					for _, f := range quick {
						path := f.Path
						// TODO(mygo 1.0): treeRow no longer takes a context: give the key to the element it makes with .Key
						a.treeRow(0, f.Name, "", path, path == a.path && !a.libOpen, iconMap, a.mapColor(path),
							func() {
								_ = a.open(path)
								a.sideFocus = "side"
							}, func(m *ui.Menu) { a.mapMenu(m, path) })
					}
					a.treeQuick = false
					sideLine()
				}
				ui.Row().Key("tree-head").Style(s.Height(36), s.Padding(2, 0, 0, 10), s.Gap(2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
					ui.Text("目录").Style(s.FontSize(textCaption), s.FontWeight(700), s.LetterSpacing(0.4), s.TextColor(faint(t)), s.Grow(1)).PassThrough(true)
					iconButton(iconPlus, "目录新建", "新建导图、文件夹", 28, true).Menu(func(m *ui.Menu) {
						if m.Item("新建导图").Chosen() {
							a.later(func() { a.newMapIn(a.treeFolder()) })
						}
						if m.Item("新建文件夹").Chosen() {
							a.later(func() { a.newFolder(a.treeFolder()) })
						}
					})
				})
				if a.libOpen { // every map, as the cards' 全部
					// TODO(mygo 1.0): treeRow no longer takes a context: give the key to the element it makes with .Key
					a.treeRow(0, "全部导图", fmt.Sprint(len(a.files)), "", a.projFolder == "", iconLevels, s.Palette.TextMuted, func() { a.projFolder = "" }, nil)
				}
				a.treeFolderRows(a.tree, 0)
			})
		})
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Column().Key("tree-foot").Style(s.Padding(6, 8, 8)).Style(s.Gap(2), s.NoShrink(true)).Children(func() {
			a.folderSwitch(true)
			a.syncFoot()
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
func (a *app) treeRow(depth int, name, count, path string, on bool, ic icon, col s.Color, click func(), menu func(m *ui.Menu)) ui.Element {
	// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Height(34), s.Padding(0, 4, 0, 10+float32(depth)*14), s.Gap(8), s.Radius(radiusRow), s.Align(s.Center), s.Width(s.Fill), s.Cursor(s.CursorPointer), s.Background(s.Palette.
		Text.Alpha(0))).Label(name)
	hoverLook(row)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	hover := row.Hovered()
	switch {
	case on:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Style(s.Background(s.Palette.Text.Alpha(0.07)))
	case hover:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Style(s.Background(s.Palette.Text.Alpha(0.04)))
	}
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	if row.Clicked() && (path == "" || a.renaming != path) { // not on a press, which may start dragging it
		a.later(click)
	}
	if menu != nil {
		row.ContextMenu(menu)
	}
	row.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if ic == iconMap { // a map is told by its color: a dot of it
			ui.Box().Style(s.Width(16), s.Height(16)).Style(s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).PassThrough(true).Children(func() { mapDot(col, 9) })
		} else {
			switch {
			case ic == iconFolder && path != "" && a.folderOpen(path):
				kubaiIcon("folder-open", sideIconSize, on || hover)
			case ic == iconFolder:
				kubaiIcon("folder", sideIconSize, on || hover)
			case ic == iconLevels:
				kubaiIcon("sitemap", sideIconSize, on || hover)
			default:
				sideTile(ic, col)
			}
		}
		if path != "" && a.renaming == path {
			a.renameInput()
			return
		}
		txt := ui.Text(midEllipsis(name, sideWidthNow()-96-float32(depth)*14)).Style(s.FontSize(textSmall+0.5), s.Grow(1), s.Shrink(1), s.MinWidth(0), s.SingleLine(true)).PassThrough(true)
		if on {
			// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
			txt.Style(s.FontWeight(700))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if path != "" && a.starred(path) && !hover && !a.treeQuick { // under 快捷访问 the star says nothing
			ui.Text("★").Style(s.FontSize(11), s.TextColor(s.Hex("#D4A836")), s.Margin(0, 6, 0, 0)).PassThrough(true)
		}
		// Its count as every count of the left column (sideCount); none
		// for a folder that holds nothing.
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if count != "" && count != "0" && !(hover && menu != nil) {
			ui.Box().Style(s.Margin(0, 6, 0, 0), s.NoShrink(true)).PassThrough(true).Children(func() { sideCount(count, on, false) })
		}
		if menu != nil {
			a.rowMore(hover, "目录菜单", menu)
		}
	})
	return row
}

// treeFolderRows shows a folder's folders, each with what it holds when
// open, then its maps, those starred first.
func (a *app) treeFolderRows(f model.Folder, depth int) {
	for _, sub := range f.Folders {
		path, open := sub.Path, a.folderOpen(sub.Path)
		ic := iconFolder
		// TODO(mygo 1.0): treeRow no longer takes a context: give the key to the element it makes with .Key
		row := a.treeRow(depth, sub.Name, fmt.Sprint(len(sub.AllFiles())), path, a.libOpen && a.projFolder == path, ic, s.Palette.TextMuted,
			func() {
				if a.libOpen && a.projFolder != path { // its cards, and what it holds
					a.projFolder = path
					a.setFolderOpen(path, true)
					return
				}
				a.setFolderOpen(path, !open)
			}, func(m *ui.Menu) { a.folderMenu(m, path) })
		if draggedOver(row) {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			row.Style(s.Background(s.Palette.Accent.Alpha(0.15)))
		}
		a.dropOnFolder(row, path)
		if a.renaming == path {
			// TODO(mygo 1.0): .ScrollIntoView takes ui.ScrollIntoViewOptions{Align: …} in 1.0 (zero: as little as shows it) and returns nothing
			row.ScrollIntoView() // a folder just made shows, wherever it sorts
		}
		if open {
			a.treeFolderRows(sub, depth+1)
		}
	}
	files := slices.Clone(f.Files)
	slices.SortStableFunc(files, func(x, y model.FileInfo) int { return b2i(a.starred(y.Path)) - b2i(a.starred(x.Path)) })
	for _, file := range files {
		path := file.Path
		a.sideItems = append(a.sideItems, path)
		// TODO(mygo 1.0): treeRow no longer takes a context: give the key to the element it makes with .Key
		row := a.treeRow(depth, file.Name, "", path, path == a.path && !a.libOpen, iconMap, a.mapColor(path),
			func() {
				_ = a.open(path)
				a.sideFocus = "side" // its keys go to the directory
			}, func(m *ui.Menu) { a.mapMenu(m, path) })
		row.Drag(fileDrag{Path: path})
		if a.treeReveal == path && !a.libOpen { // just opened: seen where it is kept
			// TODO(mygo 1.0): .ScrollIntoView takes ui.ScrollIntoViewOptions{Align: …} in 1.0 (zero: as little as shows it) and returns nothing
			row.ScrollIntoView()
			a.treeReveal = ""
		}
		// Another map dropped on a map goes under its center.
		// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if d, ok := ui.Drop[fileDrag](row); ok && d.Path != path {
			a.later(func() { a.dropOnMap(path, d) })
		}
		// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if _, over := ui.DragOver[fileDrag](row); over {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			row.Style(s.Background(s.Palette.Accent.Alpha(0.15)))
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
func (a *app) folderSwitch(wide bool) {
	// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	where := ui.Row().Key("folder-switch").Style(s.Height(30), s.Gap(8), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Background(s.Palette.
		Text.Alpha(0))).Label("切换文件夹").Tooltip("导图所在的文件夹：" + a.dir)
	if wide {
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		where.Style(s.Padding(0, 8)).Style(s.Radius(radiusSmall)).Style(s.Width(s.Fill))
	} else {
		// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Shrink is an attribute now: put s.Shrink(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		where.Style(s.Padding(0, 10)).Style(s.Radius(radiusPill)).Style(s.Shrink(1)).Style(s.MinWidth(0))
	}
	hoverLook(where)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	where.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.06))))
	where.Menu(func(m *ui.Menu) {
		if m.Item("打开其他文件夹…").Shortcut(ui.Cmd, ui.KeyO).Chosen() {
			a.pickWorkspace()
		}
		if !onPhone && m.Item(revealWord()).Chosen() {
			a.plat.ShowInFolder(a.dir)
		}
	})
	where.Children(func() {
		glyph(iconFolder, 15, s.Palette.TextMuted)
		name := ui.Text(filepath.Base(a.dir)).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Shrink(1), s.MinWidth(0)).PassThrough(true)
		if wide {
			// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
			name.Style(s.Grow(1))
		}
	})
}
