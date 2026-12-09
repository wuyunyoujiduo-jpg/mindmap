package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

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
	t := themeNow(c)
	side := ui.Column().Key("map-tree").Style(s.Width(sideWidthNow()), s.NoShrink(true), s.Height(s.Fill), s.BorderColor(hairline(t)), s.BorderWidth(0, 1, 0, 0))
	side.Children(func() {
		a.sideDrawn, a.sideItems = a.sideItems, nil // the keys go by the list drawn
		scrollView().Key("tree-scroll").Style(s.Grow(1)).Children(func() {
			defer wrote(inPlace)
			// The keys on a column in the scroll, which takes the arrows first.
			list := ui.Column().Key("tree-list").Style(s.Padding(0, 8, 12)).Style(s.Gap(0), s.Width(s.Fill)).Label("目录").FocusRing(false) // the row chosen says where the keys are
			focusAs(list, &a.sideFocus, "side")
			a.sideKeys(list)
			list.Children(func() {
				defer wrote(inPlace)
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
					treeHead("quick-head", "快捷访问", nil)
					a.treeQuick = true
					for _, f := range quick {
						path := f.Path
						a.treeRow(0, f.Name, "", path, path == a.path && !a.libOpen, iconMap, a.mapColor(path),
							func() {
								defer wrote(inPlace)
								_ = a.open(path)
								a.sideFocus = "side"
							}, func(m *ui.Menu) { a.mapMenu(m, path) })
					}
					a.treeQuick = false
					sideLine()
				}
				treeHead("tree-head", "目录", func() {
					withMenu(iconButtonInk(iconPlus, "目录新建", "新建导图、文件夹", 26, true, s.Palette.TextMuted), "tree-new", func(m *ui.Menu) {
						m.Item("新建导图").OnClick(func() {
							defer touch()
							a.later(func() { a.newMapIn(a.treeFolder()) })
						})
						m.Item("新建文件夹").OnClick(func() {
							defer touch()
							a.later(func() { a.newFolder(a.treeFolder()) })
						})
					})
				})
				if a.libOpen { // every map, as the cards' 全部
					a.treeRow(0, "全部导图", fmt.Sprint(len(a.files)), "", a.projFolder == "", iconLevels, s.Palette.TextMuted, func() { defer wrote(inPlace); a.projFolder = "" }, nil)
				}
				a.treeFolderRows(a.tree, 0)
			})
		})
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

// The directory's rows (0.116.1, 克制的科技感 as 今天's column has it since
// 0.114): words and figures, no icons. A folder is a thin chevron that
// turns as it opens, a map its color's small square; what is in a folder
// hangs on a hairline from its chevron; the row chosen is the accent's
// tint, a short bar of it at its edge, its words in it. The lavender
// folders, the bold black name on a gray block and the dots of color
// were what the user found not restrained (「感觉不好看 没有克制科技感」).
const (
	treeRowTall = 32 // a row of the directory, and of every left column (sideRowSub)
	treeIndent  = 16 // a level of folders
	treeLead    = 10 // the room of a row's chevron or square
)

// treeLeadX is where the lead of a row of depth d begins; the hairline of
// what hangs from it runs down its middle.
func treeLeadX(depth int) float32 { return 10 + float32(depth)*treeIndent }

// treeRow is a row of the directory: indented by its depth, a chevron or a
// square, a name, a count at its end, lit when it is the one shown.
func (a *app) treeRow(depth int, name, count, path string, on bool, ic icon, col s.Color, click func(), menu func(m *ui.Menu)) ui.Element {
	c := ui.Current()
	t := themeNow(c)
	row := ui.Row().Style(s.Height(treeRowTall), s.Padding(0, 4, 0, treeLeadX(depth)), s.Gap(8), s.Radius(radiusRow), s.Align(s.Center), s.Width(s.Fill), s.Cursor(s.CursorPointer), s.Background(s.Palette.
		Text.Alpha(0))).Label(name)
	hoverLook(row)
	// What the pointer over it shows, it shows by styles (GroupHover): its
	// name read first, its ⋯ in the room of its count and star. The column
	// was made anew as the pointer came and went (0.119.3).
	row.Group()
	if on {
		row.Style(s.Background(chosen(t)))
	} else {
		row.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.04))))
	}
	row.OnClick(func() { // not on a press, which may start dragging it
		if path == "" || a.renaming != path {
			a.later(click)
		}
	})
	if menu != nil {
		contextMenu(row, menu)
	}
	row.Children(func() {
		// What it hangs from: a hairline down from each folder it is in.
		for d := range depth {
			ui.Box().Style(s.Position(s.Absolute), s.Left(treeLeadX(d)+treeLead/2-0.5), s.Top(0), s.Bottom(0), s.Width(1), s.Background(hairline(t))).PassThrough(true)
		}
		if on { // the row chosen: a short bar of the accent at its edge
			ui.Box().Key("bar").Style(s.Position(s.Absolute), s.Left(0), s.Top(treeRowTall/2-7), s.Width(3), s.Height(14), s.Radius(2), s.Background(s.Palette.Accent)).PassThrough(true)
		}
		lead := ui.Box().Style(s.Width(treeLead), s.Height(treeLead), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).PassThrough(true)
		switch ic {
		case iconMap: // a map is told by its color: a small square of it
			lead.Children(func() {
				ui.Box().Style(s.Width(7), s.Height(7), s.Radius(2), s.Background(col)).PassThrough(true)
			})
		case iconFolder:
			open := path != "" && a.folderOpen(path)
			ink := faint(t)
			if on {
				ink = ink2(t)
			}
			lead.Draw(func(p *ui.Painter, r ui.Rect) { treeChevron(p, r, open, ink) })
			if !on { // under the pointer, in ink2 over it
				lead.Children(func() {
					ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(treeLead), s.Height(treeLead), s.Opacity(0), s.GroupHover(s.Opacity(1))).PassThrough(true).
						Draw(func(p *ui.Painter, r ui.Rect) { treeChevron(p, r, open, ink2(t)) })
				})
			}
		default: // 全部导图: every map, a square of none
			lead.Children(func() {
				ui.Box().Style(s.Width(7), s.Height(7), s.Radius(2), s.BorderWidth(1.2), s.BorderColor(faint(t))).PassThrough(true)
			})
		}
		if path != "" && a.renaming == path {
			a.renameInput()
			return
		}
		txt := ui.Text(midEllipsis(name, sideWidthNow()-96-float32(depth)*treeIndent)).Style(s.FontSize(textSmall+0.5), s.Grow(1), s.Shrink(1), s.MinWidth(0), s.SingleLine(true)).PassThrough(true)
		switch {
		case on:
			txt.Style(s.FontWeight(600), s.TextColor(s.Palette.Accent))
		default:
			txt.Style(s.TextColor(ink2(t)), s.GroupHover(s.TextColor(s.Palette.Text))) // read second, until it is chosen or pointed at
		}
		if path != "" && a.starred(path) && !a.treeQuick { // under 快捷访问 the star says nothing
			ui.Text("★").Style(s.FontSize(9.5), s.TextColor(faint(t)), s.Margin(0, 6, 0, 0), awayOnHover(8)).PassThrough(true)
		}
		// Its count as every count of the left column (sideCount); none
		// for a folder that holds nothing. Under the pointer the ⋯ takes
		// its room.
		if count != "" && count != "0" {
			box := ui.Box().Style(s.Margin(0, 4, 0, 0), s.NoShrink(true)).PassThrough(true)
			if menu != nil {
				box.Style(awayOnHover(8))
			}
			box.Children(func() { sideCount(count, on, false) })
		}
		if menu != nil {
			groupMore("目录菜单", path, menu)
		}
	})
	return row
}

