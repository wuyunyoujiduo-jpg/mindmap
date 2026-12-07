package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
)

// What 今天 has beside its tasks (taskspage.go): the keeping of what is
// written in the one bar (saveHomeLine), today's figures, and what waits
// for a place: a band under today's tasks or a column beside them, and
// the list 等着归位 where each is a card with what can be done with it.
// (It began as the desk, a page of its own the app opened on.)

var weekdays = []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}

// softTag is a word on a pale wash of the accent, as a tag in a note: it
// pops in.
func softTag(text string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	bg, ink := s.Palette.Accent.Alpha(0.1), t.Accent.MixOklab(t.Text, 0.25)
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	return ui.Box().Key("tag:"+text).Style(s.Height(24), s.Padding(0, 8), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Background(bg), s.NoShrink(true)).
		Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{Scale: 0.85}}).Children(func() {
		// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(textSmall), s.TextColor(ink), s.NoWrap(true))
	})
}

// titleAndSite takes a link out of a title: the words, and the link's
// site to show small beside them, so that a list reads as words.
func titleAndSite(title string) (string, string) {
	m := linkInTitle.FindString(title)
	if m == "" {
		return title, ""
	}
	site := strings.TrimPrefix(strings.TrimPrefix(m, "https://"), "http://")
	site, _, _ = strings.Cut(site, "/")
	words := strings.TrimSpace(strings.Replace(title, m, "", 1))
	if words == "" {
		words = site
	}
	return words, site
}

var linkInTitle = regexp.MustCompile(`https?://\S+`)

// saveHomeLine keeps what was typed in the one bar.
func (a *app) saveHomeLine() {
	text := strings.TrimSpace(a.homeDraft)
	if text == "" {
		return
	}
	// What it is kept as is told of the words as written, as the bar said
	// it: with its links made tokens a line that links to a clip or a
	// skill read as a plain one, and was kept as a task on 今天.
	task := a.barTask(text)
	text = a.resolveRefs(text)
	switch ask, asking := barQuestion(text); {
	case asking:
		if ask == "" {
			return
		}
		// Asked of the AI, in its panel.
		a.aiOpen, a.ai.draft = true, ask
		a.homeDraft, a.barOpen = "", false
		a.later(a.aiSend)
		return
	case task:
		day := a.barDay() // written on 今天, for today unless it says a day
		if lines := checklist(text); len(lines) > 0 {
			// A checklist is a task a line, as the quick capture has it: it
			// was kept as one task named by all its lines.
			a.addTasks(lines, day)
		} else {
			a.addTask(text, day)
		}
	case a.place() == placeCollect || linkInTitle.MatchString(text):
		// In 收集, and a link anywhere: kept as what it is, and shown there.
		clip, err := a.addClipText(text, "手动")
		if err != nil {
			a.tell("没有记下：" + err.Error())
			return
		}
		if a.place() == placeCollect {
			a.libSel = clip.ID
		} else {
			a.tell("已收藏")
		}
	default:
		if _, err := a.addMemo(text, "工作台"); err != nil {
			a.tell("没有记下：" + err.Error())
			return
		}
		a.tell("已记到随记")
	}
	a.homeDraft, a.barKind = "", barAuto
	if !a.libOpen {
		a.barOpen = false // over a map it is put away once it has kept
	}
}

// dayKey is what today's tasks were worked out of: the tasks as gathered
// (tasksState.serial) and the day.
type dayKey struct {
	tasks int
	day   time.Time
}

// todays works out today's tasks once for the tasks as gathered and the
// day, not at each asking: the page's head asked four times a frame.
func (a *app) todays(now time.Time) {
	items := a.taskItems()
	day := today(now)
	if key := (dayKey{a.tasks.serial, day}); key != a.memo.dayFor {
		a.memo.dayFor, a.memo.due, a.memo.done = key, nil, nil
		for _, it := range items {
			if d := it.date(); d != nil && countsAsTask(it) && d.Before(day.AddDate(0, 0, 1)) {
				a.memo.due = append(a.memo.due, it)
			}
			if it.doneOn(now) {
				a.memo.done = append(a.memo.done, it)
			}
		}
	}
}

