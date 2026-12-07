package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Several tasks chosen at once (the user's, 0.113): ⌘ and a click adds a
// task to those chosen or takes it out, ⇧ and a click chooses the tasks
// between; the column at the right then says how many and does to all of
// them at once what is done most (完成, a day, 删除), one 撤销 for all.
// Only 已逾期's 顺延到今天 did so before, and a week's leftovers were
// changed one by one. On a phone, which has no ⌘, a task is chosen alone.

// pickClick answers a click on a task's row with ⌘ or ⇧ held: it tells
// whether it was one.
func (a *app) pickClick(it taskItem) bool {
	mods := a.mods
	if onPhone || mods&(ui.Cmd|ui.Shift) == 0 {
		return false
	}
	if a.tasks.picked == nil {
		a.tasks.picked = map[string]bool{}
	}
	k := it.key()
	if len(a.tasks.picked) == 0 && a.tasks.sel != "" {
		a.tasks.picked[a.tasks.sel] = true // the one shown is the first chosen
	}
	if mods&ui.Shift != 0 {
		from := a.tasks.pickFrom
		if from == "" {
			from = a.tasks.sel
		}
		i, j := slices.Index(a.tasks.rowsWas, from), slices.Index(a.tasks.rowsWas, k)
		if i >= 0 && j >= 0 {
			for _, r := range a.tasks.rowsWas[min(i, j) : max(i, j)+1] {
				a.tasks.picked[r] = true
			}
		} else {
			a.tasks.picked[k] = true
		}
	} else if a.tasks.picked[k] {
		delete(a.tasks.picked, k)
	} else {
		a.tasks.picked[k] = true
	}
	a.tasks.pickFrom = k
	a.saveTaskDrafts()
	a.tasks.sel, a.tasks.draftOf = "", ""
	if len(a.tasks.picked) == 1 { // one left: it is the task shown
		for k := range a.tasks.picked {
			a.tasks.sel = k
		}
		a.tasks.picked = nil
	}
	return true
}

// picking tells whether several tasks are chosen.
func (a *app) picking() bool { return len(a.tasks.picked) > 1 }

// pickedItems are the tasks chosen, in the order the list showed them,
// those no longer there left out.
func (a *app) pickedItems(all []taskItem) []taskItem {
	var out []taskItem
	for _, it := range all {
		if a.tasks.picked[it.key()] {
			out = append(out, it)
		}
	}
	order := func(it taskItem) int {
		if i := slices.Index(a.tasks.rowsWas, it.key()); i >= 0 {
			return i
		}
		return len(a.tasks.rowsWas)
	}
	slices.SortStableFunc(out, func(x, y taskItem) int { return order(x) - order(y) })
	return out
}

// unpick lets go of the tasks chosen.
func (a *app) unpick() { a.tasks.picked, a.tasks.pickFrom = nil, "" }

// taskKept is a task as it was before a change of many, to be put back.
type taskKept struct {
	it     taskItem
	when   taskWhen
	status model.Status
	times  int
	doneAt *time.Time
}

func keepTask(it taskItem) taskKept {
	t := it.node.Task
	return taskKept{it, whenOf(t), t.Status, t.Times, t.DoneAt}
}

func (k taskKept) put(a *app) {
	a.editTask(k.it, "撤销", func(n *model.Node) {
		if n.Task == nil {
			return
		}
		n.SetStatus(k.status, a.now())
		k.when.put(n.Task)
		n.Task.Status, n.Task.Times, n.Task.DoneAt = k.status, k.times, k.doneAt
	})
}

// pickedDo changes every task chosen alike, and says so with one 撤销.
func (a *app) pickedDo(items []taskItem, said string, fn func(n *model.Node)) {
	var kept []taskKept
	for _, it := range items {
		k := keepTask(it)
		if a.editTask(it, said, fn) {
			kept = append(kept, k)
		}
	}
	a.unpick()
	a.tasks.read = time.Time{}
	if len(kept) == 0 {
		return
	}
	a.tellUndo(fmt.Sprintf("%s：%d 个任务", said, len(kept)), func() {
		for _, k := range slices.Backward(kept) {
			k.put(a)
		}
		a.tasks.read = time.Time{}
	})
}

// pickedDay puts every task chosen on a day, or none.
func (a *app) pickedDay(items []taskItem, day *time.Time) {
	said := "已清除日期"
	if day != nil {
		said = "已改到" + dayLabel(*day, a.now())
	}
	a.pickedDo(items, said, func(n *model.Node) {
		if n.Task == nil {
			return
		}
		if day == nil {
			n.Task.Due = nil
			n.Task.Start = nil
			return
		}
		d := *day
		n.Task.Due = &d
		if n.Task.Start != nil && n.Task.Start.After(d) {
			n.Task.Start = nil
		}
	})
}

// pickedDone ticks off every task chosen not done yet.
func (a *app) pickedDone(items []taskItem) {
	var todo []taskItem
	for _, it := range items {
		if !it.done() {
			todo = append(todo, it)
		}
	}
	now := a.now()
	a.pickedDo(todo, "已完成", func(n *model.Node) { n.SetStatus(model.StatusDone, now) })
}

// pickedDelete deletes every task chosen, put back by one 撤销.
func (a *app) pickedDelete(items []taskItem) {
	var backs []func()
	for _, it := range items {
		if back, err := a.removeTask(it); err == nil {
			backs = append(backs, back)
		}
	}
	a.unpick()
	a.tasks.read = time.Time{}
	if len(backs) == 0 {
		return
	}
	a.tellUndo(fmt.Sprintf("已删除 %d 个任务", len(backs)), func() {
		for _, back := range slices.Backward(backs) {
			back()
		}
		a.tasks.read = time.Time{}
	})
}

// pickedSheet is the column at the right while several tasks are chosen:
// how many, which, and what is done to all of them.
func (a *app) pickedSheet(items []taskItem) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): c.Shortcut is gone: use ui.Shortcut(mods, key, func() { … })
	if !a.barOpen && !c.FocusTakesText() && c.Shortcut(0, ui.KeyEscape) {
		a.unpick()
	}
	day := today(a.now())
	ui.Column().Key("picked").Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		ui.Row().Key("picked-head").Style(s.Height(pageHeadHeight), s.Padding(16, 12, 0, 20), s.Gap(10), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			ui.Textf("已选 %d 个任务", len(items)).Style(s.FontSize(textTitle), s.FontWeight(700), s.Grow(1))
			iconButton(iconClose, "取消选择", "取消选择（Esc）", 28, true).OnClick(func() {
				a.later(a.unpick)
			})
		})
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.ScrollView().Key("picked-body").Style(s.Grow(1), s.Gap(16)).Style(s.Padding(4, 20, 20)).Children(func() {
			ui.Column().Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
				trayHead("picked-do", "一起改", "", nil)
				ui.Row().Style(s.Wrap(true), s.Gap(6), s.GapY(6)).Children(func() {
					act := func(text, tip string, fn func()) {
						key(textKey(text, text+"（所选任务）", tip), t).OnClick(func() {
							a.later(fn)
						})
					}
					act("完成", "把所选的任务都标为完成", func() { a.pickedDone(items) })
					act("今天", "日期都改到今天", func() { a.pickedDay(items, &day) })
					tomorrow := day.AddDate(0, 0, 1)
					act("明天", "日期都改到明天", func() { a.pickedDay(items, &tomorrow) })
					monday := weekStart(day).AddDate(0, 0, 7)
					act("下周一", "日期都改到下周一（"+monday.Format("1月2日")+"）", func() { a.pickedDay(items, &monday) })
					act("清除日期", "去掉所选任务的日期", func() { a.pickedDay(items, nil) })
				})
				ghostButton("删除这些任务", "从各自的导图里删掉，可以撤销").OnClick(func() {
					a.later(func() { a.pickedDelete(items) })
				})
			})
			ui.Column().Style(s.Gap(2), s.Width(s.Fill)).Children(func() {
				trayHead("picked-list", "所选", "", nil)
				for i, it := range items {
					if i == 12 {
						ui.Textf("等 %d 个", len(items)-12).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted))
						break
					}
					ui.Row().Key("pk:"+it.key()).Style(s.Gap(8), s.MinHeight(28), s.Align(s.Center)).Children(func() {
						mapDot(a.mapColor(it.path), 6)
						title := ui.Text(it.node.Title).Style(s.FontSize(textSmall), s.SingleLine(true), s.Shrink(1), s.MinWidth(0))
						if it.done() {
							// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
							title.Style(s.TextColor(s.Palette.TextMuted)).Style(s.Strikethrough(true))
						}
					})
				}
			})
			ui.Text(strings.Join([]string{"⌘ 点击：加选或取消", "⇧ 点击：选中一段", "Esc：取消选择"}, "　")).
				Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted))
		})
	})
}
