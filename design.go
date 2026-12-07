package main

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

// The app's look, in a few pieces used everywhere; DESIGN.md says it token
// by token. It is flat and exact, as TickTick's is (the user's reference
// for the style, not for the layout, which is the app's own): the window
// is a quiet gray, and what is read and worked on is on one white leaf
// with round corners (leaf); on the leaf a lone card is a pale block
// (raise, blockFill), things of a kind are cards apart, white with a
// hairline (wallCard), a list is rows with a thin line between them, a
// field is a pale block that turns white with the accent's line when
// written in. Nothing has a shadow; what floats over the page has a flat edge (lifted).
// Corners are small and alike, not pills. Type does the ranking: a page's
// name large and bold, a part's name smaller and bold, words on things
// small and gray. One color, the accent, flat: the key that acts, what is
// chosen, links, the AI.

// Corners: a card's, a row's in a card, and a small thing's.
const (
	radiusCard  = 10
	radiusRow   = 6
	radiusSmall = 5
	radiusPill  = 7 // a key, a tab, a field: a small round corner, not a pill
)

// keyHeight is the height of a key of words.
const keyHeight = 32

// Sizes of text.
const (
	textCaption  = 12
	textSmall    = 13
	textBody     = 14
	textTitle    = 16
	textHeadline = 20
)

// toolbarHeight is the top row's, which is the window's title bar, and a
// map's own bar's under it.
const toolbarHeight = 52

// pageWidth is the most a page takes, in the middle of the room it has:
// 今天, 项目 and 收集 are columns of this width, so that their headings
// and what is under them start at the same place.
const pageWidth = 1080

// pageColumn is a page's column, in the middle of the room it has; grow
// has it take the height left.
func pageColumn(key string, grow bool) ui.Element {
	// It starts at the left column's line, on every page: a page's name
	// stays where it is from a place to another, and the room left is on
	// the right, where what is chosen opens.
	// TODO(mygo 1.0): .Padding(pagePad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Key(key).Style(s.Width(s.Fill), s.MaxWidth(pageWidth+56), s.Padding(0, pagePad()))
	if grow {
		// TODO(mygo 1.0): .MinHeight is an attribute now: put s.MinHeight(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Basis is an attribute now: put s.Basis(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
		return col.Style(s.Grow(1)).Style(s.Basis(0)).Style(s.MinHeight(0))
	}
	// TODO(mygo 1.0): .Shrink is an attribute now: put s.Shrink(…) in the element's Style, given a signal or a function of the state
	return col.Style(s.NoShrink(true))
}

// pagePad is the room at each side of a page: less on a phone's.
func pagePad() float32 {
	if narrowLayout {
		return 16
	}
	return 28
}

// The inks, four and no more (DESIGN.md): the theme's Text for what is
// read first, ink2 for what is read second (a row not chosen), the
// theme's TextMuted for words on things, faint for counts and small names.
func ink2(t *ui.Theme) s.Color {
	if t.Dark {
		return s.Hex("#C9CAD1")
	}
	return s.Hex("#3F4148")
}

func faint(t *ui.Theme) s.Color {
	if t.Dark {
		return s.Hex("#6C6F7A")
	}
	return s.Hex("#9A9DA6")
}

// teal is the hue of the lens 来源 (lens.go), and of nothing else: calm,
// and none of the colors that mean something elsewhere (the accent for
// what acts, green for done, red for late).
func teal(t *ui.Theme) s.Color {
	if t.Dark {
		return s.Hex("#4CC7D3")
	}
	return s.Hex("#0E8F9C")
}

// pageHeadHeight is the height of a page's heading: more than the
// toolbar's, for its name stands under the window's edge with room over it.
const pageHeadHeight = 56

// A figure is a number of a page's heading and what it counts.
type figure struct {
	n    int
	name string
}

// figures shows a page in a few figures under its name: the figure in the
// ink, what it counts in the muted ink.
func figures(fs ...figure) ui.Element {
	return ui.Row().Key("figures").Style(s.Gap(18), s.NoShrink(true)).Children(func() {
		for _, f := range fs {
			ui.Row().Key(f.name).Style(s.Gap(5), s.Align(s.Center)).Label(fmt.Sprintf("%d %s", f.n, f.name)).Children(func() {
				mono(ui.Text(fmt.Sprint(f.n)).Style(s.FontSize(textSmall), s.FontWeight(700)))
				ui.Text(f.name).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
			})
		}
	})
}

// A figure's tone: the ink, done's green, late's red.
const (
	toneInk = iota
	toneDone
	toneLate
)

// figureCell is a figure of a strip, with its tone.
type figureCell struct {
	figure
	tone int
}

// figureStrip is a page's figures as one strip under its name (0.114, the
// draft the user chose): each a cell, its figure large in the monospace,
// two digits at least, what it counts after it; cells cut by hairlines;
// what tail builds at its end (今天's 收工).
func figureStrip(cells []figureCell, tail func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	strip := ui.Row().Key("figures").Style(s.Width(s.Fill), s.NoShrink(true), s.Align(s.Stretch), s.Radius(radiusRow+2), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Overflow(s.Clip))
	strip.Children(func() {
		for i, f := range cells {
			cell := ui.Row().Key(f.name).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(8, 14), s.Gap(8), s.Align(s.End)).
				Label(fmt.Sprintf("%d %s", f.n, f.name))
			if i < len(cells)-1 || tail != nil {
				// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
				cell.Style(s.BorderWidth(0, 1, 0, 0)).Style(s.BorderColor(hairline(t)))
			}
			if narrowLayout {
				// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				cell.Style(s.Padding(7, 10)).Style(s.Gap(5))
			}
			cell.Children(func() {
				col := s.Palette.Text
				switch {
				case f.tone == toneDone && f.n > 0:
					col = s.Palette.Success
				case f.tone == toneLate && f.n > 0:
					col = s.Palette.Danger
				}
				mono(ui.Textf("%02d", f.n).Style(s.FontSize(19), s.FontWeight(600), s.TextColor(col), s.LineHeight(1.1), s.NoWrap(true)))
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				ui.Text(f.name).Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Shrink(1), s.MinWidth(0)).Style(s.Margin(0, 0, 2))
			})
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if tail != nil {
			ui.Row().Key("tail").Style(s.NoShrink(true), s.Align(s.Center), s.Padding(0, 6)).Children(tail)
		}
	})
	return strip
}

// meter is how far a thing is in steps, as many as there are, each a
// short bar, those done in done's green (今天's tasks under its figures).
// Past 24 it is one bar, filled to how far.
func meter(key string, done, all int) {
	if all == 0 {
		return
	}
	row := ui.Row().Key(key).Style(s.Height(4), s.Gap(3), s.Width(s.Fill), s.NoShrink(true)).PassThrough(true)
	if all > 24 {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		row.Style(s.Gap(0)).Style(s.Radius(2)).Style(s.Background(s.Palette.Text.Alpha(0.08))).Children(func() {
			ui.Box().Style(s.Width(s.Percent(100*float32(done)/float32(all))), s.Height(s.Fill), s.Radius(2), s.Background(s.Palette.Success))
		})
		return
	}
	row.Children(func() {
		for i := range all {
			col := s.Palette.Text.Alpha(0.08)
			if i < done {
				col = s.Palette.Success
			}
			// TODO(mygo 1.0): .Background(col) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Grow(1), s.Basis(0), s.Height(s.Fill), s.Radius(1), s.Background(col))
		}
	})
}