// dueToday are the tasks of today and those overdue, to do: as the left
// column counts 今天 and as its list shows them (countsAsTask: an idea
// with a day among them; the head left those out, and said one less).
func (a *app) dueToday(now time.Time) []taskItem {
	a.todays(now)
	return a.memo.due
}

// doneToday are the tasks ticked off today, one that repeats and was done
// a time among them (doneOn).
func (a *app) doneToday(now time.Time) []taskItem {
	a.todays(now)
	return a.memo.done
}

// siteChip is the site of a link taken out of a title, small beside it.
func siteChip(site string) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Border(s.Palette.Text.Alpha(0.13)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Height(22), s.Padding(0, 7), s.Gap(5), s.Radius(4), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(s.Palette.Text.Alpha(0.13)), s.NoShrink(true), s.MaxWidth(170)).Children(func() {
		ui.Box().Style(s.Width(6), s.Height(6)).Style(s.Radius(2), s.Background(s.Palette.TextMuted), s.NoShrink(true))
		// TODO(mygo 1.0): .TextColor(t.Text.MixOklab(t.TextMuted, 0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(site).Style(s.FontSize(12.5), s.TextColor(t.Text.MixOklab(t.TextMuted, 0.5)), s.SingleLine(true))
	})
}

// waitingItem is something written down lately: a task of the inbox, or
// a note or a clip no topic links to.
type waitingItem struct {
	task *taskItem
	clip *library.Clip
}

// waiting is what waits for a place: the open tasks of the inbox, which
// wait for a map, and the clips the user asked to place later
// (Clip.ToPlace) that no topic links to yet. A clip waits for nothing by
// itself: it is at home in 收集, found by its tags and the search. Before
// 0.88 every clip of the week waited, and the page read as a debt.
//
// It is worked out once for the tasks as gathered, the folder as scanned
// and the library as it stands (waitKey), not at each asking: a frame of
// 今天 asked four or five times, each a look through every map's links.
// What is given is not to be changed in place.
func (a *app) waiting() []waitingItem {
	items := a.taskItems()
	key := waitKey{a.tasks.serial, a.memo.scans, a.lib, a.lib.Version}
	if key == a.memo.waitFor {
		return a.memo.waitList
	}
	a.memo.waited++
	var out []waitingItem
	inbox := a.inboxPath()
	for _, it := range items {
		if it.path == inbox && !it.done() {
			out = append(out, waitingItem{task: &it})
		}
	}
	for _, cl := range a.lib.Clips {
		if cl.ToPlace && len(a.clipBacklinks(cl.ID)) == 0 {
			out = append(out, waitingItem{clip: cl})
		}
	}
	a.memo.waitFor, a.memo.waitList = key, out
	return out
}

// waitKey is what waiting was worked out of.
type waitKey struct {
	tasks, scans int
	lib          *library.Library
	version      int
}

// shortPlace is a place as a chip says it: the map and the topic.
func shortPlace(p taskPlace) string {
	parts := strings.Split(p.label, " › ")
	if len(parts) <= 2 {
		return p.label
	}
	return parts[0] + " › " + parts[len(parts)-1]
}

// homeWaitingCount is how many waiting things the list 等着归位 shows at
// first, and how many more each 再显示 shows: it is where each is placed,
// and showed six, the rest out of reach (0.114.1).
const homeWaitingCount = 20

