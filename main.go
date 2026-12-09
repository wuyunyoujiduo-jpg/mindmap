// MyMind is a desktop app of four places: 今天, the tasks of every map by
// their days; 项目, mind maps for managing projects, whose topics carry
// notes, tags and tasks and show as a map, an outline, a board and a
// diagram; 收集, clips and thoughts organized by AI; and 技能, the AI
// agents' skills. An AI assistant floats over them all.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/alarms"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/screenshot"
)

// desktop implements platform with MyGo's dialogs and shell.
type desktop struct {
	win     *mygo.Window
	app     *app
	capture *mygo.Window // the capture window, made the first time
	tray    *mygo.Tray
	key     string                // the capture shortcut registered
	clipKey string                // the shortcut registered to keep the clipboard
	shotKey string                // the shortcut registered to take a screenshot
	maps    map[*mygo.Window]*app // the maps' own windows (mapwindow.go)
	// The system's scheduler of reminders, made the first time (SetAlarms).
	alarmsOnce sync.Once
	scheduler  alarms.Scheduler
}

func (d *desktop) ShowCapture() {
	defer wrote(inServices | inLib)
	if d.capture == nil {
		d.capture = mygo.NewWindow(mygo.WindowOptions{
			Title:       "快速记录",
			Width:       560,
			Height:      240,
			MinWidth:    420,
			MinHeight:   200,
			AlwaysOnTop: true,
			Hidden:      true,
			Content:     ui.View(bridged(d.app.captureView)),
		})
	}
	d.capture.Show()
	d.capture.Focus()
}

func (d *desktop) HideCapture() {
	defer wrote(inServices | inLib)
	if d.capture != nil {
		d.capture.Hide()
	}
	winUpdate(d.win, func() {}) // the map may have changed
	d.UpdateTray()
}

func (d *desktop) ShowMain() {
	defer wrote(inServices | inLib)
	d.win.Show()
	d.win.Focus()
}

func (d *desktop) SetCaptureKey(key string) error {
	defer wrote(inServices | inLib)
	if d.key != "" {
		mygo.GlobalShortcut.Unregister(d.key)
	}
	d.key = ""
	if key == "" { // let go, while it is being recorded
		return nil
	}
	if err := mygo.GlobalShortcut.Register(key, func() { logShot("按下快速记录快捷键 %s", key); d.ShowCapture() }); err != nil {
		return err
	}
	d.key = key
	return nil
}

func (d *desktop) SetClipKey(key string) error {
	defer wrote(inServices | inLib)
	if d.clipKey != "" {
		mygo.GlobalShortcut.Unregister(d.clipKey)
	}
	d.clipKey = ""
	if key == "" { // let go, while it is being recorded
		return nil
	}
	if err := mygo.GlobalShortcut.Register(key, func() {
		logShot("按下收藏剪贴板快捷键 %s", key)
		winUpdate(d.win, d.app.clipFromShortcut)
	}); err != nil {
		return err
	}
	d.clipKey = key
	return nil
}

func (d *desktop) SetShotKey(key string) error {
	defer wrote(inServices | inLib)
	if d.shotKey != "" {
		mygo.GlobalShortcut.Unregister(d.shotKey)
	}
	d.shotKey = ""
	if key == "" { // let go, while it is being recorded
		return nil
	}
	if err := mygo.GlobalShortcut.Register(key, func() {
		if screenshot.LateHotKey() {
			logShot("截图快捷键 %s 在菜单收起后才送到，已经截过", key)
			return
		}
		screenshot.HotKeyFired()
		logShot("按下截图快捷键 %s", key)
		d.Screenshot(false)
	}); err != nil {
		return err
	}
	d.shotKey = key
	// With a menu open, the shortcut does not reach the app: a listener of
	// the keyboard, when allowed, sees it then.
	screenshot.ListenShotKey(key, func() {
		logShot("菜单展开时按下截图快捷键 %s", key)
		d.Screenshot(false)
	})
	return nil
}