// monoFont is the system's monospace, for figures, dates, counts and the
// keys of the keyboard (0.114's look: a quiet tech, the user's choice).
const monoFont = "monospace"

// mono sets a text in the monospace, its digits of one width.
func mono(el ui.Element) ui.Element { return el.Style(s.Font(monoFont)).Style(s.FontFeatures("tnum")) }

// kbd is a key of the keyboard written on the page (⌘J, ⌘K): small, in
// the monospace, in a hairline box. Not on a phone, which has none.
func kbd(text string) {
	if onPhone {
		return
	}

	ui.Box().Key("kbd:"+text).Style(s.Padding(1, 5), s.Radius(4), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.NoShrink(true)).PassThrough(true).Children(func() {
		mono(ui.Text(text).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoWrap(true)).PassThrough(true))
	})
}

// pageHead is a page's heading where it is told in figures: its name
// large, a word beside it, the figures under them, and at the end what
// right builds. 今天, 项目 and 收集 are headed so.
func pageHead(key, title, sub string, fs []figure, right func()) {
	pageHeadOver(key, title, sub, fs, right, false)
}

// pageHeadOver is pageHead, with what is at its right under its name when
// over is true, as on a phone: a page narrowed by what is chosen beside it
// in a small window, whose head would not shrink to it and pushed the
// details out of the window (收集 at 900 points with a clip chosen).
func pageHeadOver(key, title, sub string, fs []figure, right func(), over bool) {
	c := ui.Current()
	t := c.Theme()
	line := ui.Row
	if narrowLayout || over {
		line = ui.Column // on a phone, what is at its right goes under it
	}
	// What is at its right stands level with its name, and the strip of
	// figures is under them both, the page's width (0.114, as 今天's).
	// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
	head := line(c.Key(key)).Style(s.Padding(14, 0, 10)).Style(s.Gap(12)).Style(s.Align(s.Center)).Style(s.NoShrink(true)).Style(s.Width(s.Fill)).DragWindow()
	if narrowLayout { // under the row of keys at once, its parts one under another
		head.Style(s.Align(s.Stretch)).Style(s.Padding(2, 0, 10)).Style(s.Gap(10))
	}
	if over && !narrowLayout {
		head.Style(s.Align(s.Start)).Style(s.Gap(10))
	}
	head.Children(func() {
		name := ui.Column().Style(s.Gap(6), s.Shrink(1), s.MinWidth(0))
		if !narrowLayout && !over {
			// TODO(mygo 1.0): .Basis is an attribute now: put s.Basis(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
			name.Style(s.Grow(1)).Style(s.Basis(0))
		}
		name.Children(func() {
			ui.Row().Style(s.Gap(10), s.Align(s.End)).Children(func() {
				ui.Text(title).Style(s.FontSize(26), s.FontWeight(700), s.LetterSpacing(-0.7), s.LineHeight(1.2), s.NoWrap(true))
				if sub != "" {
					// TODO(mygo 1.0): .TextColor(ink2(t)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
					ui.Text(sub).Style(s.FontSize(textBody), s.TextColor(ink2(t)), s.SingleLine(true), s.Shrink(1), s.MinWidth(0)).Style(s.Margin(0, 0, 4))
				}
			})
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if right != nil {
			ui.Row().Style(s.Gap(10), s.Align(s.Center), s.NoShrink(true)).Children(right)
		}
	})
	if len(fs) > 0 {
		cells := make([]figureCell, len(fs))
		for i, f := range fs {
			cells[i] = figureCell{figure: f}
		}
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		figureStrip(cells, nil).Style(s.Margin(0, 0, 12))
	}
}

// captureBox is the box of a line to write something down in, the same
// on 今天's lists and in 收集: a pale block, a plus before what the caller
// builds. The caller turns it white in the accent's line while its field
// has the focus (captureFocus).
func captureBox(key string) ui.Element {
	// A dashed line on the white, where a thing is yet to be written
	// (0.114's look); white with the accent's line while written in.
	// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(s.Palette.Text.Alpha(0.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	return ui.Row().Key(key).Style(s.MinHeight(44), s.Padding(4, 8, 4, 14), s.Gap(10), s.Radius(radiusRow+2), s.Align(s.Center), s.Width(s.Fill), s.NoShrink(true), s.Background(s.Palette.
		Text.Alpha(0)), s.BorderWidth(1), s.BorderColor(s.Palette.
		Text.Alpha(0.2)), s.BorderStyle(s.Dashed)).Transition(easeLook)
}

// captureFocus outlines a captureBox whose field has the focus.
func captureFocus(box, field ui.Element) {
	c := ui.Current()
	if field.Focused() {
		focusHalo(box.Style(s.Background(cardColor(c.Theme()))).BorderStyle(s.Solid), c.Theme()) // white, in the accent's line
	}
}

// focusHalo outlines what is written in: a line in the accent, on white.
func focusHalo(el ui.Element, t *ui.Theme) ui.Element {
	return el.Style(s.BorderWidth(1.5), s.BorderColor(t.Accent)).NoShadow()
}

// lifted is the edge of what floats over the page: a bar on the canvas, a
// popup, a sheet, a dialog. A line of 1 at its edge on its white, and no
// shadow (Incipit's, the user's choice, 0.108.20: flat and exact, the
// edge drawn rather than the depth). The line is inside the element, so
// that nothing moves.
func lifted(el ui.Element, t *ui.Theme) ui.Element {
	return el.NoShadow().InsetShadow(0, 0, 0, 1, surfaceLine(t))
}

// floated is the edge of what comes forward of the page while it is used,
// the bar open: lifted's, a little firmer, as it lies over what is read.
func floated(el ui.Element, t *ui.Theme) ui.Element {
	line := t.Text.Alpha(0.17)
	if t.Dark {
		line = s.RGBA(255, 255, 255, 0.18)
	}
	return el.NoShadow().InsetShadow(0, 0, 0, 1, line)
}

// surfaceLine is the line round what floats: the ink at 13%, light on
// dark at 14%.
func surfaceLine(t *ui.Theme) s.Color {
	if t.Dark {
		return s.RGBA(255, 255, 255, 0.14)
	}
	return t.Text.Alpha(0.13)
}

// A pillMatch is the identity of the white pill of a group of tabs: the
// one of the tab chosen comes from where the last one was.
type pillMatch struct{ group string }

// slidePill is the white pill under the part chosen of a group (a
// segmented control, a row of tabs, the places' switch): built first in that
// part, it fills it, and slides there from the part chosen before.
func slidePill(group string, radius float32) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(pillColor(t)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	pill := ui.Box().Key("pill").Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Radius(radius), s.ZIndex(-1), s.Background(pillColor(t)), ui.Animate(&ui.Transition{Animation: springMove, Position: true, Size: true, Colors: true, Shadow: true, Match: pillMatch{group}})).PassThrough(true)

	if t.Dark {
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
		pill.Style(s.Shadow(0, 0, 0, 1, s.RGBA(255, 255, 255, 0.08)))
	} else {
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
		pill.Style(s.Shadow(0, 0, 0, 1, s.RGBA(0, 0, 0, 0.09))) // a hairline round it, no fall of shadow (0.114)
	}
}

// pillColor is the fill of the pill chosen: white, or, dark, a gray over
// its track.
func pillColor(t *ui.Theme) s.Color {
	if t.Dark {
		return s.Hex("#34363E")
	}
	return s.Hex("#FFFFFF")
}

