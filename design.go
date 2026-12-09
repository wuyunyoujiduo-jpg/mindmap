package main

import (
	"fmt"
	"math"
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
	col := ui.Column().Key(key).Style(s.Width(s.Fill), s.MaxWidth(pageWidth+56), s.Padding(0, pagePad()))
	if grow {
		return col.Style(s.Grow(1)).Style(s.Basis(0)).Style(s.MinHeight(0))
	}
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
	t := themeNow(c)
	strip := ui.Row().Key("figures").Style(s.Width(s.Fill), s.NoShrink(true), s.Align(s.Stretch), s.Radius(radiusRow+2), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Overflow(s.Clip))
	strip.Children(func() {
		for i, f := range cells {
			cell := ui.Row().Key(f.name).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(8, 14), s.Gap(8), s.Align(s.End)).
				Label(fmt.Sprintf("%d %s", f.n, f.name))
			if i < len(cells)-1 || tail != nil {
				cell.Style(s.BorderWidth(0, 1, 0, 0)).Style(s.BorderColor(hairline(t)))
			}
			if narrowLayout {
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
				ui.Text(f.name).Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Shrink(1), s.MinWidth(0)).Style(s.Margin(0, 0, 2))
			})
		}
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
	t := themeNow(c)
	line := ui.Row
	if narrowLayout || over {
		line = ui.Column // on a phone, what is at its right goes under it
	}
	// What is at its right stands level with its name, and the strip of
	// figures is under them both, the page's width (0.114, as 今天's).
	head := line().Key(key).Style(s.Padding(14, 0, 10)).Style(s.Gap(12)).Style(s.Align(s.Center)).Style(s.NoShrink(true)).Style(s.Width(s.Fill)).DragWindow()
	if narrowLayout { // under the row of keys at once, its parts one under another
		head.Style(s.Align(s.Stretch)).Style(s.Padding(2, 0, 10)).Style(s.Gap(10))
	}
	if over && !narrowLayout {
		head.Style(s.Align(s.Start)).Style(s.Gap(10))
	}
	head.Children(func() {
		name := ui.Column().Style(s.Gap(6), s.Shrink(1), s.MinWidth(0))
		if !narrowLayout && !over {
			name.Style(s.Grow(1)).Style(s.Basis(0))
		}
		name.Children(func() {
			ui.Row().Style(s.Gap(10), s.Align(s.End)).Children(func() {
				ui.Text(title).Style(s.FontSize(26), s.FontWeight(700), s.LetterSpacing(-0.7), s.LineHeight(1.2), s.NoWrap(true))
				if sub != "" {
					ui.Text(sub).Style(s.FontSize(textBody), s.TextColor(ink2(t)), s.SingleLine(true), s.Shrink(1), s.MinWidth(0)).Style(s.Margin(0, 0, 4))
				}
			})
		})
		if right != nil {
			ui.Row().Style(s.Gap(10), s.Align(s.Center), s.NoShrink(true)).Children(right)
		}
	})
	if len(fs) > 0 {
		cells := make([]figureCell, len(fs))
		for i, f := range fs {
			cells[i] = figureCell{figure: f}
		}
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
	return ui.Row().Key(key).Style(s.MinHeight(44), s.Padding(4, 8, 4, 14), s.Gap(10), s.Radius(radiusRow+2), s.Align(s.Center), s.Width(s.Fill), s.NoShrink(true), s.Background(s.Palette.
		Text.Alpha(0)), s.BorderWidth(1), s.BorderColor(s.Palette.
		Text.Alpha(0.2)), s.BorderStyle(s.Dashed)).Style(easeLook)
}

// captureFocus outlines a captureBox whose field has the focus.
func captureFocus(box, field ui.Element) {
	c := ui.Current()
	_ = field
	t := themeNow(c) // white, in the accent's line, while its field has the focus
	box.Style(s.FocusWithin(s.Background(cardColor(t)), s.BorderStyle(s.Solid), s.BorderWidth(1.5), s.BorderColor(t.Accent)))
}

// focusHalo outlines what is written in: a line in the accent, on white.
func focusHalo(el ui.Element, t *ui.Theme) ui.Element {
	return el.Style(s.BorderWidth(1.5), s.BorderColor(t.Accent)).Style(s.Shadow(s.BoxShadow{}))
}

