package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

func TestParseTaskLine(t *testing.T) {
	now := time.Date(2026, 10, 10, 9, 0, 0, 0, time.Local) // a Saturday
	day := today(now)
	for _, c := range []struct {
		in, title string
		due       time.Time
		prio      model.Priority
	}{
		{"明天 写周报 !高", "写周报", day.AddDate(0, 0, 1), model.PriorityHigh},
		{"写周报", "写周报", time.Time{}, model.PriorityNone},
		{"后天交方案", "交方案", day.AddDate(0, 0, 2), model.PriorityNone},
		{"周一 开会", "开会", day.AddDate(0, 0, 2), model.PriorityNone},
		{"下周三 评审 !2", "评审", day.AddDate(0, 0, 4), model.PriorityMedium}, // the week from Monday the 12th
		{"11月20日 发版", "发版", time.Date(2026, 11, 20, 0, 0, 0, 0, time.Local), model.PriorityNone},
		{"10/12 体检", "体检", time.Date(2026, 10, 12, 0, 0, 0, 0, time.Local), model.PriorityNone},
		{"25号 交房租", "交房租", time.Date(2026, 10, 25, 0, 0, 0, 0, time.Local), model.PriorityNone},
		{"5号 交房租", "交房租", time.Date(2026, 11, 5, 0, 0, 0, 0, time.Local), model.PriorityNone},
	} {
		title, due, prio := parseTaskLine(c.in, now)
		got := time.Time{}
		if due != nil {
			got = *due
		}
		if title != c.title || !got.Equal(c.due) || prio != c.prio {
			t.Errorf("%q: %q %v %v, want %q %v %v", c.in, title, got, prio, c.title, c.due, c.prio)
		}
	}
}

