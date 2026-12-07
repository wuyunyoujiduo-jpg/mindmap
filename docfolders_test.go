package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// The maps' list has the maps and their folders, not what was collected:
// that is 收集's.
func TestListHasMapsOnly(t *testing.T) {
	a, tt := newTestApp(t)
	dir := filepath.Join(a.dir, "项目资料")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	clip, err := a.addClipText("登录模块的接口说明：用户名密码登录、扫码登录", "手动")
	if err != nil {
		t.Fatal(err)
	}
	a.refreshFiles()
	a.setFolderOpen(dir, true)
	a.showProjects()
	tt.Frame()
	if _, ok := tt.Find("文档 " + clip.Label()); ok || tt.HasText("未归档") {
		t.Fatalf("a document in the maps' list: %q", tt.Texts())
	}
	if !tt.HasText("项目资料") {
		t.Fatalf("no folder: %q", tt.Texts())
	}
	// It is in 收集, as all that is collected.
	a.openList(kindAll, "")
	if hits := a.libHits(); len(hits) != 1 || hits[0].Clip != clip {
		t.Fatalf("收集 has %d", len(hits))
	}
}

// A map dragged onto a folder of the sidebar goes into it.
func TestDragIntoFolder(t *testing.T) {
	a, tt := newTestApp(t)
	dir := filepath.Join(a.dir, "team")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	a.refreshFiles()
	a.showProjects()
	tt.Frame()
	src, ok1 := tt.Find("使用指南")
	dst, ok2 := tt.Find("team")
	if !ok1 || !ok2 {
		t.Fatal("no map or folder")
	}
	tt.Press(ui.Point{X: src.X + 20, Y: src.Y + src.H/2}, 0)
	for i := 1; i <= 10; i++ {
		tt.MoveTo(ui.Point{X: src.X + 20, Y: src.Y + src.H/2 + (dst.Y-src.Y)*float32(i)/10})
	}
	tt.Release(ui.Point{X: dst.X + 20, Y: dst.Y + dst.H/2})
	tt.Frame()
	if filepath.Dir(a.path) != dir {
		t.Fatalf("map at %q", a.path)
	}
}