// treeChevron draws a folder's chevron in r: to the right shut, down open,
// a thin line as the left column's other marks are.
func treeChevron(p *ui.Painter, r ui.Rect, open bool, ink s.Color) {
	cx, cy, h := r.X+r.W/2, r.Y+r.H/2, float32(2.8)
	path := new(ui.Path).MoveTo(cx-h/2, cy-h).LineTo(cx+h/2, cy).LineTo(cx-h/2, cy+h)
	if open {
		path = new(ui.Path).MoveTo(cx-h, cy-h/2).LineTo(cx, cy+h/2).LineTo(cx+h, cy-h/2)
	}
	p.StrokePath(path, 1.3, ink)
}

// treeHead is the small name of a part of the directory, as sideHead is of
// the left column's, with what keys follow it at its end.
func treeHead(key, text string, keys func()) {
	ui.Row().Key(key).Style(s.Height(32), s.Padding(8, 0, 0, 10), s.Gap(2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		mono(ui.Text(text).Style(s.FontSize(11), s.LetterSpacing(0.9), s.TextColor(s.Palette.TextMuted), s.Grow(1))).PassThrough(true)
		if keys != nil {
			keys()
		}
	})
}

// treeFolderRows shows a folder's folders, each with what it holds when
// open, then its maps, those starred first.
func (a *app) treeFolderRows(f model.Folder, depth int) {
	defer wrote(inPlace)
	for _, sub := range f.Folders {
		path, open := sub.Path, a.folderOpen(sub.Path)
		ic := iconFolder
		row := a.treeRow(depth, sub.Name, fmt.Sprint(len(sub.AllFiles())), path, a.libOpen && a.projFolder == path, ic, s.Palette.TextMuted,
			func() {
				defer wrote(inPlace)
				if a.libOpen && a.projFolder != path { // its cards, and what it holds
					a.projFolder = path
					a.setFolderOpen(path, true)
					return
				}
				a.setFolderOpen(path, !open)
			}, func(m *ui.Menu) { a.folderMenu(m, path) })
		a.dropOnFolder(row, path)
		if a.renaming == path {
			reveal(row, ui.ScrollIntoViewOptions{}) // a folder just made shows, wherever it sorts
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
		row := a.treeRow(depth, file.Name, "", path, path == a.path && !a.libOpen, iconMap, a.mapColor(path),
			func() {
				defer wrote(inPlace)
				_ = a.open(path)
				a.sideFocus = "side" // its keys go to the directory
			}, func(m *ui.Menu) { a.mapMenu(m, path) })
		row.Drag(fileDrag{Path: path})
		if a.treeReveal == path && !a.libOpen { // just opened: seen where it is kept
			reveal(row, ui.ScrollIntoViewOptions{})
			a.treeReveal = ""
		}
		// Another map dropped on a map goes under its center.
		dropped(row, func(d fileDrag) {
			if d.Path != path {
				a.later(func() { a.dropOnMap(path, d) })
			}
		})
		dropLook[fileDrag](row, nil, s.Background(s.Palette.Accent.Alpha(0.15)))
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
	if a.libOpen { // by the cards, the keys are the page's
		return
	}
	list.OnShortcut(0, ui.KeyDown, func() { open(at + 1) })
	list.OnShortcut(0, ui.KeyUp, func() {
		if at < 0 {
			open(len(items) - 1)
			return
		}
		open(at - 1)
	})
	if at < 0 {
		return
	}
	list.OnShortcut(0, ui.KeyEnter, func() {
		defer wrote(inPlace)
		defer touch()
		if items[at] == a.inboxPath() {
			a.tell("收件箱是默认的导图，改了名就不是收件箱了")
			return
		}
		a.renaming, a.renameText = items[at], mapName(items[at])
	})
	del := func() {
		defer wrote(inWindows)
		defer touch()
		if items[at] == a.inboxPath() {
			a.tell("收件箱是兜底的导图，不能删：里面的任务归位后，它就空了")
			return
		}
		if strings.HasSuffix(items[at], model.Ext) { // a map: at once, with 撤销 (trash.go)
			path := items[at]
			a.later(func() { a.deleteMap(path) })
			return
		}
		a.deletePath, a.confirmDelete = items[at], true
	}
	list.OnShortcut(0, ui.KeyBackspace, del)
	list.OnShortcut(ui.Cmd, ui.KeyBackspace, del)
	list.OnShortcut(0, ui.KeyDelete, del)
}

// folderSwitch is the key to the folder the maps are kept in, its name on
// it, and a menu to open another or show it: at the left column's foot
// (wide, the row's width) and at 项目's (a pill beside the sync's line).
func (a *app) folderSwitch(wide bool) {
	where := ui.Row().Key("folder-switch").Style(s.Height(30), s.Gap(8), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Background(s.Palette.
		Text.Alpha(0))).Label("切换文件夹").Tooltip("导图所在的文件夹：" + a.dir)
	if wide {
		where.Style(s.Padding(0, 8)).Style(s.Radius(radiusSmall)).Style(s.Width(s.Fill))
	} else {
		where.Style(s.Padding(0, 10)).Style(s.Radius(radiusPill)).Style(s.Shrink(1)).Style(s.MinWidth(0))
	}
	hoverLook(where)
	where.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.06))))
	withMenu(where, "folder-switch", func(m *ui.Menu) {
		m.Item("打开其他文件夹…").Shortcut(ui.Cmd, ui.KeyO).OnClick(func() {
			defer touch()
			a.pickWorkspace()
		})
		if !onPhone {
			m.Item(revealWord()).OnClick(func() {
				defer wrote(inServices)
				defer touch()
				a.plat.ShowInFolder(a.dir)
			})
		}
	})
	where.Children(func() {
		glyph(iconFolder, 15, s.Palette.TextMuted)
		name := ui.Text(filepath.Base(a.dir)).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Shrink(1), s.MinWidth(0)).PassThrough(true)
		if wide {
			name.Style(s.Grow(1))
		}
	})
}
