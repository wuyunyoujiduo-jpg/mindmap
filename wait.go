package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// How the app waits (DESIGN.md's waiting): what is of this computer is
// done as it is clicked and shows nothing; a short wait for one action
// shows on its key, whose words and width stay; long work that can be
// counted is a card at the window's foot on the right, which stays on every page
// and turns into its result; work that cannot be counted says the stage
// it is in. Nothing that shows comes before 300ms or goes before 500ms
// more, so that nothing flickers.

const (
	waitDelay = 300 * time.Millisecond // before a wait shows
	waitHold  = 500 * time.Millisecond // the least it shows, once shown
	waitLong  = 10 * time.Second       // after which a wait says it is long
)

type waitState struct{ since, shown time.Time }

var waits = map[string]*waitState{}

// waitShown tells whether the wait named key shows: not before it has
// lasted waitDelay, and then for waitHold at least, though it be over.
// The one helper every spinner, skeleton and card goes through.
func waitShown(key string, busy bool) bool {
	defer wrote(inLib | inViews)
	c := ui.Current()
	if motionOff {
		return busy // the tests look at where things end
	}
	now := time.Now()
	s := waits[key]
	if busy {
		if s == nil {
			s = &waitState{since: now}
			waits[key] = s
		}
		if s.shown.IsZero() {
			if wait := waitDelay - now.Sub(s.since); wait > 0 {
				wake(c, wait)
				return false
			}
			s.shown = now
		}
		return true
	}
	if s == nil {
		return false
	}
	if !s.shown.IsZero() {
		if left := waitHold - now.Sub(s.shown); left > 0 {
			wake(c, left)
			return true
		}
	}
	delete(waits, key)
	return false
}

// waitSince is since when the wait named key has lasted, if it has begun.
func waitSince(key string) (time.Time, bool) {
	if s := waits[key]; s != nil {
		return s.since, true
	}
	return time.Time{}, false
}

// busyKey is a key that starts something to wait for: while it waits its
// words stay, fainter, with a spinner over them, its width as it was, and
// a second press does nothing. primary is the key that acts, in the accent.
func busyKey(text, tip string, busy, enabled, primary bool) ui.Element {
	c := ui.Current()
	t := themeNow(c)
	shown := waitShown("key:"+text, busy)
	b := ui.Box().Key("busy:"+text).Style(style.Height(30), style.Padding(0, 14), style.Radius(radiusPill), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).
		Label(text).Tooltip(tip)
	hoverLook(b)
	ink := style.Palette.Text
	switch {
	case primary && (enabled || busy):
		b.Style(style.Background(style.Palette.Accent))
		ink = style.Palette.AccentText
		if !busy {
			b.Style(style.Hover(style.Background(style.Palette.AccentHover)))
		}
	case primary:
		b.Style(style.Background(style.Palette.Accent.Alpha(0.32)))
		ink = style.Palette.AccentText
	default: // quiet as a textKey: no block until pointed at (0.118.3)
		ink = t.Text.MixOklab(t.TextMuted, 0.5)
		if enabled && !busy { // the words take the box's color, the accent's under the pointer
			b.Style(style.TextColor(ink), style.Hover(style.Background(style.Palette.Accent.Alpha(0.08)), style.TextColor(style.Palette.Accent)))
		}
		if !enabled && !busy {
			ink = faint(t)
		}
	}
	if enabled && !busy {
		b.Style(style.Cursor(style.CursorPointer))
		press(b, 0.97)
	}
	b.Children(func() {
		txt := ui.Text(text).Style(style.FontSize(textSmall), style.NoWrap(true)).PassThrough(true)
		if primary || !enabled || busy {
			txt.Style(style.TextColor(ink))
		}
		if primary {
			txt.Style(style.FontWeight(700))
		}
		if shown {
			txt.Style(style.TextColor(ink.Alpha(0.25)))
			ui.Box().Key("spin").Style(style.Position(style.Absolute), style.Top(0), style.Right(0), style.Bottom(0), style.Left(0), style.Align(style.Center), style.Justify(style.Center)).PassThrough(true).Children(func() {
				ui.Spinner().Style(style.Width(13), style.Height(13))
			})
		}
	})
	return b
}

// busyClick runs fn as a busyKey is clicked, when it may act.
func busyClick(b ui.Element, busy, enabled bool, fn func()) ui.Element {
	return b.OnClick(func() {
		if enabled && !busy {
			fn()
			touch()
		}
	})
}

