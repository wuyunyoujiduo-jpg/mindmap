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
				// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
				c.After(wait)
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
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(left)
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
	t := c.Theme()
	shown := waitShown("key:"+text, busy)
	b := ui.Box().Key("busy:"+text).Style(style.Height(30), style.Padding(0, 14), style.Radius(radiusPill), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).
		Label(text).Tooltip(tip)
	hoverLook(b)
	ink := style.Palette.Text
	switch {
	case primary && (enabled || busy):
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(style.Background(style.Palette.Accent))
		ink = style.Palette.AccentText
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if b.Hovered() && !busy {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			b.Style(style.Background(style.Palette.AccentHover))
		}
	case primary:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(style.Background(style.Palette.Accent.Alpha(0.32)))
		ink = style.Palette.AccentText
	default:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(style.Background(style.Palette.Text.Alpha(0.06)))
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if b.Hovered() && enabled && !busy {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			b.Style(style.Background(style.Palette.Text.Alpha(0.1)))
		}
		if !enabled && !busy {
			ink = faint(t)
		}
	}
	if enabled && !busy {
		// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
		b.Style(style.Cursor(style.CursorPointer))
		press(b, 0.97)
	}
	b.Children(func() {
		txt := ui.Text(text).Style(style.FontSize(textSmall), style.TextColor(ink), style.NoWrap(true)).PassThrough(true)
		if primary {
			// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
			txt.Style(style.FontWeight(700))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if shown {
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			txt.Style(style.TextColor(ink.Alpha(0.25)))
			ui.Box().Key("spin").Style(style.Position(style.Absolute), style.Top(0), style.Right(0), style.Bottom(0), style.Left(0), style.Align(style.Center), style.Justify(style.Center)).PassThrough(true).Children(func() {
				ui.Spinner().Style(style.Width(13), style.Height(13))
			})
		}
	})
	return b
}

// busyClicked tells whether a busyKey was pressed and may act.
func busyClicked(b ui.Element, busy, enabled bool) bool {
	return enabled && !busy && b.Clicked()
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
	c := ui.Current()
	t := c.Theme()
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
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, _ := c.Size()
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
	// TODO(mygo 1.0): .Width(min(332, w-28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Key("jobs").Style(style.Position(style.Absolute), style.Bottom(foot), style.Right(right), style.Width(min(332, w-28)), style.Gap(8), style.ZIndex(24)).Children(func() {
		for _, j := range cards {
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
			card := lifted(ui.Row().Key("job:"+j.key).Style(style.Padding(12, 14, 12, 12), style.Gap(12), style.Radius(16), style.Align(style.Center), style.Width(style.Fill), style.Background(cardColor(t))).Label(j.title), t).
				Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{Y: 24, Scale: 0.96},
					Exit: &ui.Motion{Scale: 0.96}, ExitDuration: motionQuick})
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			hover := card.Hovered()
			if j.open != nil {
				// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
				card.Style(style.Cursor(style.CursorPointer))
				card.OnClick(func() {
					a.later(j.open)
				})
			}
			card.Children(func() {
				// Its tile: the work's icon, or, done, a check on green.
				// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				tile := ui.Box().Style(style.Width(34), style.Height(34)).Style(style.Radius(10), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true), style.Background(style.Palette.Accent.Alpha(0.1))).Transition(easeLook)
				switch {
				case j.failed:
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					tile.Style(style.Background(style.Palette.Danger.Alpha(0.12))).Children(func() { glyph(iconClose, 15, style.Palette.Danger) })
				case j.done:
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					tile.Style(style.Background(style.Palette.Success)).Children(func() { glyph(iconCheck, 17, style.Hex("#FFFFFF")) })
				default:
					tile.Children(func() { kubaiIcon(j.icon, 24, true) })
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
						// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
						ui.Box().Style(style.Height(4), style.Width(style.Fill), style.Radius(2), style.Background(style.Palette.Accent.Alpha(0.12))).Style(style.Margin(4, 0, 0)).Children(func() {
							// TODO(mygo 1.0): .WidthPercent(max(min(j.frac, 1), 0.02) * 100) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.WidthPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
	t := c.Theme()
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
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if since, ok := waitSince("stage:" + key); ok && time.Since(since) > waitLong {
			ui.Text("比平时久一些。可以先做别的，好了会在这里显示。").Style(style.FontSize(textCaption), style.TextColor(faint(t)), style.Margin(0, 0, 0, 22))
		}
	})
}

// stageOver forgets a stage's wait, when what it waited for has come.
func stageOver(key string) { delete(waits, "stage:"+key) }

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
			close: func() { a.embedResult = "" }, open: func() { a.embedResult = ""; a.openList(kindAll, "") }})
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
			cancel: func() { // those not begun are left; the one going on ends
				a.libQueue = nil
				a.orgTotal = a.orgDone + 1
			},
			open: func() { a.openList(kindAll, "") }})
	} else if a.orgResult != "" {
		out = append(out, jobCard{key: "organize", title: a.orgResult, line: "标题、摘要、分类和标签都写好了", done: true,
			close: func() { a.orgResult = "" }, open: func() { a.orgResult = ""; a.openList(kindAll, "") }})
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
		out = append(out, jobCard{key: "plugin", title: a.pluginResult, line: "收集现在可以按意思搜索", done: true, close: func() { a.pluginResult = "" }})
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
	j := &copyJob{name: name, since: a.now()}
	a.copies = append(a.copies, j)
	return func() {
		a.copies = slices.DeleteFunc(a.copies, func(c *copyJob) bool { return c == j })
	}
}

// toastLook is how a toast looks: a small card at the window's foot, in
// its middle, told by its flat edge as all that floats; a check on a green
// tile before its words (a cross on red for what failed), and after them
// the key of what is next with it, as 撤销.
func toastLook() {
	c := ui.Current()
	t := c.Theme()
	ui.ToastViewportBase(func(viewport ui.Element, toasts []ui.Toast) {
		viewport.Style(style.Padding(0, 16, 22)).Style(style.Align(style.Center)).Style(style.Gap(8))
		for _, one := range toasts {
			// TODO(mygo 1.0): ui.ToastBase is gone: ToastViewportBase's toast function gets each toast's ToastParts, and c.AddToast adds one
			toast := ui.ToastBase(one)
			lifted(toast.Root.Row().Style(style.Gap(10)).Style(style.Padding(7, 14, 7, 8)).Style(style.Radius(14)).Style(style.Align(style.Center)).Style(style.Background(cardColor(t))), t)
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
			toast.Root.Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{Y: 10, Scale: 0.97},
				Exit: &ui.Motion{Scale: 0.97}, ExitDuration: motionMedium})
			toast.Root.Children(func() {
				tile := ui.Box().Style(style.Width(24), style.Height(24)).Style(style.Radius(8), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true))
				if one.Type == "error" {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					tile.Style(style.Background(style.Palette.Danger.Alpha(0.14))).Children(func() { glyph(iconClose, 12, style.Palette.Danger) })
				} else {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					tile.Style(style.Background(style.Palette.Success.Alpha(0.16))).Children(func() { glyph(iconCheck, 13, style.Palette.Success) })
				}
				ui.Text(one.Title).Style(style.FontSize(textSmall), style.MaxWidth(420), style.MaxLines(2))
				if one.Action != "" {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Center is an attribute now: put s.Center(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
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
	})
}
