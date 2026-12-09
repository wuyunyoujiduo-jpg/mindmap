package main

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
)

// The one bar, in the top row of every page, between the places and the
// keys: what is
// written in it is kept (a thought; a task where it begins with a day, or
// says how it repeats; a link), looked for as it is written (what there
// is already shows under the bar), or, begun with a ?, asked of the AI. It
// is one line until written in, then the card to write in, with its
// tools (writeCard), floating forward of the page.
func (a *app) oneBar() {
	c := ui.Current()
	t := themeNow(c)
	text := strings.TrimSpace(a.homeDraft)
	// Its room is one line's in the top row, whatever it shows: open, the
	// card lies over the page under it, so that nothing moves.
	ui.Row().Key("one-bar").Style(s.Grow(1), s.Basis(0), s.MinWidth(120), s.Height(36), s.Justify(s.Center)).Children(func() {
		ui.Column().Key("bar").Style(s.Grow(1), s.MaxWidth(640), s.Height(36)).Children(func() {
			if !a.barOpen && text == "" {
				// One line: a click opens the card, and writes in it. A pale
				// block with no outline, as a field at rest is (`captureBox`),
				// a pencil and the words faint, and ⌘J in the faint mono: a
				// hairline round it, a plus in the accent and two keycaps read
				// as a box of controls, which the user found no invitation
				// to write (0.118.3). ⌘K, the palette's, is not this bar's.
				field := ui.Row().Key("closed").Style(s.Height(36), s.Padding(0, 12, 0, 14), s.Gap(10), s.Radius(radiusPill), s.Align(s.Center), s.Width(s.Fill), s.Background(blockFill(t)), s.Cursor(s.CursorText)).Label("记一条随记或任务").Style(easeLook)
				hoverLook(field)
				field.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.075))))
				field.OnClick(func() {
					defer wrote(inLib)
					a.barOpen, a.writeRefocus = true, "home-line"
				})
				w, _ := winSize(c)
				field.Children(func() {
					glyph(iconPencil, 13, faint(t))
					ui.Text("写随记、加任务，或者问 AI…").Style(s.FontSize(textBody), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.Shrink(1), s.MinWidth(0)).PassThrough(true)
					if w >= 1000 && !onPhone {
						mono(ui.Text(keyLabel("CmdOrCtrl+J")).Key("kbd:"+keyLabel("CmdOrCtrl+J")).Style(s.FontSize(11), s.TextColor(faint(t)), s.NoWrap(true)).PassThrough(true))
					}
				})
				return
			}
			open := ui.Column().Key("open").Style(s.Position(s.Absolute), s.Top(-6), s.Left(0), s.Right(0), s.Gap(8), s.ZIndex(20))
			open.OnPressOutside(func() {
				defer wrote(inLib)
				if text == "" {
					a.barOpen = false
					touch()
				}
			})
			open.Children(func() { a.barCard(text) })
		})
	})
}

// barCard is the bar, open: the card to write in, and under it what
// there is already of what is written.
func (a *app) barCard(text string) {
	c := ui.Current()
	t := themeNow(c)
	func() {
		func() {
			defer wrote(inTasks)
			ask, asking := barQuestion(text)
			a.writeCard(writeCard{
				key: "home-line", label: "记一条随记或任务", draft: &a.homeDraft, enterSaves: true,
				placeholder: "写随记、加任务，或者问 AI…",
				sendLabel:   "记下", fileLabel: "加图片", save: a.saveHomeLine, lines: 1, over: !narrowLayout, // on a phone, in its sheet (phoneBar)
				focused: func() { defer wrote(inLib); a.barOpen = true },
				hint:    barHint(),
				esc: func() {
					defer wrote(inLib)
					if strings.TrimSpace(a.homeDraft) == "" {
						a.barOpen = false
					}
				},
				paste: func(text string) bool { // a picture or files copied: kept at once
					if text != "" {
						return false
					}
					// Shown once kept: files are copied away from the window.
					return a.clipClipboard("剪贴板", func(clips []*library.Clip, missed string, err error) {
						defer wrote(inLib)
						switch {
						case err != nil:
							a.tell(err.Error())
						case len(clips) > 0:
							if a.libSel = clips[0].ID; missed != "" {
								a.tell(missed)
							}
						}
					})
				},
				reads: func() {
					defer wrote(inLib) // what it is kept as: a click makes a task of a thought, or a thought of a task
					now := a.now()
					label, tip := "记为 随记", "现在会记成随记（收集里的一条笔记）。可以改成任务"
					switch {
					case asking:
						if ask != "" {
							softTag("问 AI")
						}
						return
					case a.barTask(text):
						label, tip = "记为 任务", "现在会记成任务（要做的事，能打勾、定日子、重复）。可以改成随记"
						if lines := checklist(text); len(lines) > 1 { // a checklist: a task a line
							label = fmt.Sprintf("记为 %d 件任务", len(lines))
							break
						}
						// As it will be kept: its day and time, how it repeats
						// (readTaskLine, which makes the task too).
						tl := readTaskLine(text, now, a.barDay(), "", "")
						if when := tl.day(now); when != "" {
							label += " · " + when
						}
						if tl.repeat != nil {
							label += " · " + tl.repeat.Label()
						}
					case linkInTitle.MatchString(text):
						label = "收藏链接"
					}
					chip := kindChip(label, a.barTask(text) || label != "记为 随记").Label("记为什么").Tooltip(tip)
					chip.OnClick(func() {
						defer wrote(inLib)
						if a.barTask(text) {
							a.barKind = barThought
						} else {
							a.barKind = barATask
						}
						a.writeRefocus = "home-line"
					})
				},
			})
			// What there is already, as it is written: a click goes to it.
			if hits := a.barHits(text, 4); len(hits) > 0 && !asking {
				lifted(ui.Column().Key("found").Style(s.Padding(6), s.Gap(1), s.Radius(radiusCard), s.Background(cardColor(t)), s.Width(s.Fill)), t).Children(func() {
					ui.Text("已经有的").Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted)).Style(s.Margin(6, 12, 2))
					for i, it := range hits {
						row := ui.Row().Key(i).Style(s.MinHeight(40), s.Padding(6, 12), s.Gap(10), s.Radius(radiusRow), s.Align(s.Center), s.Width(s.Fill), s.Cursor(s.CursorPointer), s.Background(s.Palette.
							Text.Alpha(0))).Label("已有 " + it.title)
						hoverLook(row)
						row.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.05))))
						row.OnClick(func() {
							defer wrote(inLib | inTasks)
							run := it.run
							a.homeDraft, a.barOpen = "", false
							a.later(run)
						})
						row.Children(func() {
							ui.Text(it.kind).Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted), s.Width(32), s.NoShrink(true)).PassThrough(true)
							ui.Text(it.title).Style(s.FontSize(textBody), s.SingleLine(true), s.Grow(1), s.Shrink(1), s.MinWidth(0)).PassThrough(true)
							if it.detail != "" {
								ui.Text(it.detail).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Shrink(2), s.MinWidth(0), s.MaxWidth(220)).PassThrough(true)
							}
						})
					}
				})
			}
		}()
	}()
}

