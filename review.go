package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
)

// weekReview is the week looked back on, a list of 今天's left column: in
// figures, then what was done in it, what is late and still to do (put on
// today in one go), the thoughts kept in it, and how much still waits for
// a place. Nothing is asked of an AI: it is what the maps and 收集 hold.
func (a *app) weekReview(all []taskItem) {
	c := ui.Current()
	t := c.Theme()
	now := a.now()
	day := today(now)
	back := a.tasks.reviewBack
	from := a.weekOf(day).AddDate(0, 0, -7*back)
	to := from.AddDate(0, 0, 7)
	var done, late []taskItem
	for _, it := range all {
		// Done in the week: one that repeats and was done a time in it
		// too, though it is to do again (doneAt). Late by the lists' rule
		// (late: by the day it is due, or else begins on), so that what
		// drags here is what 已逾期 lists.
		if at := it.doneAt(); at != nil && !at.Before(from) && at.Before(to) {
			done = append(done, it)
		}
		if back == 0 && it.late(day) { // what is late is late now, of no past week
			late = append(late, it)
		}
	}
	slices.SortStableFunc(done, func(x, y taskItem) int { return y.node.Task.DoneAt.Compare(*x.node.Task.DoneAt) })
	var kept []*library.Clip
	for _, cl := range a.lib.Clips {
		if isMemo(cl) && !cl.Created.Before(from) && cl.Created.Before(to) {
			kept = append(kept, cl)
		}
	}
	slices.SortStableFunc(kept, func(x, y *library.Clip) int { return y.Created.Compare(x.Created) })
	waiting := 0
	if back == 0 {
		waiting = len(a.waiting())
	}

	last := to.AddDate(0, 0, -1)
	which := "这周"
	switch {
	case back == 1:
		which = "上一周"
	case back > 1:
		which = fmt.Sprintf("%d 周前", back)
	}
	// Which week, the way to the one before and back, and the week as a
	// report to paste elsewhere.
	ui.Row().Key("review-week").Style(s.Gap(4), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
		// TODO(mygo 1.0): this handler changes a.tasks.reviewBack, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		iconButton(iconBack, "上一周", "往前一周", 24, true).OnClick(func() {
			a.tasks.reviewBack++
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if iconButton(iconForward, "下一周", "往后一周", 24, back > 0).Clicked() && back > 0 {
			a.tasks.reviewBack--
		}
		ui.Textf("%s：%d月%d日 – %d月%d日", which, from.Month(), from.Day(), last.Month(), last.Day()).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.Margin(0, 0, 0, 4))
		ui.Spacer()
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if len(done)+len(late)+len(kept) > 0 && textLink("复制成周报", "把这一周复制成一段 Markdown").Clicked() {
			a.plat.CopyText(weekReport(which, from, last, done, late, kept))
			a.tell("周报已复制，可以粘贴到别处")
		}
	})
	figures(figure{len(done), "件做完"}, figure{len(late), "件拖着"}, figure{len(kept), "条随记"}, figure{waiting, "条等着归位"})
	if len(done)+len(late)+len(kept) == 0 {
		emptyState("review", "history", which+"没有可以回顾的", "做完的任务、逾期没做的任务和"+which+"记下的随记，会汇总在这里。", nil)
		return
	}
	part := func(key, title string, n int, right func(), body func()) {
		if n == 0 {
			return
		}
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		ui.Column().Key(key).Style(s.Margin(14, 0, 0)).Style(s.Width(s.Fill)).Children(func() {
			trayHead("head", title, fmt.Sprint(n), right)
			body()
		})
	}
	part("review-done", which+"做完的", len(done), nil, func() {
		listCard("rows").Children(func() {
			for _, it := range done {
				a.doneRow(it)
			}
		})
	})
	part("review-late", "拖着的", len(late), func() {
		textLink("顺延到今天", "把拖着的都改到今天").OnClick(func() {
			items := late
			a.later(func() { a.postponeToToday(items) })
		})
	}, func() {
		listCard("rows").Children(func() {
			for _, it := range late {
				a.taskRow(it, true)
			}
		})
	})
	part("review-kept", which+"记下的随记", len(kept), nil, func() {
		for i, cl := range kept {
			if i == 12 {
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				ui.Textf("还有 %d 条，在收集里", len(kept)-i).Style(s.FontSize(textCaption), s.TextColor(faint(t))).Style(s.Margin(6, 8, 0))
				break
			}
			id := cl.ID
			text, _, _ := strings.Cut(strings.TrimSpace(library.Mask(cl.Text)), "\n")
			// TODO(mygo 1.0): .BorderColor(s.Palette.Border.Alpha(0.55)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			row := ui.Row().Key("kept:"+id).Style(s.MinHeight(40), s.Padding(6, 8), s.Gap(10), s.Align(s.Center), s.Width(s.Fill), s.Cursor(s.CursorPointer), s.BorderColor(s.Palette.
				Border.Alpha(0.55)), s.Background(s.Palette.
				Text.Alpha(0)), s.BorderWidth(0, 0, 1, 0)).Label("随记 " + cl.Label()).Transition(rowMotion)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			row.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.035))))
			row.OnClick(func() {
				a.later(func() { a.showClip(id) })
			})
			row.Children(func() {
				// TODO(mygo 1.0): .Background(clipColor(cl.Kind)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(6), s.Height(6)).Style(s.Radius(3), s.Background(clipColor(cl.Kind)), s.NoShrink(true))
				ui.Text(text).Style(s.FontSize(textBody), s.SingleLine(true), s.Grow(1), s.Shrink(1), s.MinWidth(0)).PassThrough(true)
				ui.Text(reviewDay(cl.Created, now)).Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted), s.NoWrap(true)).PassThrough(true)
			})
		}
	})
	if waiting > 0 {
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		ui.Row().Key("review-waiting").Style(s.Margin(16, 0, 0)).Style(s.Padding(0, 8), s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
			ui.Textf("还有 %d 条等着归位", waiting).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): this handler changes a.tasks.view, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			textLink("去整理 ›", "去整理").OnClick(func() {
				a.tasks.view = tasksWaiting
			})
		})
	}
}

