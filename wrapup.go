package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// 收工 (the user's, 0.113): at the day's end, what is left of today and
// what is late is gone through one task at a time, each given a place:
// done, tomorrow, next Monday, back to its project with no day, not to be
// done, or left as it is. What was late only grew before, the review of
// the week a look back and no hand to it. What was done is said at the
// end, with one 撤销 for all.

type wrapState struct {
	open                          bool
	items                         []taskItem // what was left as it began, gone through in order
	at                            int
	kept                          []taskKept
	backs                         []func() // of the tasks not to be done (deleted)
	done, moved, skipped, dropped int
}

// startWrapUp opens 收工 on what is left of today.
func (a *app) startWrapUp() {
	a.saveTaskDrafts()
	now := a.now()
	var left []taskItem
	for _, it := range a.dueToday(now) {
		if !it.done() {
			left = append(left, it)
		}
	}
	if len(left) == 0 {
		a.tell("今天的任务都做完了")
		return
	}
	a.wrap = wrapState{open: true, items: left}
}

// wrapStep does with the task shown what was chosen, and goes on.
func (a *app) wrapStep(choice string) {
	w := &a.wrap
	if w.at >= len(w.items) {
		return
	}
	it := w.items[w.at]
	day := today(a.now())
	setDay := func(d *time.Time) func(n *model.Node) {
		return func(n *model.Node) {
			if n.Task == nil {
				return
			}
			n.Task.Due, n.Task.Start = d, nil
		}
	}
	keep := keepTask(it)
	ok := true
	switch choice {
	case "done":
		if ok = a.editTask(it, "收工：完成", func(n *model.Node) { n.SetStatus(model.StatusDone, a.now()) }); ok {
			w.done++
		}
	case "tomorrow":
		d := day.AddDate(0, 0, 1)
		if ok = a.editTask(it, "收工：改到明天", setDay(&d)); ok {
			w.moved++
		}
	case "monday":
		d := weekStart(day).AddDate(0, 0, 7)
		if ok = a.editTask(it, "收工：改到下周一", setDay(&d)); ok {
			w.moved++
		}
	case "undated":
		if ok = a.editTask(it, "收工：放回项目", setDay(nil)); ok {
			w.moved++
		}
	case "drop":
		back, err := a.removeTask(it)
		if ok = err == nil; ok {
			w.backs = append(w.backs, back)
			w.dropped++
		}
	default: // left as it is
		w.skipped++
	}
	if ok && choice != "drop" && choice != "skip" {
		w.kept = append(w.kept, keep)
	}
	w.at++
	a.tasks.read = time.Time{}
}

// wrapEnd closes 收工, saying what was done with one 撤销.
func (a *app) wrapEnd() {
	w := a.wrap
	a.wrap = wrapState{}
	if len(w.kept)+len(w.backs) == 0 {
		return
	}
	a.tellUndo(wrapSaid(w), func() {
		for _, back := range slices.Backward(w.backs) {
			back()
		}
		for _, k := range slices.Backward(w.kept) {
			k.put(a)
		}
		a.tasks.read = time.Time{}
	})
}

func wrapSaid(w wrapState) string {
	s := "收工了"
	part := func(n int, what string) {
		if n > 0 {
			s += fmt.Sprintf("，%s %d 件", what, n)
		}
	}
	part(w.done, "做完")
	part(w.moved, "改了日期")
	part(w.dropped, "不做了")
	part(w.skipped, "留着")
	return s
}

// wrapView is 收工's window: the task shown, how far, and the choices.
func (a *app) wrapView() {
	c := ui.Current()
	if !a.wrap.open {
		return
	}
	t := c.Theme()
	w := &a.wrap
	open := true
	modal("wrap-up", &open, func() {
		ui.Column().Style(style.Width(modalRoom("wrap-up", 460)), style.Gap(16)).Children(func() {
			ui.Row().Style(style.Gap(10), style.Align(style.Center), style.Width(style.Fill)).Children(func() {
				ui.Text("收工").Style(style.FontSize(textTitle), style.FontWeight(700))
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if w.at < len(w.items) {
					ui.Textf("%d / %d", w.at+1, len(w.items)).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum"))
				}
				ui.Spacer()
				modalClose(&open)
			})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if w.at >= len(w.items) {
				ui.Text("今天的都安排好了。").Style(style.FontSize(textBody))
				ui.Text(wrapSaid(*w)+"。").Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted))
				ui.Row().Style(style.Justify(style.End), style.Width(style.Fill)).Children(func() {
					accentButton("好", "关闭收工").OnClick(func() {
						a.later(a.wrapEnd)
					})
				})
				return
			}
			it := w.items[w.at]
			// The task: its name, its project and where in it, its day.
			raise(ui.Column().Key("wrap-task:"+it.key()).Style(style.Padding(16, 18), style.Gap(6), style.Width(style.Fill), style.Radius(radiusCard)), t).Children(func() {
				ui.Text(it.node.Title).Style(style.FontSize(textTitle), style.FontWeight(600))
				ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					mapDot(a.mapColor(it.path), 6)
					sub := it.mapName
					if wh := it.placeIn(); wh != "" {
						sub += " · " + wh
					}
					ui.Text(sub).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
				})
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if d := it.date(); d != nil {
					col := style.Palette.TextMuted
					if d.Before(today(a.now())) {
						col = style.Palette.Danger
					}
					mono(ui.Text(rowDay(*d, a.now())).Style(style.FontSize(textSmall), style.TextColor(col)))
				}
			})
			ui.Row().Style(style.Wrap(true), style.Gap(8), style.GapY(8), style.Width(style.Fill)).Children(func() {
				step := func(text, tip, choice string) {
					key(textKey(text, text+"（收工）", tip), t).OnClick(func() {
						a.later(func() { a.wrapStep(choice) })
					})
				}
				step("做完了", "标为完成", "done")
				step("明天", "改到明天", "tomorrow")
				step("下周一", "改到下周一", "monday")
				step("放回项目", "去掉日期，留在项目里以后再排", "undated")
				step("不做了", "从导图里删掉（收工结束时可以撤销）", "drop")
			})
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
				ui.Spacer() // 先留着 says what it does: no caption to say it again
				ghostButton("先留着", "这件不动，看下一件").OnClick(func() {
					a.later(func() { a.wrapStep("skip") })
				})
				if left := len(w.items) - w.at; left > 1 {
					ghostButton(fmt.Sprintf("剩下 %d 件都改到明天", left), "这一件和后面的都改到明天").OnClick(func() {
						a.later(func() {
							for w.at < len(w.items) {
								a.wrapStep("tomorrow")
							}
						})
					})
				}
			})
		})
	})
	if !open { // closed midway: what was done stays, said with its 撤销
		a.later(a.wrapEnd)
	}
}