// A jobCard is long work shown at the window's foot on the right: what it is, how
// far, and when done what came of it.
type jobCard struct {
	key, icon   string
	title, line string
	frac        float32 // how far, 0 to 1; negative when it cannot be counted
	since       time.Time
	done        bool
	failed      bool
	cancel      func() // stops it, while it runs
	close       func() // puts the card away, once done
	open        func() // what a click on it shows
}

// timeLeft says about how long work that is frac done since since has
// left, once there is a second of it to tell from.
func timeLeft(now, since time.Time, frac float32) string {
	el := now.Sub(since)
	if since.IsZero() || el < time.Second || frac <= 0.02 {
		return "正在估算…"
	}
	left := time.Duration(float64(el) * float64(1-frac) / float64(frac))
	switch {
	case left < 5*time.Second:
		return "马上就好"
	case left < time.Minute:
		return fmt.Sprintf("约剩 %d 秒", int(left.Seconds()/5+1)*5)
	}
	return fmt.Sprintf("约剩 %d 分钟", int(left.Minutes()+1))
}

// jobsView shows the long work going on, and what was just done, as cards
// at the window's foot on the right, over whatever page shows and taking
// no room from it (under the top row they lay over a page's keys).
func (a *app) jobsView() {
	defer wrote(inViews)
	c := ui.Current()
	t := themeNow(c)
	var cards []jobCard
	for _, j := range a.jobs() {
		if j.done || waitShown("job:"+j.key, true) {
			cards = append(cards, j)
		} else {
			_ = j
		}
	}
	for key := range waits { // those over: forgotten
		if len(key) > 4 && key[:4] == "job:" && !hasJob(a.jobs(), key[4:]) {
			delete(waits, key)
		}
	}
	if len(cards) == 0 {
		return
	}
	w, _ := winSize(c)
	// At the window's foot on the right, where nothing of a page is
	// pressed: under the top row they lay over a page's own keys. Beside
	// the AI's window when that is open there.
	right := float32(14)
	if a.aiOpen {
		right += min(392, w-32) + 12
	}
	foot := float32(16)
	if !a.libOpen { // a map shows: over its canvas's bar and its sheets' row, not on them
		foot = 104
	}
	ui.Column().Key("jobs").Style(style.Position(style.Absolute), style.Bottom(foot), style.Right(right), style.Width(min(332, w-28)), style.Gap(8), style.ZIndex(24)).Children(func() {
		for _, j := range cards {
			card := lifted(ui.Row().Key("job:"+j.key).Style(style.Padding(12, 14, 12, 12), style.Gap(12), style.Radius(16), style.Align(style.Center), style.Width(style.Fill), style.Background(cardColor(t))).Label(j.title), t)
			hover := hovered(card)
			if j.open != nil {
				card.Style(style.Cursor(style.CursorPointer))
				card.OnClick(func() {
					a.later(j.open)
					touch()
				})
			}
			card.Children(func() {
				// Its tile: the work's icon, gray, or, done, a check, in a
				// hairline square (0.116.2: it was a lit icon on the accent's
				// tint, and done a white check on green).
				tile := ui.Box().Style(style.Width(34), style.Height(34)).Style(style.Radius(8), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true), style.BorderWidth(1), style.BorderColor(hairline(t))).Style(easeLook)
				switch {
				case j.failed:
					tile.Style(style.BorderColor(style.Palette.Danger.Alpha(0.5))).Children(func() { glyph(iconClose, 14, style.Palette.Danger) })
				case j.done:
					tile.Style(style.BorderColor(style.Palette.Success.Alpha(0.5))).Children(func() { glyph(iconCheck, 16, style.Palette.Success) })
				default:
					tile.Children(func() { kubaiIconOf(j.icon, 20, false, true) })
				}
				ui.Column().Style(style.Gap(3), style.Grow(1), style.Shrink(1), style.Basis(0), style.MinWidth(0)).Children(func() {
					ui.Text(j.title).Style(style.FontSize(textSmall), style.FontWeight(700), style.SingleLine(true))
					if j.line != "" {
						col := style.Palette.TextMuted
						if j.failed {
							col = style.Palette.Danger
						}
						ui.Text(j.line).Style(style.FontSize(textCaption), style.TextColor(col), style.FontFeatures("tnum"), style.MaxLines(2))
					}
					if !j.done && j.frac >= 0 {
						ui.Box().Style(style.Height(4), style.Width(style.Fill), style.Radius(2), style.Background(style.Palette.Accent.Alpha(0.12))).Style(style.Margin(4, 0, 0)).Children(func() {
							ui.Box().Style(style.Height(4), style.Width(style.Percent(max(min(j.frac, 1), 0.02)*100)), style.Radius(2), style.Background(style.Palette.Accent), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: motionSlow, Ease: easeDetent}, Width: true}))
						})
					}
				})
				// Under the pointer, the mark that stops it or puts it away.
				end, tip := j.cancel, "取消"
				if j.done {
					end, tip = j.close, "关闭"
				}
				if end != nil && (hover || j.done) {
					iconButton(iconClose, tip+" "+j.title, tip, 24, true).OnClick(func() {
						a.later(end)
						touch()
					})
				}
			})
		}
	})
}

