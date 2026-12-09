package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// fileDrag is the value a map's row carries while dragged: onto a folder,
// another map, or a topic of the canvas.
type fileDrag struct {
	Path string // the map's
}

func (a *app) pickWorkspace() {
	defer wrote(inServices)
	a.plat.PickFolder(func(dir string) {
		if dir != "" {
			a.flush()
			a.openDir(dir)
			a.cfg.save()
			if len(a.files) > 0 {
				_ = a.open(a.files[0].Path)
			}
		}
	})
}

// groupMore is the "···" of a row of a list, or of a card, shown while
// the pointer is on it: its menu, which a right click opens too; key is
// the row's. The row is a group (Element.Group), and the ⋯ shows by a
// style of its own (GroupHover), the row not made anew, as MyGo 1.0 has a
// row's actions show; at rest it takes no room, and its menu, if open,
// stays.
func groupMore(label, key string, menu func(m *ui.Menu)) {
	more := iconButton(iconMore, label, "重命名、移动、删除…", 22, true)
	more.Style(s.Width(0), s.Opacity(0), s.GroupHover(s.Width(22), s.Opacity(1)))
	withMenu(more, "row-more:"+key, menu)
}

// awayOnHover is what a group's row shows at rest and gives up its room
// for as the row is pointed at, to its ⋯ (groupMore): the row's gap
// before it taken back with it.
func awayOnHover(gap float32) s.Attr {
	return s.GroupHover(s.Width(0), s.Opacity(0), s.Margin(0, 0, 0, -gap))
}

// trashWord is where what is deleted goes, by the name the system has for
// it, as revealWord: 废纸篓 is the Mac's alone, and Windows' is 回收站.
func trashWord() string { return trashOn(runtime.GOOS) }

func trashOn(goos string) string {
	if goos == "darwin" {
		return "废纸篓"
	}
	return "回收站"
}

// folderMenu is what can be done with a folder of the list.
func (a *app) folderMenu(m *ui.Menu, path string) {
	m.Item("在此新建导图").OnClick(func() {
		defer touch()
		a.later(func() { a.newMapIn(path) })
	})
	m.Item("新建子文件夹").OnClick(func() {
		defer touch()
		a.later(func() { a.newFolder(path) })
	})
	m.Separator()
	m.Item("重命名").OnClick(func() {
		defer wrote(inPlace)
		defer touch()
		a.renaming, a.renameText = path, filepath.Base(path)
	})
	if !onPhone {
		m.Item(revealWord()).OnClick(func() {
			defer wrote(inServices)
			defer touch()
			a.plat.ShowInFolder(path)
		})
	}
	m.Separator()
	m.Item("移到" + trashWord() + "…").OnClick(func() {
		defer wrote(inWindows)
		defer touch()
		a.deletePath, a.confirmDelete = path, true
	})
}

// mapsIn are the maps of a folder and of those in it.
func (a *app) mapsIn(dir string) []model.FileInfo {
	var out []model.FileInfo
	for _, f := range a.files {
		if inside(f.Path, dir) {
			out = append(out, f)
		}
	}
	return out
}

// deleteFolder moves a folder, with the maps in it, to the trash.
func (a *app) deleteFolder(dir string) {
	defer wrote(inServices | inCfg | inMap)
	if dir == "" || dir == a.dir || !inside(dir, a.dir) {
		return
	}
	a.flush()
	maps := a.mapsIn(dir)
	if err := a.plat.Trash(dir); err != nil {
		a.saveErr = err.Error()
		return
	}
	for _, f := range maps {
		a.removeMapMeta(f.Path)
		a.dropDiasOf(f.Path)
	}
	gone := func(p string) bool { return inside(p, dir) }
	a.cfg.Favorites = slices.DeleteFunc(a.cfg.Favorites, gone)
	a.cfg.OpenFolders = slices.DeleteFunc(a.cfg.OpenFolders, gone)
	a.cfg.save()
	a.refreshFiles()
	if a.path != "" && inside(a.path, dir) {
		a.path, a.file, a.doc, a.dirty = "", nil, nil, false
		if len(a.files) > 0 {
			_ = a.open(a.files[0].Path)
		}
	}
	a.tell("已把文件夹「" + filepath.Base(dir) + "」移到" + trashWord())
}

