package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/ghsync"
	"golang.org/x/net/webdav"
)

// A move of the sync from WebDAV to OSS (0.118.4): the choice only shows
// OSS's fields; the move is asked for and confirmed; WebDAV is synced
// first and locked, and OSS made this device's copy. The other device,
// on WebDAV still, stops and is told where to; it merges into OSS.
func TestSyncSwitch(t *testing.T) {
	a, tt := newTestApp(t)
	dav := httptest.NewServer(http.StripPrefix("/dav", &webdav.Handler{FileSystem: webdav.NewMemFS(), LockSystem: webdav.NewMemLS()}))
	defer dav.Close()
	oss := httptest.NewServer(http.StripPrefix("/dav", &webdav.Handler{FileSystem: webdav.NewMemFS(), LockSystem: webdav.NewMemLS()}))
	defer oss.Close()
	// OSS is a second WebDAV folder here, under OSS's name and address.
	store := func(cfg ghsync.Config) ghsync.Config {
		if strings.HasPrefix(cfg.Repo, "oss:") {
			cfg.Store = ghsync.WebDAV(oss.URL+"/dav/MyMind", "u", "p", nil)
		}
		return cfg
	}
	var runs []ghsync.Config
	a.syncRun = func(ctx context.Context, dir string, cfg ghsync.Config, progress func(string)) (ghsync.Result, error) {
		runs = append(runs, cfg)
		return ghsync.Sync(ctx, dir, store(cfg), progress)
	}
	a.syncPeek = func(ctx context.Context, dir string, cfg ghsync.Config) (ghsync.Look, error) {
		return ghsync.Peek(ctx, dir, store(cfg))
	}
	wait := func(busy func() bool) {
		t.Helper()
		for i := 0; i < 300 && busy(); i++ {
			time.Sleep(10 * time.Millisecond)
			tt.Frame()
		}
		if busy() {
			t.Fatal("still going")
		}
		tt.Frame()
	}
	a.cfg.SyncKind, a.cfg.SyncDAV, a.cfg.SyncDAVUser, a.cfg.SyncDAVPassword = syncDAV, dav.URL+"/dav/MyMind", "u", "p"
	other := t.TempDir() // the other device, on WebDAV
	otherCfg := ghsync.Config{Repo: "webdav:" + dav.URL + "/dav/MyMind", Store: ghsync.WebDAV(dav.URL+"/dav/MyMind", "u", "p", nil), State: filepath.Join(t.TempDir(), "s.json")}
	a.syncNow()
	wait(func() bool { return a.syncBusy })
	if _, err := ghsync.Sync(context.Background(), other, otherCfg, nil); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(other, "另一台.mindmap.json"), []byte(`{"sheets":[{"id":"s","title":"另一台","root":{"id":"r","title":"另一台"}}]}`), 0o644)
	if _, err := ghsync.Sync(context.Background(), other, otherCfg, nil); err != nil {
		t.Fatal(err)
	}
	// OSS holds a map of an earlier try, which this device has not.
	earlier := t.TempDir()
	os.WriteFile(filepath.Join(earlier, "旧的.mindmap.json"), []byte(`{}`), 0o644)
	if _, err := ghsync.Sync(context.Background(), earlier, store(ghsync.Config{Repo: "oss:b.oss-cn-hangzhou.aliyuncs.com/MyMind", State: filepath.Join(t.TempDir(), "s.json")}), nil); err != nil {
		t.Fatal(err)
	}
	a.cfg.SyncOSS, a.cfg.SyncOSSKey, a.cfg.SyncOSSSecret = "b.oss-cn-hangzhou.aliyuncs.com/MyMind", "LTAI5tTest", "secret"

	a.openSyncSettings()
	tt.Frame()
	if err := tt.Click("同步存放在 阿里云 OSS"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if a.cfg.SyncKind != syncDAV || !tt.HasText("AccessKey Secret") || !tt.HasText("换到阿里云 OSS") || tt.HasText("立即同步") {
		t.Fatalf("a choice moved the sync, or did not show OSS: %q %q", a.cfg.SyncKind, tt.Texts())
	}
	snapshot(t, tt, "settings-sync-switch")
	if err := tt.Click("换过去…"); err != nil {
		t.Fatal(err)
	}
	wait(func() bool { return a.syncSwitch.peeking })
	if !tt.HasText("换到阿里云 OSS？") || !tt.HasText("阿里云 OSS 上已有 1 张导图、0 个其他文件，上次是") || !tt.HasText("其中 1 个这台没有，会从同步里拿掉") {
		t.Fatalf("the window: %q", tt.Texts())
	}
	snapshot(t, tt, "sync-switch-ask")
	if err := tt.Click("换过去"); err != nil {
		t.Fatal(err)
	}
	wait(func() bool { return a.syncSwitch.step > 0 })
	if a.syncSwitch.open || a.cfg.SyncKind != syncOSS || a.cfg.SyncMoving != "" || a.syncErr != "" {
		t.Fatalf("not moved: %+v kind %q moving %q err %q", a.syncSwitch, a.cfg.SyncKind, a.cfg.SyncMoving, a.syncErr)
	}
	if _, err := os.Stat(filepath.Join(a.dir, "另一台.mindmap.json")); err != nil {
		t.Fatal("the old place was not synced first")
	}
	if _, err := os.Stat(filepath.Join(a.dir, "旧的.mindmap.json")); err == nil {
		t.Fatal("OSS's map of before came down: this device was not the latest")
	}
	last := runs[len(runs)-1]
	if !last.Replace || !last.Switching || runs[len(runs)-2].Lock == nil || runs[len(runs)-2].Lock.To != ghsync.OSSName {
		t.Fatalf("the rounds: %+v", runs[len(runs)-2:])
	}
	if strings.Contains(runs[len(runs)-2].Lock.Where, "secret") || runs[len(runs)-2].Lock.Where != a.cfg.SyncOSS {
		t.Fatalf("the lock says %q", runs[len(runs)-2].Lock.Where)
	}
	if !tt.HasText("立即同步") {
		t.Fatalf("not OSS's card: %q", tt.Texts())
	}

	// The other device is stopped by the lock.
	_, err := ghsync.Sync(context.Background(), other, otherCfg, nil)
	var moved *ghsync.MovedError
	if !errors.As(err, &moved) || moved.Moved.Kind != syncOSS {
		t.Fatalf("the other device: %v", err)
	}
}

