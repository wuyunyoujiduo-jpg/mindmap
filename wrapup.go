package main

import (
	"fmt"
	"slices"
	"time"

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
func (a *app) wrapView(c *ui.Context) {
	if !a.wrap.open {
		return
	}
	t := c.Theme()
	w := &a.wrap
	open := true
	modal(c, "wrap-up", &open, func() {
		ui.Column(c).Width(modalRoom(c, "wrap-up", 460)).Gap(16).Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).FillWidth().Children(func() {
				ui.Text(c, "收工").FontSize(textTitle).FontWeight(700)
				if w.at < len(w.items) {
					ui.Text(c, fmt.Sprintf("%d / %d", w.at+1, len(w.items))).FontSize(textSmall).TextColor(t.TextMuted).FontFeatures("tnum")
				}
				ui.Spacer(c)
				modalClose(c, &open)
			})
			if w.at >= len(w.items) {
				ui.Text(c, "今天的都安排好了。").FontSize(textBody)
				ui.Text(c, wrapSaid(*w)+"。").FontSize(textSmall).TextColor(t.TextMuted).Wrap()
				ui.Row(c).Justify(ui.End).FillWidth().Children(func() {
					if accentButton(c, "好", "关闭收工").Clicked() {
						a.later(a.wrapEnd)
					}
				})
				return
			}
			it := w.items[w.at]
			// The task: its name, its project and where in it, its day.
			raise(ui.Column(c.Key("wrap-task:"+it.key())).Padding(16, 18).Gap(6).FillWidth().Radius(radiusCard), t).Children(func() {
				ui.Text(c, it.node.Title).FontSize(textTitle).FontWeight(600).Wrap()
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					mapDot(c, a.mapColor(it.path), 6)
					sub := it.mapName
					if wh := it.placeIn(); wh != "" {
						sub += " · " + wh
					}
					ui.Text(c, sub).FontSize(textSmall).TextColor(t.TextMuted).SingleLine().Shrink(1).MinWidth(0)
				})
				if d := it.date(); d != nil {
					col := t.TextMuted
					if d.Before(today(a.now())) {
						col = t.Danger
					}
					mono(ui.Text(c, rowDay(*d, a.now())).FontSize(textSmall).TextColor(col))
				}
			})
			ui.Row(c).Wrap().Gap(8).GapY(8).FillWidth().Children(func() {
				step := func(text, tip, choice string) {
					if key(textKey(c, text, text+"（收工）", tip), t).Clicked() {
						a.later(func() { a.wrapStep(choice) })
					}
				}
				step("做完了", "标为完成", "done")
				step("明天", "改到明天", "tomorrow")
				step("下周一", "改到下周一", "monday")
				step("放回项目", "去掉日期，留在项目里以后再排", "undated")
				step("不做了", "从导图里删掉（收工结束时可以撤销）", "drop")
			})
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Spacer(c) // 先留着 says what it does: no caption to say it again
				if ghostButton(c, "先留着", "这件不动，看下一件").Clicked() {
					a.later(func() { a.wrapStep("skip") })
				}
				if left := len(w.items) - w.at; left > 1 {
					if ghostButton(c, fmt.Sprintf("剩下 %d 件都改到明天", left), "这一件和后面的都改到明天").Clicked() {
						a.later(func() {
							for w.at < len(w.items) {
								a.wrapStep("tomorrow")
							}
						})
					}
				}
			})
		})
	})
	if !open { // closed midway: what was done stays, said with its 撤销
		a.later(a.wrapEnd)
	}
}