// lifted is the edge of what floats over the page: a bar on the canvas, a
// popup, a sheet, a dialog. A line of 1 at its edge on its white, and no
// shadow (Incipit's, the user's choice, 0.108.20: flat and exact, the
// edge drawn rather than the depth). The line is inside the element, so
// that nothing moves.
func lifted(el ui.Element, t *ui.Theme) ui.Element {
	return el.Style(s.Shadow(s.BoxShadow{})).Style(s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: surfaceLine(t), Inset: true}))
}

// floated is the edge of what comes forward of the page while it is used,
// the bar open: lifted's, a little firmer, as it lies over what is read.
func floated(el ui.Element, t *ui.Theme) ui.Element {
	line := t.Text.Alpha(0.17)
	if t.Dark {
		line = s.RGBA(255, 255, 255, 0.18)
	}
	return el.Style(s.Shadow(s.BoxShadow{})).Style(s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: line, Inset: true}))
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
	t := themeNow(c)
	// A hairline round it, no fall of shadow (0.114). Given with the
	// rest, in one style: given after, the pill made anew (at each nudge
	// of the page it is in) faded it in from none, half a second of
	// frames every 2 s on 今天 at rest (TestLiveDotRests).
	line := s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: s.RGBA(0, 0, 0, 0.09)}
	if t.Dark {
		line.Color = s.RGBA(255, 255, 255, 0.08)
	}
	ui.Box().Key("pill").Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Radius(radius), s.ZIndex(-1), s.Background(pillColor(t)), s.Shadow(line), ui.Animate(&ui.Transition{Animation: springMove, Position: true, Size: true, Colors: true, Shadow: true, Match: pillMatch{group}})).PassThrough(true)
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
	return el.Style(s.Background(t.Text.Alpha(0.022))).Style(s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: t.Text.Alpha(0.09), Inset: true})).Style(easeLook)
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
	return el.Style(s.Background(cardColor(t))).Style(s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 0.5, Color: t.Text.Alpha(0.12)})).Style(easeLook)
}

// leaf is the white sheet the pages are on, in the gray window: round
// corners, and what is in it cut to them.
func leaf(key string) ui.Element {
	return ui.Column().Key(key).Style(s.Background(s.Palette.Background), s.Radius(radiusCard), s.Overflow(s.Clip))
}

// easeLook has an element's colors and shadows change smoothly, and no
// more: what is chosen, opened or turned on changes rather than switches.
// Under the pointer, hoverLook.
var easeLook = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: motionQuick, Ease: ui.CubicBezier(0, 0, 0.58, 1)}, Colors: true, Shadow: true})

// hoverLook has what is under the pointer light up at once, in
// motionHoverIn (after Incipit's, the user's choice, 0.108.20). 1.0 times
// a change of state one way only: the slower fade back of before is gone.
func hoverLook(el ui.Element) ui.Element { return el.Style(lookMotion) }

// lookMotion is hoverLook's, with a press's give (press).
var lookMotion = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: motionHoverIn, Ease: ui.CubicBezier(0, 0, 0.58, 1)}, Colors: true, Shadow: true, Pose: true})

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

// rowMotion is how a row of a list changes: its colors glide. It came
// in, went and moved before 1.0; made anew with the view at each change
// (bridge.go), a row would come in again at every click.
var rowMotion = easeLook

// press has an element give a little under the pointer, as a key does.
func press(el ui.Element, by float32) ui.Element {
	return el.Style(s.Pressed(s.Scale(by)), lookMotion)
}

// chosenCard marks the card chosen: the accent's line around it.
func chosenCard(el ui.Element, t *ui.Theme) ui.Element {
	return el.Style(s.Shadow(s.BoxShadow{})).Style(s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1.5, Color: t.Accent}))
}

// wallCard is a card of 收集's wall, which stands by itself on the page:
// white, told by a hairline inside its edge, darker under the pointer.
func wallCard(el ui.Element, t *ui.Theme) ui.Element {
	// On the dark leaf a white line reads louder than a black one on white.
	rest, hot := float32(0.1), float32(0.24)
	if t.Dark {
		rest, hot = 0.065, 0.16
	}
	el.Style(s.Background(cardColor(t)), s.Shadow(inLine(t.Text.Alpha(rest))), s.Hover(s.Shadow(inLine(t.Text.Alpha(hot)))))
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
	t := themeNow(c)
	return ui.Row().Key(key).Style(s.Height(30), s.Gap(8), s.Align(s.Center), s.Width(s.Fill), s.NoShrink(true)).Style(s.Padding(0, 4, 6)).Children(func() {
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
	t := themeNow(c)
	row := ui.Row().Key(key).Style(s.MinHeight(50), s.Padding(8, 6), s.Gap(12), s.Align(s.Center), s.Width(s.Fill), s.BorderColor(hairline(t)), s.Background(s.Palette.
		Text.Alpha(0)), s.BorderWidth(0, 0, 1, 0)).Style(rowMotion)
	row.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.035))), s.Pressed(s.Background(s.Palette.Text.Alpha(0.06))))
	return row
}