// mapMenu is what can be done with a map of the list.
func (a *app) mapMenu(m *ui.Menu, path string) {
	if path == a.inboxPath() {
		// The inbox is the map of that name at the top of the folder: under
		// another name or in a folder it is a map as any other, and the next
		// task with no place makes a new one. So its menu says what it is and
		// offers neither: the user asked whether it could be renamed at all.
		// Nor is it put in the trash: it is where what has no place goes,
		// and is to be there always (the user, 0.96.6).
		m.Item("默认的收件箱：没说放哪的任务先到这里").Disabled(true)
		m.Separator()
		if !onPhone {
			m.Item(revealWord()).OnClick(func() {
				defer wrote(inServices)
				defer touch()
				a.plat.ShowInFolder(path)
			})
		}
		return
	}
	if !onPhone && path != a.path {
		m.Item("在新窗口打开").OnClick(func() {
			defer touch()
			a.later(func() { defer wrote(inServices); a.plat.OpenMapWindow(path) })
		})
	}
	label := "加星标（排在前面）"
	if a.starred(path) {
		label = "取消星标"
	}
	m.Item(label).OnClick(func() {
		defer touch()
		a.toggleFavorite(path)
	})
	m.Item("重命名").OnClick(func() {
		defer wrote(inPlace)
		defer touch()
		a.renaming, a.renameText = path, mapName(path)
	})
	m.Submenu("移动到", func(m *ui.Menu) {
		for _, dir := range a.tree.FolderPaths() {
			name := filepath.Base(dir)
			if dir != a.dir {
				rel, _ := filepath.Rel(a.dir, dir)
				name = strings.ReplaceAll(rel, string(filepath.Separator), " / ")
			}
			m.Item(name).Disabled(dir == filepath.Dir(path)).OnClick(func() {
				defer touch()
				to := dir
				a.later(func() { a.moveMap(path, to) })
			})
		}
	})
	m.Separator()
	if !onPhone {
		m.Item(revealWord()).OnClick(func() {
			defer wrote(inServices)
			defer touch()
			a.plat.ShowInFolder(path)
		})
	}
	m.Item("移到" + trashWord()).OnClick(func() {
		defer touch()
		a.later(func() { a.deleteMap(path) }) // at once, with 撤销 (trash.go)
	})
}

// renameInput edits the name of the map or folder being renamed.
func (a *app) renameInput() {
	defer wrote(inPlace)
	in := textInputBase(&a.renameText).Key("rename").Style(s.FontSize(13), s.Grow(1)).AutoFocus()
	done := func() {
		defer wrote(inPlace)
		if a.renaming == "" {
			return // ended already
		}
		path, name := a.renaming, a.renameText
		a.renaming = ""
		a.rename(path, name)
	}
	fieldEnds(in, func() { defer wrote(inPlace); a.renaming = "" }, done, done)
}

// rename renames a map file, or a folder, keeping what refers to it.
func (a *app) rename(path, name string) {
	defer wrote(inMap)
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	to := filepath.Join(filepath.Dir(path), name)
	if strings.HasSuffix(path, model.Ext) {
		to = filepath.Join(filepath.Dir(path), model.FileName(name))
	}
	if to == path {
		return
	}
	if path == a.inboxPath() {
		a.tell("收件箱是默认的导图，改了名就不是收件箱了")
		return
	}
	if _, err := os.Stat(to); err == nil {
		a.saveErr = "已有同名的「" + name + "」"
		return
	}
	a.flush()
	if err := os.Rename(path, to); err != nil {
		a.saveErr = err.Error()
		return
	}
	if strings.HasSuffix(path, model.Ext) {
		model.MoveAssets(path, to) // its pictures go with it
	}
	a.moved(path, to)
}