// ground is the window's own color, which the top row stands on and the
// leaf lies on.
func ground(t *ui.Theme) s.Color {
	if t.Dark {
		return s.Hex("#0D0E11")
	}
	return s.Hex(groundNow().ground)
}

// A groundLook is a color the window's ground may take, in the light
// theme, with the leaf and the trays that go with it.
type groundLook struct {
	key, name          string
	ground, tray, leaf string
}

// grounds are the grounds to choose from in the settings; the first, the
// leaf's own white, is the one taken until another is chosen.
var grounds = []groundLook{
	{"", "浅灰", "#F2F3F6", "#E7E8ED", "#FFFFFF"},
	{"violet", "淡紫", "#F4F3FB", "#E9E8F5", "#FFFFFF"},
	{"blue", "淡蓝", "#F1F5FA", "#E6EBF2", "#FFFFFF"},
	{"cream", "米色", "#F7F4EE", "#EFE9DF", "#FFFFFF"},
}

// groundKey is the ground chosen (config.Ground), set as each frame begins.
var groundKey string

func groundNow() groundLook {
	for _, g := range grounds {
		if g.key == groundKey {
			return g
		}
	}
	return grounds[0]
}

// raise gives an element a card's look on the leaf: a breath of a block
// with a hairline round it, no shadow (0.114's look: exact edges; a pale
// block with no line before); its color goes smoothly where it changes.
func raise(el ui.Element, t *ui.Theme) ui.Element {
	return el.Style(s.Background(t.Text.Alpha(0.022))).InsetShadow(0, 0, 0, 1, t.Text.Alpha(0.09)).Transition(easeLook)
}

// blockFill is the fill of a block on the leaf: a card, a field, a track.
func blockFill(t *ui.Theme) s.Color { return t.Text.Alpha(0.045) }

// restFill is the ground of a day of rest in the calendars (restDay): a
// week's column, a month's cell, a day of the small calendar. The block's
// fill at two thirds, of the ink, a little more of it in the dark;
// gray says rest there and nothing else.
func restFill(t *ui.Theme) s.Color {
	if t.Dark {
		return t.Text.Alpha(0.04)
	}
	return t.Text.Alpha(0.03)
}

// todayFill is the breath down today's column of the hours: of the
// accent, as today's date is, the gray being the days of rest's.
func todayFill(t *ui.Theme) s.Color { return t.Accent.Alpha(0.045) }

// paper gives an element the look of a card on a block (a task in a
// column of the board, of the week): white, with a hairline at its edge.
func paper(el ui.Element, t *ui.Theme) ui.Element {
	return el.Style(s.Background(cardColor(t))).Style(s.Shadow(0, 0, 0, 0.5, t.Text.Alpha(0.12))).Transition(easeLook)
}

// leaf is the white sheet the pages are on, in the gray window: round
// corners, and what is in it cut to them.
func leaf(key string) ui.Element {
	return ui.Column().Key(key).Style(s.Background(s.Palette.Background), s.Radius(radiusCard), s.Overflow(s.Clip))
}

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// easeLook has an element's colors and shadows change smoothly, and no
// more: what is chosen, opened or turned on changes rather than switches.
// Under the pointer, hoverLook.
var easeLook = ui.ElementTransition{Duration: motionQuick, Ease: ui.CubicBezier(0, 0, 0.58, 1), Colors: true, Shadows: true}

// hoverLook has what is under the pointer light up at once, in
// motionHoverIn, and fade back slowly, in motionHoverOut, as the pointer
// leaves (after Incipit's, the user's choice, 0.108.20): one length both
// ways was slow to answer or quick to drop. The length is the one of the
// frame the change begins in, which MyGo keeps for the change.
func hoverLook(el ui.Element) ui.Element {
	if el.Hovered() || el.Pressed() {
		return el.Transition(lookIn)
	}
	return el.Transition(lookOut)
}

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
var (
	lookIn  = ui.ElementTransition{Duration: motionHoverIn, Ease: ui.CubicBezier(0, 0, 0.58, 1), Colors: true, Shadows: true}
	lookOut = ui.ElementTransition{Duration: motionHoverOut, Ease: ui.CubicBezier(0, 0, 0.58, 1), Colors: true, Shadows: true}
)

// springMove is how what moves or changes its size goes: a spring that
// passes its place a little and settles (Incipit's, 0.108.20), not a
// curve that stops dead; a change on its way turns smoothly, keeping
// its speed. Colors glide (easeLook, hoverLook).
var springMove = ui.Animation{Spring: ui.SpringOptions{Duration: motionMedium, Bounce: 0.12}}

// springPress is a press's give and its spring back.
var springPress = ui.Animation{Spring: ui.SpringOptions{Duration: motionFast, Bounce: 0.2}}

// How long things take, and no other lengths (DESIGN.md's motion): the
// scale of transitions.dev (https://transitions.dev), each for what it
// names there.
const (
	motionMicro  = 80 * time.Millisecond  // a delay, a step of a shake
	motionQuick  = 150 * time.Millisecond // a color under the pointer, a press, what closes or goes
	motionFast   = 250 * time.Millisecond // what opens from a key, tabs' pill, an icon's swap, a row to its place
	motionMedium = 350 * time.Millisecond // a panel closing, a toast going
	motionSlow   = 400 * time.Millisecond // a panel opening, what was loading shown
	// Under the pointer: lit in, faded out (hoverLook), as Incipit's.
	motionHoverIn  = 90 * time.Millisecond
	motionHoverOut = 200 * time.Millisecond
)

// easeDetent is the curve things move along: fast at first, settling long.
var easeDetent = ui.CubicBezier(0.22, 1, 0.36, 1)

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
// rowMotion is how a row of a list comes, goes and makes room: it fades
// in from a little above, the others move to their places, and one gone
// fades out where it was.
var rowMotion = ui.ElementTransition{
	Animation: &springMove, Position: true, Colors: true,
	Enter: &ui.Motion{Y: -8, Scale: 0.98}, Exit: &ui.Motion{Scale: 0.97}, ExitDuration: motionQuick,
}

// press has an element give a little under the pointer, as a key does.
func press(el ui.Element, by float32) ui.Element {
	p := s.Transform{Scale: 1}
	if el.Pressed() {
		p.Scale = by
	}
	return el.AnimatePose(p, springPress)
}

// chosenCard marks the card chosen: the accent's line around it.
func chosenCard(el ui.Element, t *ui.Theme) ui.Element {
	return el.NoShadow().Style(s.Shadow(0, 0, 0, 1.5, t.Accent))
}

// wallCard is a card of 收集's wall, which stands by itself on the page:
// white, told by a hairline inside its edge, darker under the pointer.
func wallCard(el ui.Element, t *ui.Theme) ui.Element {
	// On the dark leaf a white line reads louder than a black one on white.
	rest, hot := float32(0.1), float32(0.24)
	if t.Dark {
		rest, hot = 0.065, 0.16
	}
	el.Style(s.Background(cardColor(t))).InsetShadow(0, 0, 0, 1, t.Text.Alpha(rest))
	if el.Hovered() {
		el.InsetShadow(0, 0, 0, 1, t.Text.Alpha(hot))
	}
	return press(hoverLook(el), 0.992)
}

// tray is a part of a page: a soft ground with its heading on it
// (trayHead) and what it holds in a white card (listCard), as the columns
// of the board.
func tray(key string) ui.Element {
	return ui.Column().Key(key).Style(s.Width(s.Fill))
}