func hasJob(js []jobCard, key string) bool {
	for _, j := range js {
		if j.key == key && !j.done {
			return true
		}
	}
	return false
}

// stageLines says what a wait that cannot be counted is doing: the steps
// done, each with a check, the one going on with a spinner; and, once it
// has lasted long, that it takes longer than usual.
func stageLines(key string, done []string, doing string) {
	c := ui.Current()
	t := themeNow(c)
	ui.Column().Key("stages:"+key).Style(style.Gap(6), style.Padding(6, 4), style.Width(style.Fill)).Label("进行中").Children(func() {
		for i, s := range done {
			ui.Row().Key(i).Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Box().Style(style.Width(14), style.Height(14)).Style(style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Children(func() { glyph(iconCheck, 12, style.Palette.Success) })
				ui.Text(s).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted))
			})
		}
		ui.Row().Key("doing").Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(14), style.Height(14)).Style(style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Children(func() { ui.Spinner().Style(style.Width(12), style.Height(12)) })
			ui.Text(doing).Style(style.FontSize(textSmall))
		})
		waitShown("stage:"+key, true)
		if since, ok := waitSince("stage:" + key); ok && time.Since(since) > waitLong {
			ui.Text("比平时久一些。可以先做别的，好了会在这里显示。").Style(style.FontSize(textCaption), style.TextColor(faint(t)), style.Margin(0, 0, 0, 22))
		}
	})
}

// stageOver forgets a stage's wait, when what it waited for has come.
func stageOver(key string) { defer wrote(inViews); delete(waits, "stage:"+key) }

// jobs are the long works going on and those just done, as cards: the
// library's index, a run of clips being organized, the plugin coming down.
func (a *app) jobs() []jobCard {
	var out []jobCard
	now := a.now()
	if a.embedTotal > 1 {
		done := a.embedTotal - a.embedLeft
		frac := float32(done) / float32(a.embedTotal)
		out = append(out, jobCard{key: "embed", icon: "layers", title: "建立语义索引",
			line: fmt.Sprintf("%d / %d 条 · %s", done, a.embedTotal, timeLeft(now, a.embedSince, frac)), frac: frac, since: a.embedSince,
			open: func() { a.openList(kindAll, "") }})
	} else if a.embedResult != "" {
		out = append(out, jobCard{key: "embed", title: a.embedResult, line: "现在可以按意思搜索了", done: true,
			close: func() { defer wrote(inLib); a.embedResult = "" }, open: func() { defer wrote(inLib); a.embedResult = ""; a.openList(kindAll, "") }})
	}
	if ad := a.collect.adding; ad.done < ad.total { // files being copied into 收集 (keepFiles)
		frac := float32(-1) // one file: how far it is cannot be told
		if ad.total > 1 {
			frac = float32(ad.done) / float32(ad.total)
		}
		out = append(out, jobCard{key: "add-files", icon: "file-text", title: "存到收集",
			line: fmt.Sprintf("第 %d 个，共 %d 个文件", min(ad.done+1, ad.total), ad.total), frac: frac, since: ad.since,
			open: func() { a.openList(kindAll, "") }})
	}
	if a.orgTotal > 1 {
		frac := float32(a.orgDone) / float32(a.orgTotal)
		out = append(out, jobCard{key: "organize", icon: "sparkles", title: "AI 整理资料",
			line: fmt.Sprintf("第 %d 条，共 %d 条 · %s", min(a.orgDone+1, a.orgTotal), a.orgTotal, timeLeft(now, a.orgSince, frac)), frac: frac, since: a.orgSince,
			cancel: func() {
				defer wrote(inLib) // those not begun are left; the one going on ends
				a.libQueue = nil
				a.orgTotal = a.orgDone + 1
			},
			open: func() { a.openList(kindAll, "") }})
	} else if a.orgResult != "" {
		out = append(out, jobCard{key: "organize", title: a.orgResult, line: "标题、摘要、分类和标签都写好了", done: true,
			close: func() { defer wrote(inLib); a.orgResult = "" }, open: func() { defer wrote(inLib); a.orgResult = ""; a.openList(kindAll, "") }})
	}
	for i, j := range a.copies {
		out = append(out, jobCard{key: fmt.Sprint("copy:", i, ":", j.name), icon: "import", title: "正在加上附件", line: j.name, frac: -1, since: j.since})
	}
	if job, ok := a.apkJob(now); ok { // the Android app's new version
		out = append(out, job)
	}
	switch {
	case a.pluginBusy:
		line, frac := "正在连接…", float32(-1)
		if a.pluginSize > 0 {
			frac = float32(a.pluginDone) / float32(a.pluginSize)
			line = fmt.Sprintf("%.1f / %.1f MB · %s", float64(a.pluginDone)/1e6, float64(a.pluginSize)/1e6, timeLeft(now, a.pluginSince, frac))
		}
		out = append(out, jobCard{key: "plugin", icon: "import", title: "下载语义检索插件", line: line, frac: frac, since: a.pluginSince, cancel: a.pluginCancel})
	case a.pluginResult != "":
		out = append(out, jobCard{key: "plugin", title: a.pluginResult, line: "收集现在可以按意思搜索", done: true, close: func() { defer wrote(inPlugins); a.pluginResult = "" }})
	}
	return out
}