// moveMap moves a map file into the folder dir.
func (a *app) moveMap(path, dir string) {
	defer wrote(inMap)
	if filepath.Dir(path) == dir {
		return
	}
	if path == a.inboxPath() {
		a.tell("收件箱是默认的导图，留在最外面：放进文件夹就不是收件箱了")
		return
	}
	if path == a.path {
		a.flush()
	}
	to, err := model.MoveFile(path, dir)
	if err != nil {
		a.saveErr = err.Error()
		return
	}
	a.setFolderOpen(dir, true)
	a.moved(path, to)
}

// moved follows a file or folder from one path to another: the open map,
// the favorites and the config.
func (a *app) moved(from, to string) {
	defer wrote(inMaps)
	follow := func(p string) string {
		if p == from {
			return to
		}
		if rel, err := filepath.Rel(from, p); err == nil && inside(p, from) {
			return filepath.Join(to, rel)
		}
		return p
	}
	for _, f := range a.files { // the versions of the maps follow them
		if to := follow(f.Path); to != f.Path {
			a.versions.Rename(f.Path, to)
		}
	}
	a.moveMapMetas(follow) // and their analyses
	a.moveDias(follow)     // and what was drawn of their topics
	a.renames = append(a.renames, follow)
	a.followed(follow)
	a.refreshFiles()
}

// pathAt is a map's path as it was when kept, and where it is now
// (now): a 撤销 kept on a toast followed no rename, and did nothing once
// a new map was named after its topic, or a canvas's deletion or move
// named it after another.
type pathAt struct {
	path  string
	since int // how many renames there were then (app.renames)
}

func (a *app) pathHere() pathAt { return pathAt{a.path, len(a.renames)} }

func (p pathAt) now(a *app) string {
	path := p.path
	for _, follow := range a.renames[min(p.since, len(a.renames)):] {
		path = follow(path)
	}
	return path
}

// pathFollowers are told, with the way from a path of before to where it
// is now, when a map or a folder was renamed or moved: what keeps a
// map's path follows it there (the tasks' page: the project and the task
// chosen, which stayed at the old path, the page empty after a rename).
var pathFollowers []func(a *app, follow func(string) string)

// followed follows what this computer keeps by the maps' and folders'
// paths to where they are now: the open map, how the maps were left, the
// favorites, the maps opened last, the folders shown open, the folders
// of the maps' code, and what else keeps a path (pathFollowers).
func (a *app) followed(follow func(string) string) {
	defer wrote(inCfg | inMap | inLib | inSync)
	was := a.path
	a.path = follow(a.path)
	a.renameViews(follow)
	// Only when it is the open map that moved: taken whenever anything
	// was renamed, a change the same sync had brought to the open map
	// counted as read, was never loaded, and the next save wrote over it.
	if a.path != "" && a.path != was {
		a.modTime = modTime(a.path)
	}
	for _, list := range [][]string{a.cfg.Favorites, a.cfg.Recent, a.cfg.OpenFolders} {
		for i, p := range list {
			list[i] = follow(p)
		}
	}
	if len(a.cfg.Projects) > 0 {
		projects := map[string]string{}
		for p, dir := range a.cfg.Projects {
			projects[follow(p)] = dir
		}
		a.cfg.Projects = projects
	}
	for _, m := range a.merges {
		m.path = follow(m.path)
	}
	if len(a.merges) > 0 {
		a.saveMerges()
	}
	for _, fn := range pathFollowers {
		fn(a, follow)
	}
	a.cfg.File = a.path
	a.cfg.save()
}

// newFolder creates a folder in dir and starts renaming it.
func (a *app) newFolder(dir string) {
	defer wrote(inPlace)
	name := "新建文件夹"
	for i := 2; ; i++ {
		if _, err := os.Stat(filepath.Join(dir, name)); errors.Is(err, os.ErrNotExist) {
			break
		}
		name = fmt.Sprintf("新建文件夹 %d", i)
	}
	path := filepath.Join(dir, name)
	if err := os.Mkdir(path, 0o755); err != nil {
		a.showShotAlert("没有新建文件夹", "在「"+dir+"」里新建「"+name+"」失败：\n"+err.Error(), false)
		return
	}
	a.setFolderOpen(dir, true)
	a.refreshFiles()
	a.renaming, a.renameText = path, name
	a.tell("已新建文件夹「" + name + "」，给它起个名字")
}