// Screenshot frames a part of the screen. Taken from the app, the main
// window steps aside and comes back after; taken from another app, the
// focus goes back to it. Each step is logged to screenshot.log, next to
// the settings, and what fails is said.
func (d *desktop) Screenshot(fromApp bool) {
	defer wrote(inServices | inLib)
	inApp := fromApp || d.win.IsFocused()
	logShot("截图开始：从应用内 %v，应用在前台 %v", fromApp, inApp)
	go d.overlayShot(fromApp)
}

// overlayShot takes a screenshot: every display frozen under a window of
// its own, in which a region is framed and marked up. Off the main thread.
func (d *desktop) overlayShot(fromApp bool) {
	defer wrote(inServices | inLib)
	if !screenshot.HasPermission() {
		logShot("没有屏幕录制权限")
		screenshot.RequestPermission()
		// Said in the app's window, brought to the front: a dialog of its
		// own could open behind the app the shortcut was pressed in.
		winUpdate(d.win, func() {
			d.ShowMain()
			d.app.showShotAlert("截图需要屏幕录制权限", screenshot.PermissionHelp, true)
		})
		return
	}
	if fromApp {
		d.win.Hide()
		time.Sleep(250 * time.Millisecond) // till it is off the screen
	}
	// The windows of the screenshot are panels: they show over the app the
	// shortcut was pressed in, full-screen ones too, without activating
	// this app, so the other keeps the keyboard when they close.
	ok, err := screenshot.Start(func(png []byte, act screenshot.Action) {
		logShot("截图完成：%d 字节，操作 %d", len(png), act)
		if act == screenshot.Save {
			d.saveShot(png)
			return
		}
		winUpdate(d.win, func() { d.app.keepShot(png, act, fromApp) })
	}, func() {
		if fromApp {
			winUpdate(d.win, d.ShowMain)
		}
	})
	if errors.Is(err, screenshot.ErrBusy) {
		logShot("已在截图中")
		return
	}
	if err != nil {
		logShot("截图失败：%v", err)
		winUpdate(d.win, func() {
			d.ShowMain()
			d.app.showShotAlert("截图失败", err.Error()+"\n\n截图记录在「帮助 → "+revealWord()+"截图记录」里，可以发给开发者。", false)
		})
	}
	if !ok && fromApp {
		winUpdate(d.win, d.ShowMain)
	}
}

// shotLogPath is the log of the screenshots, next to the settings.
func shotLogPath() string {
	return filepath.Join(filepath.Dir(configPath()), "screenshot.log")
}

var shotLogMu sync.Mutex

// logShot adds a line to the screenshots' log, which keeps the last
// 200 KB.
func logShot(format string, args ...any) {
	shotLogMu.Lock()
	defer shotLogMu.Unlock()
	p := shotLogPath()
	if info, err := os.Stat(p); err == nil && info.Size() > 200<<10 {
		_ = os.Rename(p, p+".old")
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
}

// ShotLog is the end of the screenshots' log.
func (d *desktop) ShotLog() string {
	data, err := os.ReadFile(shotLogPath())
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	return strings.Join(lines[max(0, len(lines)-15):], "\n")
}

// shotUnfinished tells whether the last screenshot of the log never ended,
// as when the app quit in the middle of it.
func shotUnfinished(log string) bool {
	lines := strings.Split(strings.TrimSpace(log), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		l := lines[i]
		switch {
		case strings.Contains(l, "截图开始"):
			return true
		case strings.Contains(l, "截图结束"), strings.Contains(l, "截图失败"), strings.Contains(l, "没有屏幕录制权限"),
			strings.Contains(l, "系统截图"), strings.Contains(l, "上次截图没有完成"):
			return false
		}
	}
	return false
}

// saveShot asks where to save a screenshot and saves it there. Off the
// main thread.
func (d *desktop) saveShot(png []byte) {
	dir, _ := mygo.App.Path(mygo.PathDesktop)
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Title:             "保存截图",
		DefaultPath:       filepath.Join(dir, "截图 "+time.Now().Format("2006-01-02 15.04.05")+".png"),
		Filters:           []mygo.FileFilter{{Name: "PNG 图片", Extensions: []string{"png"}}},
		CreateDirectories: true,
	})
	if err != nil || path == "" {
		return
	}
	if err := os.WriteFile(path, png, 0o644); err != nil {
		mygo.Dialog.Error("截图没有保存", err.Error())
		return
	}
	d.Notify("file:"+path, "截图已保存", path)
}

