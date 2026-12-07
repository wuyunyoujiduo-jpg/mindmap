package main

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// A map opens in a window of its own from its menu in the directory.
func TestMapWindowFromMenu(t *testing.T) {
	a, tt := newTestApp(t)
	guide := a.path
	a.newMap()
	tt.Key(0, ui.KeyEscape)
	a.showProjects()
	a.cfg.HideTree = false
	tt.Frame()
	if err := tt.RightClick(mapName(guide)); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("在新窗口打开"); err != nil {
		t.Fatalf("%v; menu %q", err, tt.Menu())
	}
	fp := a.plat.(*fakePlatform)
	if len(fp.mapWindows) != 1 || fp.mapWindows[0] != guide {
		t.Fatalf("opened %q", fp.mapWindows)
	}
}

// A map's own window: its map alone, its settings never written, a place
// asked for shown in the main window, and what the other window wrote
// taken quietly.
func TestMapWindow(t *testing.T) {
	a, _ := newTestApp(t)
	guide := a.path
	a.newMap()
	a.flush()

	b := mapWindowFor(a, &fakePlatform{}, guide)
	if !b.second || b.main != a || b.path != guide || b.doc == nil {
		t.Fatalf("second %v, path %q", b.second, b.path)
	}
	b.noMotion = true
	bt := anotherTester(b.view, 1100, 760)
	snapshot(t, bt, "map-window")

	// Its settings are not written.
	b.cfg.Ground = "test-ground"
	b.cfg.save()
	if raw, err := os.ReadFile(configPath()); err == nil {
		var c config
		_ = json.Unmarshal(raw, &c)
		if c.Ground == "test-ground" {
			t.Fatal("the second window wrote the settings")
		}
	}
	if a.cfg.readOnly {
		t.Fatal("the main window's settings were made read-only")
	}

	// A place asked for shows in the main window; the map stays here.
	b.goCollect()
	bt.Frame()
	if b.libOpen || b.path != guide {
		t.Fatalf("second window left its map: lib %v, path %q", b.libOpen, b.path)
	}
	if !a.libOpen || a.place() != placeCollect {
		t.Fatalf("收集 not shown in the main window: lib %v place %d tasks %v proj %v", a.libOpen, a.place(), a.tasks.open, a.projOpen)
	}

	// The main window opens the same map and changes it: the second takes
	// it as it is, without telling.
	a.libOpen = false
	if err := a.open(guide); err != nil {
		t.Fatal(err)
	}
	a.mutate("", func() { a.doc.Root.Title = "两个窗口" })
	a.flush()
	if !byWindow(guide) {
		t.Fatal("what the window wrote not known as the app's")
	}
	b.checked = b.checked.Add(-time.Hour)
	bt.Frame()
	if b.doc.Root.Title != "两个窗口" {
		t.Fatalf("second window shows %q", b.doc.Root.Title)
	}
	if b.conflict {
		t.Fatal("a conflict asked")
	}
}
