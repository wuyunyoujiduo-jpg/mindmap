package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/atomicfile"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Diagnostics (the user's, 0.112): what happened on the user's computer,
// to be sent when something goes wrong there, this repository's tests
// running on no Mac nor Windows. What the app logs (log.Printf: a panic of
// work, a shortcut not registered) goes to mymind.log beside the settings,
// and what ends it, a panic on the window's thread or a fault of the
// runtime, to crash.log (debug.SetCrashOutput), said as the app opens
// next. 导出诊断信息 puts them in one file with the version and the
// system, and with numbers of what is kept, never what it says: no title,
// clip, key nor token; the home folder written ~.

// logPath is the app's log, beside the settings.
func logPath() string { return filepath.Join(filepath.Dir(configPath()), "mymind.log") }

// crashPath is where what ended the app is written.
func crashPath() string { return filepath.Join(filepath.Dir(configPath()), "crash.log") }

// keepLog sends the log to mymind.log too, kept below half a megabyte (the
// one before as .old), and what ends the app to crash.log. As the app
// starts; the files are left open for its life.
func keepLog() {
	if configPath() == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(logPath()), 0o755)
	p := logPath()
	if info, err := os.Stat(p); err == nil && info.Size() > 512<<10 {
		_ = os.Rename(p, p+".old")
	}
	if f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		log.SetOutput(io.MultiWriter(os.Stderr, f))
		log.Printf("MyMind %s 启动（%s/%s）", version, runtime.GOOS, runtime.GOARCH)
	}
	c := crashPath()
	if info, err := os.Stat(c); err == nil && info.Size() > 256<<10 {
		_ = os.Rename(c, c+".old")
	}
	if f, err := os.OpenFile(c, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		_ = debug.SetCrashOutput(f, debug.CrashOptions{})
		f.Close() // SetCrashOutput keeps its own copy
	}
}

// crashedSince tells whether the app ended by a fault since it last said
// one: crash.log written after seen.
func crashedSince(seen time.Time) (time.Time, bool) {
	info, err := os.Stat(crashPath())
	if err != nil || info.Size() == 0 {
		return time.Time{}, false
	}
	return info.ModTime(), info.ModTime().After(seen)
}

// tellCrash says, as the app opens, that it ended by a fault last time,
// and where what happened can be sent from. Once a crash.
func (a *app) tellCrash() {
	defer wrote(inCfg)
	at, ok := crashedSince(a.cfg.CrashSeen)
	if !ok {
		return
	}
	first := a.cfg.CrashSeen.IsZero()
	a.cfg.CrashSeen = at
	a.cfg.save()
	if first && time.Since(at) > 7*24*time.Hour {
		return // of an old version, before this was said
	}
	a.tellAct("MyMind 上次意外退出了，可以把诊断信息发给开发者", "导出诊断信息", a.askExportDiagnostics)
}

// askExportDiagnostics saves the diagnostics where the user chooses.
func (a *app) askExportDiagnostics() {
	defer wrote(inServices)
	text := a.diagnostics()
	a.plat.SaveFile("MyMind 诊断信息 "+a.now().Format("2006-01-02")+".txt", "txt", func(path string) {
		if path == "" {
			return
		}
		if !strings.EqualFold(filepath.Ext(path), ".txt") {
			path += ".txt"
		}
		if err := atomicfile.Write(path, []byte(text), 0o644); err != nil {
			a.tell("诊断信息没有保存：" + err.Error())
			return
		}
		a.tellAct("诊断信息已保存，不含导图和收集的内容", revealWord(), func() { defer wrote(inServices); a.plat.ShowInFolder(path) })
	})
}

// diagnostics is the text of 导出诊断信息: the version, the system, how
// much is kept and how the app is set (as numbers and switches), the
// errors shown now, and the ends of the logs.
func (a *app) diagnostics() string {
	var b strings.Builder
	line := func(f string, args ...any) { fmt.Fprintf(&b, f+"\n", args...) }
	line("# MyMind 诊断信息")
	line("")
	line("生成于 %s", time.Now().Format("2006-01-02 15:04:05 -0700"))
	line("版本 %s，%s/%s，%s", version, runtime.GOOS, runtime.GOARCH, runtime.Version())
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, m := range bi.Deps {
			if m.Path == "github.com/egoist/mygo" {
				line("MyGo %s", m.Version)
			}
		}
	}
	on := func(b bool) string {
		if b {
			return "开"
		}
		return "关"
	}
	line("")
	line("## 数据（只有数量）")
	line("导图 %d 张，收集 %d 条", len(a.files), len(a.lib.Clips))
	if a.doc != nil {
		n := 0
		a.doc.Walk(func(*model.Node, *model.Node, int) bool { n++; return true })
		line("打开的导图：%d 个画布，这一个 %d 个主题", len(a.file.Sheets), n)
	}
	line("")
	line("## 设置")
	ai := "没有设置"
	if a.cfg.AIKey != "" {
		ai = "已设置"
		if a.cfg.AIProvider != "" {
			ai += "（" + a.cfg.AIProvider + "）"
		}
	}
	line("AI 密钥：%s", ai)
	line("同步：%s；备份：%s；提醒：%s；菜单栏图标：%s；登录时打开：%s",
		on(a.syncReady() && !a.cfg.SyncOff), on(a.backupDir() != ""), on(!a.cfg.NoReminders), on(!a.cfg.NoTray), on(a.atLogin == 2))
	line("外观：%q，底色：%q，左侧栏：%s", a.cfg.Appearance, a.cfg.Ground, on(!a.cfg.HideTree))
	line("")
	line("## 现在显示的错误")
	shown := false
	for _, e := range []struct{ what, err string }{{"保存", a.saveErr}, {"同步", a.syncErr}} {
		if e.err != "" {
			line("%s：%s", e.what, e.err)
			shown = true
		}
	}
	if !a.syncTried.IsZero() {
		line("上次同步：%s", a.syncTried.Format("2006-01-02 15:04"))
	}
	if !shown {
		line("没有")
	}
	tail := func(title, path string, n int) {
		line("")
		line("## %s", title)
		data, err := os.ReadFile(path)
		if err != nil || len(strings.TrimSpace(string(data))) == 0 {
			line("（空）")
			return
		}
		lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
		line("%s", strings.Join(lines[max(0, len(lines)-n):], "\n"))
	}
	tail("意外退出的记录（crash.log）", crashPath(), 300)
	tail("运行日志（mymind.log）", logPath(), 300)
	tail("截图日志（screenshot.log）", shotLogPath(), 120)
	text := b.String()
	if home, err := os.UserHomeDir(); err == nil && len(home) > 1 {
		text = strings.ReplaceAll(text, home, "~")
	}
	return text
}

// started is when the process began, about: the start is said in the log
// by its steps (logStart), for 导出诊断信息 to tell where a slow start
// goes, the phone's above all (an emulator's took twenty seconds).
var started = time.Now()

// startSaid holds the steps of the start already said; a test's apps
// tick side by side.
var (
	startSaid   = map[string]bool{}
	startSaidMu sync.Mutex
)

// logStart says once in the log how long the start took to a step.
func logStart(step string) {
	startSaidMu.Lock()
	said := startSaid[step]
	startSaid[step] = true
	startSaidMu.Unlock()
	if said {
		return
	}
	log.Printf("启动：%s，%d ms", step, time.Since(started).Milliseconds())
}