func (d *desktop) OpenShotSettings() { screenshot.OpenPermissionSettings() }

// CheckUpdates checks as the user asked: the update window opens at once,
// saying it is checking, and goes on to what it finds. (The updates are
// read from a directory always published, desktop-latest.)
func (d *desktop) CheckUpdates() { updater.CheckForUpdates() }

func (d *desktop) AutoUpdates() bool      { return updater.AutomaticChecks() }
func (d *desktop) SetAutoUpdates(on bool) { updater.SetAutomaticChecks(on) }

// SetAppearance has the whole app light or dark, whatever the system is,
// or as the system is: its windows, its menus, and the theme the pages
// are drawn in.
func (d *desktop) SetAppearance(look string) {
	switch look {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

func (d *desktop) SetAppIcon(png, tray []byte) {
	defer wrote(inServices | inLib)
	_ = mygo.App.Dock.SetIcon(png)
	_ = d.win.SetIcon(png)
	if d.tray != nil {
		_ = d.tray.SetIcon(tray, true)
	}
}

func (d *desktop) SetTray(on bool) {
	defer wrote(inServices | inLib)
	if !on {
		if d.tray != nil {
			d.tray.Destroy()
			d.tray = nil
		}
		return
	}
	if d.tray == nil {
		t, err := mygo.NewTray(mygo.TrayOptions{Icon: trayIcon(d.app.cfg.Icon), IconIsTemplate: true, ToolTip: "MyMind"})
		if err != nil {
			return
		}
		d.tray = t
	}
	d.UpdateTray()
}

// SetAlarms hands the system the reminders to come (internal/alarms): a
// Mac's UserNotifications; elsewhere none, and false.
func (d *desktop) SetAlarms(list []alarms.Alarm) bool {
	defer wrote(inServices | inLib)
	d.alarmsOnce.Do(func() {
		defer wrote(inServices | inLib)
		if s, err := alarms.NewScheduler(); err == nil {
			d.scheduler = s
		}
	})
	if d.scheduler == nil {
		return false
	}
	if ok, err := d.scheduler.Allowed(); err != nil || !ok {
		return false
	}
	if err := d.scheduler.Set(list); err != nil {
		log.Printf("提醒交给系统时出错：%v", err)
		return false
	}
	return true
}

func (d *desktop) OpenAtLogin() bool            { return mygo.App.OpenAtLogin() }
func (d *desktop) SetOpenAtLogin(on bool) error { return mygo.App.SetOpenAtLogin(on) }

// UpdateTray brings the menu bar icon's count and menu up to date, and
// the Dock's: the same menu under the icon's other click, and the count
// on it when the settings ask (config.DockBadge).
func (d *desktop) UpdateTray() {
	defer wrote(inServices | inLib)
	var items []*mygo.MenuItem
	for _, e := range d.app.trayMenu() {
		if e.sep {
			items = append(items, mygo.Separator())
			continue
		}
		run := e.run
		item := &mygo.MenuItem{Label: e.label, Disabled: run == nil}
		if run != nil {
			item.Click = func(*mygo.MenuItem, *mygo.Window) { winUpdate(d.win, run) }
		}
		items = append(items, item)
	}
	title := d.app.trayTitle() // once: it walks every map's tasks
	mygo.App.Dock.SetMenu(mygo.NewMenu(items))
	badge := title
	if !d.app.cfg.DockBadge {
		badge = ""
	}
	if badge != mygo.App.Dock.Badge() {
		mygo.App.Dock.SetBadge(badge)
	}
	if d.tray == nil {
		return
	}
	d.tray.SetMenu(mygo.NewMenu(items))
	d.tray.SetTitle(title)
}

func (d *desktop) PickFolder(done func(string)) { d.pickFolderOn(d.win, done) }

func (d *desktop) pickFolderOn(win *mygo.Window, done func(string)) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    win,
			Title:     "选择存放导图的文件夹",
			Directory: true,
		})
		dir := ""
		if err == nil && len(paths) > 0 {
			dir = paths[0]
		}
		winUpdate(win, func() { done(dir) })
	}()
}

func (d *desktop) SaveFile(name, ext string, done func(string)) {
	d.saveFileOn(d.win, name, ext, done)
}