// toggleFavorite stars a map, or takes its star off: those starred come
// first, in their folder and where maps are switched.
func (a *app) toggleFavorite(path string) {
	defer wrote(inCfg)
	if i := slices.Index(a.cfg.Favorites, path); i >= 0 {
		a.cfg.Favorites = slices.Delete(a.cfg.Favorites, i, i+1)
	} else {
		a.cfg.Favorites = append(a.cfg.Favorites, path)
	}
	a.cfg.save()
}

// starred tells whether a map is starred.
func (a *app) starred(path string) bool { return slices.Contains(a.cfg.Favorites, path) }

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// tagList is the section of the tags, shared by all maps: a row each with
// how many nodes of the open map carry it. Choosing one highlights its
// nodes and filters the tasks; its context menu renames, recolors and
// deletes it. Past a few tags, a field filters the list.
func (a *app) tagList() {
	tags := a.allTags()
	counts := map[string]int{}
	a.file.Walk(func(n *model.Node) {
		for _, tag := range n.Tags {
			counts[tag]++
		}
	})
	title := "本导图标签"
	if len(tags) > 0 {
		title = fmt.Sprintf("本导图标签 %d", len(tags))
	}
	section(iconTag, title, nil, func() {
		defer wrote(inPlace)
		if len(tags) > 8 {
			textInput(&a.tagQuery).Placeholder("筛选标签").Key("tag-query").Style(s.Margin(2, 6, 4))
		}
		if a.tagFilter != "" {
			ui.Link("清除筛选：#"+a.tagFilter, "").Style(s.FontSize(12)).Style(s.Margin(0, 12, 4)).OnClick(func() {
				defer wrote(inPlace)
				defer touch()
				a.tagFilter = ""
			})
		}
		for _, tag := range filterTags(tags, a.tagQuery) {
			a.tagRow(tag, counts[tag])
		}
		if a.tagAdding {
			in := textInput(&a.tagNew).Placeholder("标签名").Key("tag-new").AutoFocus().Style(s.Margin(2, 6, 4))
			fieldEnds(in, func() { defer wrote(inPlace); a.tagAdding, a.tagNew = false, "" }, func() {
				defer wrote(inPlace)
				a.addTag(a.tagNew)
				a.tagNew = "" // stays open for the next
			}, func() {
				defer wrote(inPlace)
				if a.tagAdding {
					a.addTag(a.tagNew)
					a.tagAdding, a.tagNew = false, ""
				}
			})
		} else {
			ui.Link("＋ 新建标签", "").Style(s.FontSize(12)).Style(s.Margin(2, 12, 4)).OnClick(func() {
				defer wrote(inPlace)
				defer touch()
				a.tagAdding = true
			})
		}
		if len(tags) == 0 {
			ui.Text("标签在所有导图间共用。选中主题后，在它的面板或菜单里打标签，也可以在标题里写 #。").
				Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Margin(2, 12))
		}
	})
}