// trayHead is a tray's heading: its title, a word on it, and at its end
// what right builds. It is as high on every tray, so that trays side by
// side start level.
func trayHead(key, title, sub string, right func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	return ui.Row().Key(key).Style(s.Height(30), s.Gap(8), s.Align(s.Center), s.Width(s.Fill), s.NoShrink(true)).Style(s.Padding(0, 4, 6)).Children(func() {
		// TODO(mygo 1.0): .TextColor(t.Text.MixOklab(t.TextMuted, 0.45)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		mono(ui.Text(title).Style(s.FontSize(11.5), s.FontWeight(600), s.LetterSpacing(0.8), s.TextColor(t.Text.MixOklab(t.TextMuted, 0.45)), s.NoWrap(true)))
		if sub != "" {
			ui.Text(sub).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.Shrink(1), s.MinWidth(0), s.SingleLine(true))
		}
		ui.Spacer()
		if right != nil {
			right()
		}
	})
}

// listCard is a list of rows (listCardRow) on the leaf: no block around
// them, a thin line under each.
func listCard(key string) ui.Element {
	return ui.Column().Key(key).Style(s.Width(s.Fill))
}

// listCardRow is a row of a list on the leaf: a thin line under it, a
// shade under the pointer.
func listCardRow(key string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .BorderColor(hairline(t)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	row := ui.Row().Key(key).Style(s.MinHeight(50), s.Padding(8, 6), s.Gap(12), s.Align(s.Center), s.Width(s.Fill), s.BorderColor(hairline(t)), s.Background(s.Palette.
		Text.Alpha(0)), s.BorderWidth(0, 0, 1, 0)).Transition(rowMotion)
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case row.Pressed():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Style(s.Background(s.Palette.Text.Alpha(0.06)))
	case row.Hovered():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Style(s.Background(s.Palette.Text.Alpha(0.035)))
	}
	return row
}

// textLink is a few words in the accent that go somewhere: no box, so
// that it ends where the part it heads ends.
func textLink(text, label string) ui.Element {
	l := ui.Box().Key("link:"+label).Style(s.Padding(0, 4), s.Cursor(s.CursorPointer), s.NoShrink(true)).Label(label)
	col := s.Palette.TextMuted
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if l.Hovered() {
		col = s.Palette.Accent
	}
	l.Children(func() { ui.Text(text).Style(s.FontSize(textSmall), s.TextColor(col)).PassThrough(true) })
	return l
}

// fieldFace is the face of a field at rest (0.114): white, a hairline
// round it; darker under the pointer.
func fieldFace(el ui.Element, t *ui.Theme) ui.Element {
	el.Style(s.Background(cardColor(t))).Style(s.BorderWidth(1), s.BorderColor(t.Text.Alpha(0.13)))
	el.Style(s.Hover(s.BorderColor(t.Text.Alpha(0.24))))
	return el
}

// accentLink is a few words in the accent, bold, with a chevron after
// them, that start something: 收工 at the end of 今天's figures (0.114).
func accentLink(text, label, tip string) ui.Element {
	// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.Row().Key("accent-link:"+label).Style(s.Height(28), s.Padding(0, 10), s.Gap(5), s.Radius(radiusPill), s.Align(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true), s.Background(s.Palette.
		Accent.Alpha(0))).Label(label).Tooltip(tip)
	hoverLook(b)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(s.Hover(s.Background(s.Palette.Accent.Alpha(0.08))))
	b.Children(func() {
		ui.Text(text).Style(s.FontSize(textSmall), s.FontWeight(700), s.TextColor(s.Palette.Accent), s.NoWrap(true)).PassThrough(true)
		glyph(iconForward, 10, s.Palette.Accent)
	})
	return press(b, 0.96)
}

// key gives a button the look of a key: a white face with a hairline
// round it; under the pointer a breath of the accent, its line too
// (0.114's look, the draft the user chose; a shade of the ground before).
func key(b ui.Element, t *ui.Theme) ui.Element {
	keyFace(b, t, b.Hovered(), b.Pressed())
	return press(hoverLook(b), 0.97)
}

// keyFace is the face of a key, pointed at (hot) or pressed.
func keyFace(b ui.Element, t *ui.Theme, hot, pressed bool) {
	switch {
	case pressed:
		b.Style(s.Background(t.Accent.Alpha(0.14))).InsetShadow(0, 0, 0, 1, t.Accent.Alpha(0.45))
	case hot:
		b.Style(s.Background(t.Accent.Alpha(0.07))).InsetShadow(0, 0, 0, 1, t.Accent.Alpha(0.35))
	default:
		b.Style(s.Background(cardColor(t))).InsetShadow(0, 0, 0, 1, t.Text.Alpha(0.13))
	}
}

// dropButton is a key that opens a menu (the caller's Menu): its text
// and a mark that it opens.
func dropButton(k, text, label, tip string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := key(ui.Row().Key(k).Style(s.Height(keyHeight), s.Padding(0, 11, 0, 14), s.Gap(5), s.Radius(radiusPill), s.Align(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true)).Label(label).Tooltip(tip), t)
	b.Children(func() {
		ui.Text(text).Style(s.FontSize(textBody), s.MaxWidth(160), s.SingleLine(true)).PassThrough(true)
		chevron(s.Palette.TextMuted)
	})
	return b
}

// chevron is the mark that something opens a menu or a choice: a small
// angle drawn as a thin line, the same wherever it is. Never a letter
// (⌄, ▾), which sits low and is of another weight on each font.
func chevron(col s.Color) ui.Element {
	return ui.Box().Style(s.Width(10), s.Height(10)).Style(s.NoShrink(true)).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2+0.5
		p.StrokePath(new(ui.Path).MoveTo(cx-3.5, cy-1.75).LineTo(cx, cy+1.75).LineTo(cx+3.5, cy-1.75), 1.3, col)
	})
}

// hairline is the color of the thin lines between parts.
func hairline(t *ui.Theme) s.Color { return t.Border.Alpha(0.75) }

// sectionHeader is the small heading of a part of a panel.
func sectionHeader(text string) ui.Element {
	return partName(text)
}

// partName is the small name of a part: in the monospace, spaced, muted
// (0.114's look; the heads of the left column, of a list's groups, of a
// field of the settings).
func partName(text string) ui.Element {
	return mono(ui.Text(text).Style(s.FontSize(11), s.FontWeight(600), s.LetterSpacing(0.8), s.TextColor(s.Palette.TextMuted)))
}

// inlineInput is a line of text edited in place: no box until hovered or
// focused, as titles in Notes and Things.
func inlineInput(value *string, size float32, bold bool, placeholder, label string) ui.Element {
	in := ui.TextInputBase(value).Placeholder(placeholder).Style(s.FontSize(size), s.Padding(4, 6), s.Radius(radiusSmall), s.Width(s.Fill)).Label(label)

	if bold { // a name: heavy, and at a heading's size a little together
		// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
		in.Style(s.FontWeight(700))
		if size >= textHeadline {
			// TODO(mygo 1.0): .LetterSpacing is an attribute now: put s.LetterSpacing(…) in the element's Style, given a signal or a function of the state
			in.Style(s.LetterSpacing(-0.4))
		}
	}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case in.Focused():
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		in.Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Accent.Alpha(0.6)))
	case in.Hovered():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		in.Style(s.Background(s.Palette.Text.Alpha(0.05)))
	}
	return in
}