// textLink is a few words in the accent that go somewhere: no box, so
// that it ends where the part it heads ends.
func textLink(text, label string) ui.Element {
	l := ui.Box().Key("link:"+label).Style(s.Padding(0, 4), s.Cursor(s.CursorPointer), s.NoShrink(true)).Label(label)
	l.Style(s.TextColor(s.Palette.TextMuted), s.Hover(s.TextColor(s.Palette.Accent)))
	l.Children(func() { ui.Text(text).Style(s.FontSize(textSmall)).PassThrough(true) })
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
	b := ui.Row().Key("accent-link:"+label).Style(s.Height(28), s.Padding(0, 10), s.Gap(5), s.Radius(radiusPill), s.Align(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true), s.Background(s.Palette.
		Accent.Alpha(0))).Label(label).Tooltip(tip)
	hoverLook(b)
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
	keyFace(b, t, false)
	return press(hoverLook(b), 0.97)
}

// keyFace is the face of a key: under the pointer, pressed, or held hot
// (its menu open).
func keyFace(b ui.Element, t *ui.Theme, hot bool) {
	if hot {
		b.Style(s.Background(t.Accent.Alpha(0.07)), s.Shadow(inLine(t.Accent.Alpha(0.35))))
	} else {
		b.Style(s.Background(cardColor(t)), s.Shadow(inLine(t.Text.Alpha(0.13))))
	}
	b.Style(s.Hover(s.Background(t.Accent.Alpha(0.07)), s.Shadow(inLine(t.Accent.Alpha(0.35)))),
		s.Pressed(s.Background(t.Accent.Alpha(0.14)), s.Shadow(inLine(t.Accent.Alpha(0.45)))))
}

// inLine is a line of 1 inside an element's edge, in col.
func inLine(col s.Color) s.BoxShadow {
	return s.BoxShadow{Spread: 1, Color: col, Inset: true}
}

// dropButton is a key that opens a menu (the caller's Menu): its text
// and a mark that it opens.
func dropButton(k, text, label, tip string) ui.Element {
	c := ui.Current()
	t := themeNow(c)
	b := key(ui.Row().Key(k).Style(s.Height(keyHeight), s.Padding(0, 11, 0, 14), s.Gap(5), s.Radius(radiusPill), s.Align(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true)).Label(label).Tooltip(tip), t)
	b.Children(func() {
		ui.Text(text).Style(s.FontSize(textBody), s.MaxWidth(160), s.SingleLine(true)).PassThrough(true)
		chevron(s.Palette.TextMuted)
	})
	return b
}

// quietDrop is dropButton's quiet kind, among the quiet words of a task's
// details (propChip): the words muted, no box until pointed at.
func quietDrop(k, text, label, tip string) ui.Element {
	t := themeNow(ui.Current())
	b := ui.Row().Key(k).Style(s.Height(26), s.Padding(0, 7, 0, 9), s.Gap(4), s.Radius(radiusSmall), s.Align(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true), s.Background(s.Palette.Text.Alpha(0))).Label(label).Tooltip(tip)
	hoverLook(b)
	b.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.05))))
	b.Children(func() {
		ui.Text(text).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.MaxWidth(160), s.SingleLine(true)).PassThrough(true)
		chevron(faint(t))
	})
	return press(b, 0.96)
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
	in := textInputBase(value).Placeholder(placeholder).Style(s.FontSize(size), s.Padding(4, 6), s.Radius(radiusSmall), s.Width(s.Fill)).Label(label)

	if bold { // a name: heavy, and at a heading's size a little together
		in.Style(s.FontWeight(700))
		if size >= textHeadline {
			in.Style(s.LetterSpacing(-0.4))
		}
	}
	in.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.05))), s.Focused(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Accent.Alpha(0.6))))
	return in
}