// A folder is renamed and moved to the trash from its menu: its maps go
// with it, and what pointed at them.
func TestFolderRenameAndDelete(t *testing.T) {
	a, tt := newTestApp(t)
	plat := a.plat.(*fakePlatform)
	dir := filepath.Join(a.dir, "旧项目")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	a.refreshFiles()
	guide := a.path
	a.newMap() // another map, which stays outside the folder
	a.flush()
	if err := a.open(guide); err != nil {
		t.Fatal(err)
	}
	a.moveMap(a.path, dir)
	a.toggleFavorite(a.path)
	a.showProjects()
	tt.Frame()

	// Renamed from the menu: the open map and 快捷访问 follow.
	_, ok := tt.Find("旧项目")
	if !ok {
		t.Fatalf("no folder row: %q", tt.Texts())
	}
	if err := tt.RightClick("旧项目"); err != nil { // its menu
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("重命名"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.renaming != dir {
		t.Fatalf("renaming %q", a.renaming)
	}
	a.renaming = ""
	a.rename(dir, "归档项目")
	to := filepath.Join(a.dir, "归档项目")
	if filepath.Dir(a.path) != to || !slices.Contains(a.cfg.Favorites, a.path) {
		t.Fatalf("after the rename: %q, %v", a.path, a.cfg.Favorites)
	}
	tt.Frame()
	snapshot(t, tt, "folder-row")

	// To the trash, once confirmed: with its map, another one opened.
	if err := tt.RightClick("归档项目"); err != nil { // a right click opens the same menu
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("移到" + trashWord() + "…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.confirmDelete || !tt.HasText("把文件夹「归档项目」移到"+trashWord()+"？") || !tt.HasText("里面的 1 张导图会一起移走，可以在"+trashWord()+"中找回。") {
		t.Fatalf("not asked: %q", tt.Texts())
	}
	snapshot(t, tt, "folder-delete")
	if err := tt.Click("移到" + trashWord()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Contains(plat.trashed, to) {
		t.Fatalf("trashed %v", plat.trashed)
	}
	if len(a.cfg.Favorites) != 0 || a.path == "" || inside(a.path, to) {
		t.Fatalf("left: favorites %v, open %q", a.cfg.Favorites, a.path)
	}
	if slices.ContainsFunc(a.files, func(f model.FileInfo) bool { return inside(f.Path, to) }) {
		t.Fatal("the folder's maps are still listed")
	}
}

// The maps' directory is beside 项目's cards and beside a map opened: a
// click on a map goes to it, a folder shows its cards; it can be put away.
func TestMapTree(t *testing.T) {
	a, tt := newTestApp(t)
	guide := a.path
	dir := filepath.Join(a.dir, "工作")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	a.newMapIn(dir)
	a.flush()
	other := a.path
	a.renaming = ""
	a.refreshFiles()
	a.setFolderOpen(dir, true)
	tt.Frame()
	if !a.treeShown() || !tt.HasText("目录") || a.sideWidth() != sideWidthOf {
		t.Fatalf("no directory beside the map: %q", tt.Texts())
	}
	snapshot(t, tt, "tree-map")
	// One click from a map to another.
	if err := tt.Click(mapName(guide)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.path != guide || a.libOpen {
		t.Fatalf("not at the map clicked: %q", a.path)
	}
	// By the cards, a folder shows its own.
	a.showProjects()
	tt.Frame()
	if err := tt.Click("工作"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.projFolder != dir || !tt.HasText("1 张导图") {
		t.Fatalf("the folder's cards are not shown: %q", a.projFolder)
	}
	snapshot(t, tt, "tree-projects")
	_ = other
	// Put away, the folders are a row of pills again; 今天 has none.
	if err := tt.Click("收起侧栏"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.treeShown() || !a.cfg.HideTree || !tt.HasText("全部") {
		t.Fatal("the directory is not put away")
	}
	a.cfg.HideTree = false
	a.showLibrary()
	a.tasks.open = true
	tt.Frame()
	if a.treeShown() {
		t.Fatal("the directory shows in 今天")
	}
}

// The one bar is in the top row over a map too.
func TestBarOverMap(t *testing.T) {
	a, tt := newTestApp(t)
	if err := tt.Click("记一条随记或任务"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !a.barOpen || !tt.HasText("加粗") {
		t.Fatalf("no bar over the map: %q", tt.Texts())
	}
	tt.Type("画布上记的一句")
	tt.Frame()
	snapshot(t, tt, "bar-over-map")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.barOpen || len(a.lib.Clips) != 1 || a.lib.Clips[0].Text != "画布上记的一句" {
		t.Fatalf("not kept and put away: open %v, clips %d", a.barOpen, len(a.lib.Clips))
	}
}

// TestMapFacesFollowStructure: a map's card shows it laid out as it is,
// a logic chart to one side, an org chart downward, and so on.
func TestMapFacesFollowStructure(t *testing.T) {
	a, tt := newTestApp(t)
	for _, s := range model.Structures {
		f := model.NewFile(s.Label())
		d := f.Sheets[0]
		d.Structure = s
		for i, name := range []string{"目标", "范围说明", "里程碑", "风险", "分工"} {
			n, err := d.AddChild(d.Root.ID, name)
			if err != nil {
				t.Fatal(err)
			}
			for range i % 3 {
				if _, err := d.AddChild(n.ID, "细项"); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := f.Save(filepath.Join(a.dir, model.FileName(s.Label()))); err != nil {
			t.Fatal(err)
		}
	}
	a.refreshFiles()
	a.showProjects()
	tt.Frame()
	tt.Frame()
	for _, s := range model.Structures {
		if !tt.HasText(s.Label()) {
			t.Fatalf("%s is not shown: %q", s.Label(), tt.Texts())
		}
	}
	snapshot(t, tt, "projects-faces")
}

// TestWideProjectsAndWall: in a wide window 项目 has a second column, of
// what goes on in the projects, and 收集's wall more columns; in an
// ordinary one neither.
func TestWideProjectsAndWall(t *testing.T) {
	a, tt := newTestApp(t)
	for _, s := range model.Structures {
		f := model.NewFile(s.Label())
		d := f.Sheets[0]
		d.Structure = s
		for _, name := range []string{"目标", "范围说明", "里程碑"} {
			if _, err := d.AddChild(d.Root.ID, name); err != nil {
				t.Fatal(err)
			}
		}
		if err := f.Save(filepath.Join(a.dir, model.FileName(s.Label()))); err != nil {
			t.Fatal(err)
		}
	}
	a.refreshFiles()
	a.addTask("今天 写周报", nil)
	a.addTask("明天 交报销", nil)
	for i := range 9 {
		if _, err := a.addMemo(fmt.Sprintf("第 %d 条随记，长短不一%s", i, strings.Repeat("，再多写一点", i%4)), "手动"); err != nil {
			t.Fatal(err)
		}
	}
	a.showProjects()
	tt.Frame()
	if tt.HasText("接下来的任务") {
		t.Fatal("the rail shows in an ordinary window")
	}
	tt.Resize(2000, 1000)
	tt.Frame()
	tt.Frame()
	for _, want := range []string{"接下来的任务", "最近在做", "任务 写周报"} {
		if !tt.HasText(want) {
			t.Fatalf("no %q in a wide window: %q", want, tt.Texts())
		}
	}
	snapshot(t, tt, "projects-wide")
	a.openList(kindAll, "")
	tt.Frame()
	tt.Frame()
	first, _ := tt.Find("资料 " + a.lib.Clips[0].Label())
	if first.W > 420 {
		t.Fatalf("a card of the wall is stretched: %v wide", first.W)
	}
	snapshot(t, tt, "library-wide")
}

// TestInboxStaysTheInbox: the inbox is the map of its name at the top of
// the folder, where what has no place goes: it is neither renamed, put in
// a folder nor deleted, and its menu says what it is.
func TestInboxStaysTheInbox(t *testing.T) {
	a, tt := newTestApp(t)
	a.addTask("买墨水", nil)
	dir := filepath.Join(a.dir, "杂")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	a.refreshFiles()
	a.showProjects()
	tt.Frame()
	if err := tt.RightClick(inboxName); err != nil {
		t.Fatal(err)
	}
	menu := strings.Join(tt.Menu(), "|")
	if strings.Contains(menu, "重命名") || strings.Contains(menu, "移动到") || !strings.Contains(menu, "默认的收件箱") {
		t.Fatalf("the inbox's menu: %q", menu)
	}
	if strings.Contains(menu, "移到"+trashWord()) {
		t.Fatalf("the inbox can be deleted: %q", menu)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	// Nor by the delete key in the directory, where it is chosen.
	if err := tt.Click(inboxName); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if a.confirmDelete || !strings.Contains(a.notice, "兜底") {
		t.Fatalf("the delete key: asked %v, told %q", a.confirmDelete, a.notice)
	}
	a.deleteMap(a.inboxPath())
	a.rename(a.inboxPath(), "杂事")
	a.moveMap(a.inboxPath(), dir)
	if _, err := os.Stat(a.inboxPath()); err != nil {
		t.Fatalf("the inbox went: %v", err)
	}
	if !strings.Contains(a.notice, "收件箱") {
		t.Fatalf("not told why: %q", a.notice)
	}
}

// 项目's cards are the map changed last first, starred or not, whichever
// folder it is in.
func TestProjectsByLastChange(t *testing.T) {
	a, _ := newTestApp(t)
	sub := filepath.Join(a.dir, "子文件夹")
	os.MkdirAll(sub, 0o755)
	old := filepath.Join(a.dir, model.FileName("旧的"))
	fresh := filepath.Join(sub, model.FileName("新改的"))
	for i, p := range []string{old, fresh} {
		if err := model.NewFile(mapName(p)).Save(p); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(time.Duration(i+1) * time.Hour) // after the guide map, written now
		os.Chtimes(p, at, at)
	}
	a.cfg.Favorites = append(a.cfg.Favorites, old) // starred, and older: after
	a.refreshFiles()
	var names []string
	for _, f := range a.projectFiles(a.tree) {
		names = append(names, mapName(f.Path))
	}
	if len(names) < 2 || names[0] != "新改的" || slices.Index(names, "旧的") < slices.Index(names, "新改的") {
		t.Fatalf("the map changed last is not first: %v", names)
	}
}