// inlineArea is inlineInput's many-line kind.
func inlineArea(value *string, size float32, minLines, maxLines int, placeholder, label string) ui.Element {
	in := ui.TextAreaBase(value).Lines(minLines, maxLines).Placeholder(placeholder).Style(s.FontSize(size), s.Padding(8, 10), s.Radius(radiusRow), s.Width(s.Fill), s.LineHeight(1.5)).Label(label)

	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case in.Focused():
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		in.Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Accent.Alpha(0.6)))
	case in.Hovered():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		in.Style(s.Background(s.Palette.Text.Alpha(0.05)))
	}
	return in
}

// propRow is a property of an inspector: its name on the left, its value.
func propRow(name string, fn func()) {
	// The name stands by the value's first line, should the value wrap.
	ui.Row().Key("prop:"+name).Style(s.Gap(8), s.Align(s.Start), s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(44), s.Height(30), s.NoShrink(true), s.Align(s.Center)).Children(func() {
			ui.Text(name).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted))
		})
		ui.Row().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.MinHeight(30), s.Gap(6), s.Wrap(true), s.GapY(6), s.Align(s.Center)).Children(fn)
	})
}

// segmented is a choice among a few, all of them shown: as tabGroup, but
// as wide as the room it has, its parts equal; label names the choice
// before each part's name. It gives the part clicked, else the one chosen.
func segmented(key, label string, names []string, chosenPart int) int {
	c := ui.Current()
	t := c.Theme()
	out := chosenPart
	well(ui.Row().Key(key).Style(s.Padding(2), s.Gap(2), s.Radius(radiusRow), s.Grow(1), s.Basis(0), s.MinWidth(0)), t).Children(func() {
		for i, name := range names {
			on := i == chosenPart
			// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.Box().Key("part:"+name).Style(s.Height(28), s.Radius(radiusSmall), s.Align(s.Center), s.Justify(s.Center), s.Grow(1), s.Basis(0), s.MinWidth(0), s.Cursor(s.CursorPointer), s.Background(s.Palette.
				Text.Alpha(0))).Label(label + " " + name)
			hoverLook(b)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if !on && b.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				b.Style(s.Background(s.Palette.Text.Alpha(0.05)))
			}
			// TODO(mygo 1.0): this handler changes out, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				out = i
			})
			b.Children(func() {
				if on {
					slidePill(key, radiusSmall)
					// TODO(mygo 1.0): .ZIndex is an attribute now: put s.ZIndex(…) in the element's Style, given a signal or a function of the state
					b.Style(s.ZIndex(-1)) // under the others, which the pill slides behind
				}
				txt := ui.Text(name).Style(s.FontSize(textSmall), s.NoWrap(true)).PassThrough(true)
				if on {
					// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
					txt.Style(s.FontWeight(700))
				} else {
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					txt.Style(s.TextColor(t.Text.MixOklab(t.TextMuted, 0.6)))
				}
			})
		}
	})
	return out
}

// chipButton is a small round button of a word, as a day to choose.
func chipButton(text, label, tip string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := ui.Box().Key("chip:"+label).Style(s.Height(28), s.Padding(0, 12), s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true)).Label(label).Tooltip(tip)
	hoverLook(b)
	press(b, 0.96)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	keyFace(b, t, b.Hovered(), b.Pressed())
	b.Children(func() { ui.Text(text).Style(s.FontSize(textSmall), s.NoWrap(true)).PassThrough(true) })
	return b
}

// dateProp is the row of a day that may not be set: the day to change
// and to clear (dateField, the app's small calendar), or, with none, a
// few days near to choose from.
func (a *app) dateProp(name, label string, date *time.Time, now time.Time, set func(*time.Time)) {
	propRow(name, func() {
		if date == nil {
			day := today(now)
			for _, q := range []struct {
				label string
				d     time.Time
			}{{"今天", day}, {"明天", day.AddDate(0, 0, 1)}, {"下周一", weekStart(day).AddDate(0, 0, 7)}} {
				chipButton(q.label, label+" "+q.label, label+"定在"+q.label+"，之后可以再改").OnClick(func() {
					d := q.d
					set(&d)
				})
			}
			return
		}
		d := *date
		if a.dateField("date:"+label, label, &d) {
			d = today(d)
			set(&d)
		}
		iconButton(iconClose, "清除"+label, "清除"+label, 24, true).OnClick(func() {
			set(nil)
		})
	})
}

// ghostButton is a button of text with no box until hovered.
func ghostButton(text, tip string) ui.Element {
	// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.Box().Key("ghost:"+text).Style(s.Padding(5, 10), s.Radius(radiusPill), s.Cursor(s.CursorPointer), s.NoShrink(true), s.Background(s.Palette.
		Text.Alpha(0))).Label(text).Tooltip(tip)

	hoverLook(b)
	press(b, 0.96)
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case b.Pressed():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Background(s.Palette.Text.Alpha(0.1)))
	case b.Hovered():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Background(s.Palette.Text.Alpha(0.06)))
	}
	b.Children(func() {
		ui.Text(text).Style(s.FontSize(textSmall), s.TextColor(s.Palette.Accent)).PassThrough(true)
	})
	return b
}

// searchBox is a field of search as in a toolbar: a rounded, tinted box
// with a magnifier, outlined while focused.
func searchBox(key string, value *string, placeholder, label, tip string, width float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(cardColor(t)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(s.Palette.Text.Alpha(0.13)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Row().Key(key+"-box").Style(s.Height(keyHeight), s.Width(width), s.Shrink(1), s.MinWidth(80), s.Padding(0, 12), s.Gap(7), s.Radius(radiusPill), s.Align(s.Center), s.Background(cardColor(t)), s.BorderWidth(1), s.BorderColor(s.Palette.
		Text.Alpha(0.13)))
	hoverLook(box)
	var in ui.Element
	box.Children(func() {
		ui.Box().Style(s.Width(14), s.Height(14)).Style(s.NoShrink(true)).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, 13, iconSearch, s.Palette.TextMuted) })
		in = ui.TextInputBase(value).Placeholder(placeholder).Key(key).Label(label).Style(s.FontSize(textBody), s.Grow(1)).Tooltip(tip)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		switch {
		case in.Focused():
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			focusHalo(box.Style(s.Background(cardColor(t))), t)
		case box.Hovered():
			// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
			box.Style(s.BorderColor(s.Palette.Text.Alpha(0.24)))
		}
	})
	return in
}

// listRow is a row of a list that acts when clicked: text on the left, a
// soft highlight under the pointer, as the suggestions of Spotlight.
func listRow(ic icon, text string) ui.Element {
	// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.Row().Key("row:"+text).Style(s.Padding(8, 10), s.Gap(10), s.Radius(radiusRow), s.Align(s.Center), s.Width(s.Fill), s.Cursor(s.CursorPointer), s.Background(s.Palette.
		Text.Alpha(0))).Label(text)
	hoverLook(b)
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case b.Pressed():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Background(s.Palette.Text.Alpha(0.1)))
	case b.Hovered():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Background(s.Palette.Text.Alpha(0.06)))
	}
	b.Children(func() {
		ui.Box().Style(s.Width(16), s.Height(16)).Style(s.NoShrink(true)).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, 14, ic, s.Palette.Accent) })
		ui.Text(text).Style(s.FontSize(textBody), s.Grow(1)).PassThrough(true)
	})
	return b
}

// pill is a small rounded label, as a kind or a category.
func pill(text string, bg, fg s.Color) ui.Element {
	return ui.Box().Key("pill:"+text).Style(s.Padding(2, 7), s.Radius(4), s.Background(bg), s.NoShrink(true)).Children(func() {
		ui.Text(text).Style(s.FontSize(textCaption), s.TextColor(fg), s.NoWrap(true))
	})
}

