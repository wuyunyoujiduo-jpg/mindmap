package main

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// The timeline: the tasks with dates as bars on days, grouped by branch,
// with today and the weekends. Dragging a bar moves its dates; dragging
// its right end changes its due date.

// tlLabelW is the width of the column of the topics' names: on a phone
// less, which left the days a third of the screen.
func tlLabelW() float32 {
	if narrowLayout {
		return 120
	}
	return 220
}

const (
	tlRowH  = 30
	tlHeadH = 52
)

// tlRow is a line of the timeline: a group's heading or a task.
type tlRow struct {
	group string
	task  model.TaskNode
}

// tlDrag is a bar being dragged: by how much, and whether by its end.
type tlDrag struct {
	id   string
	dx   float32
	edge bool
}

// span is the days a task covers on the timeline.
func span(task *model.Task) (from, to time.Time, ok bool) {
	switch {
	case task.Start != nil && task.Due != nil:
		return today(*task.Start), today(*task.Due), true
	case task.Due != nil:
		return today(*task.Due), today(*task.Due), true
	case task.Start != nil:
		return today(*task.Start), today(*task.Start), true
	}
	return time.Time{}, time.Time{}, false
}

func daysBetween(a, b time.Time) int {
	return int(math.Round(today(b).Sub(today(a)).Hours() / 24))
}