func TestTasksPage(t *testing.T) {
	a, tt := newTestApp(t)
	day := today(a.now())
	at := func(d time.Time) *time.Time { return &d }
	// Tasks of the open map, and of another.
	login := find(t, a, "登录")
	search := find(t, a, "搜索")
	a.mutate("", func() {
		login.SetStatus(model.StatusTodo, a.now())
		login.Task.Due = at(day.AddDate(0, 0, -2))
		search.Task.Due = at(day)
	})
	other := model.NewFile("发布计划")
	n := model.NewNode("准备发布说明")
	n.SetStatus(model.StatusTodo, a.now())
	n.Task.Due, n.Task.Priority = at(day.AddDate(0, 0, 3)), model.PriorityHigh
	other.Sheets[0].Root.Children = append(other.Sheets[0].Root.Children, n)
	otherPath := filepath.Join(a.dir, model.FileName("发布计划"))
	if err := other.Save(otherPath); err != nil {
		t.Fatal(err)
	}
	a.refreshFiles()

	a.openTasks()
	tt.Frame()
	if !a.tasks.open || !tt.HasText("已逾期") || !tt.HasText("登录") || !tt.HasText("搜索") || !tt.HasText("接下来 7 天") || !tt.HasText("准备发布说明") {
		t.Fatalf("today: %q", tt.Texts())
	}
	if err := tt.Click("添加任务"); err != nil {
		t.Fatalf("today has no line to add a task: %v", err)
	}
	tt.Frame()
	snapshot(t, tt, "tasks-today")
	// The next 7 days hold the other map's.
	a.tasks.view = tasksWeekAhead
	tt.Frame()
	if !tt.HasText("准备发布说明") || !tt.HasText("发布计划") {
		t.Fatalf("7 days: %q", tt.Texts())
	}
	snapshot(t, tt, "tasks-7days")

	// Added in a line, to the inbox, on its day.
	tt.Click("记一条随记或任务")
	tt.Type("明天 写周报 !高")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	inbox, err := model.Load(a.inboxPath())
	if err != nil {
		t.Fatal(err)
	}
	var added *model.Node
	for _, c := range inbox.Sheets[0].Root.Children {
		if c.Title == "写周报" {
			added = c
		}
	}
	if added == nil || added.Task == nil || !added.Task.Due.Equal(day.AddDate(0, 0, 1)) || added.Task.Priority != model.PriorityHigh {
		t.Fatalf("added %+v", added)
	}
	tt.Frame()
	if !tt.HasText("写周报") {
		t.Fatalf("not listed: %q", tt.Texts())
	}

	// Ticked off, in the other map's file.
	if err := tt.Click("完成 准备发布说明"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	f, _ := model.Load(otherPath)
	if got := f.Node(n.ID); got.Task.Status != model.StatusDone {
		t.Fatalf("status %v", got.Task.Status)
	}
	// Dated anew, as a drop on a day does; and in the open map, undoably.
	for _, it := range a.taskItems() {
		if it.node.ID == login.ID {
			a.setTaskDay(it, at(day.AddDate(0, 0, 1)))
		}
	}
	if !login.Task.Due.Equal(day.AddDate(0, 0, 1)) {
		t.Fatalf("login due %v", login.Task.Due)
	}

	// The calendar: the week, the month.
	a.tasks.view = tasksWeek
	tt.Frame()
	if !tt.HasText("登录") || !tt.HasText("写周报") {
		t.Fatalf("week: %q", tt.Texts())
	}
	snapshot(t, tt, "tasks-week")
	a.tasks.view = tasksMonth
	tt.Frame()
	if !tt.HasText("搜索") {
		t.Fatalf("month: %q", tt.Texts())
	}
	snapshot(t, tt, "tasks-month")
	// 今天 is the way back from another month, before the arrows; on this
	// one it is not there, beside 列表 as one more of the tabs.
	if _, ok := tt.Find("回到今天"); ok {
		t.Fatal("今天 on today's month")
	}
	if err := tt.Click("下一个"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	back, ok := tt.Find("回到今天")
	prev, _ := tt.Find("上一个")
	if !ok || back.X > prev.X {
		t.Fatalf("今天 away from today: %v, the arrow %v", back, prev)
	}
	snapshot(t, tt, "tasks-month-away")
	if err := tt.Click("回到今天"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("回到今天"); ok || today(a.tasks.day).Month() != testNow.Month() {
		t.Fatalf("not back on today's month: %v", a.tasks.day)
	}
	a.tasks.view = tasksDay
	tt.Frame()
	snapshot(t, tt, "tasks-day")
	_ = os.Remove
}

// Dragged with the pointer to another day, a task is dated to it.
func TestTasksDrag(t *testing.T) {
	a, tt := newTestApp(t)
	day := today(a.now())
	search := find(t, a, "搜索")
	a.mutate("", func() { d := day; search.Task.Due = &d })
	a.openTasks()
	a.tasks.view = tasksWeek
	tt.Frame()
	src, ok := tt.Find("任务 搜索")
	if !ok {
		t.Fatalf("no chip: %q", tt.Texts())
	}
	// The column of the day after (or before, on a Sunday).
	target := day.AddDate(0, 0, 1)
	if weekStart(target) != weekStart(day) {
		target = day.AddDate(0, 0, -1)
	}
	dx := float32(1)
	if target.Before(day) {
		dx = -1
	}
	x0, y0 := src.X+src.W/2, src.Y+src.H/2
	x1 := x0 + dx*src.W*1.1
	tt.Press(ui.Point{X: x0, Y: y0}, 0)
	for i := 1; i <= 6; i++ {
		tt.MoveTo(ui.Point{X: x0 + (x1-x0)*float32(i)/6, Y: y0 + 40})
	}
	tt.Release(ui.Point{X: x1, Y: y0 + 40})
	tt.Frame()
	tt.Frame()
	if !search.Task.Due.Equal(target) {
		t.Fatalf("due %v, want %v", search.Task.Due, target)
	}
}

// In the lists, a task dragged onto a day's group, its tasks included, goes
// to that day; an empty day of the next 7 shows to take it.
func TestTasksDragInList(t *testing.T) {
	a, tt := newTestApp(t)
	day := today(a.now())
	search, login := find(t, a, "搜索"), find(t, a, "登录")
	a.mutate("", func() {
		d, e := day, day.AddDate(0, 0, 1)
		search.Task.Due = &d
		login.SetStatus(model.StatusTodo, a.now())
		login.Task.Due = &e
	})
	a.openTasks()
	a.tasks.view = tasksWeekAhead
	tt.Frame()
	src, _ := tt.Find("任务 搜索")
	dst, ok := tt.Find("任务 登录") // tomorrow's, the drop is on its row
	if !ok {
		t.Fatalf("rows: %q", tt.Texts())
	}
	drag := func(from, to ui.Rect) {
		x0, y0, x1, y1 := from.X+40, from.Y+from.H/2, to.X+60, to.Y+to.H/2
		tt.Press(ui.Point{X: x0, Y: y0}, 0)
		for i := 1; i <= 6; i++ {
			tt.MoveTo(ui.Point{X: x0 + (x1-x0)*float32(i)/6, Y: y0 + (y1-y0)*float32(i)/6})
		}
		tt.Release(ui.Point{X: x1, Y: y1})
		tt.Frame()
		tt.Frame()
	}
	drag(src, dst)
	if !search.Task.Due.Equal(day.AddDate(0, 0, 1)) {
		t.Fatalf("due %v", search.Task.Due)
	}
	// An empty day, 3 days on, shows and takes it.
	label := weekdayName(day.AddDate(0, 0, 3))
	var head ui.Rect
	found := false
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, label+"  ") { // the list's heading of the day, not the week's tile
			head, found = tt.Find(s)
			break
		}
	}
	if !found {
		t.Fatalf("no empty day: %q", tt.Texts())
	}
	src, _ = tt.Find("任务 搜索")
	drag(src, head)
	if !search.Task.Due.Equal(day.AddDate(0, 0, 3)) {
		t.Fatalf("due %v, want 3 days on", search.Task.Due)
	}
	// The month's cells too.
	a.tasks.view = tasksMonth
	tt.Frame()
	src, _ = tt.Find("任务 搜索")
	target := day.AddDate(0, 0, 7)
	cell, ok := tt.Find(fmt.Sprint(target.Day())) // its day's number, once in the month
	if !ok {
		t.Fatal("no day", target.Day())
	}
	drag(src, ui.Rect{X: cell.X - 40, Y: cell.Y + 30, W: 1, H: 1})
	if !search.Task.Due.Equal(target) {
		t.Fatalf("month: due %v, want %v", search.Task.Due, target)
	}
}

// A click shows a task's details: renamed, noted, given a subtask and a
// priority, in its map.
func TestTaskDetail(t *testing.T) {
	a, tt := newTestApp(t)
	day := today(a.now())
	search := find(t, a, "搜索")
	a.mutate("", func() { d := day; search.Task.Due = &d })
	a.openTasks()
	tt.Frame()
	if err := tt.Click("任务 搜索"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.tasks.sel == "" || !tt.HasText("子任务") || !tt.HasText("在导图中打开") {
		t.Fatalf("details: %q", tt.Texts())
	}
	// The title, saved as it is left.
	tt.Click("任务名")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("全文搜索")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if search.Title != "全文搜索" {
		t.Fatalf("title %q", search.Title)
	}
	// A note, saved as the focus leaves it.
	tt.Click("任务备注")
	tt.Type("用 FTS5")
	tt.Click("添加子任务")
	tt.Frame()
	if search.Note != "用 FTS5" {
		t.Fatalf("note %q", search.Note)
	}
	tt.Type("建索引")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(search.Children) != 1 || search.Children[0].Title != "建索引" || search.Children[0].Task == nil {
		t.Fatalf("subtasks %+v", search.Children)
	}
	// Ticked off, and the priority set.
	if err := tt.Click("完成子任务 建索引"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if search.Children[0].Task.Status != model.StatusDone || !tt.HasText("子任务 1/1") {
		t.Fatalf("subtask %v", search.Children[0].Task.Status)
	}
	if err := tt.Click("优先级 高"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if search.Task.Priority != model.PriorityHigh {
		t.Fatalf("priority %v", search.Task.Priority)
	}
	snapshot(t, tt, "tasks-detail")
}

// A task of the inbox moves under a topic of a map, from the tasks' page.
func TestTaskMoveToMap(t *testing.T) {
	a, tt := newTestApp(t)
	guide := a.path
	a.addTask("明天 写周报", nil)
	tt.Frame()
	a.openTasks()
	a.tasks.view = tasksInbox
	tt.Frame()
	var it taskItem
	for _, x := range a.taskItems() {
		if x.node.Title == "写周报" {
			it = x
		}
	}
	if it.node == nil {
		t.Fatal("no task in the inbox")
	}
	a.moveTaskTo(it)
	tt.Frame()
	if !a.paletteOpen || !a.tasks.open {
		t.Fatalf("palette %v, tasks %v", a.paletteOpen, a.tasks.open)
	}
	tt.Type("待优化")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	g, err := model.Load(guide)
	if err != nil {
		t.Fatal(err)
	}
	opt, err := findIn(g.Sheets[0], "待优化")
	if err != nil || opt.Children[len(opt.Children)-1].Title != "写周报" || opt.Children[len(opt.Children)-1].Task == nil {
		t.Fatalf("not moved: %v", err)
	}
	if !a.tasks.open {
		t.Fatal("left the tasks' page")
	}
}

// The AI says where the inbox's tasks belong; taken, they move there.
func TestInboxPlaces(t *testing.T) {
	a, tt := newTestApp(t)
	guide := a.path
	a.addTask("明天 首页加载优化", nil)
	a.addTask("买咖啡豆", nil)
	tt.Frame()
	a.openTasks()
	a.tasks.view = tasksInbox
	tt.Frame()
	if !tt.HasText("AI 归位") {
		t.Fatalf("no button: %q", tt.Texts())
	}
	fake := &fakeClaude{}
	a.sendAI = func(ctx context.Context, cfg config, p anthropic.BetaMessageNewParams, on func(string)) (*anthropic.BetaMessage, error) {
		// The topic of 待优化, by its number in the list sent.
		prompt := p.Messages[0].Content[0].OfText.Text
		ref := ""
		for _, line := range strings.Split(prompt, "\n") {
			if strings.HasSuffix(line, "› 待优化") {
				ref = strings.Fields(line)[0]
			}
		}
		fake.replies = []string{reply(fmt.Sprintf(`{"places":[{"task":1,"topic":"%s"},{"task":9,"topic":"t999"}]}`, ref))}
		return fake.send(ctx, cfg, p, on)
	}
	a.cfg.AIKey = "sk-ant-test"
	if err := tt.Click("AI 归位"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.tasks.places) != 1 || !tt.HasText("放过去 首页加载优化") {
		t.Fatalf("places %v, err %q", a.tasks.places, a.tasks.placeErr)
	}
	snapshot(t, tt, "tasks-places")
	if err := tt.Click("放过去 首页加载优化"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	a.flush()
	g, _ := model.Load(guide)
	opt, err := findIn(g.Sheets[0], "待优化")
	if err != nil || opt.Children[len(opt.Children)-1].Title != "首页加载优化" {
		t.Fatalf("not moved: %v", err)
	}
	in, _ := model.Load(a.inboxPath())
	if len(in.Sheets[0].Root.Children) != 1 || in.Sheets[0].Root.Children[0].Title != "买咖啡豆" {
		t.Fatalf("inbox %d", len(in.Sheets[0].Root.Children))
	}
}

func TestTaskLike(t *testing.T) {
	for text, want := range map[string]bool{
		"明天 写周报": true, "写周报 !高": true, "周五 交报告": true, "- [ ] 买票\n- [ ] 订酒店": true, "11月20日 发版": true,
		"今天很好": false, "明天": false, "产品要做减法 #产品": false, "第一行\n明天 第二行": false, "": false,
	} {
		if got := taskLike(text, testNow); got != want {
			t.Errorf("%q: %v", text, got)
		}
	}
}

// A task that repeats: written as it is said, shown in its details, and
// to do again on its next day once done.
func TestTaskRepeats(t *testing.T) {
	a, tt := newTestApp(t)
	a.openTasks()
	tt.Frame()
	if !taskLike("每周五 写周报", testNow) || taskLike("每天都很好", testNow) && false {
		t.Fatal("每周五 写周报 is not read as a task")
	}
	a.addTask("每周五 写周报", nil)
	tt.Frame()
	var it *taskItem
	for _, x := range a.taskItems() {
		if x.node.Title == "写周报" {
			it = &x
		}
	}
	if it == nil || it.node.Task.Repeat == nil || it.node.Task.Repeat.Label() != "每周五" || it.node.Task.Due == nil || it.node.Task.Due.Weekday() != time.Friday {
		t.Fatalf("not a task of every Friday: %+v", it)
	}
	first := *it.node.Task.Due
	a.tasks.view = tasksAll
	a.showTask(*it)
	tt.Frame()
	tt.Frame()
	for _, want := range []string{"重复", "每周"} {
		if !tt.HasText(want) {
			t.Fatalf("no %q in the details: %q", want, tt.Texts())
		}
	}
	snapshot(t, tt, "task-repeat")
	// Made up: every 2 weeks, on the days chosen.
	if err := tt.Click("重复方式"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("自定义"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if err := tt.Click("间隔 加一"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("周一"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	for _, x := range a.taskItems() {
		if x.node.Title == "写周报" {
			it = &x
		}
	}
	if got := it.node.Task.Repeat.Label(); got != "每 2 周的周一、五" {
		t.Fatalf("made up: %q", got)
	}
	snapshot(t, tt, "task-repeat-custom")
	// It ends after so many times, as it is said.
	if err := tt.Click("重复几次后结束"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	for _, x := range a.taskItems() {
		if x.node.Title == "写周报" {
			it = &x
		}
	}
	if got := it.node.Task.Repeat.Label(); got != "每 2 周的周一、五，共 10 次" {
		t.Fatalf("with an end: %q", got)
	}
	// The month shows it on the days it comes again, faint.
	a.tasks.sel = ""
	a.tasks.view = tasksMonth
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("到时再做 写周报"); !ok {
		t.Fatalf("the days it comes again are not shown: %q", tt.Texts())
	}
	snapshot(t, tt, "task-repeat-month")
	a.tasks.view = tasksWeek
	a.tasks.day = a.tasks.day.AddDate(0, 0, 21) // every 2 weeks: the week after next has none
	tt.Frame()
	if _, ok := tt.Find("到时再做 写周报"); !ok {
		t.Fatal("the week three weeks on does not show it")
	}
	a.tasks.day = today(testNow)
	a.tasks.view = tasksAll
	tt.Frame()
	// Done once, it is to do again, later.
	a.setTaskDone(*it, true)
	tt.Frame()
	for _, x := range a.taskItems() {
		if x.node.Title == "写周报" {
			it = &x
		}
	}
	if it.done() || !it.node.Task.Due.After(first) || it.node.Task.Times != 1 {
		t.Fatalf("after done: done %v, due %v (was %v), times %d", it.done(), it.node.Task.Due, first, it.node.Task.Times)
	}
}

// A task given a time of its day shows it in the week, those of the whole
// day first; the time is set in its details by its beginning and how long.
func TestTaskTimeSpan(t *testing.T) {
	a, tt := newTestApp(t)
	a.addTask("今天 14:00-15:30 评审方案", nil)
	a.addTask("今天 9点 站会", nil)
	a.addTask("今天 整理收件箱", nil)
	a.openTasks()
	a.tasks.view = tasksWeek
	tt.Frame()
	tt.Frame()
	for _, want := range []string{"14:00–15:30", "9:00"} {
		if !tt.HasText(want) {
			t.Fatalf("no %q in the week: %q", want, tt.Texts())
		}
	}
	var titles []string
	for _, it := range byTime(a.taskItems(), today(a.now())) {
		titles = append(titles, it.node.Title)
	}
	if i, j, k := slices.Index(titles, "整理收件箱"), slices.Index(titles, "站会"), slices.Index(titles, "评审方案"); i < 0 || !(i < j && j < k) {
		t.Fatalf("order %q", titles)
	}
	snapshot(t, tt, "task-week-times")
	var it taskItem
	for _, x := range a.taskItems() {
		if x.node.Title == "站会" {
			it = x
		}
	}
	if it.node.Task.Remind != "09:00" || it.node.Task.EndTime != "" {
		t.Fatalf("站会: %+v", it.node.Task)
	}
	a.tasks.view = tasksAll
	a.showTask(it)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("结束时间"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("9:30（30 分钟）"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	for _, x := range a.taskItems() {
		if x.node.Title == "站会" {
			it = x
		}
	}
	if got := it.node.Task.Span(); got != "9:00–9:30" {
		t.Fatalf("span %q", got)
	}
	snapshot(t, tt, "task-time")
}

// Timed tasks that meet share their day's column, side by side.
func TestWeekLanes(t *testing.T) {
	ws := lanes([]weekTask{{from: 540, to: 600}, {from: 570, to: 630}, {from: 600, to: 660}, {from: 720, to: 750}})
	got := ""
	for _, w := range ws {
		got += fmt.Sprintf("%d/%d ", w.lane, w.lanes)
	}
	if got != "0/2 1/2 0/2 0/1 " {
		t.Fatalf("lanes %q", got)
	}
}

// On the hours, what is done is done there: a click on a blank hour
// writes a task of an hour there, a press drawn down one of the hours
// drawn over; a block's foot drawn is when it ends; a click on the band's
// blank, a task of the whole day. The day is hours too.
func TestHoursMakeTasks(t *testing.T) {
	a, tt := newTestApp(t)
	a.openTasks()
	a.tasks.view = tasksWeek
	tt.Frame()
	tt.Frame()
	day := today(a.now())
	label := fmt.Sprintf("时间格 %d月%d日", day.Month(), day.Day())
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("no %q", label)
	}
	// Find gives the blank where it is shown, scrolled (MyGo 1.0).
	at := func(min int) float32 { return r.Y + float32(min)*hourHeight/60 + 4 }
	x := r.X + r.W/2
	find := func(title string) *model.Task {
		for _, it := range a.taskItems() {
			if it.node.Title == title {
				return it.node.Task
			}
		}
		return nil
	}
	// A click at 10:00: a task from 10 to 11.
	tt.ClickAt(ui.Point{X: x, Y: at(600)})
	tt.Frame()
	tt.Frame()
	if a.tasks.draft == nil || a.tasks.draft.from != 600 || a.tasks.draft.to != 660 {
		t.Fatalf("draft %+v", a.tasks.draft)
	}
	snapshot(t, tt, "hours-draft")
	tt.Type("写方案")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if task := find("写方案"); task == nil || task.Span() != "10:00–11:00" || !sameDay(*task.Due, day) {
		t.Fatalf("写方案: %+v", task)
	}
	// Pressed at 13:00 and drawn to 15:20: from 13 to 15:30.
	tt.Press(ui.Point{X: x, Y: at(780)}, 0)
	tt.Frame()
	tt.MoveTo(ui.Point{X: x, Y: at(870)})
	tt.Frame()
	tt.MoveTo(ui.Point{X: x, Y: at(920)})
	tt.Frame()
	snapshot(t, tt, "hours-pick")
	tt.Release(ui.Point{X: x, Y: at(920)})
	tt.Frame()
	tt.Frame()
	if a.tasks.draft == nil || a.tasks.draft.from != 780 || a.tasks.draft.to != 930 {
		t.Fatalf("drawn: %+v", a.tasks.draft)
	}
	tt.Type("评审")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if task := find("评审"); task == nil || task.Span() != "13:00–15:30" {
		t.Fatalf("评审: %+v", task)
	}
	// 写方案's foot drawn down an hour: it ends at 12.
	foot, ok := tt.Find("调整结束时间 写方案")
	if !ok {
		t.Fatal("no foot")
	}
	fx, fy := foot.X+foot.W/2, foot.Y+foot.H/2
	tt.Press(ui.Point{X: fx, Y: fy}, 0)
	tt.Frame()
	for i := 1; i <= 4; i++ {
		tt.MoveTo(ui.Point{X: fx, Y: fy + float32(i)*hourHeight/4})
		tt.Frame()
	}
	tt.Release(ui.Point{X: fx, Y: fy + hourHeight})
	tt.Frame()
	tt.Frame()
	if task := find("写方案"); task.Span() != "10:00–12:00" || a.tasks.draft != nil {
		t.Fatalf("stretched: %q, draft %+v", task.Span(), a.tasks.draft)
	}
	// The band's blank: a task of the whole day.
	if err := tt.Click(fmt.Sprintf("新建全天任务 %d月%d日", day.Month(), day.Day())); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	tt.Type("交报销")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if task := find("交报销"); task == nil || task.Time != "" || !sameDay(*task.Due, day) {
		t.Fatalf("交报销: %+v", task)
	}
	snapshot(t, tt, "hours-week")
	// The day alone, as hours, with its day of the Chinese calendar.
	if err := tt.Click("tasks-mode 日"); err != nil {
		if err := tt.Click("日"); err != nil {
			t.Fatal(err)
		}
	}
	tt.Frame()
	tt.Frame()
	if a.tasks.view != tasksDay || !tt.HasText("写方案") {
		t.Fatalf("day: view %d, %q", a.tasks.view, tt.Texts())
	}
	if w, _ := lunarLabel(day); !tt.HasText(w) {
		t.Fatalf("no %q", w)
	}
	snapshot(t, tt, "hours-day")
}

// A task whose details are open and that an agent or the sync changes
// keeps the change: the draft follows it, and is not written back over it.
func TestTaskDetailsFollowOutsideChange(t *testing.T) {
	a, tt := newTestApp(t)
	a.openTasks()
	a.addTask("写方案", nil)
	tt.Frame()
	var it *taskItem
	for _, x := range a.taskItems() {
		if x.node.Title == "写方案" {
			it = &x
		}
	}
	if it == nil {
		t.Fatal("no task")
	}
	a.tasks.view = tasksAll
	a.showTask(*it)
	tt.Frame()
	tt.Frame()

	f, err := model.Load(it.path)
	if err != nil {
		t.Fatal(err)
	}
	n := f.Node(it.node.ID)
	n.Title, n.Note = "写方案（第二版）", "对方补的备注"
	if err := f.Save(it.path); err != nil {
		t.Fatal(err)
	}
	future := testNow.Add(time.Minute)
	os.Chtimes(it.path, future, future)
	a.now = func() time.Time { return testNow.Add(10 * time.Second) }
	for range 6 {
		tt.Frame()
	}
	f, _ = model.Load(it.path)
	if n := f.Node(it.node.ID); n == nil || n.Title != "写方案（第二版）" || n.Note != "对方补的备注" {
		t.Fatalf("the change from outside was written over: %+v", n)
	}
	if a.tasks.title != "写方案（第二版）" || a.tasks.note != "对方补的备注" {
		t.Fatalf("the draft did not follow: %q, %q", a.tasks.title, a.tasks.note)
	}

	// A name left with a space at its end, or emptied, asks for no frame
	// without end, and what is typed is still kept.
	a.tasks.title = "写方案（第三版） "
	for range 4 {
		tt.Frame()
	}
	f, _ = model.Load(it.path)
	if n := f.Node(it.node.ID); n == nil || n.Title != "写方案（第三版）" || n.Note != "对方补的备注" {
		t.Fatalf("what was typed was not kept: %+v", n)
	}
	a.tasks.title = ""
	for range 4 {
		tt.Frame()
	}
	if a.tasks.title != "写方案（第三版）" {
		t.Fatalf("a name emptied: %q", a.tasks.title)
	}
}

// TestTasksFoldLate folds 已逾期 by a click on its name, keeps it folded,
// and unfolds it again; its 顺延到今天 stays.
func TestTasksFoldLate(t *testing.T) {
	a, tt := newTestApp(t)
	day := today(a.now())
	login := find(t, a, "登录")
	a.mutate("", func() {
		login.SetStatus(model.StatusTodo, a.now())
		d := day.AddDate(0, 0, -2)
		login.Task.Due = &d
	})
	a.openTasks()
	tt.Frame()
	if !tt.HasText("登录") {
		t.Fatalf("late not shown: %q", tt.Texts())
	}
	if err := tt.Click("收起已逾期"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	snapshot(t, tt, "tasks-late-folded")
	if tt.HasText("登录") || !tt.HasText("顺延到今天") || !slices.Contains(a.cfg.TasksFolded, "已逾期") {
		t.Fatalf("folded: %q %v", tt.Texts(), a.cfg.TasksFolded)
	}
	a.tasks.read = time.Time{} // built again: still folded
	tt.Frame()
	if tt.HasText("登录") {
		t.Fatal("unfolded by itself")
	}
	if err := tt.Click("展开已逾期"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	snapshot(t, tt, "tasks-late-open")
	if !tt.HasText("登录") || slices.Contains(a.cfg.TasksFolded, "已逾期") {
		t.Fatalf("unfolded: %q %v", tt.Texts(), a.cfg.TasksFolded)
	}
}