// inlineArea is inlineInput's many-line kind.
func inlineArea(value *string, size float32, minLines, maxLines int, placeholder, label string) ui.Element {
	in := textAreaBase(value).Lines(minLines, maxLines).Placeholder(placeholder).Style(s.FontSize(size), s.Padding(8, 10), s.Radius(radiusRow), s.Width(s.Fill), s.LineHeight(1.5)).Label(label)

	in.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.05))), s.Focused(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Accent.Alpha(0.6))))
	return in
}

// propRow is a property of an inspector: its name on the left, its value.
func propRow(name string, fn func()) {
	// The name stands by the value's first line, should the value wrap.
	ui.Row().Key("prop:"+name).Style(s.Gap(8), s.Align(s.Start), s.Width(s.Fill)).Children(func() {
		// The name faint, the values quiet words close together (0.118.3).
		ui.Row().Style(s.Width(48), s.Height(28), s.NoShrink(true), s.Align(s.Center)).Children(func() {
			ui.Text(name).Style(s.FontSize(textCaption), s.LineHeight(1), s.TextColor(faint(themeNow(ui.Current()))))
		})
		ui.Row().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.MinHeight(28), s.Gap(2), s.Wrap(true), s.GapY(2), s.Align(s.Center)).Children(fn)
	})
}

// segmented is a choice among a few, all of them shown: as tabGroup, but
// as wide as the room it has, its parts equal; label names the choice
// before each part's name. It gives the part clicked, else the one chosen.
func segmented(key, label string, names []string, chosenPart int) int {
	c := ui.Current()
	t := themeNow(c)
	out := picked(key, chosenPart)
	well(ui.Row().Key(key).Style(s.Padding(2), s.Gap(2), s.Radius(radiusRow), s.Grow(1), s.Basis(0), s.MinWidth(0)), t).Children(func() {
		for i, name := range names {
			on := i == chosenPart
			b := ui.Box().Key("part:"+name).Style(s.Height(28), s.Radius(radiusSmall), s.Align(s.Center), s.Justify(s.Center), s.Grow(1), s.Basis(0), s.MinWidth(0), s.Cursor(s.CursorPointer), s.Background(s.Palette.
				Text.Alpha(0))).Label(label + " " + name)
			hoverLook(b)
			if !on {
				b.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.05))))
			}
			b.OnClick(func() { pick(key, i) })
			b.Children(func() {
				if on {
					slidePill(key, radiusSmall)
					b.Style(s.ZIndex(-1)) // under the others, which the pill slides behind
				}
				txt := ui.Text(name).Style(s.FontSize(textSmall), s.NoWrap(true)).PassThrough(true)
				if on {
					txt.Style(s.FontWeight(700))
				} else {
					txt.Style(s.TextColor(t.Text.MixOklab(t.TextMuted, 0.6)))
				}
			})
		}
	})
	return out
}

// picks are the parts chosen by a click, which the next making of the
// view returns from segmented or tabGroup, as a click was polled before
// 1.0: a caller sets what it chose the build after the click.
var picks = map[string]int{}

func pick(key string, i int) {
	defer wrote(inViews)
	picks[key] = i
	touch()
}

// picked is what was picked of key since the last build, once, else at.
func picked(key string, at int) int {
	defer wrote(inViews)
	if i, ok := picks[key]; ok {
		delete(picks, key)
		partAnew()() // what the caller sets now shows as its part is made again
		return i
	}
	return at
}

// chipButton is a small round button of a word, as a day to choose.
func chipButton(text, label, tip string) ui.Element {
	// Quiet, as the task's details' other choices (propChip).
	b := ui.Box().Key("chip:"+label).Style(s.Height(26), s.Padding(0, 9), s.Radius(radiusSmall), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true), s.Background(s.Palette.Text.Alpha(0))).Label(label).Tooltip(tip)
	hoverLook(b)
	press(b, 0.96)
	b.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.05))))
	b.Children(func() {
		ui.Text(text).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.NoWrap(true)).PassThrough(true)
	})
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
	b := ui.Box().Key("ghost:"+text).Style(s.Padding(5, 10), s.Radius(radiusPill), s.Cursor(s.CursorPointer), s.NoShrink(true), s.Background(s.Palette.
		Text.Alpha(0))).Label(text).Tooltip(tip)

	hoverLook(b)
	press(b, 0.96)
	// Its words quiet ink, the accent's only under the pointer (0.118.3:
	// thirty-five of them in the accent made blue words everywhere, the
	// color saying nothing).
	t := themeNow(ui.Current())
	b.Style(s.TextColor(t.Text.MixOklab(t.TextMuted, 0.5)), s.Hover(s.Background(s.Palette.Accent.Alpha(0.08)), s.TextColor(s.Palette.Accent)), s.Pressed(s.Background(s.Palette.Accent.Alpha(0.12))))
	b.Children(func() {
		ui.Text(text).Style(s.FontSize(textSmall)).PassThrough(true)
	})
	return b
}

