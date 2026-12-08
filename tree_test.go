package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// treeTestApp is an app whose directory holds a folder 工作, open, of
// three maps.
func treeTestApp(t *testing.T) (*app, *tester) {
	a, tt := newTestApp(t)
	work := filepath.Join(a.dir, "工作")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"甲", "乙", "丙"} {
		if err := model.NewFile(n).Save(filepath.Join(work, n+model.Ext)); err != nil {
			t.Fatal(err)
		}
	}
	a.refreshFiles()
	a.setFolderOpen(work, true)
	a.showProjects()
	tt.Frame()
	tt.Frame()
	return a, tt
}

// rowKeysShown counts the directory's ⋯ that show.
func rowKeysShown(tt *tester) int {
	n := 0
	for _, x := range tt.AccessAll() {
		if x.Name == "目录菜单" && x.Bounds.W > 1 {
			n++
		}
	}
	return n
}

// A row's ⋯ shows while the pointer is on it, and goes when it leaves,
// though the views were made anew meanwhile: a leave that came while a
// redraw was asked and not made was dropped, and rows stayed lit, their
// ⋯ shown, one after another as the pointer went down the directory.
func TestTreeRowLeftAsMadeAnew(t *testing.T) {
	_, tt := treeTestApp(t)
	over := func(name string) {
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("no %s: %q", name, tt.Texts())
		}
		tt.MoveTo(ui.Point{X: r.X + 2, Y: r.Y + r.H/2})
		tt.Frame()
	}
	away := ui.Point{X: 900, Y: 500}
	for _, name := range []string{"甲", "乙", "丙"} {
		over(name)
		if n := rowKeysShown(tt); n != 1 {
			t.Fatalf("over %s: %d ⋯ shown", name, n)
		}
		redraw.Update(func(n int) int { return n + 1 }) // a redraw asked, not yet made
		tt.MoveTo(away)                                 // and the pointer gone meanwhile
		tt.Frame()
		tt.Advance(350 * time.Millisecond)
		tt.Frame()
		if n := rowKeysShown(tt); n != 0 {
			t.Fatalf("left %s: %d ⋯ still shown", name, n)
		}
	}
	// Still on it as it is made anew, its ⋯ stays.
	over("乙")
	for range 3 {
		redrawNow()
		tt.Frame()
		tt.Advance(350 * time.Millisecond)
		tt.Frame()
	}
	if n := rowKeysShown(tt); n != 1 {
		t.Fatalf("still on 乙: %d ⋯ shown", n)
	}
}

// The directory as the user's (0.116.1's look): folders in folders, a
// map starred, a folder chosen among the cards, a map open.
func TestTreeLook(t *testing.T) {
	a, tt := newTestApp(t)
	maps := map[string][]string{
		"AI":            {"AI", "hert"},
		"AI故事":          {"故事一"},
		"zhoupu":        {"周报"},
		"zhoupu/ergora": {"ergora", "ergora上手指南", "ergora上线", "个人助手"},
		"zhoupu/team":   {"团队"},
		"zhoupu/迭代":     {"迭代一", "迭代二"},
		"minigame":      {"小游戏"},
	}
	for dir, names := range maps {
		at := filepath.Join(a.dir, filepath.FromSlash(dir))
		if err := os.MkdirAll(at, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, n := range names {
			if err := model.NewFile(n).Save(filepath.Join(at, n+model.Ext)); err != nil {
				t.Fatal(err)
			}
		}
	}
	a.refreshFiles()
	for _, dir := range []string{"AI", "zhoupu", "zhoupu/ergora"} {
		a.setFolderOpen(filepath.Join(a.dir, filepath.FromSlash(dir)), true)
	}
	a.toggleFavorite(filepath.Join(a.dir, "AI", "AI"+model.Ext))
	a.showProjects()
	a.projFolder = filepath.Join(a.dir, "AI")
	tt.Frame()
	tt.Frame()
	snapshot(t, tt, "tree-folder-chosen")
	if err := a.open(filepath.Join(a.dir, "zhoupu", "ergora", "ergora"+model.Ext)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	snapshot(t, tt, "tree-map-open")
	tt.SetDark(true) // and as the window turns dark, made anew by it (themeNow)
	tt.Frame()
	tt.Frame()
	snapshot(t, tt, "tree-dark")
	for _, want := range []string{"快捷访问", "ergora上手指南", "个人助手", "hert"} {
		if !tt.HasText(want) {
			t.Fatalf("no %s: %q", want, tt.Texts())
		}
	}
}
