package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// 登录时打开 is the system's: read as the settings open, set by its row.
func TestOpenAtLogin(t *testing.T) {
	a, tt := newTestApp(t)
	fp := a.plat.(*fakePlatform)
	a.openSettings()
	a.settingsTab = 0
	tt.Frame()
	if !tt.HasText("登录时打开") {
		t.Fatalf("no row: %q", tt.Texts())
	}
	scrollTo(t, tt, "登录时打开", 640, 400) // far down the page
	snapshot(t, tt, "settings-login")
	if err := tt.Click("登录时打开"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !fp.atLogin || a.atLogin != 2 {
		t.Fatalf("not set: %v %d", fp.atLogin, a.atLogin)
	}
	// Changed in the system's settings meanwhile: read again as they open.
	fp.atLogin = false
	a.settingsOpen = false
	a.openSettings()
	tt.Frame()
	if a.atLogin != 1 {
		t.Fatalf("read %d", a.atLogin)
	}
}

// A reminder clicked opens its task on today's list; the day's opens the
// list; a clip kept by a shortcut, the clip.
func TestNotificationOpens(t *testing.T) {
	a, tt := newTestApp(t)
	fp := a.plat.(*fakePlatform)
	day := today(testNow).AddDate(0, 0, 1)
	a.mutate("", func() {
		n, _ := a.doc.AddChild(a.doc.Root.ID, "写周报")
		n.Task = &model.Task{Due: &day, Remind: "08:00"}
	})
	a.now = func() time.Time { return day.Add(9 * time.Hour) }
	a.remindedAt, a.tasks.read = time.Time{}, time.Time{}
	a.reminderCheck()
	var task string
	for _, id := range fp.noteIDs {
		if strings.HasPrefix(id, "task:") {
			task = id
		}
	}
	if task == "" || !slices.Contains(fp.noteIDs, "today") {
		t.Fatalf("notified %q", fp.noteIDs)
	}
	a.showProjects()
	a.openNotified(task)
	tt.Frame()
	if a.place() != placeToday || a.tasks.view != tasksToday || "task:"+a.tasks.sel != task {
		t.Fatalf("place %d, view %d, chosen %q", a.place(), a.tasks.view, a.tasks.sel)
	}
	if !tt.HasText("写周报") {
		t.Fatal("the task not shown")
	}
	a.openNotified("task:" + a.path + "#gone")
	tt.Frame()
	if !tt.HasText("这条任务已经不在了") {
		t.Fatal("a task gone not said")
	}
	clip := &library.Clip{Kind: library.KindText, Text: "记一下"}
	if err := a.lib.Add(clip, testNow); err != nil {
		t.Fatal(err)
	}
	a.openNotified("clip:" + clip.ID)
	if a.place() != placeCollect || a.libSel != clip.ID {
		t.Fatal("the clip not shown")
	}
}

// 导出诊断信息: the version, the system, numbers and switches, the logs'
// ends; never a title, a clip's words nor a key; the home folder as ~.
func TestDiagnostics(t *testing.T) {
	a, _ := newTestApp(t)
	fp := a.plat.(*fakePlatform)
	a.cfg.AIKey = "sk-ant-secret-key-123"
	a.cfg.SyncToken = "ghp_secrettoken456"
	clip := &library.Clip{Kind: library.KindText, Text: "我的私事"}
	if err := a.lib.Add(clip, testNow); err != nil {
		t.Fatal(err)
	}
	home, _ := os.UserHomeDir()
	_ = os.MkdirAll(filepath.Dir(logPath()), 0o755)
	_ = os.WriteFile(logPath(), []byte("2026/12/04 后台任务出错：读不了 "+filepath.Join(home, "x.json")+"\n"), 0o644)
	_ = os.WriteFile(crashPath(), []byte("panic: boom\n\ngoroutine 1 [running]:\n"), 0o644)
	out := filepath.Join(t.TempDir(), "诊断")
	fp.savePath = out
	a.askExportDiagnostics()
	data, err := os.ReadFile(out + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{"版本 " + version, "收集 1 条", "AI 密钥：已设置", "panic: boom", "读不了 ~"} {
		if !strings.Contains(text, want) {
			t.Fatalf("no %q in:\n%s", want, text)
		}
	}
	for _, not := range []string{"sk-ant", "ghp_", "我的私事", a.doc.Root.Title, home} {
		if strings.Contains(text, not) {
			t.Fatalf("%q in:\n%s", not, text)
		}
	}

	// Ended by a fault since last said: said once as the app opens.
	a.tellCrash()
	if !strings.Contains(a.notice, "上次意外退出") || a.noticeAct != "导出诊断信息" {
		t.Fatalf("said %q", a.notice)
	}
	a.notice = ""
	a.tellCrash()
	if a.notice != "" {
		t.Fatal("said twice")
	}
}