// searchBox is a field of search as in a toolbar: a rounded, tinted box
// with a magnifier, outlined while focused.
func searchBox(key string, value *string, placeholder, label, tip string, width float32) ui.Element {
	c := ui.Current()
	t := themeNow(c)
	box := ui.Row().Key(key+"-box").Style(s.Height(keyHeight), s.Width(width), s.Shrink(1), s.MinWidth(80), s.Padding(0, 12), s.Gap(7), s.Radius(radiusPill), s.Align(s.Center), s.Background(cardColor(t)), s.BorderWidth(1), s.BorderColor(s.Palette.
		Text.Alpha(0.13)))
	hoverLook(box)
	var in ui.Element
	box.Children(func() {
		ui.Box().Style(s.Width(14), s.Height(14)).Style(s.NoShrink(true)).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, 13, iconSearch, s.Palette.TextMuted) })
		in = textInputBase(value).Placeholder(placeholder).Key(key).Label(label).Style(s.FontSize(textBody), s.Grow(1)).Tooltip(tip)
		box.Style(s.Hover(s.BorderColor(s.Palette.Text.Alpha(0.24))), s.FocusWithin(s.Background(cardColor(t)), s.BorderWidth(1.5), s.BorderColor(t.Accent)))
	})
	return in
}

// listRow is a row of a list that acts when clicked: text on the left, a
// soft highlight under the pointer, as the suggestions of Spotlight.
func listRow(ic icon, text string) ui.Element {
	b := ui.Row().Key("row:"+text).Style(s.Padding(8, 10), s.Gap(10), s.Radius(radiusRow), s.Align(s.Center), s.Width(s.Fill), s.Cursor(s.CursorPointer), s.Background(s.Palette.
		Text.Alpha(0))).Label(text)
	hoverLook(b)
	b.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.06))), s.Pressed(s.Background(s.Palette.Text.Alpha(0.1))))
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
	t := themeNow(c)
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
	t := themeNow(c)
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
	t := themeNow(c)
	b := ui.ButtonBase().Key("ink:"+text).Style(s.Height(keyHeight), s.Padding(0, 16), s.Radius(radiusPill), s.NoShrink(true)).Label(text).Disabled(!enabled)
	jewel(b, t, enabled)
	if enabled {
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
	t := themeNow(c)
	b := key(ui.Box().Key("soft:"+text).Style(s.Height(keyHeight), s.Padding(0, 14), s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true)).Label(text).Tooltip(tip), t)
	b.Children(func() { ui.Text(text).Style(s.FontSize(textSmall), s.NoWrap(true)).PassThrough(true) })
	return b
}

// quietTheme is the app's palette over the system's theme: a leaf near
// white, its trays and controls a shade of warm gray, white cards, a
// near-black ink, lines thin and warm; a violet-blue for what is chosen
// and for the AI, used sparingly. Color is kept for small things that
// mean something: a map's dot, a kind's pill.
// quietThemes gives the window c the app's light and dark themes, which
// it follows the system's appearance by (or the one chosen), and returns
// the one it has. They are set anew only as the ground changes: a theme
// set at each build starts its change at each, and the build again.
func quietThemes(c *ui.Context) *ui.Theme {
	if g, ok := themesSet[c]; !ok || g != groundKey {
		themesSet[c] = groundKey
		c.SetThemes(quietTheme(ui.LightTheme()), quietTheme(ui.DarkTheme()))
	}
	return themeNow(c)
}