func (d *desktop) saveFileOn(win *mygo.Window, name, ext string, done func(string)) {
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:            win,
			Title:             "导出",
			DefaultPath:       name,
			Filters:           []mygo.FileFilter{{Name: strings.ToUpper(ext), Extensions: []string{ext}}},
			CreateDirectories: true,
		})
		if err != nil {
			path = ""
		}
		winUpdate(win, func() { done(path) })
	}()
}

func (d *desktop) OpenFile(title string, exts []string, done func(string)) {
	d.openFileOn(d.win, title, exts, done)
}

func (d *desktop) openFileOn(win *mygo.Window, title string, exts []string, done func(string)) {
	go func() {
		opts := mygo.OpenDialogOptions{Parent: win, Title: title}
		if len(exts) > 0 {
			opts.Filters = []mygo.FileFilter{{Name: strings.ToUpper(exts[0]), Extensions: exts}}
		}
		paths, err := mygo.Dialog.Open(opts)
		path := ""
		if err == nil && len(paths) > 0 {
			path = paths[0]
		}
		winUpdate(win, func() { done(path) })
	}()
}

func (d *desktop) CopyText(s string) { _ = mygo.Clipboard.Write(transfer.TextData(s)) }

func (d *desktop) CopyImage(png []byte) {
	_ = mygo.Clipboard.Write(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, png))))
}

func (d *desktop) ClipboardText() string {
	b, _ := mygo.Clipboard.ReadFormat(transfer.Text)
	return string(b)
}

func (d *desktop) OpenURL(url string) { _ = mygo.Shell.OpenExternal(url) }

func (d *desktop) Notify(id, title, body string) {
	n := mygo.NewNotification(mygo.NotificationOptions{ID: id, Title: title, Body: body, Group: "reminders"})
	go func() { _ = n.Show() }() // the first asks for permission and waits
}
func (d *desktop) OpenPath(path string) { _ = mygo.Shell.OpenPath(path) }

func (d *desktop) ShowInFolder(path string) { mygo.Shell.ShowItemInFolder(path) }

func (d *desktop) Trash(path string) error { return mygo.Shell.TrashItem(path) }

func (d *desktop) TrashKept(path string) (string, error) {
	at, err := mygo.Shell.TrashItemResult(path)
	if errors.Is(err, errors.ErrUnsupported) { // moved all the same, where it cannot be found
		return "", mygo.Shell.TrashItem(path)
	}
	return at, err
}

func (d *desktop) ClipboardImage() []byte { return mygo.Clipboard.ReadImage() }

func (d *desktop) ClipboardFiles() []string {
	files, _ := mygo.Clipboard.ReadFiles()
	return files
}

func (d *desktop) PickImage(done func(string)) { d.pickImageOn(d.win, done) }

func (d *desktop) pickImageOn(win *mygo.Window, done func(string)) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  win,
			Title:   "选择图片",
			Filters: []mygo.FileFilter{{Name: "图片", Extensions: []string{"png", "jpg", "jpeg", "gif", "webp", "bmp"}}},
		})
		path := ""
		if err == nil && len(paths) > 0 {
			path = paths[0]
		}
		winUpdate(win, func() { done(path) })
	}()
}

func (d *desktop) SetFullScreen(on bool) {
	defer wrote(inServices | inLib)
	if d.win != nil && d.win.IsFullScreen() != on {
		d.win.SetFullScreen(on)
	}
}

// resourcesDir is where the app's resources are.
func resourcesDir() string {
	dir, err := mygo.App.Path(mygo.PathResources)
	if err != nil {
		return ""
	}
	return dir
}

//go:embed mygo.json
var mygoJSON []byte

// version is the app's, from mygo.json, and appName its name.
var version, appName = func() (string, string) {
	var c struct{ Version, Name string }
	_ = json.Unmarshal(mygoJSON, &c)
	return c.Version, c.Name
}()

