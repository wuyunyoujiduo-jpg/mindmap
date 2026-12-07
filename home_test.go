package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

func TestHome(t *testing.T) {
	a, tt := newTestApp(t)
	for i := range 4 {
		clip, err := a.addClipText(fmt.Sprintf("资料 %d", i), "手动")
		if err != nil {
			t.Fatal(err)
		}
		clip.Created = testNow.Add(-time.Duration(i) * time.Hour)
	}
	toPlaceAll(a)
	a.showProjects()
	tt.Frame()
	if err := tt.Click("今天"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.libOpen || !a.tasks.open {
		t.Fatal("今天 not shown")
	}
	// Today's page: what waits is a band of lines under the tasks; its
	// cards, with all that can be done, are the list's of the left column.
	for _, want := range []string{"今天", "等着归位", "记下的 资料 0", "去整理"} {
		if !tt.HasText(want) {
			t.Fatalf("no %q: %q", want, tt.Texts())
		}
	}
	if tt.HasText("操作 资料 0") {
		t.Fatal("a card of what waits is on today's page")
	}
	snapshot(t, tt, "home")
	if err := tt.Click("去整理"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.tasks.view != tasksWaiting || !tt.HasText("操作 资料 0") {
		t.Fatalf("the list of what waits is not shown: %q", tt.Texts())
	}
	snapshot(t, tt, "home-waiting")
	a.tasks.view = tasksToday
	tt.Frame()

	// The line: a day makes it a task, else it is a note of 随记.
	if err := tt.Click("记一条随记或任务"); err != nil {
		t.Fatal(err)
	}
	tt.Type("今天 写周报 !高")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.homeDraft != "" || !tt.HasText("任务 写周报") {
		t.Fatalf("no task: %q %q", a.homeDraft, tt.Texts())
	}
	// On 今天 a plain line is a task too, until the bar is told otherwise.
	tt.Type("随记来了")
	tt.Frame()
	if !tt.HasText("记为 任务 · 今天") {
		t.Fatalf("not read as a task on 今天: %q", tt.Texts())
	}
	if err := tt.Click("记为什么"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("记为 随记") {
		t.Fatalf("not made a thought: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(a.lib.Clips) != 5 || a.lib.Clips[0].Text != "随记来了" || !isMemo(a.lib.Clips[0]) {
		t.Fatalf("no note: %d", len(a.lib.Clips))
	}
	snapshot(t, tt, "home-filled")
	// A note just written waits for nothing: it is at home in 收集.
	if a.lib.Clips[0].ToPlace {
		t.Fatal("a note just written waits for a place")
	}
	// Asked to be placed, it waits with the inbox's task; let off, it
	// waits no more, and comes back when that is undone.
	toPlaceAll(a)
	tt.Frame()
	if err := tt.RightClick("记下的 资料 0"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("不用归位了，留在收集"); err != nil {
		t.Fatalf("%v: %q", err, tt.Menu())
	}
	tt.Frame()
	tt.Frame()
	if n := len(a.waiting()); n != 5 || !tt.HasText("撤销") {
		t.Fatalf("left in 收集 %d: %q", n, tt.Texts())
	}
	snapshot(t, tt, "home-kept")
	if err := tt.Click("撤销"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if tt.HasText("撤销") {
		t.Fatal("still said left")
	}
	if n := len(a.waiting()); n != 6 || tt.HasText("待归位") {
		t.Fatalf("lately %d: %q", n, tt.Texts())
	}
	if !tt.HasText(testNow.Format("2006-01-02") + " · " + weekdays[testNow.Weekday()] + " · W41") {
		t.Fatalf("the day's line: %q", tt.Texts())
	}
	// However old, what was asked to be placed waits; what was not, never did.
	a.lib.Clips[0].Created = testNow.AddDate(0, 0, -30)
	if n := len(a.waiting()); n != 6 {
		t.Fatalf("an old clip asked to be placed left by itself: %d", n)
	}
	a.lib.Clips[0].ToPlace = false
	a.lib.Version++ // as a write of the clip counts: what waits is worked out of the library as it stands
	if n := len(a.waiting()); n != 5 {
		t.Fatalf("a clip not to place waits: %d", n)
	}
	a.lib.Clips[0].ToPlace = true
	a.lib.Version++
	a.lib.Clips[0].Created = testNow
	// What can be done with a card is under the key at its corner, on the
	// list of what waits.
	a.tasks.view = tasksWaiting
	tt.Frame()
	row, _ := tt.Find("记下的 随记来了")
	tt.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
	tt.Frame()
	if err := tt.Click("操作 随记来了"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("放到导图…"); err != nil {
		t.Fatalf("%v: %q", err, tt.Menu())
	}
	tt.Frame()
	if !a.paletteOpen || a.paletteMode != paletteAttach {
		t.Fatal("no topic asked for")
	}
	a.paletteOpen = false
	tt.Frame()
}

// The list's keys go through its maps; dark, the pages read as well.
func TestHomeDaysKeysAndDark(t *testing.T) {
	a, tt := newTestApp(t)
	for i := range 3 {
		clip, err := a.addClipText(fmt.Sprintf("第 %d 条", i), "手动")
		if err != nil {
			t.Fatal(err)
		}
		clip.Created = testNow.Add(-time.Duration(i) * 24 * time.Hour)
	}
	tt.SetDark(true)
	a.libOpen, a.tasks.open = true, true
	tt.Frame()
	snapshot(t, tt, "home-dark")
	a.tasks.open = false
	tt.Frame()
	snapshot(t, tt, "library-dark")
}

func TestMidEllipsis(t *testing.T) {
	if s := midEllipsis("短名字", 200); s != "短名字" {
		t.Fatalf("short %q", s)
	}
	s := midEllipsis("资料 6：关于工作的一些记录和后续安排", 120)
	if []rune(s)[0] != '资' || !strings.HasSuffix(s, "安排") || !strings.Contains(s, "…") {
		t.Fatalf("cut %q", s)
	}
}

// #标签 in the palette finds what carries the tag: notes, clips, topics.
func TestPaletteTag(t *testing.T) {
	a, _ := newTestApp(t)
	a.addMemo("列表可以用虚拟滚动 #性能", "随记")
	a.addMemo("周末去爬山", "随记")
	a.paletteMode, a.paletteQuery = paletteAll, "#性能"
	var kinds []string
	for _, it := range a.paletteItems() {
		kinds = append(kinds, it.kind+":"+it.title)
	}
	if len(kinds) != 2 || kinds[0] != "随记:列表可以用虚拟滚动 #性能" || kinds[1] != "主题:列表加载慢" {
		t.Fatalf("items %q", kinds)
	}
}

// The window's controls sit over the map's bar: what is in it keeps clear.
func TestRailClearsWindowControls(t *testing.T) {
	_, tt := newTestApp(t)
	tt.SetTitleBar(ui.TitleBar{Height: 38, Left: 80})
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("导图颜色")
	if !ok || r.X < 80+12 {
		t.Fatalf("the map's title starts at %v, under the window's controls", r.X)
	}
}

// The topic's panel is put away at first, the canvas having the room; the
// toolbar's button shows it, and the choice is kept.
func TestPanelPutAway(t *testing.T) {
	dir := t.TempDir()
	a := newApp(&fakePlatform{}, config{Dir: dir})
	a.now = func() time.Time { return testNow }
	tt := newTester(a.view, 1280, 800)
	a.openDir(dir)
	if len(a.files) > 0 {
		_ = a.open(a.files[0].Path)
	}
	a.libOpen = false
	tt.Frame()
	if _, ok := tt.Find("备注内容"); ok || !a.panelOff {
		t.Fatalf("the panel shows at first: %q", tt.Texts())
	}
	snapshot(t, tt, "map-panel-away")
	if err := tt.Click("主题面板"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("备注内容"); !ok || !a.cfg.PanelOpen {
		t.Fatalf("the panel is not shown: %q", tt.Texts())
	}
}

// TestHomeTicksAndReads: a task ticked on 今天 is done; the line says what
// it reads of what is written in it.
func TestHomeTicksAndReads(t *testing.T) {
	a, tt := newTestApp(t)
	a.addTask("今天 写周报", nil)
	a.showLibrary()
	a.tasks.open = true
	tt.Frame()
	if len(a.doneToday(testNow)) != 0 {
		t.Fatal("nothing is done yet")
	}
	if err := tt.Click("完成 写周报"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if len(a.doneToday(testNow)) != 1 || !tt.HasText("已完成") {
		t.Fatalf("the task done is not shown: %q", tt.Texts())
	}
	if err := tt.Click("记一条随记或任务"); err != nil {
		t.Fatal(err)
	}
	tt.Type("周五 给客户发报价单 #报价")
	tt.Frame()
	for _, want := range []string{"记下", "任务 · 周五", "加图片", "编号列表"} {
		if !tt.HasText(want) {
			t.Fatalf("the line does not say %q: %q", want, tt.Texts())
		}
	}
	snapshot(t, tt, "home-typed")

	// A # offers the tags used last; a click writes one.
	for i, tag := range []string{"会议", "产品"} {
		cl, _ := a.addMemo("旧的一条 #"+tag, "手动")
		cl.Created = testNow.Add(time.Duration(i) * time.Minute)
	}
	a.homeDraft = "新的想法 #"
	tt.Frame()
	if got := a.recentTags("", 6); len(got) < 2 || got[0] != "产品" {
		t.Fatalf("tags offered %q", got)
	}
	if err := tt.Click("用标签 会议"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.homeDraft != "新的想法 #会议 " || tt.HasText("用标签 产品") {
		t.Fatalf("draft %q", a.homeDraft)
	}
	a.homeDraft = "要点"
	tt.Frame()
	tt.Click("圆点列表")
	tt.Frame()
	tt.Click("编号列表")
	tt.Frame()
	if a.homeDraft != "要点\n- \n1. " {
		t.Fatalf("lists %q", a.homeDraft)
	}

	// An @ offers the notes kept last; the one chosen is kept as a
	// reference, and shows under the note's words, going to it.
	a.homeDraft = "接着上次的想法 @"
	tt.Frame()
	old := a.clipsNamed("", 1)[0]
	if err := tt.Click("引用 " + refName(old)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	a.homeDraft += "**要紧**"
	a.saveHomeLine()
	toPlaceAll(a)
	a.tasks.view = tasksWaiting // where a note shows whole, with what it refers to
	tt.Frame()
	kept := a.clipsNamed("接着上次", 1)
	if len(kept) != 1 || !strings.Contains(kept[0].Text, "<clip:"+old.ID+">") {
		t.Fatalf("reference not kept: %+v", kept)
	}
	if !tt.HasText("前往引用 "+refName(old)) || tt.HasText("<clip:") {
		t.Fatalf("reference not shown: %q", tt.Texts())
	}
	snapshot(t, tt, "home-refs")
}

// TestGroundChosen: the window's ground is white until another is chosen
// in the settings, which is kept.
func TestGroundChosen(t *testing.T) {
	a, tt := newTestApp(t)
	a.showLibrary()
	a.tasks.open = true
	tt.Frame()
	if groundNow().key != "" || ground(a.theme()) != style.Hex("#F2F3F6") {
		t.Fatalf("the ground is %q", groundNow().name)
	}
	snapshot(t, tt, "ground-gray")
	a.openSettings()
	tt.Frame()
	if err := tt.Click("底色 淡紫"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.cfg.Ground != "violet" || loadConfig().Ground != "violet" {
		t.Fatalf("ground %q", a.cfg.Ground)
	}
	a.settingsOpen = false
	tt.Frame()
	snapshot(t, tt, "ground-violet")
}

// The one bar, at the foot of every page of lists: one line until it is
// written in; what there is already shows over it; a ? asks the AI.
func TestOneBar(t *testing.T) {
	a, tt := newTestApp(t)
	if _, err := a.addMemo("缓存要加随机过期时间", "手动"); err != nil {
		t.Fatal(err)
	}
	a.showProjects()
	tt.Frame()
	if !tt.HasText("写随记、加任务，或者问 AI…") || tt.HasText("加粗") {
		t.Fatalf("the bar is not one line on 项目: %q", tt.Texts())
	}
	snapshot(t, tt, "bar-closed")
	if err := tt.Click("记一条随记或任务"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !a.barOpen || !tt.HasText("B") {
		t.Fatal("the bar did not open with its tools")
	}
	tt.Type("缓存")
	tt.Frame()
	if !tt.HasText("已经有的") {
		t.Fatalf("what there is already is not shown: %q", tt.Texts())
	}
	snapshot(t, tt, "bar-found")
	a.homeDraft = "每周五 写周报"
	tt.Frame()
	if !tt.HasText("任务 · 周五 · 每周五") {
		t.Fatalf("not read as a task that repeats: %q", tt.Texts())
	}
	snapshot(t, tt, "bar-task")
	a.homeDraft = "https://example.com/a 一篇文章"
	tt.Frame()
	if !tt.HasText("收藏链接") {
		t.Fatal("not read as a link")
	}
	// A ? asks the AI, in its panel.
	a.homeDraft = "? 缓存怎么设计"
	tt.Frame()
	if !tt.HasText("问 AI") {
		t.Fatal("not read as a question")
	}
	a.saveHomeLine()
	tt.Frame()
	if !a.aiOpen || a.homeDraft != "" {
		t.Fatalf("the AI was not asked: open %v, draft %q", a.aiOpen, a.homeDraft)
	}
}

// What waits for a place says one by its words alone, with no AI asked,
// and one key puts it there.
func TestWaitingSaysItsPlace(t *testing.T) {
	a, tt := newTestApp(t)
	clip, err := a.addClipText("登录 功能", "手动")
	if err != nil {
		t.Fatal(err)
	}
	toPlaceAll(a)
	a.showLibrary()
	a.tasks.open = true
	tt.Frame()
	tt.Frame()
	p, ok := a.nearPlace("c:"+clip.ID, clip)
	if !ok || !strings.Contains(p.label, "登录") {
		t.Fatalf("no place by its words: %+v %v", p, ok)
	}
	if !tt.HasText("→ " + shortPlace(p)) { // the line of today's page says it too
		t.Fatalf("the line does not say it: %q", tt.Texts())
	}
	a.tasks.view = tasksWaiting
	tt.Frame()
	if !tt.HasText("→ " + shortPlace(p)) {
		t.Fatalf("the card does not say it: %q", tt.Texts())
	}
	snapshot(t, tt, "today-places")
	if err := tt.Click("放过去 " + clip.Label()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.clipBacklinks(clip.ID)) != 1 {
		t.Fatal("not put there")
	}
}

// A thought is made a task by a link, and a task kept as a thought: each
// stays what it is, in its own place.
func TestThoughtAndTask(t *testing.T) {
	a, tt := newTestApp(t)
	memo, err := a.addMemo("换一家云服务商 #运维\n比较价格和迁移成本", "手动")
	if err != nil {
		t.Fatal(err)
	}
	toPlaceAll(a)
	a.openTasks()
	a.tasks.view = tasksWaiting
	tt.Frame()
	if err := tt.Click("操作 换一家云服务商 #运维"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	if err := tt.ChooseMenuItem("转成任务"); err != nil {
		t.Fatalf("%v: %q", err, tt.Menu())
	}
	tt.Frame()
	tt.Frame()
	var made *taskItem
	for _, it := range a.taskItems() {
		if it.node.Title == "换一家云服务商" {
			made = &it
		}
	}
	if made == nil || made.path != a.inboxPath() || !slices.Contains(made.node.Links, clipScheme+memo.ID) {
		t.Fatalf("no task of the thought: %+v", made)
	}
	if a.lib.Find(memo.ID) == nil {
		t.Fatal("the thought did not stay")
	}
	// The task's details read the thought it came of.
	a.tasks.sel = made.key()
	tt.Frame()
	if !tt.HasText("比较价格和迁移成本") {
		t.Fatalf("the thought is not read in the task: %q", tt.Texts())
	}
	snapshot(t, tt, "task-thought")

	// A task kept as a thought links to it; made one, it is a task no more.
	a.addTask("给车做保养", nil)
	var car taskItem
	for _, it := range a.taskItems() {
		if it.node.Title == "给车做保养" {
			car = it
		}
	}
	n := len(a.lib.Clips)
	a.taskToMemo(car, true)
	if len(a.lib.Clips) != n+1 || len(a.taskClips(find2(a, "给车做保养"))) != 1 {
		t.Fatalf("not kept as a thought: %d %d %+v", n, len(a.lib.Clips), find2(a, "给车做保养").Links)
	}
	a.taskToMemo(car, false)
	if find2(a, "给车做保养") != nil {
		t.Fatal("the task stayed")
	}
}

// find2 is the task of a title among every map's, or nil.
func find2(a *app, title string) *model.Node {
	a.tasks.read = time.Time{}
	for _, it := range a.taskItems() {
		if it.node.Title == title {
			return it.node
		}
	}
	return nil
}

// TestLateTasksPutOnToday: the heading of what is late puts it all on
// today, and that can be taken back.
func TestLateTasksPutOnToday(t *testing.T) {
	a, tt := newTestApp(t)
	a.addTask("写周报", nil)
	a.addTask("交报销", nil)
	late := today(a.now()).AddDate(0, 0, -3)
	for _, it := range a.taskItems() {
		a.setTaskDay(it, &late)
	}
	a.openTasks()
	tt.Frame()
	if !tt.HasText("已逾期") {
		t.Fatalf("nothing is late: %q", tt.Texts())
	}
	if err := tt.Click("顺延到今天"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	for _, it := range a.taskItems() {
		if it.done() {
			continue
		}
		if d := it.date(); d == nil || !sameDay(*d, a.now()) {
			t.Fatalf("%s is on %v", it.node.Title, d)
		}
	}
	if tt.HasText("已逾期") || a.noticeUndo == nil {
		t.Fatalf("still late, or no way back: %q", tt.Texts())
	}
	a.noticeUndo()
	for _, it := range a.taskItems() {
		if it.done() {
			continue
		}
		if d := it.date(); d == nil || !sameDay(*d, late) {
			t.Fatalf("%s is not back: %v", it.node.Title, d)
		}
	}
}

// TestTodayOnAWideWindow: in a wide window what waits stands beside the
// tasks, in a column of its own, not under them with half the window
// empty; with a task's details open, or in a narrow window, it is the
// band under them again.
func TestTodayOnAWideWindow(t *testing.T) {
	a, tt := newTestApp(t)
	a.addTask("今天 写周报", nil)
	a.addTask("交报销", nil)
	for _, s := range []string{"周报模板改成三段式：做了什么、卡在哪、下周做什么", "买了永久的流量", "换一家云服务商，比较价格和迁移成本"} {
		if _, err := a.addMemo(s, "手动"); err != nil {
			t.Fatal(err)
		}
	}
	toPlaceAll(a)
	a.openTasks()
	tt.Resize(2000, 1000)
	tt.Frame()
	tt.Frame()
	rail, ok := tt.Find("记下的 买了永久的流量")
	list, ok2 := tt.Find("任务 写周报")
	if !ok || !ok2 || rail.X < list.X+list.W-1 {
		t.Fatalf("what waits is not beside the tasks: %v %v", rail, list)
	}
	snapshot(t, tt, "today-wide")
	// A task chosen in the list: its details are beside the list, and what
	// waits is under the tasks, not a column between the two.
	if err := tt.Click("任务 写周报"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	under, _ := tt.Find("记下的 买了永久的流量")
	list2, _ := tt.Find("任务 写周报")
	sheet, ok := tt.Find("任务备注")
	if !ok || under.Y < list2.Y+list2.H || under.X >= sheet.X || list2.X != list.X {
		t.Fatalf("with a task chosen: waiting %v, the task %v (was %v), its details %v", under, list2, list, sheet)
	}
	// The list takes the room up to the details: no blank column between.
	if gap := sheet.X - (list2.X + list2.W); gap > 80 {
		t.Fatalf("a blank of %v between the task %v and its details %v", gap, list2, sheet)
	}
	snapshot(t, tt, "today-wide-detail")
	// Chosen from what waits beside the tasks, the column stays, its
	// details beside it.
	a.tasks.sel = ""
	tt.Frame()
	tt.Frame()
	if err := tt.Click("记下的 交报销"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	stays, _ := tt.Find("记下的 交报销")
	list3, _ := tt.Find("任务 写周报")
	if a.tasks.sel == "" || stays.X < list3.X+list3.W-1 {
		t.Fatalf("chosen from what waits, its column left: %v %v", stays, list3)
	}
	a.tasks.sel = ""
	tt.Resize(1280, 800)
	tt.Frame()
	tt.Frame()
	band, _ := tt.Find("记下的 买了永久的流量")
	list, _ = tt.Find("任务 写周报")
	if band.Y < list.Y+list.H {
		t.Fatalf("narrow, what waits is not under the tasks: %v %v", band, list)
	}
}

// toPlaceAll has every clip wait for a place, as one the user asked to
// place later does: no clip waits by itself.
func toPlaceAll(a *app) {
	for _, cl := range a.lib.Clips {
		cl.ToPlace = true
	}
	a.lib.Version++ // as the writes of the clips count: what waits is worked out of the library as it stands
}