var themesSet = map[*ui.Context]string{}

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
	t := themeNow(c)
	out := picked(key, chosenTab)
	well(ui.Row().Key(key).Style(s.Padding(2), s.Gap(2), s.Radius(radiusPill), s.NoShrink(true)), t).Children(func() {
		for i, name := range names {
			on := i == chosenTab
			b := ui.Box().Key("tab:"+name).Style(s.Height(28), s.Padding(0, 14), s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Background(s.Palette.
				Text.Alpha(0))).Label(name)

			hoverLook(b)
			if !on {
				b.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.05))))
			}
			b.OnClick(func() { pick(key, i) })
			b.Children(func() {
				if on {
					slidePill(key, radiusPill)
					b.Style(s.ZIndex(-1)) // under the others, which the pill slides behind
				}
				txt := ui.Text(name).Style(s.FontSize(textSmall)).PassThrough(true)
				if on {
					txt.Style(s.FontWeight(700))
				} else {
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
	b := ui.Box().Key("add:"+text).Style(s.Padding(5, 10), s.Radius(radiusPill), s.Cursor(s.CursorPointer), s.NoShrink(true), s.Background(s.Palette.
		Text.Alpha(0))).Label(text).Tooltip(tip)

	hoverLook(b)
	b.Style(s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.Text.Alpha(0.06)), s.TextColor(s.Palette.Text)), s.Pressed(s.Background(s.Palette.Text.Alpha(0.1)), s.TextColor(s.Palette.Text)))
	b.Children(func() { ui.Text(text).Style(s.FontSize(textSmall)).PassThrough(true) })
	return b
}

// emptyState says that a page or a list has nothing yet: an icon, a line,
// a word on what to do, and, when act builds one, the key that does it.
func emptyState(key, icon, title, sub string, act func()) {
	c := ui.Current()
	t := themeNow(c)
	ui.Column().Key("empty:"+key).Style(s.Padding(36, 20), s.Gap(6), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
		kubaiIconOf(icon, 44, false, true).Style(s.Margin(0, 0, 8)) // gray and smaller (0.116.2: 64, in color)
		ui.Text(title).Style(s.FontSize(textTitle), s.FontWeight(700), s.TextColor(ink2(t)))
		if sub != "" {
			ui.Text(sub).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.5), s.MaxWidth(420), s.TextAlign(s.Center))
		}
		if act != nil {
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
			ui.Box().Key(i).Style(s.Height(11), s.Width(s.Percent(w*100)), s.Radius(6), s.Background(shade))
		}
	})
}

// skeletonShapes stands for what is being read or written, in its own
// shape: body builds pale shapes of the shade given, where and as large
// as what will come, and they breathe together. What comes then takes
// their places, and nothing moves.
func skeletonShapes(key string, body func(shade s.Color)) ui.Element {
	col := ui.Column().Key("skeleton:"+key).Style(s.Gap(9), s.Padding(4, 0), s.Width(s.Fill)).Label("正在载入")
	if !motionOff { // they breathe together: the column's opacity, in a loop
		breath := ui.Loop(1800*time.Millisecond, ui.EaseInOut)
		col.Style(s.Opacity(func() float32 { return 1 - 0.55*float32(math.Sin(math.Pi*float64(breath.Get()))) }))
	}
	return col.Children(func() { body(s.Palette.Text.Alpha(0.08)) })
}

// emptyNote says, under a part's heading, that the part has nothing yet.
func emptyNote(text string) {
	ui.Text(text).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted)).Style(s.Margin(2, 10, 10))
}

// modal is a dialog over the dimmed window, as ui.Modal's, in the app's
// look: large round corners, lifted well over the page.
func modal(key string, open *bool, fn func()) {
	c := ui.Current()
	if narrowLayout && !smallModals[key] { // a page of its own on a phone (phonePage)
		phonePage(key, open, fn)
		return
	}
	t := themeNow(c)
	w, _ := winSize(c)
	ui.Dialog(bind(open), func(panel ui.Element) { // over the dimmed window, its edge drawn
		// As wide as what it holds asks (modalRoom), within the window:
		// MyGo 1.0's dialog is at most 560, and the settings ran past it.
		// No ring when it takes the keys (⌘? opens the shortcuts): its edge is
		// a hairline, as every window's.
		lifted(observed(panel.Key(key).FocusRing(false).Style(s.Radius(radiusCard+2), s.MaxWidth(max(w-40, 280)), ui.Animate(nil))), t)
		fn()
	})
}

// windowFlag is the flag a window is open by, for a window open while
// the app's state says so (the tour's step): the same from build to
// build, so that the window put away (Escape, a press beside it) is seen
// as the view is made anew, which it asks; set again once seen.
func windowFlag(key string) *bool {
	defer wrote(inViews)
	f := windowFlags[key]
	if f == nil {
		f = new(bool)
		*f = true
		windowFlags[key] = f
	}
	return f
}