// chosen is the fill of the row chosen in a list: a breath of the accent
// (0.114's look, after the draft the user chose; a neutral gray before).
func chosen(t *ui.Theme) s.Color {
	if t.Dark {
		return t.Accent.Alpha(0.16)
	}
	return t.Accent.Alpha(0.075)
}

// chosenLine is the hairline round a row chosen, of the accent.
func chosenLine(t *ui.Theme) s.Color { return t.Accent.Alpha(0.35) }

// section is a part of a panel or a detail: a quiet heading, an icon and a
// title in the muted text, with what right builds at its end, then body,
// under a hairline rather than in a card.
func section(ic icon, title string, right func(), body func()) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .BorderColor(hairline(t)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	ui.Column().Key("section:"+title).Style(s.Padding(14, 0, 4)).Style(s.Gap(10), s.Width(s.Fill), s.BorderColor(hairline(t)), s.BorderWidth(1, 0, 0, 0)).Children(func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center), s.MinHeight(20)).Children(func() {
			glyph(ic, 13, s.Palette.TextMuted)
			partName(title).Style(s.Grow(1))
			if right != nil {
				right()
			}
		})
		body()
	})
}

// accentButton is the one key of a part that acts: in the ink, its text
// in the page's color. The accent is kept for what is chosen.
func accentButton(text, tip string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := ui.Box().Key("accent:"+text).Style(s.Height(keyHeight), s.Padding(0, 16), s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true)).Label(text).Tooltip(tip)
	jewel(b, t, true)
	b.Children(func() {
		ui.Text(text).Style(s.FontSize(textSmall), s.FontWeight(700), s.TextColor(s.Palette.AccentText), s.NoWrap(true)).PassThrough(true)
	})
	return press(hoverLook(b), 0.97)
}

// inkButton is the key that acts, where the system's would be a button
// in the accent: in the ink, taking the keyboard as a button does, dimmed
// and deaf when not enabled.
func inkButton(text string, enabled bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := ui.ButtonBase().Key("ink:"+text).Style(s.Height(keyHeight), s.Padding(0, 16), s.Radius(radiusPill), s.NoShrink(true)).Label(text).Disabled(!enabled)
	jewel(b, t, enabled)
	if enabled {
		// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Cursor(s.CursorPointer))
	}
	b.Children(func() {
		ui.Text(text).Style(s.FontSize(textSmall), s.FontWeight(700), s.TextColor(s.Palette.AccentText), s.NoWrap(true)).PassThrough(true)
	})
	return press(hoverLook(b), 0.97)
}

// softButton is a key of a word, for what is beside the one that acts.
func softButton(text, tip string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := key(ui.Box().Key("soft:"+text).Style(s.Height(keyHeight), s.Padding(0, 14), s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true)).Label(text).Tooltip(tip), t)
	b.Children(func() { ui.Text(text).Style(s.FontSize(textSmall), s.NoWrap(true)).PassThrough(true) })
	return b
}

// quietTheme is the app's palette over the system's theme: a leaf near
// white, its trays and controls a shade of warm gray, white cards, a
// near-black ink, lines thin and warm; a violet-blue for what is chosen
// and for the AI, used sparingly. Color is kept for small things that
// mean something: a map's dot, a kind's pill.
func quietTheme(base *ui.Theme) *ui.Theme {
	t := *base
	if t.Dark {
		t.Background, t.Surface = s.Hex("#17181C"), s.Hex("#212228")
		t.SurfaceHover, t.SurfacePressed = s.Hex("#2C2E35"), s.Hex("#383A42")
		t.Border = s.Hex("#2F3139")
		t.Text, t.TextMuted = s.Hex("#ECEDF1"), s.Hex("#9195A1")
		t.Accent, t.AccentHover, t.AccentPressed = s.Hex("#7D89FF"), s.Hex("#909AFF"), s.Hex("#6A76F0")
		t.Danger = s.Hex("#FF6B6B")
	} else {
		g := groundNow()
		// MyGo's own fields, selects and steppers are drawn on Surface
		// within Border: white within a hairline, as the app's (fieldFace).
		t.Background, t.Surface = s.Hex(g.leaf), s.Hex("#FFFFFF")
		t.SurfaceHover, t.SurfacePressed = s.Hex("#EEEFF3"), s.Hex("#E3E5EA")
		t.Border = s.Hex("#DFE1E6")
		t.Text, t.TextMuted = s.Hex("#15161A"), s.Hex("#6B6E78")
		t.Accent, t.AccentHover, t.AccentPressed = s.Hex("#4C5BF5"), s.Hex("#3E4CE6"), s.Hex("#3240CC")
		t.Danger = s.Hex("#D93F45")
	}
	t.AccentText = s.Hex("#FFFFFF")
	// Scroll bars are thin and faint until the pointer is on them.
	t.ScrollbarStyle = ui.ScrollbarStyle{ThumbWidth: 4, TrackWidth: 10, Thumb: t.Text.Alpha(0.13), Hover: t.Text.Alpha(0.3), Active: t.Text.Alpha(0.4)}
	t.Success = s.Hex("#30A46C")
	t.Radius = 8
	t.Selection = t.Accent.Alpha(0.22)
	t.Focus = t.Accent.Alpha(0.45)
	return &t
}

// cardColor is the fill of a card: white, or, dark, lighter than the
// tray it is in.
func cardColor(t *ui.Theme) s.Color {
	if t.Dark {
		return s.Hex("#17181C")
	}
	return s.Hex("#FFFFFF")
}

// mapPalette are the colors maps take: coral, amber, green, blue, purple
// and rose, as bright as each other.
var mapPalette = []string{"#E8684A", "#E8A13A", "#3DAA7D", "#3B8FE0", "#8B6FE0", "#D95C8C"}

// tinted is a color as a light fill and as a deep ink to write on it: a
// chip of the color that reads.
func tinted(t *ui.Theme, col s.Color) (bg, ink s.Color) {
	if t.Dark {
		return col.Alpha(0.22), col.MixOklab(t.Text, 0.45)
	}
	return col.Alpha(0.14), col.MixOklab(t.Text, 0.5)
}

// tabGroup is a few tabs in a gray box, the one chosen raised on white,
// as a segmented control; it gives the one clicked, else the one chosen.
func tabGroup(key string, names []string, chosenTab int) int {
	c := ui.Current()
	t := c.Theme()
	out := chosenTab
	well(ui.Row().Key(key).Style(s.Padding(2), s.Gap(2), s.Radius(radiusPill), s.NoShrink(true)), t).Children(func() {
		for i, name := range names {
			on := i == chosenTab
			// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.Box().Key("tab:"+name).Style(s.Height(28), s.Padding(0, 14), s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Background(s.Palette.
				Text.Alpha(0))).Label(name)

			hoverLook(b)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if !on && b.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				b.Style(s.Background(s.Palette.Text.Alpha(0.05)))
			}
			// TODO(mygo 1.0): this handler changes out, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				out = i
			})
			b.Children(func() {
				if on {
					slidePill(key, radiusPill)
					// TODO(mygo 1.0): .ZIndex is an attribute now: put s.ZIndex(…) in the element's Style, given a signal or a function of the state
					b.Style(s.ZIndex(-1)) // under the others, which the pill slides behind
				}
				txt := ui.Text(name).Style(s.FontSize(textSmall)).PassThrough(true)
				if on {
					// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
					txt.Style(s.FontWeight(700))
				} else {
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					txt.Style(s.TextColor(t.Text.MixOklab(t.TextMuted, 0.6)))
				}
			})
		}
	})
	return out
}

