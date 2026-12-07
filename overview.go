package main

import (
	"fmt"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// The overview: how the map's tasks stand, by branch and iteration; what
// is overdue, due this week, blocked, and done lately.

// overviewCards is how many cards a list of the overview shows.
const overviewCards = 24

func (a *app) overviewView() {
	c := ui.Current()
	now := a.now()
	day := today(now)
	weekEnd := day.AddDate(0, 0, 7)
	var all, done, doing, overdue, doneWeek int
	var late, dueSoon, recent []model.TaskNode
	for _, tn := range a.file.Tasks() {
		task := tn.Node.Task
		all++
		switch task.Status {
		case model.StatusDone:
			done++
			if task.DoneAt != nil && task.DoneAt.After(day.AddDate(0, 0, -7)) {
				doneWeek++
				recent = append(recent, tn)
			}
			continue
		case model.StatusDoing:
			doing++
		}
		if task.Overdue(now) {
			overdue++
			late = append(late, tn)
		} else if task.Due != nil && task.Due.Before(weekEnd) {
			dueSoon = append(dueSoon, tn)
		}
	}
	sortTasks(late)
	sortTasks(dueSoon)
	pct := 0
	if all > 0 {
		pct = done * 100 / all
	}
	// On a phone the page's width (the audit of 0.108.8: the bars and the
	// cards of fixed widths ran past the screen): tiles two to a line,
	// a branch's name and bar sharing the line, the cards one under another.
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, _ := c.Size()
	pad, nameW, barW, cardW := float32(24), float32(220), float32(280), float32(300)
	if narrowLayout {
		pad, nameW = pagePad(), 96
		barW, cardW = max(w-2*pad-nameW-2*12-40, 60), w-2*pad-2
	}
	ui.ScrollView().Key("overview").Style(s.Grow(1)).Children(func() {
		ui.Column().Style(s.Padding(20, pad), s.Gap(22), s.MaxWidth(980)).Children(func() {
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Text("总览 · "+mapName(a.path)).Style(s.FontSize(18), s.FontWeight(s.Bold), s.Grow(1))
				on := !a.cfg.NoReminders
				ui.Text("到期提醒").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Margin(0, 8, 0, 0))
				// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep on in a *ui.Signal and pass it
				// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if ui.Switch(&on).Label("到期提醒").Tooltip("任务今天到期或已逾期时，每天提醒一次（系统通知）").Changed() {
					a.cfg.NoReminders = !on
					a.cfg.save()
				}
			})
			tiles := ui.Row().Style(s.Gap(12), s.Wrap(true))
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if narrowLayout {
				tiles = ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(10))
			}
			tiles.Children(func() {
				tile := func(label, value string, col s.Color) {
					ui.Column().Key(label).Style(s.Padding(12, 16), s.Gap(4), s.Radius(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.MinWidth(130)).Children(func() {
						ui.Text(label).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						ui.Text(value).Style(s.FontSize(24), s.FontWeight(s.Bold), s.TextColor(col))
					})
				}
				tile("任务", strconv.Itoa(all), s.Palette.Text)
				tile("已完成", fmt.Sprintf("%d · %d%%", done, pct), s.Hex("#16a34a"))
				tile("进行中", strconv.Itoa(doing), s.Hex("#f59e0b"))
				tile("已逾期", strconv.Itoa(overdue), map[bool]s.Color{true: s.Palette.Danger, false: s.Palette.Text}[overdue > 0])
				tile("近 7 天完成", strconv.Itoa(doneWeek), s.Palette.Accent)
			})
			a.section2("各分支进度", func() {
				// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				for _, d := range a.file.Sheets {
					for _, b := range d.Root.Children {
						bd, bt := b.Progress()
						if b.Task != nil {
							bt++
							if b.Task.Status == model.StatusDone {
								bd++
							}
						}
						if bt == 0 {
							continue
						}
						name := b.Title
						if len(a.file.Sheets) > 1 {
							name = d.Name() + " › " + name
						}
						id, sheet := b.ID, d.ID
						row := ui.Row().Key(b.ID).Style(s.Gap(12), s.Align(s.Center), s.Cursor(s.CursorPointer)).Label(name)
						row.OnClick(func() {
							a.later(func() { a.goToNode(a.path, sheet, id) })
						})
						row.Children(func() {
							ui.Text(name).Style(s.FontSize(13), s.Width(nameW), s.MaxLines(1))
							progressBar(float32(bd)/float32(bt), barW)
							ui.Textf("%d/%d", bd, bt).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						})
					}
				}
			})
			list := func(title string, tasks []model.TaskNode) {
				if len(tasks) == 0 {
					return
				}
				a.section2(fmt.Sprintf("%s %d", title, len(tasks)), func() {
					ui.Row().Style(s.Wrap(true), s.Gap(10)).Children(func() {
						for i, tn := range tasks {
							if i == overviewCards {
								break
							}
							ui.Box().Key(tn.Node.ID).Style(s.Width(cardW)).Children(func() { a.taskCard(tn, true) })
						}
					})
					if len(tasks) > overviewCards {
						ui.Link(fmt.Sprintf("还有 %d 个，在任务里查看全部", len(tasks)-overviewCards), "").Style(s.FontSize(12)).OnClick(func() {
							a.later(a.openTasks)
						})
					}
				})
			}
			list("已逾期", late)
			list("7 天内到期", dueSoon)
			list("近 7 天完成", recent)

			if all == 0 {
				ui.Text("这个导图还没有任务。选中主题，在右侧点「＋ 任务」即可。").Style(s.TextColor(s.Palette.TextMuted))
			}
		})
	})
}

// section2 is a titled part of the overview.
func (a *app) section2(title string, fn func()) {
	ui.Column().Key(title).Style(s.Gap(10)).Children(func() {
		ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		fn()
	})
}

// progressBar shows a share done.
func progressBar(frac float32, width float32) {
	ui.Box().Style(s.Width(width), s.Height(8), s.Radius(999), s.Background(s.Palette.Border)).Children(func() {
		ui.Box().Style(s.Width(width*max(0, min(frac, 1))), s.Height(8), s.Radius(999), s.Background(s.Hex("#22c55e")))
	})
}