func (a *app) tagRow(tag string, count int) {
	defer wrote(inPlace)
	if a.tagRenaming == tag {
		in := textInput(&a.tagRenameText).Key("tag-rename").AutoFocus().Style(s.Margin(2, 6))
		done := func() {
			defer wrote(inPlace)
			if a.tagRenaming != tag {
				return // ended already
			}
			to := a.tagRenameText
			a.tagRenaming = ""
			a.renameTag(tag, to)
		}
		fieldEnds(in, func() { defer wrote(inPlace); a.tagRenaming = "" }, done, done)
		return
	}
	active := a.tagFilter == tag
	row := ui.Row().Style(s.Padding(4, 8, 4, 12), s.Gap(8), s.Radius(radiusSmall), s.Align(s.Center), s.Cursor(s.CursorPointer)).Label("筛选标签 " + tag).Tooltip("只看带这个标签的主题")
	if active {
		row.Style(s.Background(tagColor(tag).Alpha(0.18)))
	} else {
		row.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.06))))
	}
	row.OnClick(func() {
		defer wrote(inPlace)
		defer touch()
		if active {
			a.tagFilter = ""
		} else {
			a.tagFilter = tag
		}
	})
	// What can be done with a tag is one menu, under the ⋯ the pointer
	// shows at its row's end and under the pointer's other key: that key
	// alone was the way to it, and a tip said so.
	menu := func(m *ui.Menu) {
		m.Item("重命名").OnClick(func() {
			defer wrote(inPlace)
			defer touch()
			a.tagRenaming, a.tagRenameText = tag, tag
		})
		m.Submenu("颜色", func(m *ui.Menu) {
			cur := ""
			if i := a.libraryIndex(tag); i >= 0 {
				cur = a.cfg.Tags[i].Color
			}
			m.Item("自动").Checked(cur == "").OnClick(func() {
				defer touch()
				a.setTagColor(tag, "")
			})
			for _, col := range tagColorChoices {
				m.Item(col.name).Checked(cur == col.hex).OnClick(func() {
					defer touch()
					a.setTagColor(tag, col.hex)
				})
			}
		})
		m.Separator()
		m.Item("删除（从所有导图的主题上移除）").OnClick(func() {
			defer touch()
			a.later(func() { a.deleteTag(tag) })
		})
	}
	contextMenu(row, menu)
	row.Group() // under the pointer, by styles (GroupHover): the column was made anew as it came
	row.Children(func() {
		ui.Box().Style(s.Width(8), s.Height(8)).Style(s.Radius(999), s.Background(tagColor(tag)))
		text := ui.Text(tag).Style(s.FontSize(13), s.Grow(1), s.SingleLine(true))
		if active {
			text.Style(s.FontWeight(s.Bold))
		}
		// Under the pointer its count gives way to the ⋯, which lies over
		// the row's end and takes no room of it: the row is as it was.
		if count > 0 {
			ui.Text(fmt.Sprint(count)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.GroupHover(s.Opacity(0)))
		}
		ui.Box().Key("more").Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Right(2), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			more := iconButton(iconMore, "标签菜单 "+tag, "重命名、改颜色、删除…", 22, true)
			more.Style(s.Opacity(0), s.GroupHover(s.Opacity(1))) // its menu, if open, stays
			withMenu(more, "tag-menu:"+tag, menu)
		})
	})
}

// filterTags returns the tags containing query, ignoring case.
func filterTags(tags []string, query string) []string {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return tags
	}
	var out []string
	for _, tag := range tags {
		if strings.Contains(strings.ToLower(tag), q) {
			out = append(out, tag)
		}
	}
	return out
}

// sideTile is a row's icon in the maps' list, of the rail's family: thin
// lines in the muted ink. A map's carries a dot of the map's color, the
// one place its color shows there.
func sideTile(ic icon, col s.Color) {
	ui.Box().Style(s.Width(18), s.Height(18)).Style(s.NoShrink(true)).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
		switch ic {
		case iconMap:
			drawRailMap(p, r, 17, s.Palette.TextMuted)
			p.FillPath(new(ui.Path).Circle(r.X+r.W*0.29, r.Y+r.H/2, 2.6), col) // its topic, in its color
		default:
			drawIcon(p, r, 15, ic, s.Palette.TextMuted)
		}
	})
}

// folderOpen tells whether a folder of the sidebar is shown open: those
// opened, as the config keeps them through restarts and updates; others
// are closed.
func (a *app) folderOpen(path string) bool { return slices.Contains(a.cfg.OpenFolders, path) }

// setFolderOpen opens or closes a folder of the sidebar, as kept.
func (a *app) setFolderOpen(path string, open bool) {
	defer wrote(inCfg)
	if a.folderOpen(path) == open {
		return
	}
	if open {
		a.cfg.OpenFolders = append(a.cfg.OpenFolders, path)
	} else {
		a.cfg.OpenFolders = slices.DeleteFunc(a.cfg.OpenFolders, func(p string) bool { return p == path })
	}
	a.cfg.save()
}
