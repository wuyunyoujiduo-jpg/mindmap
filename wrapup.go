package main

import (
	"bytes"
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
	marks                         []byte // what became of each gone through: d done, m moved, x dropped, s left
}

// startWrapUp opens 收工 on what is left of today.
func (a *app) startWrapUp() {
	defer wrote(inMap)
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
	defer wrote(inMap | inLib | inTasks)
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
	mark := byte('s')
	if ok {
		mark = map[string]byte{"done": 'd', "tomorrow": 'm', "monday": 'm', "undated": 'm', "drop": 'x'}[choice]
		if mark == 0 {
			mark = 's'
		}
	}
	w.marks = append(w.marks, mark)
	w.at++
	a.tasks.read = time.Time{}
}

// wrapEnd closes 收工, saying what was done with one 撤销.
func (a *app) wrapEnd() {
	defer wrote(inMap)
	w := a.wrap
	a.wrap = wrapState{}
	if len(w.kept)+len(w.backs) == 0 {
		return
	}
	a.tellUndo(wrapSaid(w), func() {
		defer wrote(inTasks)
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

// wrapView is 收工's window: the task shown, how far, and the choices;
// after its draft (0.118): a strip of a segment a task, each in the color
// of what became of it, the task a hairline's card, the choices tiles that
// say what each does (the days they give in the mono), a tally at the foot.
func (a *app) wrapView() {
	defer wrote(inMap)
	c := ui.Current()
	if !a.wrap.open {
		return
	}
	t := themeNow(c)
	w := &a.wrap
	open := windowFlag("wrap-up")
	defer wroteAt(open) // a window's flag: the views' own
	if !*open {         // closed midway: what was done stays, said with its 撤销
		*open = true
		a.later(a.wrapEnd)
		return
	}
	now := a.now()
	day := today(now)
	modal("wrap-up", open, func() {
		ui.Column().Style(style.Width(modalRoom("wrap-up", 500))).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(10), style.Width(style.Fill)).Children(func() {
				ui.Text("收工").Style(style.FontSize(textWindow), style.FontWeight(700), style.NoShrink(true))
				mono(ui.Text(day.Format("01-02")+" · "+weekdayName(day)).Style(style.FontSize(11), style.TextColor(faint(t)), style.Grow(1)))
				if w.at < len(w.items) {
					mono(ui.Textf("%d / %d", w.at+1, len(w.items)).Style(style.FontSize(textSmall), style.TextColor(ink2(t))))
				}
				modalClose(open)
			})
			wrapStrip(w, t)
			if w.at >= len(w.items) {
				ui.Text("今天的都安排好了。").Style(style.FontSize(15), style.FontWeight(600), style.Margin(20, 0, 14))
				figureStrip([]figureCell{
					{figure{w.done, "做完"}, toneDone},
					{figure{w.moved, "改了日期"}, toneInk},
					{figure{w.dropped, "不做了"}, toneInk},
					{figure{w.skipped, "留着"}, toneInk},
				}, nil)
				if len(w.kept)+len(w.backs) > 0 {
					ui.Text("关掉后可以一次撤销这些改动。").Style(style.FontSize(textCaption), style.TextColor(faint(t)), style.Margin(12, 0, 0))
				}
				wrapFoot(t, func() {
					ui.Spacer()
					accentButton("好", "关闭收工").OnClick(func() {
						a.later(a.wrapEnd)
					})
				})
				return
			}
			it := w.items[w.at]
			// The task: its name, its project and where in it, its day.
			ui.Column().Key("wrap-task:"+it.key()).Style(style.Padding(16, 18), style.Gap(6), style.Width(style.Fill), style.Radius(12), style.Margin(16, 0, 0),
				style.Background(cardColor(t)), style.BorderWidth(1), style.BorderColor(hairline(t))).Children(func() {
				ui.Text(it.node.Title).Style(style.FontSize(textTitle), style.FontWeight(600))
				ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					defer wrote(inMap | inLib)
					mapDot(a.mapColor(it.path), 6)
					sub := it.mapName
					if wh := it.placeIn(); wh != "" {
						sub += " · " + wh
					}
					ui.Text(sub).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
				})
				if d := it.date(); d != nil {
					col := style.Palette.TextMuted
					if d.Before(day) {
						col = style.Palette.Danger
					}
					mono(ui.Text(rowDay(*d, now)).Style(style.FontSize(12), style.TextColor(col)))
				}
			})
			// The choices: what each does under its name.
			tomorrow, monday := day.AddDate(0, 0, 1), weekStart(day).AddDate(0, 0, 7)
			cols := 3
			if narrowLayout {
				cols = 2
			}
			inkTwo := ink2(t)
			tiles := []struct {
				name, says, choice string
				col                *style.Color
				days               bool
			}{
				{"做完了", "标为完成", "done", &style.Palette.Success, false},
				{"明天", tomorrow.Format("01-02") + " " + weekdayName(tomorrow), "tomorrow", nil, true},
				{"下周一", monday.Format("01-02"), "monday", nil, true},
				{"放回项目", "去掉日期，以后再排", "undated", nil, false},
				{"不做了", "删掉，结束时可撤销", "drop", &style.Palette.Danger, false},
				{"先留着", "不动，看下一件", "skip", &inkTwo, false},
			}
			ui.Column().Style(style.Gap(8), style.Width(style.Fill), style.Margin(14, 0, 0)).Children(func() {
				for r := 0; r < len(tiles); r += cols {
					ui.Row().Style(style.Gap(8), style.Width(style.Fill), style.Align(style.Stretch)).Children(func() {
						for _, tl := range tiles[r:min(r+cols, len(tiles))] {
							label := tl.name + "（收工）"
							if tl.choice == "skip" {
								label = "先留着"
							}
							b := ui.Column().Key("wrap:"+tl.choice).Style(style.Gap(3), style.Padding(10, 12), style.Radius(10), style.Grow(1), style.Basis(0), style.MinWidth(0),
								style.Cursor(style.CursorPointer), style.Background(cardColor(t)), style.BorderWidth(1), style.BorderColor(hairline(t))).Label(label)
							hoverLook(b)
							press(b, 0.98)
							b.Style(style.Hover(style.BorderColor(style.Palette.Text.Alpha(0.22)), style.Background(style.Palette.Text.Alpha(0.02))))
							b.Children(func() {
								name := ui.Text(tl.name).Style(style.FontSize(13.5), style.FontWeight(600)).PassThrough(true)
								if tl.col != nil {
									name.Style(style.TextColor(*tl.col))
								}
								says := ui.Text(tl.says).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted)).PassThrough(true)
								if tl.days {
									mono(says)
								}
							})
							choice := tl.choice
							b.OnClick(func() {
								a.later(func() { a.wrapStep(choice) })
							})
						}
					})
				}
			})
			wrapFoot(t, func() {
				n := func(m byte) int { return bytes.Count(w.marks, []byte{m}) }
				mono(ui.Text(fmt.Sprintf("做完 %d · 改期 %d · 不做 %d", n('d'), n('m'), n('x'))).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), style.Grow(1)))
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
}

// wrapStrip is a segment a task, each in the color of what became of it:
// done green, moved the accent, dropped and left grays; the one shown in
// the ink, those to come pale.
func wrapStrip(w *wrapState, t *ui.Theme) {
	ui.Row().Key("wrap-strip").Style(style.Gap(4), style.Width(style.Fill), style.Margin(12, 0, 0)).Children(func() {
		for i := range w.items {
			col := style.Palette.Text.Alpha(0.08)
			switch {
			case i < len(w.marks):
				col = map[byte]style.Color{'d': style.Palette.Success, 'm': t.Accent, 'x': style.Palette.Text.Alpha(0.25), 's': style.Palette.Text.Alpha(0.12)}[w.marks[i]]
			case i == w.at:
				col = style.Palette.Text
			}
			ui.Box().Style(style.Height(4), style.Radius(2), style.Grow(1), style.Basis(0), style.Background(col))
		}
	})
}

// wrapFoot is 收工's foot, under a hairline.
func wrapFoot(t *ui.Theme, fn func()) {
	ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Width(style.Fill), style.Margin(18, 0, 0), style.Padding(12, 0, 0),
		style.BorderWidth(1, 0, 0, 0), style.BorderColor(hairline(t))).Children(fn)
}