// homeWaiting is 刚记下的: what was written down lately, each a card with
// where the AI would put it, to take or to choose another. Only the
// inbox's tasks wait for a place, a map to be done on; a note or a clip
// has its place, 收集, and may be put on a map as well.
func (a *app) homeWaiting() {
	// All that waits, as the left column counts it. (The desk that was
	// left out the tasks of today it showed above: the row then said two
	// where the page said nothing waits.)
	items := a.waiting()
	suggested := len(a.tasks.places) + len(a.clipPlaces)
	tray("home-waiting").Children(func() {
		trayHead("head:刚记下的", "刚记下的", "收件箱的任务，和标了待归位的资料", func() {
			switch {
			case a.tasks.placing || a.clipPlacing: // said under the heading, by its steps
			case suggested > 0:
				ghostButton("全部归位", "按 AI 的建议都放过去").OnClick(func() {
					a.later(a.takeAllPlaces)
				})
			case len(items) > 0:
				sparkKey("AI 归位", "让 AI 建议每条该放到哪张导图的哪个主题下，你确认后才放").OnClick(func() {
					a.later(a.askAllPlaces)
				})
			}
		})
		// What was just left in 收集, and the way back: it stays said until
		// another is left, or the page is.
		// The AI asked where each would go: what it is doing, or why it
		// did not, here, with the way to try again.
		placing := a.tasks.placing || a.clipPlacing
		if !placing {
			stageOver("place-all")
		}
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch failed := cmpOr(a.tasks.placeErr, a.clipPlaceErr); {
		case placing:
			stageLines("place-all", []string{fmt.Sprintf("读了 %d 条等着归位的，和各导图的主题", len(items))}, "AI 正在给每条找去处…")
		case placeFailed(failed):
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			ui.Row().Key("place-failed").Style(s.Padding(2, 4, 8)).Style(s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
				ui.Text(failed).Style(s.FontSize(textSmall), s.TextColor(s.Palette.Danger), s.Grow(1), s.Shrink(1), s.MinWidth(0))
				sparkKey("重试", "再让 AI 看一遍").OnClick(func() {
					a.later(a.askAllPlaces)
				})
				// TODO(mygo 1.0): this handler changes a.tasks.placeErr, a.clipPlaceErr, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				addButton("知道了", "").OnClick(func() {
					a.tasks.placeErr, a.clipPlaceErr = "", ""
				})
			})
		}
		a.keptLastRow()
		if len(items) == 0 {
			emptyNote("收件箱里的任务，和你标了「待归位」的资料，会出现在这里。")
			return
		}
		// Each thing a card of its own on the white page, as 收集's wall.
		ui.Column().Key("home-lately").Style(s.Gap(10), s.Width(s.Fill)).Children(func() {
			shown := max(a.waitingShown, homeWaitingCount)
			for i, w := range items {
				if i == shown {
					break
				}
				a.waitingCard(w, i)
			}
			if rest := len(items) - shown; rest > 0 {
				// TODO(mygo 1.0): this handler changes a.waitingShown, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				textKey(fmt.Sprintf("再显示 %d 条", min(rest, homeWaitingCount)), "再显示", "还有 "+fmt.Sprint(rest)+" 条").OnClick(func() {
					a.waitingShown = shown + homeWaitingCount
				})
			}
		})
	})
}

// askAllPlaces asks the AI where each thing that waits would go: the tasks
// of the inbox and the notes. Nothing is moved until each is agreed to.
func (a *app) askAllPlaces() {
	a.suggestPlaces()
	var clips []*library.Clip
	for _, w := range a.waiting() {
		if w.clip != nil {
			clips = append(clips, w.clip)
		}
	}
	if len(clips) > 0 {
		a.suggestClipPlaces(clips)
	}
}

// keptLastRow says what was just left in 收集, and gives the way back: it
// stays said until another is left, or the page is.
func (a *app) keptLastRow() {
	c := ui.Current()
	t := c.Theme()
	cl := a.lib.Find(a.keptLast)
	if cl == nil || cl.ToPlace {
		return
	}
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
	ui.Row().Key("kept-last").Style(s.MinHeight(36), s.Padding(4, 12, 4, 20), s.Gap(8), s.Radius(radiusRow), s.Align(s.Center), s.Width(s.Fill), s.Background(blockFill(t))).Style(s.Margin(0, 0, 8)).
		Transition(rowMotion).Children(func() {
		ui.Text("不用归位了，它还在收集里：").Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		ui.Text(refName(cl)).Style(s.FontSize(textSmall), s.SingleLine(true), s.Grow(1), s.Shrink(1), s.MinWidth(0))
		ghostButton("撤销", "放回「等着归位」").OnClick(func() {
			a.later(func() { a.unkeep(cl) })
		})
	})
}

// bandCount is how many waiting things today's page shows.
const bandCount = 4

// waitingOnToday is what waits for a place and is not among the tasks
// shown: today's page says it once.
func (a *app) waitingOnToday(shown []taskItem) []waitingItem {
	now := a.now()
	listed := map[string]bool{}
	for _, it := range shown {
		if d := it.date(); d != nil && countsAsTask(it) && !d.After(today(now)) {
			listed[it.key()] = true // today's and the late are above already
		}
	}
	return slices.DeleteFunc(slices.Clone(a.waiting()), func(w waitingItem) bool { return w.task != nil && listed[w.task.key()] })
}