var windowFlags = map[string]*bool{}

// smallModals are the windows that stay windows on a phone: a few lines
// and keys, which fit one there. The others are pages (phonePage).
var smallModals = map[string]bool{"tour": true, "apk-update": true, "merge": true, "sync-switch": true}

// modalRoom is how wide what a window holds is: at most most, 40 in from
// the window's sides; on a phone a page's width (phonePage). A width of the window less 80 left a page cut short of
// a phone's side (the user's screenshot of the search, 0.108.7).
func modalRoom(key string, most float32) float32 {
	c := ui.Current()
	w, _ := winSize(c)
	if narrowLayout && !smallModals[key] {
		return w - 2*pagePad()
	}
	// 40 in from the window's sides, as the dialog is (modal), less its
	// padding of 20: a phone's small window had 48 and ran 32 past it,
	// the update's key out of it (0.115.1, TestWindowHoldsWhatItShows).
	return min(most, w-80)
}

// textWindow is a window's name: one size for all (0.115.1; they were 16
// to 18, each its own).
const textWindow = 17

// modalHead is a window's head: its name, the keys of its own that act on
// the whole after it (keys, or nil), and its ✕ at the end (modalClose),
// none where open is nil: one that asks, and is answered by its keys.
func modalHead(title string, open *bool, keys func()) {
	ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
		ui.Text(title).Style(s.FontSize(textWindow), s.FontWeight(700), s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0))
		if keys != nil {
			keys()
		}
		if open != nil {
			modalClose(open)
		}
	})
}

// modalClose is a window's ✕ at its head's end: none on a phone, whose
// page has ‹ 返回 over it and the system's back.
func modalClose(open *bool) {
	if narrowLayout {
		return
	}
	iconButton(iconClose, "关闭", "关闭（Esc）", 28, true).OnClick(func() {
		defer wroteAt(open)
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
	defer wrote(inViews)
	c := ui.Current()
	t := themeNow(c)
	if narrowLayout && key != "clip-sheet" {
		// MyGo keeps a sheet's state by its flag's address: one flag a
		// sheet, open while it is built.
		open := sheetsOpen[key]
		if open == nil {
			open = new(bool)
			*open = true
			sheetsOpen[key] = open
		}
		if !*open {
			// Put away (back, a finger pulling it down): what it shows is
			// let go, and the flag set for the next it shows. Set before
			// it was read, it opened the sheet again at once (0.115).
			*open = true
			close()
			touch()
			return
		}
		mobile.Sheet(bind(open), mobile.SheetOptions{Detents: []float32{0.92}, Label: "详情"}, func() {
			// The focus a sheet moves into it lands on it, not on its first
			// field, which would bring the keyboard up over what is read.
			col := observed(ui.Column().Key(key).Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill)).Focusable().FocusRing(false))
			keepFocus(col, "sheet:"+key)
			col.Children(body)
		})
		return
	}
	if narrowLayout {
		ui.Column().Key(key).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.ZIndex(12), s.Background(cardColor(t))).Children(func() {
			sheetBackTo("收集", close) // a clip's: the one sheet that covers the page
			ui.Column().Key("body").Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill)).Children(body)
		})
		return
	}
	sw, over := sheetWidth(key, width)
	if over { // a small window: over the page's right, its edge drawn, the page left as it is
		floated(ui.Column().Key(key).Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Width(sw), s.ZIndex(12), s.Background(cardColor(t))), t).Children(body)
		return
	}
	ui.Column().Key(key).Style(s.Width(sw), s.NoShrink(true), s.Height(s.Fill), s.BorderColor(hairline(t)), s.BorderWidth(0, 0, 0, 1)).Children(body)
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
	w, _ := winSize(c)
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
	t := themeNow(c)
	return ui.Column().Key("field:"+title).Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
		partName(title).Style(s.Margin(0, 6))
		raise(ui.Column().Key("card").Style(s.Padding(16, 18), s.Gap(12), s.Radius(radiusCard), s.Width(s.Fill)), t).Children(body)
	})
}

// button is the system's button in the app's look: a pill.
func button(text string) ui.Element {
	c := ui.Current()
	b := ui.Button(text).Style(s.Radius(radiusPill), s.Padding(0, 14), s.MinHeight(30))
	keyFace(b, themeNow(c), false) // a key's face, as the app's own (0.114)
	if narrowLayout {              // a finger's: 36 high, as the phone's other keys
		b.Style(s.MinHeight(36))
	}
	return b
}

