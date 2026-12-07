package main

import (
	"fmt"
	"math"
	"slices"
	"time"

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

func (a *app) timelineView(c *ui.Context) {
	t := c.Theme()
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

	ui.Column(c).Grow(1).Children(func() {
		ui.Row(c).Padding(8, 12).Gap(10).AlignItems(ui.Center).Children(func() {
			if !narrowLayout { // a phone's bar names the view, and has no room for the words
				ui.Text(c, "时间线").Bold()
			}
			scale := 0
			if a.tlWeeks {
				scale = 1
			}
			ui.Row(c).Width(136).Shrink(0).Children(func() {
				if i := segmented(c, "tl-scale", "时间线刻度", []string{"按天", "按周"}, scale); i != scale {
					a.tlWeeks = i == 1
				}
			})
			if !narrowLayout {
				ui.Spacer(c)
				ui.Text(c, "拖动条形调整日期，拖右端改截止日期").FontSize(12).TextColor(t.TextMuted)
			}
		})
		ui.Divider(c)
		if len(rows) == 0 && len(unplanned) == 0 {
			ui.Text(c, "没有任务。在主题详情里用「＋ 任务」把它设为任务并设置日期后，会显示在这里。").TextColor(t.TextMuted).Margin(24)
			return
		}
		ui.ScrollBoth(c.Key("timeline")).Grow(1).TrackScroll(&a.tlScroll).Children(func() {
			grid := ui.Column(c).Width(width).Height(tlHeadH + float32(len(rows))*tlRowH + 8)
			grid.Draw(func(p *ui.Painter, r ui.Rect) {
				// Weekends, iterations, the days' heads and today.
				for i := 0; i < days; i++ {
					d := first.AddDate(0, 0, i)
					dx := r.X + tlLabelW() + float32(i)*dayW
					if wd := d.Weekday(); wd == time.Saturday || wd == time.Sunday {
						p.Fill(ui.Rect{X: dx, Y: r.Y + tlHeadH, W: dayW, H: r.H - tlHeadH}, t.Text.Alpha(0.035), 0)
					}
					if !a.tlWeeks || d.Weekday() == time.Monday {
						label := d.Format("2")
						if d.Day() == 1 || i == 0 || a.tlWeeks {
							label = d.Format("1/2")
						}
						p.Text(dx+3, r.Y+tlHeadH-18, label, 11, t.TextMuted)
						p.Line(dx, r.Y+tlHeadH-4, dx, r.Y+tlHeadH, 1, t.Border)
					}
				}
				p.Line(r.X+tlLabelW(), r.Y+tlHeadH, r.X+r.W, r.Y+tlHeadH, 1, t.Border)
				tx := r.X + x(day) + dayW/2
				p.Line(tx, r.Y+tlHeadH-4, tx, r.Y+r.H, 1.5, t.Danger.Alpha(0.7))
			})
			grid.Children(func() {
				ui.Box(c).Height(tlHeadH)
				// Only the rows in view, and the room of the others.
				_, h := c.Size()
				from := max(0, int((a.tlScroll.Y-tlHeadH)/tlRowH)-5)
				to := min(len(rows), from+int(h/tlRowH)+10)
				from = min(from, to)
				ui.Box(c).Height(float32(from) * tlRowH)
				for i := from; i < to; i++ {
					a.timelineRow(c.Key(fmt.Sprint("row", i)), rows[i], first, dayW, width)
				}
			})
			if len(unplanned) > 0 {
				ui.Column(c).Padding(12).Gap(6).Children(func() {
					ui.Text(c, fmt.Sprintf("未安排日期 %d", len(unplanned))).FontSize(12).Bold().TextColor(t.TextMuted)
					ui.Row(c).Wrap().Gap(6).Children(func() {
						for i, tn := range unplanned {
							if i == 200 {
								ui.Text(c, fmt.Sprintf("还有 %d 个", len(unplanned)-i)).FontSize(12).TextColor(t.TextMuted)
								break
							}
							n := tn.Node
							chip := ui.Row(c.Key(n.ID)).Padding(3, 8).Gap(6).Radius(6).Background(t.Surface).Border(1, t.Border).
								AlignItems(ui.Center).Cursor(ui.CursorPointer).Tooltip("排到今天开始，持续 3 天").Label("安排 " + n.Title)
							if chip.Clicked() {
								a.later(func() {
									a.mutate("", func() {
										s, d := today(a.now()), today(a.now()).AddDate(0, 0, 2)
										n.Task.Start, n.Task.Due = &s, &d
									})
								})
							}
							chip.Children(func() {
								statusIcon(c, n.Task.Status, 12)
								ui.Text(c, n.Title).FontSize(12)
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
func (a *app) timelineRow(c *ui.Context, row tlRow, first time.Time, dayW, width float32) {
	t := c.Theme()
	if row.task.Node == nil {
		ui.Row(c).Height(tlRowH).Width(width).AlignItems(ui.Center).Padding(0, 12).Children(func() {
			ui.Text(c, row.group).FontSize(12).Bold().TextColor(t.TextMuted)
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
	line := ui.Row(c).Height(tlRowH).Width(width)
	if n.ID == a.selected {
		line.Background(t.Accent.Alpha(0.07))
	}
	line.Children(func() {
		label := ui.Row(c).Width(tlLabelW()).Height(tlRowH).Padding(0, 8, 0, 24).Gap(6).AlignItems(ui.Center).
			Cursor(ui.CursorPointer).Label(n.Title)
		if label.Clicked() {
			a.selectTask(row.task)
		}
		if label.DoubleClicked() {
			a.showView(viewMap)
			a.selectNode(n.ID)
		}
		label.Children(func() {
			title := ui.Text(c, n.Title).FontSize(12).MaxLines(1)
			if task.Status == model.StatusDone {
				title.Strikethrough().TextColor(t.TextMuted)
			}
		})
		col := statusColor(task.Status)
		milestone := task.Start == nil && task.Due != nil
		bar := ui.Box(c.Key("bar")).Absolute().Left(left).Top(6).Height(tlRowH - 12).Width(w).Radius(4).
			Background(col.Alpha(0.85)).Cursor(ui.CursorGrab).Tooltip(n.Title + " · " + dateRange(task)).Label("条 " + n.Title)
		if milestone {
			const m = 13 // a diamond on the due day
			bar.Size(m, m).Top((tlRowH - m) / 2).Left(left + dayW/2 - m/2).Radius(2).Rotate(45)
		}
		if task.Overdue(a.now()) {
			bar.Border(2, t.Danger)
		}
		if bar.Pressed() {
			a.selectTask(row.task)
		}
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
				if w > 70 {
					ui.Text(c, n.Title).FontSize(11).TextColor(textOn(col)).MaxLines(1).Margin(0, 6).PassThrough()
				}
				end := ui.Box(c.Key("end")).Absolute().Right(0).Top(0).Bottom(0).Width(6).Cursor(ui.CursorResizeEW).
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