// railRoom is the least room today's page needs to stand what waits
// beside the tasks rather than under them.
const railRoom = 1180

// todayRoom is the room today's page has: the window's, less the left
// column and the details of a task chosen.
func (a *app) todayRoom() float32 {
	c := ui.Current()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, _ := c.Size()
	room := w - 12
	if a.sideShown() {
		room -= sideWidthOf
	}
	if a.tasks.sel != "" {
		room -= sheetTakes("task-sheet", 400)
	}
	return room
}

// waitingHead is the heading of what waits on today's page, with the
// AI's key and the way to the list where each is placed.
func (a *app) waitingHead(n int) {
	all := func() { a.tasks.view, a.tasks.onMap = tasksWaiting, "" }
	trayHead("head:等着归位", "等着归位", fmt.Sprintf("%d 条", n), func() {
		// The AI's key is here too: it asks, and shows the list, where
		// each of its places is agreed to on its card.
		// While the AI is asked the wait is on the key, as every key's
		// (busyKey): its words and its width stay, a spinner over them, a
		// second press does nothing. A bare spinner stood in its place.
		busy := a.tasks.placing || a.clipPlacing
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if sparkKeyBusy("AI 归位", "让 AI 建议每条该放到哪张导图的哪个主题下；到「等着归位」里逐条确认后才放", busy).Clicked() && !busy {
			a.later(func() {
				a.askAllPlaces()
				all()
			})
		}
		textLink("去整理 ›", "去整理").Tooltip("每条该放到哪张导图：在「等着归位」里一条条放").OnClick(func() {
			a.later(all)
		})
	})
}

// waitingMore is the way to those the page has no room for.
func (a *app) waitingMore(more int) {
	if more <= 0 {
		return
	}
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	ui.Box().Style(s.Padding(6, 4, 0)).Children(func() {
		textLink(fmt.Sprintf("还有 %d 条 ›", more), "还有更多").OnClick(func() {
			a.later(func() { a.tasks.view, a.tasks.onMap = tasksWaiting, "" })
		})
	})
}

// waitingBand is what waits for a place, under today's tasks: cut from
// them by a line and a breath of shade the page's width, each thing one
// line (its words, where it would go, when), a few of them; a click opens
// one, and the rest are a click away, on the left column's list. The
// cards with all that can be done are that list's: here they crowded the
// tasks. In a wide window it stands beside the tasks (waitingRail).
func (a *app) waitingBand(shown []taskItem) {
	c := ui.Current()
	t := c.Theme()
	items := a.waitingOnToday(shown)
	if cl := a.lib.Find(a.keptLast); len(items) == 0 && (cl == nil || cl.ToPlace) {
		return
	}
	// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0.018)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	ui.Column().Key("waiting-band").Style(s.Width(s.Fill), s.BorderColor(hairline(t)), s.Background(s.Palette.
		Text.Alpha(0.018)), s.BorderWidth(1, 0, 0, 0)).Style(s.Padding(14, 0, 28)).
		Children(func() {
			pageColumn("band-column", false).Style(s.MaxWidth(todayWidth+56), s.Gap(2)).Children(func() {
				a.waitingHead(len(items))
				a.keptLastRow()
				for i, w := range items {
					if i == bandCount {
						break
					}
					a.waitingLine(w, false)
				}
				a.waitingMore(len(items) - bandCount)
			})
		})
}

// railCount is how many waiting things the rail shows.
const railCount = 12