func (a *app) timelineView() {
	c := ui.Current()
	day := today(a.now())
	dayW := float32(28)
	if a.tlWeeks {
		dayW = 10
	}
	var rows []tlRow
	var unplanned []model.TaskNode
	first, last := day.AddDate(0, 0, -3), day.AddDate(0, 0, 21)
	groups := map[string][]model.TaskNode{}
	var order []string
	for _, tn := range a.visibleTasks() {
		from, to, ok := span(tn.Node.Task)
		if !ok {
			unplanned = append(unplanned, tn)
			continue
		}
		if from.Before(first) {
			first = from.AddDate(0, 0, -2)
		}
		if to.After(last) {
			last = to.AddDate(0, 0, 7)
		}
		g := "（中心）"
		if len(tn.Parents) > 1 {
			g = tn.Parents[1]
		}
		if len(a.file.Sheets) > 1 {
			g = tn.Sheet.Name() + " › " + g
		}
		if _, ok := groups[g]; !ok {
			order = append(order, g)
		}
		groups[g] = append(groups[g], tn)
	}
	for _, g := range order {
		rows = append(rows, tlRow{group: g})
		tasks := groups[g]
		sortTasksByStart(tasks)
		for _, tn := range tasks {
			rows = append(rows, tlRow{task: tn})
		}
	}
	days := daysBetween(first, last) + 1
	width := tlLabelW() + float32(days)*dayW
	x := func(d time.Time) float32 { return tlLabelW() + float32(daysBetween(first, d))*dayW }

	ui.Column().Style(style.Grow(1)).Children(func() {
		ui.Row().Style(style.Padding(8, 12), style.Gap(10), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if !narrowLayout { // a phone's bar names the view, and has no room for the words
				ui.Text("时间线").Style(style.FontWeight(style.Bold))
			}
			scale := 0
			if a.tlWeeks {
				scale = 1
			}
			ui.Row().Style(style.Width(136), style.NoShrink(true)).Children(func() {
				if i := segmented("tl-scale", "时间线刻度", []string{"按天", "按周"}, scale); i != scale {
					a.tlWeeks = i == 1
				}
			})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if !narrowLayout {
				ui.Spacer()
				ui.Text("拖动条形调整日期，拖右端改截止日期").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
			}
		})
		ui.Divider()
		if len(rows) == 0 && len(unplanned) == 0 {
			ui.Text("没有任务。在主题详情里用「＋ 任务」把它设为任务并设置日期后，会显示在这里。").Style(style.TextColor(style.Palette.TextMuted), style.Margin(24))
			return
		}
		ui.ScrollView().Style(style.Overflow(style.ScrollBoth), style.Grow(1)).Key("timeline").TrackScroll(&a.tlScroll).Children(func() {
			// TODO(mygo 1.0): .Width(width) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height(tlHeadH + float32(len(rows))*tlRowH + 8) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			grid := ui.Column().Style(style.Width(width), style.Height(tlHeadH+float32(len(rows))*tlRowH+8))
			grid.Draw(func(p *ui.Painter, r ui.Rect) {
				// Weekends, iterations, the days' heads and today.
				for i := 0; i < days; i++ {
					d := first.AddDate(0, 0, i)
					dx := r.X + tlLabelW() + float32(i)*dayW
					if wd := d.Weekday(); wd == time.Saturday || wd == time.Sunday {
						p.Fill(ui.Rect{X: dx, Y: r.Y + tlHeadH, W: dayW, H: r.H - tlHeadH}, style.Palette.Text.Alpha(0.035), 0)
					}
					if !a.tlWeeks || d.Weekday() == time.Monday {
						label := d.Format("2")
						if d.Day() == 1 || i == 0 || a.tlWeeks {
							label = d.Format("1/2")
						}
						p.Text(dx+3, r.Y+tlHeadH-18, label, 11, style.Palette.TextMuted)
						p.Line(dx, r.Y+tlHeadH-4, dx, r.Y+tlHeadH, 1, style.Palette.Border)
					}
				}
				p.Line(r.X+tlLabelW(), r.Y+tlHeadH, r.X+r.W, r.Y+tlHeadH, 1, style.Palette.Border)
				tx := r.X + x(day) + dayW/2
				p.Line(tx, r.Y+tlHeadH-4, tx, r.Y+r.H, 1.5, style.Palette.Danger.Alpha(0.7))
			})
			grid.Children(func() {
				ui.Box().Style(style.Height(tlHeadH))
				// Only the rows in view, and the room of the others.
				// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
				_, h := c.Size()
				from := max(0, int((a.tlScroll.Y-tlHeadH)/tlRowH)-5)
				to := min(len(rows), from+int(h/tlRowH)+10)
				from = min(from, to)
				// TODO(mygo 1.0): .Height(float32(from) * tlRowH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Height(float32(from) * tlRowH))
				for i := from; i < to; i++ {
					// TODO(mygo 1.0): timelineRow no longer takes a context: give the key to the element it makes with .Key
					a.timelineRow(rows[i], first, dayW, width)
				}
			})
			if len(unplanned) > 0 {
				ui.Column().Style(style.Padding(12), style.Gap(6)).Children(func() {
					ui.Textf("未安排日期 %d", len(unplanned)).Style(style.FontSize(12), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
					ui.Row().Style(style.Wrap(true), style.Gap(6)).Children(func() {
						for i, tn := range unplanned {
							if i == 200 {
								ui.Textf("还有 %d 个", len(unplanned)-i).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
								break
							}
							n := tn.Node
							chip := ui.Row().Key(n.ID).Style(style.Padding(3, 8), style.Gap(6), style.Radius(6), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Align(style.Center), style.Cursor(style.CursorPointer)).Tooltip("排到今天开始，持续 3 天").Label("安排 " + n.Title)
							chip.OnClick(func() {
								a.later(func() {
									a.mutate("", func() {
										s, d := today(a.now()), today(a.now()).AddDate(0, 0, 2)
										n.Task.Start, n.Task.Due = &s, &d
									})
								})
							})
							chip.Children(func() {
								statusIcon(n.Task.Status, 12)
								ui.Text(n.Title).Style(style.FontSize(12))
							})
						}
					})
				})
			}
		})
	})
}

// sortTasksByStart puts the tasks by the day each begins on, those of a
// day as they came: each one's span worked out once, and sorted as a list
// is (it was an insertion sort that worked out two spans at each
// comparison: a thousand tasks, a million spans a frame).
func sortTasksByStart(tasks []model.TaskNode) {
	type begun struct {
		tn model.TaskNode
		at time.Time
	}
	by := make([]begun, len(tasks))
	for i, tn := range tasks {
		by[i].tn = tn
		by[i].at, _, _ = span(tn.Node.Task)
	}
	slices.SortStableFunc(by, func(x, y begun) int { return x.at.Compare(y.at) })
	for i := range by {
		tasks[i] = by[i].tn
	}
}