func main() {
	defer wrote(inServices | inLib | inWindows)
	// "MindMap mcp" serves the maps to AI coding agents on stdin and
	// stdout, without a window (see internal/mcp).
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		hideFromDock()
		if err := serveMCP(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	// "MyMind hook start|stop" answers Claude Code's hooks (mcp.go).
	if len(os.Args) > 1 && os.Args[1] == "hook" {
		hideFromDock()
		serveHook(os.Args[2:])
		return
	}
	// Updates: a window, as Sparkle's, offers a new version once a day and
	// installs it, then restarts the app (mygo.json's updates).
	// A phone's app is updated by its package (phone.go's apkURL).
	if !onPhone {
		mygo.Use(updater.Plugin)
	}
	screenshot.Log = logShot
	keepLog() // mymind.log and crash.log, for 导出诊断信息 (diag.go)
	plat := &desktop{}
	cfg := loadConfig()
	a := newApp(plat, cfg)
	logStart("读好设置和导图")
	plat.app = a
	if !a.cfg.TourDone {
		a.tourStep = 1 // the first run
	}
	// What the system gives the app from outside (share.go): a mymind://
	// address, a file dropped on its icon; those it is started with come
	// before its window, and wait for it.
	var early []func()
	given := func(fn func()) {
		if a.post == nil {
			early = append(early, fn)
			return
		}
		a.post(fn)
	}
	mygo.App.OnOpenURL(func(raw string) { given(func() { a.openURL(raw) }) })
	mygo.App.OnOpenFile(func(path string) { given(func() { a.openFile(path) }) })
	// A notification clicked opens what it was of, in the main window: a
	// reminder its task, a clip kept by a shortcut the clip; one clicked
	// after the app quit starts it, and waits for its window as these do.
	mygo.App.OnNotificationClick(func(id string) {
		given(func() {
			plat.ShowMain()
			a.openNotified(id)
		})
	})
	mygo.App.WhenReady(func() {
		defer wrote(inServices | inLib | inTasks | inSkills | inPlace)
		logStart("系统就绪")
		opts := mygo.WindowOptions{
			Title:     "MyMind",
			Width:     1280,
			Height:    800,
			MinWidth:  900,
			MinHeight: 560,
			StateKey:  "main",
			// The top row is the window's title bar, the window's controls
			// at its left end (topBar).
			TitleBarStyle: mygo.TitleBarHiddenInset,
			Vibrancy:      mygo.VibrancySidebar,
			Content:       ui.View(bridgedApp(a)),
		}
		if onPhone {
			// A phone's page, white or the dark's, under the surface until
			// its first frame: Android makes the surface again as the app
			// is come back to, and with no color it showed black a moment
			// (the user's, 0.108.9).
			opts.BackgroundColor = "light-dark(#FFFFFF, #1C1C1E)"
			switch a.cfg.Appearance {
			case "light":
				opts.BackgroundColor = "#FFFFFF"
			case "dark":
				opts.BackgroundColor = "#1C1C1E"
			}
		}
		win := mygo.NewWindow(opts)
		plat.win = win
		if !onPhone { // a phone has no shortcuts of the whole system, no screenshot of the app's, no tray
			plat.desktopReady(a)
		}
		if a.cfg.Appearance != "" {
			plat.SetAppearance(a.cfg.Appearance)
		}
		a.post = func(fn func()) { winUpdate(win, fn) }
		watchPinch(func(m float64) { a.post(func() { a.pinch(float32(m)) }) })
		a.async = func(work func() (any, error), done func(any, error)) {
			go func() {
				// A panic in it is an error of it, not the end of the app
				// (guarded).
				v, err := guarded(work)
				winUpdate(win, func() {
					a.panicked(err)
					done(v, err)
				})
			}()
		}
		// The agents and their skills, looked at now and whenever the app
		// is come back to: one may have been installed meanwhile.
		// Not on a phone, whose agents there are none (phone.go).
		a.holidaysFetch()
		if !onPhone {
			a.skillsFetchTable()
			a.skills.tidy = true
			a.skillsRescan()
			mygo.App.OnDidBecomeActive(func() { winUpdate(win, a.skillsActive) })
		}
		// A phone's updates (apkupdate.go): a look once a day, and the
		// installer once the app may install, come back to from the system.
		a.installer = apkInstaller()
		a.board = homeBoard() // the widget on the home screen
		a.apkDue()
		mygo.App.OnActivate(func(bool) { winUpdate(win, a.apkActive) })
		a.windowUp = true
		a.indexLibrary() // 收集's words, away from the window
		a.loadMeasured() // the texts measured before (measurecache.go)
		// A picture's words, read here; those kept before, once (ocr.go).
		a.reader = ocrReader()
		a.listener = phoneListener() // a thought said (voice.go)
		a.cal.cals = systemCalendars()
		winUpdate(win, a.scanOld)
		winUpdate(win, a.tellCrash) // ended by a fault last time: said, with the way to send it
		// What was shared to the app, as it opens and is come back to.
		a.inbox = shareInbox()
		winUpdate(win, a.takeShared)
		mygo.App.OnActivate(func(bool) { winUpdate(win, a.takeShared) })
		for _, fn := range early {
			winUpdate(win, fn)
		}
		early = nil
		// A sync round as the app is come back to, and as a phone's is put
		// away (syncOnTurn).
		mygo.App.OnDidBecomeActive(func() { winUpdate(win, a.syncOnTurn) })
		if onPhone {
			mygo.App.OnDidResignActive(func() { winUpdate(win, a.syncOnTurn) })
		}
		if onPhone { // the last picture over the window as the app comes back (resume.go)
			a.cover = resumeCover()
			mygo.App.OnDidBecomeActive(func() { winUpdate(win, a.coverBack) })
		}
		// What is of the whole app goes to the main window, shown; what is
		// of a map, to the window it is chosen in, a map's own too
		// (mapwindow.go).
		item := func(label, accel string, fn func()) *mygo.MenuItem {
			return &mygo.MenuItem{Label: label, Accelerator: accel, Click: func(_ *mygo.MenuItem, w *mygo.Window) {
				if plat.appOf(w) != a {
					plat.ShowMain()
				}
				winUpdate(win, fn)
			}}
		}
		mapItem := func(label, accel string, fn func(a *app)) *mygo.MenuItem {
			return &mygo.MenuItem{Label: label, Accelerator: accel, Click: func(_ *mygo.MenuItem, w *mygo.Window) {
				b, to := plat.appOf(w), win
				if b != a {
					to = w
				}
				winUpdate(to, func() { fn(b) })
			}}
		}
		mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
			{Label: "MyMind", Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleAbout},
				item("检查更新…", "", plat.CheckUpdates),
				mygo.Separator(),
				item("设置…", "CmdOrCtrl+,", a.openSettings),
				mygo.Separator(),
				{Role: mygo.RoleHide},
				{Role: mygo.RoleHideOthers},
				{Role: mygo.RoleUnhide},
				mygo.Separator(),
				{Role: mygo.RoleQuit},
			}},
			{Label: "文件", Submenu: []*mygo.MenuItem{
				item("新建导图", "CmdOrCtrl+N", a.newMap),
				item("从模板新建…", "CmdOrCtrl+Shift+N", func() { defer wrote(inWindows); a.templatesOpen = true }),
				item("打开文件夹…", "CmdOrCtrl+O", a.pickWorkspace),
				item("截图…", "", a.screenshot),
				mapItem("保存", "CmdOrCtrl+S", (*app).save),
				mapItem("历史版本…", "CmdOrCtrl+Shift+H", (*app).openHistory),
				mygo.Separator(),
				item("快速记录…", "", plat.ShowCapture),
				item("打开收件箱", "", func() { _ = a.open(a.inboxPath()) }),
				// No key of its own: 前往's 收集 has the places' (⌥⌘3), and
				// ⌘⇧L, which this took first, is the canvas's 关联线.
				item("打开收集", "", a.showLibrary),
				item("收藏剪贴板到收集", "", a.clipFromShortcut),
				mygo.Separator(),
				item("导入 XMind…", "CmdOrCtrl+Shift+I", a.askImportXMind),
				item("导入 Markdown / OPML…", "", a.askImportOutline),
				item("导入文件夹里的文档…", "", a.askImportFolder),
				mygo.Separator(),
				item("导入 flomo、Notion 导出的笔记…", "", a.askImportNotesFile),
				item("导入 Obsidian 库或笔记文件夹…", "", a.askImportNotesFolder),
				mygo.Separator(),
				mapItem("导出为图片…", "CmdOrCtrl+Shift+E", (*app).askExportImage),
				mapItem("导出为 Markdown…", "", (*app).askExportMarkdown),
				mapItem("导出为 XMind…", "", (*app).askExportXMind),
				mapItem("导出为 OPML…", "", (*app).askExportOPML),
				mapItem("导出任务到日历（.ics）…", "", (*app).askExportICS),
				mapItem("导出演说为 PDF…", "", (*app).askExportSlides),
				mapItem("复制当前画布为 Markdown", "CmdOrCtrl+Shift+C", (*app).copyMarkdown),
				mygo.Separator(),
				{Role: mygo.RoleClose},
			}},
			{Role: mygo.RoleEditMenu},
			{Label: "前往", Submenu: []*mygo.MenuItem{
				mapItem("命令面板…", "CmdOrCtrl+K", func(a *app) { a.openPalette(paletteAll) }),
				mapItem("快速切换导图…", "CmdOrCtrl+P", func(a *app) { a.openPalette(paletteMaps) }),
				mapItem("搜索所有导图…", "CmdOrCtrl+Shift+F", func(a *app) { a.openPalette(paletteSearch) }),
				mygo.Separator(),
				mapItem("后退", "CmdOrCtrl+[", (*app).goBack),
				mapItem("前进", "CmdOrCtrl+]", (*app).goForward),
				mygo.Separator(),
				item("今天", "CmdOrCtrl+Alt+1", a.goToday),
				item("项目", "CmdOrCtrl+Alt+2", a.showProjects),
				item("收集", "CmdOrCtrl+Alt+3", a.goCollect),
				item("技能", "CmdOrCtrl+Alt+4", a.showSkills),
				item("记一条…", "CmdOrCtrl+J", a.openBar),
				item("收工…", "", func() { a.goToday(); a.startWrapUp() }),
				mygo.Separator(),
				// What changes the map, or how it shows, is done to the map
				// seen: with 今天, 收集 or 技能 over it, these show it first
				// (menuOnMap, menuView), where they changed it behind the page.
				mapItem("聚焦所选分支", "Alt+Enter", func(a *app) { a.menuOnMap(func() { a.focusOn(a.selected) }) }),
				mapItem("退出聚焦", "", func(a *app) { a.menuOnMap(func() { a.focusOn("") }) }),
				mygo.Separator(),
				mapItem("全部折叠", "", func(a *app) { a.menuOnMap(a.foldAll) }),
				mapItem("全部展开", "Alt+0", func(a *app) { a.menuOnMap(func() { a.expandTo(0) }) }),
				mapItem("展开到第 1 层", "Alt+1", func(a *app) { a.menuOnMap(func() { a.expandTo(1) }) }),
				mapItem("展开到第 2 层", "Alt+2", func(a *app) { a.menuOnMap(func() { a.expandTo(2) }) }),
				mapItem("展开到第 3 层", "Alt+3", func(a *app) { a.menuOnMap(func() { a.expandTo(3) }) }),
			}},
			{Label: "视图", Submenu: []*mygo.MenuItem{
				mapItem("导图", "CmdOrCtrl+1", func(a *app) { a.menuView(viewMap) }),
				mapItem("大纲", "CmdOrCtrl+2", func(a *app) { a.menuView(viewOutline) }),
				mapItem("看板", "CmdOrCtrl+3", func(a *app) { a.menuView(viewBoard) }),
				mapItem("时间线", "CmdOrCtrl+4", func(a *app) { a.menuView(viewTimeline) }),
				mapItem("总览", "CmdOrCtrl+5", func(a *app) { a.menuView(viewOverview) }),
				mapItem("图解", "CmdOrCtrl+6", func(a *app) { a.menuView(viewDiagram) }),
				mygo.Separator(),
				mapItem("在导图中查找", "CmdOrCtrl+F", func(a *app) { defer wrote(inMap); a.menuView(viewMap); a.searchOpen = true }),
				mygo.Separator(),
				mapItem("显示/隐藏右侧面板", "CmdOrCtrl+Alt+I", (*app).togglePanel),
				mygo.Separator(),
				mapItem("显示全部主题", "", func(a *app) { defer wrote(inMap); a.menuView(viewMap); a.taskFilter = taskFilterNone }),
				mapItem("只亮没做完的任务", "", func(a *app) { defer wrote(inMap); a.menuView(viewMap); a.taskFilter = taskFilterOpen }),
				mapItem("只亮本周的任务", "", func(a *app) { defer wrote(inMap); a.menuView(viewMap); a.taskFilter = taskFilterWeek }),
				mygo.Separator(),
				// The canvas's lenses (lens.go), as its row at the lower left.
				{Label: "镜头", Submenu: []*mygo.MenuItem{
					mapItem("分支", "", func(a *app) { a.menuLens(lensBranch) }),
					mapItem("新旧", "", func(a *app) { a.menuLens(lensAge) }),
					mapItem("来源", "", func(a *app) { a.menuLens(lensSrc) }),
					mapItem("进度", "", func(a *app) { a.menuLens(lensTask) }),
				}},
				mygo.Separator(),
				mapItem("放大", "CmdOrCtrl+=", func(a *app) { a.zoomStep(true) }),
				mapItem("缩小", "CmdOrCtrl+-", func(a *app) { a.zoomStep(false) }),
				mapItem("实际大小", "CmdOrCtrl+0", func(a *app) { a.setZoom(1) }),
				mapItem("回到中心", "CmdOrCtrl+Shift+0", (*app).recenter),
				mygo.Separator(),
				mapItem("开始演说", "CmdOrCtrl+Enter", func(a *app) { a.startPresenting("") }),
				mapItem("新建画布", "CmdOrCtrl+T", (*app).menuNewSheet),

				mygo.Separator(),
				{Role: mygo.RoleToggleFullScreen},
			}},
			{Role: mygo.RoleWindowMenu},
			{Label: "帮助", Submenu: []*mygo.MenuItem{
				item("快捷键", "CmdOrCtrl+Shift+/", func() { defer wrote(inWindows); a.cheatsOpen = true }),
				item("连接 AI 编程工具（MCP）…", "", func() { defer wrote(inWindows); a.mcpOpen = true }),
				mygo.Separator(),
				item(revealWord()+"截图记录", "", func() { plat.ShowInFolder(shotLogPath()) }),
				item("导出诊断信息…", "", a.askExportDiagnostics),
			}},
		}))
	})
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { a.flush(); plat.flushMaps() })
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	a.flush()
}