// waitingRail is the band in a wide window: a column of its own at the
// tasks' right, the page's height, so that the room a large screen has is
// used and the tasks are not pushed down. Each thing is a line or two,
// where it would go under its words.
func (a *app) waitingRail(shown []taskItem) {
	c := ui.Current()
	t := c.Theme()
	items := a.waitingOnToday(shown)
	// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0.018)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Key("waiting-rail").Style(s.Grow(2), s.Basis(0), s.MinWidth(340), s.Height(s.Fill), s.BorderColor(hairline(t)), s.Background(s.Palette.
		Text.Alpha(0.018)), s.BorderWidth(0, 0, 0, 1)).Label("等着归位").Children(func() {
		ui.ScrollView().Key("rail-scroll").Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			ui.Column().Style(s.Padding(18, 20, 32)).Style(s.Gap(2), s.Width(s.Fill), s.MaxWidth(620)).Children(func() {
				a.waitingHead(len(items))
				a.keptLastRow()
				if len(items) == 0 {
					emptyNote("收件箱里的任务，和你标了「待归位」的资料，会出现在这里。")
				}
				for i, w := range items {
					if i == railCount {
						break
					}
					a.waitingLine(w, true)
				}
				a.waitingMore(len(items) - railCount)
			})
		})
	})
}

// waitingLine is one waiting thing as a line of the band; in the rail,
// which is narrower, where it would go is under its words.
func (a *app) waitingLine(w waitingItem, rail bool) {
	c := ui.Current()
	t := c.Theme()
	key, text, when := "", "", ""
	var place taskPlace
	has := false
	if w.task != nil {
		key, text, when = "t:"+w.task.node.ID, w.task.node.Title, "任务"
		place, has = a.tasks.places[w.task.node.ID]
		if !has {
			place, has = a.nearPlace(key, &library.Clip{Title: w.task.node.Title, Text: w.task.node.Note})
		}
	} else {
		cl := w.clip
		key, text, when = "c:"+cl.ID, cl.Label(), relTime(a.now(), cl.Created)
		if isMemo(cl) {
			if first, _, _ := strings.Cut(strings.TrimSpace(library.Mask(cl.Text)), "\n"); first != "" {
				text = first
			}
		}
		place, has = a.clipPlaces[cl.ID]
		if !has {
			place, has = a.nearPlace(key, cl)
		}
	}
	text, _ = titleAndSite(strings.TrimSpace(refToken.ReplaceAllString(text, "")))
	// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	row := ui.Row().Key("line:"+key).Style(s.MinHeight(36), s.Padding(6, 8), s.Gap(10), s.Radius(radiusRow), s.Align(s.Center), s.Width(s.Fill), s.Cursor(s.CursorPointer), s.Background(s.Palette.
		Text.Alpha(0))).Label("记下的 " + text).Transition(rowMotion)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	row.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.05))))
	row.OnClick(func() {
		a.later(func() {
			a.openWaiting(w)
			if rail && w.task != nil {
				a.tasks.selRail = w.task.key() // chosen from the column: it stays (tasksView)
			}
		})
	})
	row.ContextMenu(func(m *ui.Menu) { a.waitingMenu(m, w, has) })
	row.Children(func() {
		if w.task != nil {
			a.taskCircle(*w.task, 15)
		} else {
			ui.Box().Style(s.Width(15), s.Height(15)).Style(s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).PassThrough(true).Children(func() { mapDot(clipColor(w.clip.Kind), 7) })
		}
		// Where it would go, short enough for its room: the whole of it
		// is said under the pointer.
		where := shortPlace(place)
		if r := []rune(where); len(r) > 18 {
			where = string(r[:17]) + "…"
		}
		if rail {
			ui.Column().Style(s.Gap(5), s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0)).PassThrough(true).Children(func() {
				ui.Text(text).Style(s.FontSize(textBody), s.LineHeight(1.45), s.MaxLines(2))
				if has {
					softTag("→ " + where).Tooltip(place.label).Style(s.AlignSelf(s.Start))
				}
			})
		} else {
			ui.Text(text).Style(s.FontSize(textBody), s.SingleLine(true), s.Grow(1), s.Shrink(1), s.MinWidth(0)).PassThrough(true)
			if has {
				softTag("→ " + where).Tooltip(place.label)
			}
		}
		ui.Text(when).Style(s.FontSize(textCaption), s.TextColor(faint(t)), s.NoWrap(true), s.NoShrink(true)).PassThrough(true)
	})
}

