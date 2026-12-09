package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// The AI and all the projects. It could search the maps by a word and
// read one (search_maps, read_map), and so answered of the map shown and
// of what a word found; asked which projects were stuck this week it had
// nothing to go by but to read every map whole. list_projects is every
// map with how far it is, list_tasks the tasks of all of them; and on
// 今天 and 项目, where no map is shown, the question brings the projects
// (it brought what 收集 holds, which those pages are not about).
//
// The figures are the pages' own (taskItems, countsAsTask, late, doneAt):
// what the AI says is late is what 今天 lists as late.

const projectsPrompt = `用户的每张导图是一个项目，任务是导图上的主题。问题涉及多个项目或所有任务时（“这周哪些项目卡住了”“接下来该先做什么”“哪些逾期了”“这周做完了什么”），调用 list_projects 看每个项目的进展，用 list_tasks 列出各项目的任务，要看某个项目的细节再用 read_map。用户在「今天」或「项目」页提问时，消息里已经附带项目概况，够用就不用再调 list_projects。
判断一个项目“卡住”要有依据：有逾期的任务、还有待做的却很久没有做完任何一项、很久没有改动。回答时说出依据的数字和任务，不要猜原因；概况里看不出的就说看不出。`

const (
	toolListProjects = "list_projects"
	toolListTasks    = "list_tasks"
)

// Which tasks list_tasks lists.
var taskWhichs = []string{"late", "today", "week", "doing", "open", "done_week"}

