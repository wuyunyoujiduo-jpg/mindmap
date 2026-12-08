package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/ghsync"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
	"golang.org/x/net/webdav"
)

// The sync is set up in the settings, runs when asked, by itself after a
// change, and says how it stands in the sidebar.
func TestSyncWithGitHub(t *testing.T) {
	a, tt := newTestApp(t)
	clock := testNow
	a.now = func() time.Time { return clock }
	var runs []ghsync.Config
	a.syncCheckRepo = func(_ context.Context, cfg ghsync.Config) (*ghsync.Repo, error) {
		return &ghsync.Repo{FullName: cfg.Repo, Private: true}, nil
	}
	a.syncRun = func(_ context.Context, dir string, cfg ghsync.Config, progress func(string)) (ghsync.Result, error) {
		runs = append(runs, cfg)
		progress("正在下载 1 个文件…")
		if len(runs) == 1 { // a map made on another computer comes down
			os.WriteFile(filepath.Join(dir, "另一台电脑.mindmap.json"), []byte(`{"sheets":[{"id":"s","title":"另一台电脑","root":{"id":"r","title":"另一台电脑"}}]}`), 0o644)
			return ghsync.Result{Pulled: 1, Written: []string{"另一台电脑.mindmap.json"}}, nil
		}
		return ghsync.Result{Pushed: 1}, nil
	}

	a.openSyncSettings()
	tt.Frame()
	if !tt.HasText("创建应用密码") || !tt.HasText("WebDAV") { // WebDAV first, 坚果云's address offered
		t.Fatalf("not 坚果云's WebDAV first: %q", tt.Texts())
	}
	if err := tt.Click("同步存放在 GitHub"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	snapshot(t, tt, "settings-sync")
	if err := tt.Click("同步仓库"); err != nil {
		t.Fatal(err)
	}
	tt.Type("https://github.com/me/notes.git")
	if err := tt.Click("同步令牌"); err != nil {
		t.Fatal(err)
	}
	tt.Type("github_pat_x")
	if err := tt.Click("检查连接"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.cfg.SyncRepo != "me/notes" || a.cfg.SyncToken != "github_pat_x" || !tt.HasText("✓ 已连接私有仓库 me/notes") {
		t.Fatalf("repo %q token %q: %q", a.cfg.SyncRepo, a.cfg.SyncToken, tt.Texts())
	}
	if err := tt.Click("立即同步"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(runs) != 1 || runs[0].Repo != "me/notes" || runs[0].Token != "github_pat_x" {
		t.Fatalf("runs %+v", runs)
	}
	if !slicesHasName(a, "另一台电脑") {
		t.Fatal("the map that came down is not in the sidebar")
	}
	a.settingsOpen = false
	a.showProjects()
	tt.Frame()
	if !tt.HasText("已同步 " + clock.Format("15:04")) {
		t.Fatalf("no status: %q", tt.Texts())
	}

	// A change here goes up with the next round, by itself: not at once,
	// each sync being calls of the account's hour.
	clock = clock.Add(time.Second)
	clock = clock.Add(time.Minute)
	a.syncDue()
	if len(runs) != 1 {
		t.Fatal("synced at once after a change")
	}
	clock = clock.Add(syncEvery)
	a.syncDue()
	if len(runs) != 2 {
		t.Fatalf("runs %d", len(runs))
	}
	// Turned off, it waits to be asked.
	a.cfg.SyncOff = true
	clock = clock.Add(time.Hour)
	a.syncDue()
	if len(runs) != 2 {
		t.Fatal("synced while off")
	}
}

func slicesHasName(a *app, name string) bool {
	for _, f := range a.files {
		if strings.Contains(f.Path, name) {
			return true
		}
	}
	return false
}

// The settings choose how screenshots are taken, and show their log.
func TestShotSettings(t *testing.T) {
	a, tt := newTestApp(t)
	a.openSettings()
	tt.Frame()
	snapshot(t, tt, "settings-shot")
	// The screenshots' log is not shown (帮助 → 在访达中显示截图记录 has it).
	if tt.HasText("2026-10-11 15:04:05 截图开始") || tt.HasText("复制截图记录") {
		t.Fatal("the log is shown")
	}
	// Every tab is as high: the window does not jump.
	general, ok := tt.Find("设置内容")
	if !ok {
		t.Fatal("no settings")
	}
	for _, tab := range []string{"备份", "同步", "连接", "资料整理"} {
		if err := tt.Click(tab); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if r, _ := tt.Find("设置内容"); r.H != general.H || r.Y != general.Y {
			t.Fatalf("%s: %v, 通用 %v", tab, r, general)
		}
	}
}

func TestShotUnfinished(t *testing.T) {
	for log, want := range map[string]bool{
		"": false,
		"a 截图开始：…\nb 截图窗口已打开":               true,
		"a 截图开始：…\nb 截图结束":                  false,
		"a 截图开始\nb 没有屏幕录制权限":                false,
		"a 截图开始\nb 截图结束\nc 截图开始\nd 正在截取屏幕…": true,
		"a 截图开始\nb 上次截图没有完成":                false,
	} {
		if shotUnfinished(log) != want {
			t.Errorf("%q: %v", log, !want)
		}
	}
}

// A map changed on two computers is merged by the sync; where both
// changed one thing, a window asks which to keep, as git does.
func TestSyncMergeAsks(t *testing.T) {
	a, tt := newTestApp(t)
	a.cfg.SyncRepo, a.cfg.SyncToken = "me/notes", "github_pat_x"
	path := filepath.Join(a.dir, "AI.mindmap.json")
	base := model.NewFile("AI")
	base.Sheets[0].Root.ID = "r"
	n, _ := base.Sheets[0].AddChild("r", "模型")
	if err := base.Save(path); err != nil {
		t.Fatal(err)
	}
	ours, theirs := base.Clone(), base.Clone()
	ours.Node(n.ID).Title = "这台的名字"
	theirs.Node(n.ID).Title = "另一台的名字"
	added, _ := theirs.Sheets[0].AddChild("r", "另一台加的")
	if err := ours.Save(path); err != nil {
		t.Fatal(err)
	}
	b, _ := base.Marshal()
	o, _ := ours.Marshal()
	r, _ := theirs.Marshal()
	a.syncRun = func(_ context.Context, dir string, cfg ghsync.Config, _ func(string)) (ghsync.Result, error) {
		data, ok := cfg.Merge("AI.mindmap.json", b, o, r, ghsync.MergeInfo{
			BaseAt: testNow.Add(-26 * time.Hour), LocalAt: testNow.Add(-time.Hour), RemoteAt: testNow.Add(-2 * time.Hour), RemoteFrom: "Office-Mac"})
		if !ok {
			t.Fatal("not merged")
		}
		os.WriteFile(filepath.Join(dir, "AI.mindmap.json"), data, 0o644)
		return ghsync.Result{Pulled: 1, Written: []string{"AI.mindmap.json"}, Merged: []string{"AI.mindmap.json"}}, nil
	}
	a.syncNow()
	tt.Frame()
	tt.Frame()
	snapshot(t, tt, "sync-merge-ask")
	if !a.mergeOpen || !tt.HasText("合并「AI」") || !tt.HasText("「模型」的标题") || !tt.HasText("另一台的名字") ||
		!tt.HasText("原来：模型（上次两边一致，昨天 07:00 同步时）") || !tt.HasText("在 AI") ||
		!tt.HasText("另一台电脑 · Office-Mac") || !tt.HasText("导图最后改于 今天 08:00") || !tt.HasText("较新") {
		t.Fatalf("not asked: %q", tt.Texts())
	}
	if f, _ := model.Load(path); f.Node(added.ID) == nil {
		t.Fatal("what the other computer added is not merged")
	}
	if err := tt.Click("另一台电脑 · Office-Mac"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("完成"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	f, _ := model.Load(path)
	if a.mergeOpen || f.Node(n.ID).Title != "另一台的名字" || f.Node(added.ID) == nil {
		t.Fatalf("open %v, title %q", a.mergeOpen, f.Node(n.ID).Title)
	}
}

// A copy kept by a sync before is merged into its map, and asked about.
func TestConflictCopyMerged(t *testing.T) {
	a, tt := newTestApp(t)
	path := filepath.Join(a.dir, "AI.mindmap.json")
	cp := filepath.Join(a.dir, "AI (GitHub 冲突 2026-10-11 1011).mindmap.json")
	f := model.NewFile("AI")
	n, _ := f.Sheets[0].AddChild(f.Sheets[0].Root.ID, "两边都有")
	n.Note = "这台的备注"
	if err := f.Save(path); err != nil {
		t.Fatal(err)
	}
	g := f.Clone()
	added, _ := g.Sheets[0].AddChild(g.Sheets[0].Root.ID, "只在副本")
	g.Node(n.ID).Note = "副本的备注"
	if err := g.Save(cp); err != nil {
		t.Fatal(err)
	}
	a.refreshFiles()
	a.mergeConflictCopies()
	tt.Frame()
	if _, err := os.Stat(cp); err == nil {
		t.Fatal("the copy stayed")
	}
	m, _ := model.Load(path)
	if m.Node(added.ID) == nil {
		t.Fatal("the copy's topic is not merged")
	}
	if !a.mergeOpen || !tt.HasText("「两边都有」的备注") {
		t.Fatalf("not asked: %q", tt.Texts())
	}
	// Taken back: both files as they were.
	a.noticeUndo()
	if _, err := os.Stat(cp); err != nil || len(a.merges) != 0 {
		t.Fatal("not taken back")
	}
	if m, _ := model.Load(path); m.Node(added.ID) != nil {
		t.Fatal("the map not as it was")
	}
}

// 坚果云's WebDAV is set up as GitHub was: its address, account and 应用密码,
// checked against the server, and the sync runs to it.
func TestSyncWithWebDAV(t *testing.T) {
	a, tt := newTestApp(t)
	srv := httptest.NewServer(http.StripPrefix("/dav", &webdav.Handler{FileSystem: webdav.NewMemFS(), LockSystem: webdav.NewMemLS()}))
	defer srv.Close()
	var runs []ghsync.Config
	a.syncRun = func(_ context.Context, dir string, cfg ghsync.Config, progress func(string)) (ghsync.Result, error) {
		runs = append(runs, cfg)
		return ghsync.Result{Pushed: 1}, nil
	}
	a.openSyncSettings()
	tt.Frame()
	if a.syncDrafts[2] != davDefault {
		t.Fatalf("address offered %q", a.syncDrafts[2])
	}
	a.syncDrafts[2] = srv.URL + "/dav/MyMind"
	for _, f := range []struct{ field, text string }{{"WebDAV 账号", "me@example.com"}, {"WebDAV 密码", "app-password"}} {
		if err := tt.Click(f.field); err != nil {
			t.Fatal(err)
		}
		tt.Type(f.text)
	}
	snapshot(t, tt, "settings-sync-webdav")
	if err := tt.Click("检查连接"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 50 && a.syncChecking; i++ {
		time.Sleep(20 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if a.cfg.SyncDAVUser != "me@example.com" || a.cfg.SyncDAVPassword != "app-password" || !tt.HasText("✓ 已连接WebDAV，文件夹可以读写") {
		t.Fatalf("user %q: %q", a.cfg.SyncDAVUser, tt.Texts())
	}
	if !a.syncReady() {
		t.Fatal("not ready")
	}
	if err := tt.Click("立即同步"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(runs) != 1 || runs[0].Store == nil || runs[0].Repo != "webdav:"+srv.URL+"/dav/MyMind" {
		t.Fatalf("runs %+v", runs)
	}
}

// TestSyncOnTurn: the app come back to, or a phone's put away, starts a
// round, at most one a minute: written on the Mac, the phone showed it
// only at its round, up to five minutes on (0.115.2).
func TestSyncOnTurn(t *testing.T) {
	a, tt := newTestApp(t)
	a.cfg.SyncKind, a.cfg.SyncRepo, a.cfg.SyncToken = "github", "me/notes", "github_pat_x"
	rounds := 0
	a.syncRun = func(context.Context, string, ghsync.Config, func(string)) (ghsync.Result, error) {
		rounds++
		return ghsync.Result{}, nil
	}
	now := testNow
	a.now = func() time.Time { return now }
	a.syncTried = now.Add(-3 * time.Minute) // a round three minutes ago: the next in two
	a.syncOnTurn()
	tt.Frame()
	if rounds != 1 {
		t.Fatalf("come back to: %d rounds", rounds)
	}
	now = now.Add(20 * time.Second)
	a.syncOnTurn() // switched away and back at once
	tt.Frame()
	if rounds != 1 {
		t.Fatalf("a round again within the minute: %d", rounds)
	}
	now = now.Add(time.Minute)
	a.cfg.SyncOff = true
	a.syncOnTurn()
	tt.Frame()
	if rounds != 1 {
		t.Fatal("a round with the sync turned off")
	}
	a.cfg.SyncOff = false
	a.syncOnTurn()
	tt.Frame()
	if rounds != 2 {
		t.Fatalf("a minute on: %d rounds", rounds)
	}
}

// 阿里云 OSS is set up as 坚果云 is: the bucket's address, said wrong as it
// is written, and an AccessKey; the sync runs to it with one store kept
// from round to round, a new one when the place or the key changes. On a
// phone the fields stay within the screen.
func TestSyncWithOSS(t *testing.T) {
	a, tt := newTestApp(t)
	var runs []ghsync.Config
	a.syncRun = func(_ context.Context, dir string, cfg ghsync.Config, progress func(string)) (ghsync.Result, error) {
		runs = append(runs, cfg)
		return ghsync.Result{Pushed: 1}, nil
	}
	a.openSyncSettings()
	tt.Frame()
	if err := tt.Click("同步存放在 阿里云 OSS"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if a.cfg.SyncKind != syncOSS || !tt.HasText("AccessKey Secret") {
		t.Fatalf("kind %q: %q", a.cfg.SyncKind, tt.Texts())
	}
	if err := tt.Click("OSS 地址"); err != nil {
		t.Fatal(err)
	}
	tt.Type("oss-cn-shanghai.aliyuncs.com")
	tt.Frame()
	if !tt.HasText("地址前面少了 Bucket 名：Bucket名.oss-cn-hangzhou.aliyuncs.com") {
		t.Fatalf("not said wrong: %q", tt.Texts())
	}
	a.syncDrafts[5] = "https://xalilo-mymind.oss-cn-shanghai.aliyuncs.com/MyMind/"
	for _, f := range []struct{ field, text string }{{"OSS AccessKey ID", "LTAI5tTest"}, {"OSS AccessKey Secret", "secret"}} {
		if err := tt.Click(f.field); err != nil {
			t.Fatal(err)
		}
		tt.Type(f.text)
	}
	tt.Frame()
	snapshot(t, tt, "settings-sync-oss")
	if err := tt.Click("立即同步"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.cfg.SyncOSS != "https://xalilo-mymind.oss-cn-shanghai.aliyuncs.com/MyMind" || a.cfg.SyncOSSKey != "LTAI5tTest" || a.cfg.SyncOSSSecret != "secret" {
		t.Fatalf("saved %q %q %q", a.cfg.SyncOSS, a.cfg.SyncOSSKey, a.cfg.SyncOSSSecret)
	}
	if len(runs) != 1 || runs[0].Store == nil || runs[0].Store.Name() != ghsync.OSSName || runs[0].Repo != "oss:xalilo-mymind.oss-cn-shanghai.aliyuncs.com/MyMind/" {
		t.Fatalf("runs %+v", runs)
	}
	if !a.syncReady() || a.syncWhere() != ghsync.OSSName {
		t.Fatal("not ready to sync to OSS")
	}
	if a.syncConfig().Store != runs[0].Store {
		t.Fatal("a store made anew for the next round")
	}
	a.cfg.SyncOSS = "xalilo-mymind.oss-cn-shanghai.aliyuncs.com/MyMind" // the same place, written without https://
	if cfg := a.syncConfig(); cfg.Repo != runs[0].Repo {
		t.Fatalf("another place: %q", cfg.Repo)
	}
	a.cfg.SyncOSSSecret = "another"
	if a.syncConfig().Store == runs[0].Store {
		t.Fatal("the store kept though the key changed")
	}

	was := onPhone
	onPhone = true
	defer func() { onPhone = was }()
	const W = 390
	tt.Resize(W, 844)
	a.openSyncSettings()
	for range 3 {
		tt.Frame()
	}
	snapshot(t, tt, "settings-sync-oss-phone")
	if !tt.HasText("AccessKey Secret") {
		t.Fatalf("not OSS's on the phone: %q", tt.Texts())
	}
	for _, e := range tt.AccessAll() {
		b := e.Bounds
		if b.W > 0 && b.H > 0 && (b.X < -0.5 || b.X+b.W > W+0.5) {
			t.Errorf("past the screen's side: %q %+v", cmpOr(e.Name, e.Placeholder), b)
		}
		// A field with a link beside it ran past its card: the two are put
		// one under the other where they have no room together.
		if strings.HasPrefix(e.Name, "OSS ") && b.X+b.W > W-16 {
			t.Errorf("past its card: %q %+v", e.Name, b)
		}
	}
}