// waitingCard is one thing written down, the i-th row of its card: what
// it is, and under it where it may go.
func (a *app) waitingCard(w waitingItem, i int) {
	c := ui.Current()
	t := c.Theme()
	key, text, kind := "", "", ""
	var place taskPlace
	has := false
	ic := iconPencil
	if w.task != nil {
		key, text, kind = "t:"+w.task.node.ID, w.task.node.Title, "收件箱"
		if d := w.task.date(); d != nil {
			kind = dayLabel(*d, a.now())
		}
		place, has = a.tasks.places[w.task.node.ID]
	} else {
		cl := w.clip
		key, text, kind = "c:"+cl.ID, cl.Label(), relTime(a.now(), cl.Created) // its icon says its kind
		if isMemo(cl) {
			if first, _, _ := strings.Cut(strings.TrimSpace(library.Mask(cl.Text)), "\n"); first != "" {
				text = first // else its title or its note, as its label has it
			}
		} else {
			ic = kindIcon(cl.Kind)
		}
		place, has = a.clipPlaces[cl.ID]
	}
	// With none of the AI's, where its words alone would put it: each card
	// says a place, and one key puts it there.
	near := false
	if !has {
		if w.task != nil {
			place, has = a.nearPlace("t:"+w.task.node.ID, &library.Clip{Title: w.task.node.Title, Text: w.task.node.Note})
		} else {
			place, has = a.nearPlace("c:"+w.clip.ID, w.clip)
		}
		near = has
	}
	_ = ic
	full := text // with what it refers to, which shows under its words
	text = strings.TrimSpace(refToken.ReplaceAllString(text, ""))
	// A card each, as a note is: when over the words, what can be done
	// with it under the pointer, where the AI would put it under the words.
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	card := wallCard(ui.Column().Key("waiting:"+key).Style(s.Padding(14, 14, 18, 20), s.Gap(6), s.Radius(radiusCard), s.Width(s.Fill)).Label("记下的 "+text), t).
		Transition(rowMotion).Style(s.Cursor(s.CursorPointer))
	card.ContextMenu(func(m *ui.Menu) { a.waitingMenu(m, w, has) })
	card.OnClick(func() {
		a.later(func() { a.openWaiting(w) })
	})
	card.Children(func() {
		ui.Row().Style(s.Height(26), s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
			if w.task != nil {
				a.taskCircle(*w.task, 16)
			}
			ui.Text(kind).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted))
			ui.Spacer()
			// One key for all that can be done, as the pointer's other key.
			// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			more := ui.Box().Key("more").Style(s.Width(28), s.Height(28)).Style(s.Radius(radiusPill), s.NoShrink(true), s.Cursor(s.CursorPointer), s.Background(s.Palette.
				Text.Alpha(0))).Label("操作 " + text).Tooltip("转成任务、放到导图、留在收集…")

			hoverLook(more)
			ink := s.Palette.TextMuted.Alpha(0.7)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if more.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				more.Style(s.Background(s.Palette.Text.Alpha(0.06)))
				ink = s.Palette.Text
			}
			more.Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, 15, iconMore, ink) })
			more.Menu(func(m *ui.Menu) { a.waitingMenu(m, w, has) })
		})
		words, site := titleAndSite(full)
		var tags []string // those its words do not already say
		if w.clip != nil {
			for _, tag := range w.clip.Tags {
				if !strings.Contains(full, "#"+tag) && len(tags) < 3 {
					tags = append(tags, tag)
				}
			}
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if site != "" || len(tags) > 0 {
			ui.Row().Style(s.Gap(6), s.Wrap(true), s.GapY(4), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
				for _, tag := range tags {
					softTag("#" + tag)
				}
				if site != "" {
					siteChip(site)
				}
			})
		}
		a.noteText(words, 15, 4)
		if has {
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
			ui.Row().Key("sugg").Style(s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Style(s.Padding(8, 0, 0)).
				Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{Y: -6}}).Children(func() {
				// The place gives way, cut short, to the keys: a long one took
				// the row and squeezed 放过去 into two lines, the user saw.
				// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				where := ui.Box().Key("where").Style(s.Height(24), s.Padding(0, 8), s.Radius(6), s.Align(s.Center), s.Background(s.Palette.Accent.Alpha(0.1)), s.Shrink(1), s.MinWidth(0)).Tooltip(place.label)
				where.Children(func() {
					// TODO(mygo 1.0): .TextColor(t.Accent.MixOklab(t.Text, 0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("→ "+shortPlace(place)).Style(s.FontSize(textSmall), s.TextColor(t.Accent.MixOklab(t.Text, 0.25)), s.SingleLine(true), s.Shrink(1), s.MinWidth(0))
				})
				ui.Spacer()
				textKey("换一个", "换一个 "+text, "自己选放到哪").OnClick(func() {
					a.later(func() { a.placeWaiting(w) })
				})
				go_ := ui.Box().Key("take").Style(s.Height(28), s.Padding(0, 12), s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer)).
					Label("放过去 " + text).Transition(easeLook)
				jewel(go_, t, true)
				go_.OnClick(func() {
					a.later(func() {
						if near { // taken as the AI's would be
							if w.task != nil {
								if a.tasks.places == nil {
									a.tasks.places = map[string]taskPlace{}
								}
								a.tasks.places[w.task.node.ID] = place
							} else {
								if a.clipPlaces == nil {
									a.clipPlaces = map[string]taskPlace{}
								}
								a.clipPlaces[w.clip.ID] = place
							}
						}
						if w.task != nil {
							a.takePlace(*w.task)
						} else {
							a.takeClipPlace(w.clip)
						}
					})
				})
				press(go_, 0.96)
				go_.Children(func() {
					ui.Text("放过去").Style(s.FontSize(textSmall), s.FontWeight(700), s.TextColor(s.Palette.AccentText), s.NoWrap(true)).PassThrough(true)
				})
			})
		}
	})
}