// rowsField is a part of the settings whose card holds rows (setRow),
// one under another with a thin line between (setLine); note, if any, is
// said small under the card.
func rowsField(title, note string, body func()) ui.Element {
	c := ui.Current()
	t := themeNow(c)
	col := ui.Column()
	if title != "" {
		// A field without a name is told by its place: the switch of the
		// sync has one a kind, and one key for them all was given twice
		// under one parent, which MyGo 1.0 warns of.
		col.Key("field:" + title)
	}
	return col.Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
		if title != "" {
			// A group's name: a part's, in the monospace (partName).
			partName(title).Style(s.Margin(0, 4))
		}
		// White with a hairline, as the cards of one kind on the leaf
		// (0.117.4's draft; a pale block before).
		ui.Column().Key("card").Style(s.Padding(0, 16), s.Radius(radiusCard), s.Width(s.Fill), s.Background(cardColor(t)), s.BorderWidth(1), s.BorderColor(hairline(t))).Children(body)
		if note != "" {
			ui.Text(note).Style(s.FontSize(textCaption), s.TextColor(faint(t)), s.LineHeight(1.5), s.Margin(0, 4))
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
	row := ui.Row().Key("row:"+title).Style(s.MinHeight(56), s.Padding(10, 0), s.Gap(16), s.Align(s.Center), s.Width(s.Fill))
	name := float32(0)
	if narrowLayout { // on a phone, what sets it goes under its name where it has no room beside it
		row.Style(s.Wrap(true))
		name = 150
	}
	row.Children(func() {
		ui.Column().Style(s.Gap(2), s.Grow(1), s.Shrink(1), s.Basis(name), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(s.FontSize(textBody)) // a row's name is read, not shouted: regular, its word under it muted
			switch {
			case wrong != "":
				ui.Text(wrong).Key("wrong").Style(s.FontSize(textSmall), s.TextColor(s.Palette.Danger), s.LineHeight(1.45))
			case sub != "":
				ui.Text(sub).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.45))
			}
		})
		if control != nil {
			keys := ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true))
			if narrowLayout { // a few to a line, as the screen holds them
				keys.Style(s.Wrap(true)).Style(s.GapY(8)).Style(s.Shrink(1)).Style(s.MinWidth(0), s.MaxWidth(s.Fill))
			}
			keys.Children(control)
		}
	})
}

// setLine is the thin line between two rows of a card of the settings.
func setLine() {
	c := ui.Current()
	ui.Box().Style(s.Height(1), s.Width(s.Fill), s.NoShrink(true), s.Background(hairline(themeNow(c))))
}

// area is a box to write several lines in, in the app's look: a pale
// shade of the page with round corners, white with the accent's line and
// halo while written in, as the one bar is.
func area(value *string) ui.Element {
	c := ui.Current()
	t := themeNow(c)
	in := textAreaBase(value).Style(s.Padding(10, 12), s.Radius(radiusRow+2), s.Width(s.Fill), s.LineHeight(1.5), s.FontSize(textBody), s.Background(cardColor(t)), s.BorderWidth(1), s.BorderColor(s.Palette.
		Text.Alpha(0.13)))
	hoverLook(in)
	in.Style(s.Hover(s.BorderColor(s.Palette.Text.Alpha(0.24))), s.Focused(s.Background(cardColor(t)), s.BorderWidth(1.5), s.BorderColor(t.Accent)))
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
	if !enabled {
		return b.Style(s.Background(t.Text.Alpha(0.14)))
	}
	return b.Style(s.Background(t.Accent), s.Hover(s.Background(t.AccentHover)), s.Pressed(s.Background(t.AccentPressed)))
}

// escRest is where the focus goes when Escape is pressed while a field of
// a pane is written in (app.escLeave): the field is left, and the next
// Escape puts the pane away. MyGo takes the focus off a field only by
// giving it to another thing.
func (a *app) escRest() {
	defer wrote(inPlace)
	rest := ui.Box().Key("esc-rest").Style(s.Width(0), s.Height(0)).Focusable().FocusRing(false).Label("详情")
	if a.escLeave {
		a.escLeave = false
		leaveField() // the field is not given the focus back as the view is made anew
		rest.AutoFocus()
	}
}