// A copyJob is a file being copied into a map's assets, as an attachment
// or a picture: of a large one the copy lasts, away from the window's
// work, and nothing said that it was going on.
type copyJob struct {
	name  string
	since time.Time
}

// copying says a file is being copied into the map, until done is called:
// a card among the long work's once it lasts (jobsView, which shows none
// before waitDelay: most copies are over by then, and show nothing).
func (a *app) copying(name string) (done func()) {
	defer wrote(inMap)
	j := &copyJob{name: name, since: a.now()}
	a.copies = append(a.copies, j)
	return func() {
		defer wrote(inMap)
		a.copies = slices.DeleteFunc(a.copies, func(c *copyJob) bool { return c == j })
	}
}

// toastLook is how a toast looks: a small card at the window's foot, in
// its middle, told by its flat edge as all that floats; a check on a green
// tile before its words (a cross on red for what failed), and after them
// the key of what is next with it, as 撤销.
func toastLook() {
	c := ui.Current()
	t := themeNow(c)
	ui.ToastViewportBase(func(viewport ui.Element) {
		viewport.Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(0), style.Padding(0, 16, 22), style.Align(style.Center), style.Gap(8)).PassThrough(true) // the toasts take the pointer, not the band they stand in
	}, func(toast ui.ToastParts) {
		one := toast.Toast
		lifted(toast.Root.Style(style.Direction(style.Horizontal), style.Gap(10), style.Padding(7, 14, 7, 8), style.Radius(14), style.Align(style.Center), style.Background(cardColor(t))), t)
		tile := ui.Box().Style(style.Width(24), style.Height(24)).Style(style.Radius(8), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true))
		if one.Type == "error" {
			tile.Style(style.Background(style.Palette.Danger.Alpha(0.14))).Children(func() { glyph(iconClose, 12, style.Palette.Danger) })
		} else {
			tile.Style(style.Background(style.Palette.Success.Alpha(0.16))).Children(func() { glyph(iconCheck, 13, style.Palette.Success) })
		}
		ui.Text(one.Title).Style(style.FontSize(textSmall), style.MaxWidth(420), style.MaxLines(2))
		if one.Action != "" {
			act := toast.ActionButton().Style(style.Height(26)).Style(style.Padding(0, 10)).Style(style.Radius(radiusSmall)).Style(style.Align(style.Center), style.Justify(style.Center)).Style(style.Cursor(style.CursorPointer)).
				Style(style.Background(style.Palette.Accent.Alpha(0.1)))
			hoverLook(act)
			act.Style(style.Hover(style.Background(style.Palette.Accent.Alpha(0.18))))
			act.Children(func() {
				ui.Text(one.Action).Style(style.FontSize(textSmall), style.FontWeight(700), style.TextColor(style.Palette.Accent), style.NoWrap(true))
			})
		}
	})
}