// reviewDay is the day of the week a thing was kept on, 今天 for today.
func reviewDay(at, now time.Time) string {
	if sameDay(at, now) {
		return "今天"
	}
	return weekdayName(at)
}

// weekReport is a week as a report in Markdown: what was done, by map,
// what is late, the thoughts kept.
func weekReport(which string, from, last time.Time, done, late []taskItem, kept []*library.Clip) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 周报（%d月%d日 – %d月%d日）\n", from.Month(), from.Day(), last.Month(), last.Day())
	if len(done) > 0 {
		fmt.Fprintf(&b, "\n## 做完的（%d）\n", len(done))
		var maps []string
		by := map[string][]taskItem{}
		for _, it := range done {
			if _, ok := by[it.mapName]; !ok {
				maps = append(maps, it.mapName)
			}
			by[it.mapName] = append(by[it.mapName], it)
		}
		for _, m := range maps {
			fmt.Fprintf(&b, "\n**%s**\n", m)
			for _, it := range by[m] {
				fmt.Fprintf(&b, "- %s\n", it.node.Title)
			}
		}
	}
	if len(late) > 0 {
		fmt.Fprintf(&b, "\n## 拖着的（%d）\n\n", len(late))
		for _, it := range late {
			d := it.date() // the day it is late by: due, or else begun
			fmt.Fprintf(&b, "- %s（%s，原定 %d月%d日）\n", it.node.Title, it.mapName, d.Month(), d.Day())
		}
	}
	if len(kept) > 0 {
		fmt.Fprintf(&b, "\n## 记下的随记（%d）\n\n", len(kept))
		for _, cl := range kept {
			text, _, _ := strings.Cut(strings.TrimSpace(library.Mask(cl.Text)), "\n")
			fmt.Fprintf(&b, "- %s\n", text)
		}
	}
	return b.String()
}