func projectSchemas() []toolSchema {
	str := func(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
	return []toolSchema{
		{toolListProjects, "列出用户的所有项目（每张导图一个）：路径、待做、进行中、逾期、本周到期、本周完成的任务数，最近一次完成任务和最近一次改动的日期。",
			map[string]any{
				"type":                 "object",
				"properties":           map[string]any{},
				"required":             []string{},
				"additionalProperties": false,
			}},
		{toolListTasks, "列出各项目里的任务：所在项目、标题、状态、日期、优先级和它在导图里的位置。",
			map[string]any{
				"type": "object",
				"properties": map[string]any{
					"which": map[string]any{"type": "string", "enum": taskWhichs,
						"description": "late 已逾期；today 今天要做的（含逾期）；week 本周到期的；doing 进行中；open 所有没做完的；done_week 本周做完的"},
					"map": str("只看这张导图：它的路径，来自 list_projects；所有项目留空字符串"),
				},
				"required":             []string{"which", "map"},
				"additionalProperties": false,
			}},
	}
}

// projectLine is a map as a project: its tasks counted.
type projectLine struct {
	path                         string
	open, doing, late, due, done int        // to do; of them in hand, late, due this week; done this week
	lastDone                     *time.Time // the last task done
	changed                      time.Time  // when a topic of it last changed, or its file
	firstLate                    string     // the title of the task late the longest
}

// week is the week of now: its first day and the day after its last.
func (a *app) week(now time.Time) (from, to time.Time) {
	from = a.weekOf(today(now))
	return from, from.AddDate(0, 0, 7)
}

// projectLines are the maps as projects, those with something late
// first, then by what is to do, then by when they changed.
func (a *app) projectLines(now time.Time) []projectLine {
	defer wrote(inMap | inLib)
	day := today(now)
	from, to := a.week(now)
	lines := map[string]*projectLine{}
	var order []*projectLine
	for _, fi := range a.files {
		l := &projectLine{path: fi.Path, changed: fi.Modified}
		f := a.file
		if fi.Path != a.path {
			f = a.indexed(fi.Path)
		}
		if f != nil {
			var newest time.Time
			f.Walk(func(n *model.Node) {
				if n.Changed.After(newest) {
					newest = n.Changed
				}
			})
			// A file written by the sync is as new as the sync: what its
			// topics say of themselves is when it was worked on.
			if !newest.IsZero() {
				l.changed = newest
			}
		}
		lines[fi.Path] = l
		order = append(order, l)
	}
	for _, it := range a.taskItems() {
		l := lines[it.path]
		if l == nil {
			continue
		}
		if at := it.doneAt(); at != nil {
			if l.lastDone == nil || at.After(*l.lastDone) {
				l.lastDone = at
			}
			if !at.Before(from) && at.Before(to) {
				l.done++
			}
		}
		if !countsAsTask(it) {
			continue
		}
		l.open++
		if it.node.Task.Status == model.StatusDoing {
			l.doing++
		}
		if it.late(day) {
			if l.late == 0 { // the items come by their day: the first is the oldest
				l.firstLate = it.node.Title
			}
			l.late++
		}
		if d := it.date(); d != nil && !d.Before(from) && d.Before(to) {
			l.due++
		}
	}
	slices.SortStableFunc(order, func(x, y *projectLine) int {
		return cmp.Or(cmp.Compare(y.late, x.late), cmp.Compare(y.open, x.open), y.changed.Compare(x.changed))
	})
	out := make([]projectLine, len(order))
	for i, l := range order {
		out[i] = *l
	}
	return out
}

// daysAgo says a day and how long ago it was.
func daysAgo(at, now time.Time) string {
	n := int(today(now).Sub(today(at.In(now.Location()))).Hours()/24 + 0.5)
	s := at.In(now.Location()).Format("2006-01-02")
	switch {
	case n <= 0:
		return s + "（今天）"
	case n == 1:
		return s + "（昨天）"
	}
	return fmt.Sprintf("%s（%d 天前）", s, n)
}

// projectsText answers list_projects, and is what a question asked on
// 今天 or 项目 brings: every map with a task to do a line, the others
// their names.
func (a *app) projectsText() (string, int) {
	now := a.now()
	from, to := a.week(now)
	lines := a.projectLines(now)
	var b strings.Builder
	fmt.Fprintf(&b, "今天是 %s，%s；本周是 %s 到 %s。\n", now.Format("2006-01-02"), weekdayName(now),
		from.Format("01-02"), to.AddDate(0, 0, -1).Format("01-02"))
	if len(lines) == 0 {
		return b.String() + "还没有导图。", 0
	}
	var idle []string
	n := 0
	for _, l := range lines {
		name := mapName(l.path)
		if l.path == a.inboxPath() {
			name += "（收件箱：还没有归到项目里的任务）"
		}
		if l.open == 0 && l.done == 0 {
			idle = append(idle, fmt.Sprintf("「%s」（路径：%s，最近改动 %s）", name, a.mapKey(l.path), l.changed.In(now.Location()).Format("2006-01-02")))
			continue
		}
		n++
		fmt.Fprintf(&b, "- 「%s」（路径：%s", name, a.mapKey(l.path))
		if dir := a.relDir(l.path); dir != "导图" {
			b.WriteString("；文件夹 " + dir)
		}
		if a.starred(l.path) {
			b.WriteString("；星标")
		}
		fmt.Fprintf(&b, "）没做完 %d 项", l.open)
		if l.open > 0 {
			fmt.Fprintf(&b, "（进行中 %d，逾期 %d，本周到期 %d）", l.doing, l.late, l.due)
		}
		fmt.Fprintf(&b, "；本周做完 %d 项", l.done)
		if l.lastDone != nil {
			b.WriteString("；最近一次做完任务 " + daysAgo(*l.lastDone, now))
		} else {
			b.WriteString("；还没有做完过任务")
		}
		b.WriteString("；最近改动 " + daysAgo(l.changed, now))
		if l.firstLate != "" {
			b.WriteString("；逾期最久的：" + l.firstLate)
		}
		b.WriteString("\n")
	}
	if n == 0 {
		b.WriteString("没有哪张导图有没做完的任务。\n")
	}
	if len(idle) > 0 {
		more := ""
		if len(idle) > 40 {
			more = fmt.Sprintf(" 等 %d 张", len(idle))
			idle = idle[:40]
		}
		b.WriteString("没有待做任务、本周也没有做完任务的导图：" + strings.Join(idle, "、") + more + "\n")
	}
	return b.String(), len(lines)
}

// tasksMost is how many tasks list_tasks gives at most.
const tasksMost = 120

// tasksText answers list_tasks: the tasks of a kind, of every map or of
// one, by their day.
func (a *app) tasksText(which, key string) (string, int) {
	now := a.now()
	day := today(now)
	from, to := a.week(now)
	key = strings.TrimSpace(strings.ReplaceAll(key, "\\", "/"))
	if key != "" && !slices.ContainsFunc(a.files, func(fi model.FileInfo) bool { return a.mapKey(fi.Path) == key }) {
		return "找不到这张导图：" + key + "。路径用 list_projects 给出的。", 0
	}
	var of []taskItem
	for _, it := range a.taskItems() {
		if key != "" && a.mapKey(it.path) != key {
			continue
		}
		d := it.date()
		ok := false
		switch which {
		case "late":
			ok = it.late(day)
		case "today":
			ok = countsAsTask(it) && d != nil && d.Before(day.AddDate(0, 0, 1))
		case "week":
			ok = countsAsTask(it) && d != nil && !d.Before(from) && d.Before(to)
		case "doing":
			ok = !it.done() && it.node.Task.Status == model.StatusDoing
		case "done_week":
			at := it.doneAt()
			ok = at != nil && !at.Before(from) && at.Before(to)
		default: // open
			ok = countsAsTask(it)
		}
		if ok {
			of = append(of, it)
		}
	}
	if len(of) == 0 {
		return "没有这样的任务。", 0
	}
	var b strings.Builder
	fmt.Fprintf(&b, "今天是 %s。共 %d 项", now.Format("2006-01-02"), len(of))
	if len(of) > tasksMost {
		fmt.Fprintf(&b, "，这里是日期最早的 %d 项", tasksMost)
	}
	b.WriteString("：\n")
	for _, it := range of[:min(len(of), tasksMost)] {
		t := it.node.Task
		fmt.Fprintf(&b, "- [%s] %s（%s", it.mapName, it.node.Title, t.Status.Label())
		if d := it.date(); d != nil {
			b.WriteString("，" + d.Format("2006-01-02"))
			if t.Time != "" {
				b.WriteString(" " + t.Time)
			}
			if it.late(day) {
				fmt.Fprintf(&b, "，逾期 %d 天", int(day.Sub(*d).Hours()/24+0.5))
			}
		} else if which != "done_week" {
			b.WriteString("，没有日期")
		}
		if at := it.doneAt(); at != nil && which == "done_week" {
			b.WriteString("，" + at.In(now.Location()).Format("01-02") + " 做完")
		}
		if t.Priority != model.PriorityNone {
			b.WriteString("，优先级" + t.Priority.Label())
		}
		if t.Repeat != nil {
			b.WriteString("，重复")
		}
		b.WriteString("）")
		if it.where != "" {
			b.WriteString(" 在 " + it.where)
		}
		b.WriteString("\n")
	}
	return b.String(), len(of)
}

// taskWhichName says a kind of tasks as the conversation shows it.
func taskWhichName(which string) string {
	switch which {
	case "late":
		return "逾期的任务"
	case "today":
		return "今天要做的任务"
	case "week":
		return "本周到期的任务"
	case "doing":
		return "进行中的任务"
	case "done_week":
		return "本周做完的任务"
	}
	return "没做完的任务"
}

// aiOnProjects tells whether a question is of all the projects: asked on
// 今天 or on 项目, with no map shown.
func (a *app) aiOnProjects() bool {
	return a.libOpen && (a.place() == placeToday || a.place() == placeMaps)
}

// projectsSnapshot is what a question asked on 今天 or 项目 brings: the
// projects, and what is to do today.
func (a *app) projectsSnapshot() string {
	page := "今天"
	if a.place() == placeMaps {
		page = "项目"
	}
	text, _ := a.projectsText()
	out := "用户正在看「" + page + "」页，没有打开哪张导图。\n" + text
	if today, n := a.tasksText("today", ""); n > 0 {
		out += "\n今天要做的和已逾期的：\n" + today
	}
	return out
}