// waitingMenu is what can be done with something written down: under
// the key at its card's corner, and under the pointer's other key. A
// thought is made a task, put on a map, left in 收集; a task given its
// day, kept as a thought.
func (a *app) waitingMenu(m *ui.Menu, w waitingItem, has bool) {
	if it := w.task; it != nil {
		if m.Item("看详情").Chosen() {
			a.later(func() { a.openWaiting(w) })
		}
		m.Separator()
		a.taskMenu(m, *it)
		return
	}
	place := "放到导图…"
	if has {
		place = "放到别处…"
	}
	cl := w.clip
	if m.Item("打开").Chosen() {
		a.later(func() { a.openWaiting(w) })
	}
	m.Separator()
	if m.Item("转成任务").Chosen() {
		a.later(func() { a.clipToTask(cl) })
	}
	if m.Item(place).Chosen() {
		a.later(func() { a.placeWaiting(w) })
	}
	if m.Item("不用归位了，留在收集").Chosen() {
		a.later(func() {
			cl.ToPlace = false
			a.saveClip(cl)
			a.keptLast = cl.ID
		})
	}
	m.Separator()
	if m.Item("复制内容").Chosen() {
		a.later(func() { a.copyClip(cl) })
	}
	star := "加星标"
	if cl.Starred {
		star = "取消星标"
	}
	if m.Item(star).Chosen() {
		cl.Starred = !cl.Starred
		a.saveClip(cl)
	}
	m.Separator()
	if m.Item("删除").Chosen() {
		a.later(func() {
			a.openWaiting(w)
			a.libConfirm = true
		})
	}
}

// openWaiting opens something written down: a task's details beside the
// list, a thought in 收集.
func (a *app) openWaiting(w waitingItem) {
	if w.task != nil {
		a.tasks.sel, a.tasks.draftOf = w.task.key(), ""
		return
	}
	a.openList(kindAll, "")
	a.libSel = w.clip.ID
}

// unkeep has a clip left in 收集 wait for a place again.
func (a *app) unkeep(cl *library.Clip) {
	cl.ToPlace = true
	a.saveClip(cl)
	if a.keptLast == cl.ID {
		a.keptLast = ""
	}
}

// placeWaiting asks where something written down goes: a topic of a map.
func (a *app) placeWaiting(w waitingItem) {
	if w.task != nil {
		a.moveTaskTo(*w.task)
		return
	}
	a.attachRef = clipScheme + w.clip.ID
	a.openPalette(paletteAttach)
}