// desktopReady sets up what a desktop has and a phone has not: the
// shortcuts of the whole system, the screenshot's, the tray, the icon.
func (d *desktop) desktopReady(a *app) {
	plat := d
	if err := plat.SetCaptureKey(a.captureKey()); err != nil {
		log.Printf("快速记录快捷键 %s: %v", a.captureKey(), err)
		logShot("注册快速记录快捷键 %s 失败：%v", a.captureKey(), err)
	} else {
		logShot("已注册快速记录快捷键 %s", a.captureKey())
	}
	if err := plat.SetClipKey(a.clipKey()); err != nil {
		log.Printf("收藏剪贴板快捷键 %s: %v", a.clipKey(), err)
		logShot("注册收藏剪贴板快捷键 %s 失败：%v", a.clipKey(), err)
	} else {
		logShot("已注册收藏剪贴板快捷键 %s", a.clipKey())
	}
	// The last screenshot never ended: the app quit in it, most
	// likely. The system's tool is offered.
	if log := plat.ShotLog(); shotUnfinished(log) {
		logShot("上次截图没有完成")
		a.showShotAlert("上次截图没有完成",
			"截图时 MyMind 可能意外退出了。截图记录在「帮助 → "+revealWord()+"截图记录」里，可以发给开发者。", false)
	}
	screenshot.WatchMenus() // the shortcuts work with a menu open too
	if err := plat.SetShotKey(a.shotKey()); err != nil {
		log.Printf("截图快捷键 %s: %v", a.shotKey(), err)
		logShot("注册截图快捷键 %s 失败：%v", a.shotKey(), err)
	} else {
		logShot("已注册截图快捷键 %s", a.shotKey())
	}
	plat.SetTray(!a.cfg.NoTray)
	if a.cfg.Icon != "" {
		plat.SetAppIcon(appIconPNG(a.cfg.Icon), trayIcon(a.cfg.Icon))
	}
}