// barHint is the faint line under the bar's words while there are none:
// what else it takes than a thought. Not on a phone, whose bar is short.
func barHint() string {
	if narrowLayout {
		return ""
	}
	return "以「明天」「周五」开头是任务，贴链接是收藏，以 ? 开头是问 AI"
}

// kindChip says what the bar's words are kept as, and a click changes it:
// a thought quiet, in the muted words; a task or a link in the accent on
// its tint, as what the words have become.
func kindChip(label string, marked bool) ui.Element {
	t := themeNow(ui.Current())
	ink, bg := s.Palette.TextMuted, s.Palette.Accent.Alpha(0)
	if marked {
		ink, bg = t.Accent, s.Palette.Accent.Alpha(0.075)
	}
	b := ui.Box().Key("tag:"+label).Style(s.Height(26), s.Padding(0, 8), s.Radius(7), s.Align(s.Center), s.Justify(s.Center), s.Background(bg), s.NoShrink(true), s.Cursor(s.CursorPointer)).Style(easeLook)
	hoverLook(b)
	b.Style(s.Hover(s.Background(s.Palette.Accent.Alpha(0.1))))
	b.Children(func() {
		ui.Text(label).Style(s.FontSize(textCaption), s.TextColor(ink), s.NoWrap(true)).PassThrough(true)
	})
	return press(b, 0.96)
}

// What the bar keeps its words as, when chosen by hand; else by the words
// and the place (barTask).
const (
	barAuto = iota
	barATask
	barThought
)

// barTask tells whether what is written in the bar is kept as a task: as
// chosen on the bar; else where it reads as one (a day, a way to repeat),
// and, on 今天, whatever is one plain line.
func (a *app) barTask(text string) bool {
	switch a.barKind {
	case barATask:
		return true
	case barThought:
		return false
	}
	if taskLike(text, a.now()) {
		return true
	}
	// A task is one plain line: what has a link, a tag, a reference, bold
	// or lines is a note's.
	note := linkInTitle.MatchString(text) || strings.ContainsAny(text, "\n#") || strings.Contains(text, "**") || strings.Contains(text, "[[") || len(a.writeRefs) > 0
	return a.place() == placeToday && !note
}

// barDay is the day a task written in the bar goes on where its line says
// none: on 今天, today; elsewhere none.
func (a *app) barDay() *time.Time {
	if a.place() != placeToday {
		return nil
	}
	d := today(a.now())
	return &d
}

// barQuestion tells whether what is written in the bar asks the AI: it
// begins with a question mark, and what is asked follows.
func barQuestion(text string) (string, bool) {
	for _, mark := range []string{"?", "？"} {
		if q, ok := strings.CutPrefix(text, mark); ok {
			return strings.TrimSpace(q), true
		}
	}
	return "", false
}

// barHits are the maps, topics, notes and clips that have what is written
// in the bar: n at most.
func (a *app) barHits(text string, n int) []paletteItem {
	defer wrote(inWindows | inMemo)
	if text == "" || strings.Contains(text, "\n") || a.lib == nil {
		return nil
	}
	mode, query := a.paletteMode, a.paletteQuery
	a.paletteMode, a.paletteQuery = paletteAll, text
	items := a.foundIn(&a.memo.found[1]) // kept while the words and what they are found in stand
	a.paletteMode, a.paletteQuery = mode, query
	var out []paletteItem
	for _, it := range items {
		if it.kind != "命令" && len(out) < n {
			out = append(out, it)
		}
	}
	return out
}