// textKey is a few words that act, with a shade under the pointer and
// no more.
func textKey(text, label, tip string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.Box().Key("textkey:"+label).Style(s.Height(28), s.Padding(0, 12), s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true), s.Background(s.Palette.
		Text.Alpha(0))).Label(label).Tooltip(tip)

	hoverLook(b)
	ink := t.Text.MixOklab(t.TextMuted, 0.5)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() { // a breath of the accent, the words in it (0.114)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Background(s.Palette.Accent.Alpha(0.08)))
		ink = s.Palette.Accent
	}
	b.Children(func() {
		// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(textSmall), s.TextColor(ink), s.NoWrap(true)).PassThrough(true)
	})
	return press(b, 0.96)
}

// sparkKey is a key of the AI's that stands by a heading: the spark and
// its words in the accent, on no block until pointed at.
func sparkKey(text, tip string) ui.Element {
	return sparkKeyBusy(text, tip, false)
}

// sparkKeyBusy is sparkKey while what it started may be going on (busy):
// its wait shows on it as on a busyKey, by waitShown, the spark and the
// words fainter under a spinner, the key's width as it was. The caller
// does nothing with a press while it is busy.
func sparkKeyBusy(text, tip string, busy bool) ui.Element {
	shown := waitShown("key:"+text, busy)
	// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.Row().Key("spark:"+text).Style(s.Height(28), s.Padding(0, 8), s.Gap(5), s.Radius(radiusPill), s.Align(s.Center), s.NoShrink(true), s.Background(s.Palette.
		Accent.Alpha(0))).Label(text).Tooltip(tip)
	hoverLook(b)
	if !busy {
		// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Cursor(s.CursorPointer))
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(s.Hover(s.Background(s.Palette.Accent.Alpha(0.09))))
		press(b, 0.96)
	}
	ink := s.Palette.Accent
	if shown {
		ink = s.Palette.Accent.Alpha(0.25)
	}
	b.Children(func() {
		glyph(iconSparkle, 13, ink)
		ui.Text(text).Style(s.FontSize(textSmall), s.FontWeight(700), s.TextColor(ink), s.NoWrap(true)).PassThrough(true)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if shown {
			ui.Box().Key("spin").Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0), s.Align(s.Center), s.Justify(s.Center)).PassThrough(true).Children(func() {
				ui.Spinner().Style(s.Width(13), s.Height(13))
			})
		}
	})
	return b
}

// nearPlace is where something written down would go by its words alone,
// with no AI: the topic of the maps most about it, not of the inbox. It
// is looked for once, and again when a map changes.
func (a *app) nearPlace(key string, cl *library.Clip) (taskPlace, bool) {
	// Of the maps as they stand, the open one and those read (a place taken
	// in a map not open was offered still); of the words as they are.
	of := tasksOf{a.memo.maps, a.memo.scans, a.edits, a.path}
	if a.nearPlaces == nil || a.nearOf != of {
		a.nearPlaces, a.nearOf = map[string]*taskPlace{}, of
	}
	key += "\x00" + clipQuery(cl)
	p, ok := a.nearPlaces[key]
	if !ok {
		for _, f := range a.placesFor(cl, 4) {
			if f.path != a.inboxPath() && sharesWord(clipQuery(cl), f.title) {
				p = &taskPlace{path: f.path, sheet: f.sheet, node: f.id, label: f.title}
				break
			}
		}
		a.nearPlaces[key] = p
	}
	if p == nil {
		return taskPlace{}, false
	}
	return *p, true
}

// sharesWord tells whether a text and a place's name have two letters
// running in common, letters of words and not digits or marks: a place
// that only shares a number with what waits is not its place.
func sharesWord(text, name string) bool {
	word := func(r rune) bool { return unicode.IsLetter(r) }
	rs := []rune(strings.ToLower(text))
	name = strings.ToLower(name)
	for i := 0; i+1 < len(rs); i++ {
		if word(rs[i]) && word(rs[i+1]) && strings.Contains(name, string(rs[i:i+2])) {
			return true
		}
	}
	return false
}

// markToPlace has a clip wait for a place on a map, and says so with the
// way back.
func (a *app) markToPlace(cl *library.Clip) {
	cl.ToPlace = true
	a.saveClip(cl)
	id := cl.ID
	a.tellUndo("已放进「等着归位」", func() {
		if cl := a.lib.Find(id); cl != nil {
			cl.ToPlace = false
			a.saveClip(cl)
		}
	})
}