// timelineRow is a group's heading, or a task's label and bar.
func (a *app) timelineRow(row tlRow, first time.Time, dayW, width float32) {
	if row.task.Node == nil {
		ui.Row().Style(style.Height(tlRowH), style.Width(width), style.Align(style.Center), style.Padding(0, 12)).Children(func() {
			ui.Text(row.group).Style(style.FontSize(12), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
		})
		return
	}
	n := row.task.Node
	task := n.Task
	from, to, _ := span(task)
	left := tlLabelW() + float32(daysBetween(first, from))*dayW
	w := float32(daysBetween(from, to)+1) * dayW
	if d := a.tlDrag; d.id == n.ID {
		if d.edge {
			w = max(w+d.dx, dayW)
		} else {
			left += d.dx
		}
	}
	line := ui.Row().Style(style.Height(tlRowH), style.Width(width))
	if n.ID == a.selected {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		line.Style(style.Background(style.Palette.Accent.Alpha(0.07)))
	}
	line.Children(func() {
		// TODO(mygo 1.0): .Width(tlLabelW()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		label := ui.Row().Style(style.Width(tlLabelW()), style.Height(tlRowH), style.Padding(0, 8, 0, 24), style.Gap(6), style.Align(style.Center), style.Cursor(style.CursorPointer)).Label(n.Title)
		label.OnClick(func() {
			a.selectTask(row.task)
		})
		// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
		if label.DoubleClicked() {
			a.showView(viewMap)
			a.selectNode(n.ID)
		}
		label.Children(func() {
			title := ui.Text(n.Title).Style(style.FontSize(12), style.MaxLines(1))
			if task.Status == model.StatusDone {
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
				title.Style(style.Strikethrough(true)).Style(style.TextColor(style.Palette.TextMuted))
			}
		})
		col := statusColor(task.Status)
		milestone := task.Start == nil && task.Due != nil
		// TODO(mygo 1.0): .Left(left) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Width(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(col.Alpha(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		bar := ui.Box().Key("bar").Style(style.Position(style.Absolute), style.Left(left), style.Top(6), style.Height(tlRowH-12), style.Width(w), style.Radius(4), style.Background(col.Alpha(0.85)), style.Cursor(style.CursorGrab)).Tooltip(n.Title + " · " + dateRange(task)).Label("条 " + n.Title)
		if milestone {
			const m = 13 // a diamond on the due day
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
			bar.Style(style.Width(m), style.Height(m)).Style(style.Top((tlRowH - m) / 2)).Style(style.Left(left + dayW/2 - m/2)).Style(style.Radius(2)).Style(style.Rotate(45))
		}
		if task.Overdue(a.now()) {
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			bar.Style(style.BorderWidth(2), style.BorderColor(style.Palette.Danger))
		}
		// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
		if bar.Pressed() {
			a.selectTask(row.task)
		}
		// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
		if dx, _, ok := bar.Dragged(); ok {
			if a.tlDrag.id != n.ID {
				a.tlDrag = tlDrag{id: n.ID}
			}
			a.tlDrag.dx += dx
		} else if a.tlDrag.id == n.ID && !a.tlDrag.edge {
			a.moveDates(n, int(math.Round(float64(a.tlDrag.dx/dayW))), false)
			a.tlDrag = tlDrag{}
		}
		if !milestone {
			bar.Children(func() {
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if w > 70 {
					// TODO(mygo 1.0): .TextColor(textOn(col)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(n.Title).Style(style.FontSize(11), style.TextColor(textOn(col)), style.MaxLines(1), style.Margin(0, 6)).PassThrough(true)
				}
				end := ui.Box().Key("end").Style(style.Position(style.Absolute), style.Right(0), style.Top(0), style.Bottom(0), style.Width(6), style.Cursor(style.CursorResizeEW)).
					Label("调整截止 " + n.Title)
				if dx, _, ok := end.Dragged(); ok {
					if a.tlDrag.id != n.ID {
						a.tlDrag = tlDrag{id: n.ID, edge: true}
					}
					a.tlDrag.dx += dx
				} else if a.tlDrag.id == n.ID && a.tlDrag.edge {
					a.moveDates(n, int(math.Round(float64(a.tlDrag.dx/dayW))), true)
					a.tlDrag = tlDrag{}
				}
			})
		}
	})
}

// moveDates moves a task's dates by days, or only its due date (end).
func (a *app) moveDates(n *model.Node, days int, end bool) {
	if days == 0 {
		return
	}
	shift := func(d *time.Time) *time.Time {
		if d == nil {
			return nil
		}
		x := d.AddDate(0, 0, days)
		return &x
	}
	a.mutate("", func() {
		task := n.Task
		if end {
			if task.Due == nil {
				task.Due = shift(task.Start)
			} else {
				task.Due = shift(task.Due)
			}
			if task.Start != nil && task.Due.Before(*task.Start) {
				s := *task.Due
				task.Start = &s
			}
			return
		}
		task.Start, task.Due = shift(task.Start), shift(task.Due)
	})
}