// addButton is a button that adds a part to a page: as ghostButton, in
// the muted text, for a row of them is not what the page is about.
func addButton(text, tip string) ui.Element {
	// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.Box().Key("add:"+text).Style(s.Padding(5, 10), s.Radius(radiusPill), s.Cursor(s.CursorPointer), s.NoShrink(true), s.Background(s.Palette.
		Text.Alpha(0))).Label(text).Tooltip(tip)

	hoverLook(b)
	col := s.Palette.TextMuted
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case b.Pressed():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Background(s.Palette.Text.Alpha(0.1)))
		col = s.Palette.Text
	case b.Hovered():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Background(s.Palette.Text.Alpha(0.06)))
		col = s.Palette.Text
	}
	b.Children(func() { ui.Text(text).Style(s.FontSize(textSmall), s.TextColor(col)).PassThrough(true) })
	return b
}

// emptyState says that a page or a list has nothing yet: an icon, a line,
// a word on what to do, and, when act builds one, the key that does it.
func emptyState(key, icon, title, sub string, act func()) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	ui.Column().Key("empty:"+key).Style(s.Padding(36, 20), s.Gap(6), s.Align(s.Center), s.Width(s.Fill)).
		Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{Y: 12}}).Children(func() {
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		kubaiIcon(icon, 64, false).Style(s.Margin(0, 0, 6))
		// TODO(mygo 1.0): .TextColor(ink2(t)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(s.FontSize(textTitle), s.FontWeight(700), s.TextColor(ink2(t)))
		if sub != "" {
			ui.Text(sub).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.5), s.MaxWidth(420), s.TextAlign(s.Center))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if act != nil {
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			ui.Box().Style(s.Margin(10, 0, 0)).Children(act)
		}
	})
}

// motionOff is set while nothing animates (the tests): what pulses is still.
var motionOff bool

// skeleton stands for lines being read or written by the AI: pale bars
// of the widths given (a part of the room each), which breathe.
func skeleton(key string, widths ...float32) {
	skeletonShapes(key, func(shade s.Color) {
		for i, w := range widths {
			// TODO(mygo 1.0): .WidthPercent(w * 100) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.WidthPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Key(i).Style(s.Height(11), s.Width(s.Percent(w*100)), s.Radius(6), s.Background(shade))
		}
	})
}

// skeletonShapes stands for what is being read or written, in its own
// shape: body builds pale shapes of the shade given, where and as large
// as what will come, and they breathe together. What comes then takes
// their places, and nothing moves.
func skeletonShapes(key string, body func(shade s.Color)) ui.Element {
	c := ui.Current()
	col := ui.Column().Key("skeleton:"+key).Style(s.Gap(9), s.Padding(4, 0), s.Width(s.Fill)).Label("正在载入")
	lit := float32(1)
	if !motionOff {
		const beat = 900 * time.Millisecond
		now := time.Now()
		if (now.UnixMilli()/beat.Milliseconds())%2 == 1 {
			lit = 0.45
		}
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(beat - time.Duration(now.UnixNano())%beat)
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		lit = col.AnimateTo("breath", lit, ui.Animation{Duration: beat, NonMotion: true})
	}
	return col.Children(func() { body(s.Palette.Text.Alpha(0.08 * lit)) })
}

// emptyNote says, under a part's heading, that the part has nothing yet.
func emptyNote(text string) {
	// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
	ui.Text(text).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted)).Style(s.Margin(2, 10, 10))
}

// modal is a dialog over the dimmed window, as ui.Modal's, in the app's
// look: large round corners, lifted well over the page.
func modal(key string, open *bool, fn func()) ui.Element {
	c := ui.Current()
	if narrowLayout && !smallModals[key] { // a page of its own on a phone (phonePage)
		return phonePage(key, open, fn)
	}
	t := c.Theme()
	// TODO(mygo 1.0): ui.Modal is gone: use ui.Dialog(open, func(panel ui.Element) { … })
	return lifted(ui.Modal(open, fn).Key(key).Style(s.Radius(radiusCard+2)), t) // over the dimmed window, its edge drawn
}

// smallModals are the windows that stay windows on a phone: a few lines
// and keys, which fit one there. The others are pages (phonePage).
var smallModals = map[string]bool{"tour": true, "apk-update": true, "merge": true}

// modalRoom is how wide what a window holds is: at most most, 40 in from
// the window's sides; on a phone a page's width (phonePage), or a small
// window's 24 in. A width of the window less 80 left a page cut short of
// a phone's side (the user's screenshot of the search, 0.108.7).
func modalRoom(key string, most float32) float32 {
	c := ui.Current()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, _ := c.Size()
	switch {
	case narrowLayout && !smallModals[key]:
		return w - 2*pagePad()
	case narrowLayout:
		return min(most, w-48)
	}
	return min(most, w-80)
}

// modalClose is a window's ✕ at its head's end: none on a phone, whose
// page has ‹ 返回 over it and the system's back.
func modalClose(open *bool) {
	if narrowLayout {
		return
	}
	// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	iconButton(iconClose, "关闭", "关闭（Esc）", 28, true).OnClick(func() {
		*open = false
	})
}

// sheetsOpen are the phone's sheets' flags, by the sheet (sheet).
var sheetsOpen = map[string]*bool{}

// sheet is what is chosen, in a column at the leaf's right, a thin line
// between it and the page: the page beside it stays as it is, so that
// another row chosen shows in the same column. On a phone it rises from
// the window's foot over the page (mobile.Sheet), a finger pulling it
// down and away, which close takes; a clip, which is read at length,
// covers the page instead, under the way back to 收集 (phone.go).
func sheet(key string, width float32, close func(), body func()) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if narrowLayout && key != "clip-sheet" {
		// MyGo keeps a sheet's state by its flag's address: one flag a
		// sheet, open while it is built.
		open := sheetsOpen[key]
		if open == nil {
			open = new(bool)
			sheetsOpen[key] = open
		}
		*open = true
		mobile.Sheet(open, mobile.SheetOptions{Detents: []float32{0.92}, Label: "详情"}, func() {
			// The focus a sheet moves into it lands on it, not on its first
			// field, which would bring the keyboard up over what is read.
			ui.Column().Key(key).Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill)).Focusable().FocusRing(false).Children(body)
		})
		if !*open {
			close()
		}
		return
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if narrowLayout {
		// TODO(mygo 1.0): .Background(cardColor(t)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		ui.Column().Key(key).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.ZIndex(12), s.Background(cardColor(t))).
			Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{X: 24}}).Children(func() {
			sheetBackTo("收集", close) // a clip's: the one sheet that covers the page
			ui.Column().Key("body").Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill)).Children(body)
		})
		return
	}
	sw, over := sheetWidth(key, width)
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if over { // a small window: over the page's right, its edge drawn, the page left as it is
		// TODO(mygo 1.0): .Width(sw) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(cardColor(t)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		floated(ui.Column().Key(key).Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Width(sw), s.ZIndex(12), s.Background(cardColor(t))), t).
			Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{X: 24}}).Children(body)
		return
	}
	// TODO(mygo 1.0): .Width(sw) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .BorderColor(hairline(t)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Key(key).Style(s.Width(sw), s.NoShrink(true), s.Height(s.Fill), s.BorderColor(hairline(t)), s.BorderWidth(0, 0, 0, 1)).
		Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{X: 24}}).Children(body)
}