// A device whose place was left stops its rounds, says so at its foot
// and in the settings, and is taken to the place it went to: a merge.
func TestSyncMovedHere(t *testing.T) {
	a, tt := newTestApp(t)
	a.cfg.SyncKind, a.cfg.SyncDAV, a.cfg.SyncDAVUser, a.cfg.SyncDAVPassword = syncDAV, "https://dav.example.com/MyMind", "u", "p"
	var runs []ghsync.Config
	a.syncRun = func(_ context.Context, _ string, cfg ghsync.Config, _ func(string)) (ghsync.Result, error) {
		runs = append(runs, cfg)
		if cfg.Switching {
			return ghsync.Result{Pushed: 1}, nil
		}
		return ghsync.Result{}, &ghsync.MovedError{Moved: ghsync.Moved{To: ghsync.OSSName, Kind: syncOSS, Where: "b.oss-cn-hangzhou.aliyuncs.com/MyMind", By: "MacBook", At: testNow}}
	}
	a.syncPeek = func(context.Context, string, ghsync.Config) (ghsync.Look, error) {
		return ghsync.Look{Maps: 3, At: testNow, By: "MacBook"}, nil
	}
	a.syncNow()
	for i := 0; i < 100 && a.syncBusy; i++ {
		time.Sleep(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if a.syncMoved == nil || !tt.HasText("同步暂停") {
		t.Fatalf("not paused: %q", tt.Texts())
	}
	n := len(runs)
	a.syncTried = time.Time{}
	a.syncDue()
	a.syncOnTurn()
	if len(runs) != n {
		t.Fatal("a round on a place left")
	}
	a.openSyncSettings()
	tt.Frame()
	if !tt.HasText("同步已换到阿里云 OSS") {
		t.Fatalf("no card: %q", tt.Texts())
	}
	snapshot(t, tt, "settings-sync-moved")
	if err := tt.Click("去换过去"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.syncView != syncOSS || a.syncDrafts[5] != "b.oss-cn-hangzhou.aliyuncs.com/MyMind" {
		t.Fatalf("not taken to OSS: %q %q", a.syncView, a.syncDrafts[5])
	}
	a.syncDrafts[6], a.syncDrafts[7] = "LTAI5tTest", "secret"
	tt.Frame()
	// Below the fold where fonts are taller (CI's): scrolled to.
	if r, ok := tt.Find("换过去…"); ok { // the settings' page to its end
		tt.Scroll(ui.Point{X: r.X + r.W/2, Y: 500}, 0, 2000)
		tt.Frame()
	}
	if err := tt.Click("换过去…"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100 && a.syncSwitch.peeking; i++ {
		time.Sleep(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if !tt.HasText("阿里云 OSS 上已是最新：这台的改动合并进去，不会丢") {
		t.Fatalf("the window: %q", tt.Texts())
	}
	if err := tt.Click("换过去"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100 && a.syncSwitch.step > 0; i++ {
		time.Sleep(10 * time.Millisecond)
		tt.Frame()
	}
	last := runs[len(runs)-1]
	if a.cfg.SyncKind != syncOSS || a.syncMoved != nil || last.Replace || !last.Switching || last.Lock != nil || len(runs) != n+1 {
		t.Fatalf("not merged into OSS: kind %q runs %+v", a.cfg.SyncKind, runs[n:])
	}
}