// sideBeside is the width of the left column as the page is built
// (view): what lays out a page beside it reads it.
var sideBeside float32

// pageLeast is the least room a page keeps beside a sheet: a list's head
// and rows, which do not shrink under it. 收集's wall is one column of
// cards there, and its head stacked (libraryColumn), in less.
func pageLeast(key string) float32 {
	if key == "clip-sheet" || key == "grow-sheet" {
		return 300
	}
	return 440
}

// sheetWidth is how wide a sheet of most width is, and whether it lies
// over the page: in a small window the page would keep less than
// pageLeast beside it, and the two would not fit, the details running
// out of the window (今天 at 900 points with a task chosen).
func sheetWidth(key string, width float32) (float32, bool) {
	c := ui.Current()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, _ := c.Size()
	if sw := min(width, w*0.4); w-12-sideBeside-sw >= pageLeast(key) {
		return sw, false
	}
	return min(width, w-12-sideBeside-40), true
}

// sheetTakes is the room a sheet of most width takes from the page
// beside it: none when it lies over the page.
func sheetTakes(key string, width float32) float32 {
	if sw, over := sheetWidth(key, width); !over {
		return sw
	}
	return 0
}

// field is a part of the settings: its name, small, over a white card
// that holds what body builds.
func field(title string, body func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Column().Key("field:"+title).Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
		partName(title).Style(s.Margin(0, 6))
		raise(ui.Column().Key("card").Style(s.Padding(16, 18), s.Gap(12), s.Radius(radiusCard), s.Width(s.Fill)), t).Children(body)
	})
}

// button is the system's button in the app's look: a pill.
func button(text string) ui.Element {
	c := ui.Current()
	b := ui.Button(text).Style(s.Radius(radiusPill), s.Padding(0, 14), s.MinHeight(30))
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	keyFace(b, c.Theme(), b.Hovered(), b.Pressed()) // a key's face, as the app's own (0.114)
	if narrowLayout {                               // a finger's: 36 high, as the phone's other keys
		// TODO(mygo 1.0): .MinHeight is an attribute now: put s.MinHeight(…) in the element's Style, given a signal or a function of the state
		b.Style(s.MinHeight(36))
	}
	return b
}

// rowsField is a part of the settings whose card holds rows (setRow),
// one under another with a thin line between (setLine); note, if any, is
// said small under the card.
func rowsField(title, note string, body func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Column().Key("field:"+title).Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
		if title != "" {
			// A group's name, small and quiet, as a list's groups are named.
			ui.Text(title).Style(s.FontSize(textCaption), s.FontWeight(700), s.LetterSpacing(0.3), s.TextColor(s.Palette.TextMuted), s.Margin(0, 6))
		}
		raise(ui.Column().Key("card").Style(s.Padding(4, 18), s.Radius(radiusCard), s.Width(s.Fill)), t).Children(body)
		if note != "" {
			ui.Text(note).Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.5), s.Margin(0, 8))
		}
	})
}

// setRow is a row of the settings: what it is, a word on it under its
// name, and at its end what sets it.
func setRow(title, sub string, control func()) {
	setRowSays(title, sub, "", control)
}

// setRowSays is setRow with what is wrong with what was written in it,
// said under its name as it is written (wrong == "" for nothing).
func setRowSays(title, sub, wrong string, control func()) {
	row := ui.Row().Key("row:"+title).Style(s.MinHeight(52), s.Padding(10, 0), s.Gap(16), s.Align(s.Center), s.Width(s.Fill))
	name := float32(0)
	if narrowLayout { // on a phone, what sets it goes under its name where it has no room beside it
		// TODO(mygo 1.0): .Wrap is an attribute now: put s.Wrap(…) in the element's Style, given a signal or a function of the state
		row.Style(s.Wrap(true))
		name = 150
	}
	row.Children(func() {
		ui.Column().Style(s.Gap(2), s.Grow(1), s.Shrink(1), s.Basis(name), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(s.FontSize(textBody)) // a row's name is read, not shouted: regular, its word under it muted
			switch {
			case wrong != "":
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
				ui.Text(wrong).Key("wrong").Style(s.FontSize(textSmall), s.TextColor(s.Palette.Danger), s.LineHeight(1.45)).
					Transition(ui.ElementTransition{Duration: motionQuick, Ease: easeDetent, Enter: &ui.Motion{Y: -4}})
			case sub != "":
				ui.Text(sub).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.45))
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if control != nil {
			keys := ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true))
			if narrowLayout { // a few to a line, as the screen holds them
				// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Shrink is an attribute now: put s.Shrink(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .GapY is an attribute now: put s.GapY(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Wrap is an attribute now: put s.Wrap(…) in the element's Style, given a signal or a function of the state
				keys.Style(s.Wrap(true)).Style(s.GapY(8)).Style(s.Shrink(1)).Style(s.MinWidth(0))
			}
			keys.Children(control)
		}
	})
}

// setLine is the thin line between two rows of a card of the settings.
func setLine() {
	c := ui.Current()
	// TODO(mygo 1.0): .Background(hairline(c.Theme())) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Height(1), s.Width(s.Fill), s.NoShrink(true), s.Background(hairline(c.Theme())))
}

// area is a box to write several lines in, in the app's look: a pale
// shade of the page with round corners, white with the accent's line and
// halo while written in, as the one bar is.
func area(value *string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(cardColor(t)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(s.Palette.Text.Alpha(0.13)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	in := ui.TextAreaBase(value).Style(s.Padding(10, 12), s.Radius(radiusRow+2), s.Width(s.Fill), s.LineHeight(1.5), s.FontSize(textBody), s.Background(cardColor(t)), s.BorderWidth(1), s.BorderColor(s.Palette.
		Text.Alpha(0.13)))
	hoverLook(in)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case in.Focused():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		focusHalo(in.Style(s.Background(cardColor(t))), t)
	case in.Hovered():
		// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
		in.Style(s.BorderColor(s.Palette.Text.Alpha(0.24)))
	}
	return in
}

// well is a track (of tabs, of a segmented control): a pale block, which
// the white pill chosen stands on.
func well(el ui.Element, t *ui.Theme) ui.Element {
	return el.Style(s.Background(t.Text.Alpha(0.055)))
}

// jewel is the key that acts: the accent, flat; a shade deeper under the
// pointer and when pressed.
func jewel(b ui.Element, t *ui.Theme, enabled bool) ui.Element {
	switch {
	case !enabled:
		return b.Style(s.Background(t.Text.Alpha(0.14)))
	case b.Pressed():
		return b.Style(s.Background(t.AccentPressed))
	case b.Hovered():
		return b.Style(s.Background(t.AccentHover))
	}
	return b.Style(s.Background(t.Accent))
}

// escRest is where the focus goes when Escape is pressed while a field of
// a pane is written in (app.escLeave): the field is left, and the next
// Escape puts the pane away. MyGo takes the focus off a field only by
// giving it to another thing.
func (a *app) escRest() {
	rest := ui.Box().Key("esc-rest").Style(s.Width(0), s.Height(0)).Focusable().FocusRing(false).Label("详情")
	if a.escLeave {
		a.escLeave = false
		// TODO(mygo 1.0): .Focus() gives the focus once and returns nothing in 1.0 (called every frame, it kept it): in a view, .AutoFocus(); from a handler, el.Focus()
		rest.Focus()
	}
}
