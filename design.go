package main

import (
	"fmt"
	"time"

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
func pageColumn(c *ui.Context, key string, grow bool) ui.Element {
	// It starts at the left column's line, on every page: a page's name
	// stays where it is from a place to another, and the room left is on
	// the right, where what is chosen opens.
	col := ui.Column(c.Key(key)).FillWidth().MaxWidth(pageWidth+56).Padding(0, pagePad())
	if grow {
		return col.Grow(1).Basis(0).MinHeight(0)
	}
	return col.Shrink(0)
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
func ink2(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex("#C9CAD1")
	}
	return ui.Hex("#3F4148")
}

func faint(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex("#6C6F7A")
	}
	return ui.Hex("#9A9DA6")
}

// teal is the hue of the lens 来源 (lens.go), and of nothing else: calm,
// and none of the colors that mean something elsewhere (the accent for
// what acts, green for done, red for late).
func teal(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex("#4CC7D3")
	}
	return ui.Hex("#0E8F9C")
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
func figures(c *ui.Context, fs ...figure) ui.Element {
	t := c.Theme()
	return ui.Row(c.Key("figures")).Gap(18).Shrink(0).Children(func() {
		for _, f := range fs {
			ui.Row(c.Key(f.name)).Gap(5).AlignItems(ui.Center).Label(fmt.Sprintf("%d %s", f.n, f.name)).Children(func() {
				mono(ui.Text(c, fmt.Sprint(f.n)).FontSize(textSmall).FontWeight(700))
				ui.Text(c, f.name).FontSize(textSmall).TextColor(t.TextMuted).NoWrap()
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
func figureStrip(c *ui.Context, cells []figureCell, tail func()) ui.Element {
	t := c.Theme()
	strip := ui.Row(c.Key("figures")).FillWidth().Shrink(0).AlignItems(ui.Stretch).Radius(radiusRow+2).
		Border(1, t.Border).Clip()
	strip.Children(func() {
		for i, f := range cells {
			cell := ui.Row(c.Key(f.name)).Grow(1).Basis(0).MinWidth(0).Padding(8, 14).Gap(8).AlignItems(ui.End).
				Label(fmt.Sprintf("%d %s", f.n, f.name))
			if i < len(cells)-1 || tail != nil {
				cell.BorderWidth(0, 1, 0, 0).BorderColor(hairline(t))
			}
			if narrowLayout {
				cell.Padding(7, 10).Gap(5)
			}
			cell.Children(func() {
				col := t.Text
				switch {
				case f.tone == toneDone && f.n > 0:
					col = t.Success
				case f.tone == toneLate && f.n > 0:
					col = t.Danger
				}
				mono(ui.Text(c, fmt.Sprintf("%02d", f.n)).FontSize(19).FontWeight(600).TextColor(col).LineHeight(1.1).NoWrap())
				ui.Text(c, f.name).FontSize(textCaption).TextColor(t.TextMuted).Margin(0, 0, 2).SingleLine().Shrink(1).MinWidth(0)
			})
		}
		if tail != nil {
			ui.Row(c.Key("tail")).Shrink(0).AlignItems(ui.Center).Padding(0, 6).Children(tail)
		}
	})
	return strip
}

// meter is how far a thing is in steps, as many as there are, each a
// short bar, those done in done's green (今天's tasks under its figures).
// Past 24 it is one bar, filled to how far.
func meter(c *ui.Context, key string, done, all int) {
	t := c.Theme()
	if all == 0 {
		return
	}
	row := ui.Row(c.Key(key)).Height(4).Gap(3).FillWidth().Shrink(0).PassThrough()
	if all > 24 {
		row.Gap(0).Radius(2).Background(t.Text.Alpha(0.08)).Children(func() {
			ui.Box(c).WidthPercent(100 * float32(done) / float32(all)).FillHeight().Radius(2).Background(t.Success)
		})
		return
	}
	row.Children(func() {
		for i := range all {
			col := t.Text.Alpha(0.08)
			if i < done {
				col = t.Success
			}
			ui.Box(c).Grow(1).Basis(0).FillHeight().Radius(1).Background(col)
		}
	})
}

// monoFont is the system's monospace, for figures, dates, counts and the
// keys of the keyboard (0.114's look: a quiet tech, the user's choice).
const monoFont = "monospace"

// mono sets a text in the monospace, its digits of one width.
func mono(el ui.Element) ui.Element { return el.Font(monoFont).FontFeatures("tnum") }

// kbd is a key of the keyboard written on the page (⌘J, ⌘K): small, in
// the monospace, in a hairline box. Not on a phone, which has none.
func kbd(c *ui.Context, text string) {
	if onPhone {
		return
	}
	t := c.Theme()
	ui.Box(c.Key("kbd:"+text)).Padding(1, 5).Radius(4).Border(1, t.Border).Shrink(0).PassThrough().Children(func() {
		mono(ui.Text(c, text).FontSize(11).TextColor(t.TextMuted).NoWrap().PassThrough())
	})
}

// pageHead is a page's heading where it is told in figures: its name
// large, a word beside it, the figures under them, and at the end what
// right builds. 今天, 项目 and 收集 are headed so.
func pageHead(c *ui.Context, key, title, sub string, fs []figure, right func()) {
	pageHeadOver(c, key, title, sub, fs, right, false)
}

// pageHeadOver is pageHead, with what is at its right under its name when
// over is true, as on a phone: a page narrowed by what is chosen beside it
// in a small window, whose head would not shrink to it and pushed the
// details out of the window (收集 at 900 points with a clip chosen).
func pageHeadOver(c *ui.Context, key, title, sub string, fs []figure, right func(), over bool) {
	t := c.Theme()
	line := ui.Row
	if narrowLayout || over {
		line = ui.Column // on a phone, what is at its right goes under it
	}
	// What is at its right stands level with its name, and the strip of
	// figures is under them both, the page's width (0.114, as 今天's).
	head := line(c.Key(key)).Padding(14, 0, 10).Gap(12).AlignItems(ui.Center).Shrink(0).FillWidth().DragWindow()
	if narrowLayout { // under the row of keys at once, its parts one under another
		head.AlignItems(ui.Stretch).Padding(2, 0, 10).Gap(10)
	}
	if over && !narrowLayout {
		head.AlignItems(ui.Start).Gap(10)
	}
	head.Children(func() {
		name := ui.Column(c).Gap(6).Shrink(1).MinWidth(0)
		if !narrowLayout && !over {
			name.Grow(1).Basis(0)
		}
		name.Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.End).Children(func() {
				ui.Text(c, title).FontSize(26).FontWeight(700).LetterSpacing(-0.7).LineHeight(1.2).NoWrap()
				if sub != "" {
					ui.Text(c, sub).FontSize(textBody).TextColor(ink2(t)).Margin(0, 0, 4).SingleLine().Shrink(1).MinWidth(0)
				}
			})
		})
		if right != nil {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Shrink(0).Children(right)
		}
	})
	if len(fs) > 0 {
		cells := make([]figureCell, len(fs))
		for i, f := range fs {
			cells[i] = figureCell{figure: f}
		}
		figureStrip(c, cells, nil).Margin(0, 0, 12)
	}
}

// captureBox is the box of a line to write something down in, the same
// on 今天's lists and in 收集: a pale block, a plus before what the caller
// builds. The caller turns it white in the accent's line while its field
// has the focus (captureFocus).
func captureBox(c *ui.Context, key string) ui.Element {
	t := c.Theme()
	// A dashed line on the white, where a thing is yet to be written
	// (0.114's look); white with the accent's line while written in.
	return ui.Row(c.Key(key)).MinHeight(44).Padding(4, 8, 4, 14).Gap(10).Radius(radiusRow+2).AlignItems(ui.Center).FillWidth().Shrink(0).
		Background(t.Text.Alpha(0)).Border(1, t.Text.Alpha(0.2)).BorderStyle(ui.BorderDashed).Transition(easeLook)
}

// captureFocus outlines a captureBox whose field has the focus.
func captureFocus(c *ui.Context, box, field ui.Element) {
	if field.Focused() {
		focusHalo(box.Background(cardColor(c.Theme())).BorderStyle(ui.BorderSolid), c.Theme()) // white, in the accent's line
	}
}

// focusHalo outlines what is written in: a line in the accent, on white.
func focusHalo(el ui.Element, t *ui.Theme) ui.Element {
	return el.Border(1.5, t.Accent).NoShadow()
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
		line = ui.RGBA(255, 255, 255, 0.18)
	}
	return el.NoShadow().InsetShadow(0, 0, 0, 1, line)
}

// surfaceLine is the line round what floats: the ink at 13%, light on
// dark at 14%.
func surfaceLine(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.RGBA(255, 255, 255, 0.14)
	}
	return t.Text.Alpha(0.13)
}

// A pillMatch is the identity of the white pill of a group of tabs: the
// one of the tab chosen comes from where the last one was.
type pillMatch struct{ group string }

// slidePill is the white pill under the part chosen of a group (a
// segmented control, a row of tabs, the places' switch): built first in that
// part, it fills it, and slides there from the part chosen before.
func slidePill(c *ui.Context, group string, radius float32) {
	t := c.Theme()
	pill := ui.Box(c.Key("pill")).Absolute().Top(0).Left(0).Right(0).Bottom(0).Radius(radius).PassThrough().ZIndex(-1).
		Background(pillColor(t)).
		Transition(ui.ElementTransition{Animation: &springMove, Match: pillMatch{group}})
	if t.Dark {
		pill.Shadow(0, 0, 0, 1, ui.RGBA(255, 255, 255, 0.08))
	} else {
		pill.Shadow(0, 0, 0, 1, ui.RGBA(0, 0, 0, 0.09)) // a hairline round it, no fall of shadow (0.114)
	}
}

// pillColor is the fill of the pill chosen: white, or, dark, a gray over
// its track.
func pillColor(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex("#34363E")
	}
	return ui.Hex("#FFFFFF")
}

// ground is the window's own color, which the top row stands on and the
// leaf lies on.
func ground(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex("#0D0E11")
	}
	return ui.Hex(groundNow().ground)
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
	return el.Background(t.Text.Alpha(0.022)).InsetShadow(0, 0, 0, 1, t.Text.Alpha(0.09)).Transition(easeLook)
}

// blockFill is the fill of a block on the leaf: a card, a field, a track.
func blockFill(t *ui.Theme) ui.Color { return t.Text.Alpha(0.045) }

// restFill is the ground of a day of rest in the calendars (restDay): a
// week's column, a month's cell, a day of the small calendar. The block's
// fill at two thirds, of the ink, a little more of it in the dark;
// gray says rest there and nothing else.
func restFill(t *ui.Theme) ui.Color {
	if t.Dark {
		return t.Text.Alpha(0.04)
	}
	return t.Text.Alpha(0.03)
}

// todayFill is the breath down today's column of the hours: of the
// accent, as today's date is, the gray being the days of rest's.
func todayFill(t *ui.Theme) ui.Color { return t.Accent.Alpha(0.045) }

// paper gives an element the look of a card on a block (a task in a
// column of the board, of the week): white, with a hairline at its edge.
func paper(el ui.Element, t *ui.Theme) ui.Element {
	return el.Background(cardColor(t)).Shadow(0, 0, 0, 0.5, t.Text.Alpha(0.12)).Transition(easeLook)
}

// leaf is the white sheet the pages are on, in the gray window: round
// corners, and what is in it cut to them.
func leaf(c *ui.Context, key string) ui.Element {
	return ui.Column(c.Key(key)).Background(c.Theme().Background).Radius(radiusCard).Clip()
}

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

// rowMotion is how a row of a list comes, goes and makes room: it fades
// in from a little above, the others move to their places, and one gone
// fades out where it was.
var rowMotion = ui.ElementTransition{
	Animation: &springMove, Position: true, Colors: true,
	Enter: &ui.Motion{Y: -8, Scale: 0.98}, Exit: &ui.Motion{Scale: 0.97}, ExitDuration: motionQuick,
}

// press has an element give a little under the pointer, as a key does.
func press(el ui.Element, by float32) ui.Element {
	p := ui.Pose{Scale: 1}
	if el.Pressed() {
		p.Scale = by
	}
	return el.AnimatePose(p, springPress)
}

// chosenCard marks the card chosen: the accent's line around it.
func chosenCard(el ui.Element, t *ui.Theme) ui.Element {
	return el.NoShadow().Shadow(0, 0, 0, 1.5, t.Accent)
}

// wallCard is a card of 收集's wall, which stands by itself on the page:
// white, told by a hairline inside its edge, darker under the pointer.
func wallCard(el ui.Element, t *ui.Theme) ui.Element {
	// On the dark leaf a white line reads louder than a black one on white.
	rest, hot := float32(0.1), float32(0.24)
	if t.Dark {
		rest, hot = 0.065, 0.16
	}
	el.Background(cardColor(t)).InsetShadow(0, 0, 0, 1, t.Text.Alpha(rest))
	if el.Hovered() {
		el.InsetShadow(0, 0, 0, 1, t.Text.Alpha(hot))
	}
	return press(hoverLook(el), 0.992)
}

// tray is a part of a page: a soft ground with its heading on it
// (trayHead) and what it holds in a white card (listCard), as the columns
// of the board.
func tray(c *ui.Context, key string) ui.Element {
	return ui.Column(c.Key(key)).FillWidth()
}

// trayHead is a tray's heading: its title, a word on it, and at its end
// what right builds. It is as high on every tray, so that trays side by
// side start level.
func trayHead(c *ui.Context, key, title, sub string, right func()) ui.Element {
	t := c.Theme()
	return ui.Row(c.Key(key)).Height(30).Padding(0, 4, 6).Gap(8).AlignItems(ui.Center).FillWidth().Shrink(0).Children(func() {
		mono(ui.Text(c, title).FontSize(11.5).FontWeight(600).LetterSpacing(0.8).TextColor(t.Text.MixOklab(t.TextMuted, 0.45)).NoWrap())
		if sub != "" {
			ui.Text(c, sub).FontSize(textSmall).TextColor(t.TextMuted).Shrink(1).MinWidth(0).SingleLine()
		}
		ui.Spacer(c)
		if right != nil {
			right()
		}
	})
}

// listCard is a list of rows (listCardRow) on the leaf: no block around
// them, a thin line under each.
func listCard(c *ui.Context, key string) ui.Element {
	return ui.Column(c.Key(key)).FillWidth()
}

// listCardRow is a row of a list on the leaf: a thin line under it, a
// shade under the pointer.
func listCardRow(c *ui.Context, key string) ui.Element {
	t := c.Theme()
	row := ui.Row(c.Key(key)).MinHeight(50).Padding(8, 6).Gap(12).AlignItems(ui.Center).FillWidth().
		BorderWidth(0, 0, 1, 0).BorderColor(hairline(t)).Background(t.Text.Alpha(0)).Transition(rowMotion)
	switch {
	case row.Pressed():
		row.Background(t.Text.Alpha(0.06))
	case row.Hovered():
		row.Background(t.Text.Alpha(0.035))
	}
	return row
}

// textLink is a few words in the accent that go somewhere: no box, so
// that it ends where the part it heads ends.
func textLink(c *ui.Context, text, label string) ui.Element {
	t := c.Theme()
	l := ui.Box(c.Key("link:"+label)).Padding(0, 4).Cursor(ui.CursorPointer).Label(label).Shrink(0)
	col := t.TextMuted
	if l.Hovered() {
		col = t.Accent
	}
	l.Children(func() { ui.Text(c, text).FontSize(textSmall).TextColor(col).PassThrough() })
	return l
}

// fieldFace is the face of a field at rest (0.114): white, a hairline
// round it; darker under the pointer.
func fieldFace(el ui.Element, t *ui.Theme) ui.Element {
	el.Background(cardColor(t)).Border(1, t.Text.Alpha(0.13))
	if el.Hovered() {
		el.BorderColor(t.Text.Alpha(0.24))
	}
	return el
}

// accentLink is a few words in the accent, bold, with a chevron after
// them, that start something: 收工 at the end of 今天's figures (0.114).
func accentLink(c *ui.Context, text, label, tip string) ui.Element {
	t := c.Theme()
	b := ui.Row(c.Key("accent-link:"+label)).Height(28).Padding(0, 10).Gap(5).Radius(radiusPill).AlignItems(ui.Center).
		Cursor(ui.CursorPointer).Label(label).Tooltip(tip).Shrink(0).Background(t.Accent.Alpha(0))
	hoverLook(b)
	if b.Hovered() {
		b.Background(t.Accent.Alpha(0.08))
	}
	b.Children(func() {
		ui.Text(c, text).FontSize(textSmall).FontWeight(700).TextColor(t.Accent).NoWrap().PassThrough()
		glyph(c, iconForward, 10, t.Accent)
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
		b.Background(t.Accent.Alpha(0.14)).InsetShadow(0, 0, 0, 1, t.Accent.Alpha(0.45))
	case hot:
		b.Background(t.Accent.Alpha(0.07)).InsetShadow(0, 0, 0, 1, t.Accent.Alpha(0.35))
	default:
		b.Background(cardColor(t)).InsetShadow(0, 0, 0, 1, t.Text.Alpha(0.13))
	}
}

// dropButton is a key that opens a menu (the caller's Menu): its text
// and a mark that it opens.
func dropButton(c *ui.Context, k, text, label, tip string) ui.Element {
	t := c.Theme()
	b := key(ui.Row(c.Key(k)).Height(keyHeight).Padding(0, 11, 0, 14).Gap(5).Radius(radiusPill).AlignItems(ui.Center).Cursor(ui.CursorPointer).
		Label(label).Tooltip(tip).Shrink(0), t)
	b.Children(func() {
		ui.Text(c, text).FontSize(textBody).MaxWidth(160).SingleLine().PassThrough()
		chevron(c, t.TextMuted)
	})
	return b
}

// chevron is the mark that something opens a menu or a choice: a small
// angle drawn as a thin line, the same wherever it is. Never a letter
// (⌄, ▾), which sits low and is of another weight on each font.
func chevron(c *ui.Context, col ui.Color) ui.Element {
	return ui.Box(c).Size(10, 10).Shrink(0).PassThrough().Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2+0.5
		p.StrokePath(new(ui.Path).MoveTo(cx-3.5, cy-1.75).LineTo(cx, cy+1.75).LineTo(cx+3.5, cy-1.75), 1.3, col)
	})
}

// hairline is the color of the thin lines between parts.
func hairline(t *ui.Theme) ui.Color { return t.Border.Alpha(0.75) }

// sectionHeader is the small heading of a part of a panel.
func sectionHeader(c *ui.Context, text string) ui.Element {
	return partName(c, text)
}

// partName is the small name of a part: in the monospace, spaced, muted
// (0.114's look; the heads of the left column, of a list's groups, of a
// field of the settings).
func partName(c *ui.Context, text string) ui.Element {
	return mono(ui.Text(c, text).FontSize(11).FontWeight(600).LetterSpacing(0.8).TextColor(c.Theme().TextMuted))
}

// inlineInput is a line of text edited in place: no box until hovered or
// focused, as titles in Notes and Things.
func inlineInput(c *ui.Context, value *string, size float32, bold bool, placeholder, label string) ui.Element {
	t := c.Theme()
	in := ui.TextInputBase(c, value).FontSize(size).Placeholder(placeholder).Label(label).
		Padding(4, 6).Radius(radiusSmall).FillWidth()
	if bold { // a name: heavy, and at a heading's size a little together
		in.FontWeight(700)
		if size >= textHeadline {
			in.LetterSpacing(-0.4)
		}
	}
	switch {
	case in.Focused():
		in.Background(t.Background).Border(1, t.Accent.Alpha(0.6))
	case in.Hovered():
		in.Background(t.Text.Alpha(0.05))
	}
	return in
}

// inlineArea is inlineInput's many-line kind.
func inlineArea(c *ui.Context, value *string, size float32, minLines, maxLines int, placeholder, label string) ui.Element {
	t := c.Theme()
	in := ui.TextAreaBase(c, value).FontSize(size).Lines(minLines, maxLines).Placeholder(placeholder).Label(label).
		Padding(8, 10).Radius(radiusRow).FillWidth().LineHeight(1.5)
	switch {
	case in.Focused():
		in.Background(t.Background).Border(1, t.Accent.Alpha(0.6))
	case in.Hovered():
		in.Background(t.Text.Alpha(0.05))
	}
	return in
}

// propRow is a property of an inspector: its name on the left, its value.
func propRow(c *ui.Context, name string, fn func()) {
	t := c.Theme()
	// The name stands by the value's first line, should the value wrap.
	ui.Row(c.Key("prop:" + name)).Gap(8).AlignItems(ui.Start).FillWidth().Children(func() {
		ui.Row(c).Width(44).Height(30).Shrink(0).AlignItems(ui.Center).Children(func() {
			ui.Text(c, name).FontSize(textSmall).TextColor(t.TextMuted)
		})
		ui.Row(c).Grow(1).Shrink(1).MinWidth(0).MinHeight(30).Gap(6).Wrap().GapY(6).AlignItems(ui.Center).Children(fn)
	})
}

// segmented is a choice among a few, all of them shown: as tabGroup, but
// as wide as the room it has, its parts equal; label names the choice
// before each part's name. It gives the part clicked, else the one chosen.
func segmented(c *ui.Context, key, label string, names []string, chosenPart int) int {
	t := c.Theme()
	out := chosenPart
	well(ui.Row(c.Key(key)).Padding(2).Gap(2).Radius(radiusRow).Grow(1).Basis(0).MinWidth(0), t).Children(func() {
		for i, name := range names {
			on := i == chosenPart
			b := ui.Box(c.Key("part:" + name)).Height(28).Radius(radiusSmall).Center().Grow(1).Basis(0).MinWidth(0).Cursor(ui.CursorPointer).
				Label(label + " " + name).Background(t.Text.Alpha(0))
			hoverLook(b)
			if !on && b.Hovered() {
				b.Background(t.Text.Alpha(0.05))
			}
			if b.Clicked() {
				out = i
			}
			b.Children(func() {
				if on {
					slidePill(c, key, radiusSmall)
					b.ZIndex(-1) // under the others, which the pill slides behind
				}
				txt := ui.Text(c, name).FontSize(textSmall).NoWrap().PassThrough()
				if on {
					txt.FontWeight(700)
				} else {
					txt.TextColor(t.Text.MixOklab(t.TextMuted, 0.6))
				}
			})
		}
	})
	return out
}

// chipButton is a small round button of a word, as a day to choose.
func chipButton(c *ui.Context, text, label, tip string) ui.Element {
	t := c.Theme()
	b := ui.Box(c.Key("chip:"+label)).Height(28).Padding(0, 12).Radius(radiusPill).Center().Cursor(ui.CursorPointer).
		Label(label).Tooltip(tip).Shrink(0)
	hoverLook(b)
	press(b, 0.96)
	keyFace(b, t, b.Hovered(), b.Pressed())
	b.Children(func() { ui.Text(c, text).FontSize(textSmall).NoWrap().PassThrough() })
	return b
}

// dateProp is the row of a day that may not be set: the day to change
// and to clear (dateField, the app's small calendar), or, with none, a
// few days near to choose from.
func (a *app) dateProp(c *ui.Context, name, label string, date *time.Time, now time.Time, set func(*time.Time)) {
	propRow(c, name, func() {
		if date == nil {
			day := today(now)
			for _, q := range []struct {
				label string
				d     time.Time
			}{{"今天", day}, {"明天", day.AddDate(0, 0, 1)}, {"下周一", weekStart(day).AddDate(0, 0, 7)}} {
				if chipButton(c, q.label, label+" "+q.label, label+"定在"+q.label+"，之后可以再改").Clicked() {
					d := q.d
					set(&d)
				}
			}
			return
		}
		d := *date
		if a.dateField(c, "date:"+label, label, &d) {
			d = today(d)
			set(&d)
		}
		if iconButton(c, iconClose, "清除"+label, "清除"+label, 24, true).Clicked() {
			set(nil)
		}
	})
}

// ghostButton is a button of text with no box until hovered.
func ghostButton(c *ui.Context, text, tip string) ui.Element {
	t := c.Theme()
	b := ui.Box(c.Key("ghost:"+text)).Padding(5, 10).Radius(radiusPill).Cursor(ui.CursorPointer).Label(text).Tooltip(tip).Shrink(0).
		Background(t.Text.Alpha(0))
	hoverLook(b)
	press(b, 0.96)
	switch {
	case b.Pressed():
		b.Background(t.Text.Alpha(0.1))
	case b.Hovered():
		b.Background(t.Text.Alpha(0.06))
	}
	b.Children(func() { ui.Text(c, text).FontSize(textSmall).TextColor(t.Accent).PassThrough() })
	return b
}

// searchBox is a field of search as in a toolbar: a rounded, tinted box
// with a magnifier, outlined while focused.
func searchBox(c *ui.Context, key string, value *string, placeholder, label, tip string, width float32) ui.Element {
	t := c.Theme()
	box := ui.Row(c.Key(key+"-box")).Height(keyHeight).Width(width).Shrink(1).MinWidth(80).Padding(0, 12).Gap(7).Radius(radiusPill).
		AlignItems(ui.Center).Background(cardColor(t)).Border(1, t.Text.Alpha(0.13))
	hoverLook(box)
	var in ui.Element
	box.Children(func() {
		ui.Box(c).Size(14, 14).Shrink(0).PassThrough().Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, 13, iconSearch, t.TextMuted) })
		in = ui.TextInputBase(c.Key(key), value).Placeholder(placeholder).Label(label).FontSize(textBody).Grow(1).Tooltip(tip)
		switch {
		case in.Focused():
			focusHalo(box.Background(cardColor(t)), t)
		case box.Hovered():
			box.BorderColor(t.Text.Alpha(0.24))
		}
	})
	return in
}

// listRow is a row of a list that acts when clicked: text on the left, a
// soft highlight under the pointer, as the suggestions of Spotlight.
func listRow(c *ui.Context, ic icon, text string) ui.Element {
	t := c.Theme()
	b := ui.Row(c.Key("row:"+text)).Padding(8, 10).Gap(10).Radius(radiusRow).AlignItems(ui.Center).FillWidth().
		Cursor(ui.CursorPointer).Label(text).Background(t.Text.Alpha(0))
	hoverLook(b)
	switch {
	case b.Pressed():
		b.Background(t.Text.Alpha(0.1))
	case b.Hovered():
		b.Background(t.Text.Alpha(0.06))
	}
	b.Children(func() {
		ui.Box(c).Size(16, 16).Shrink(0).PassThrough().Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, 14, ic, t.Accent) })
		ui.Text(c, text).FontSize(textBody).Grow(1).PassThrough()
	})
	return b
}

// pill is a small rounded label, as a kind or a category.
func pill(c *ui.Context, text string, bg, fg ui.Color) ui.Element {
	return ui.Box(c.Key("pill:"+text)).Padding(2, 7).Radius(4).Background(bg).Shrink(0).Children(func() {
		ui.Text(c, text).FontSize(textCaption).TextColor(fg).NoWrap()
	})
}

// chosen is the fill of the row chosen in a list: a breath of the accent
// (0.114's look, after the draft the user chose; a neutral gray before).
func chosen(t *ui.Theme) ui.Color {
	if t.Dark {
		return t.Accent.Alpha(0.16)
	}
	return t.Accent.Alpha(0.075)
}

// chosenLine is the hairline round a row chosen, of the accent.
func chosenLine(t *ui.Theme) ui.Color { return t.Accent.Alpha(0.35) }

// section is a part of a panel or a detail: a quiet heading, an icon and a
// title in the muted text, with what right builds at its end, then body,
// under a hairline rather than in a card.
func section(c *ui.Context, ic icon, title string, right func(), body func()) {
	t := c.Theme()
	ui.Column(c.Key("section:"+title)).Padding(14, 0, 4).Gap(10).FillWidth().
		BorderWidth(1, 0, 0, 0).BorderColor(hairline(t)).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).MinHeight(20).Children(func() {
			glyph(c, ic, 13, t.TextMuted)
			partName(c, title).Grow(1)
			if right != nil {
				right()
			}
		})
		body()
	})
}

// accentButton is the one key of a part that acts: in the ink, its text
// in the page's color. The accent is kept for what is chosen.
func accentButton(c *ui.Context, text, tip string) ui.Element {
	t := c.Theme()
	b := ui.Box(c.Key("accent:"+text)).Height(keyHeight).Padding(0, 16).Radius(radiusPill).Center().
		Cursor(ui.CursorPointer).Label(text).Tooltip(tip).Shrink(0)
	jewel(b, t, true)
	b.Children(func() {
		ui.Text(c, text).FontSize(textSmall).FontWeight(700).TextColor(t.AccentText).NoWrap().PassThrough()
	})
	return press(hoverLook(b), 0.97)
}

// inkButton is the key that acts, where the system's would be a button
// in the accent: in the ink, taking the keyboard as a button does, dimmed
// and deaf when not enabled.
func inkButton(c *ui.Context, text string, enabled bool) ui.Element {
	t := c.Theme()
	b := ui.ButtonBase(c.Key("ink:"+text)).Height(keyHeight).Padding(0, 16).Radius(radiusPill).Label(text).Shrink(0).Disabled(!enabled)
	jewel(b, t, enabled)
	if enabled {
		b.Cursor(ui.CursorPointer)
	}
	b.Children(func() {
		ui.Text(c, text).FontSize(textSmall).FontWeight(700).TextColor(t.AccentText).NoWrap().PassThrough()
	})
	return press(hoverLook(b), 0.97)
}

// softButton is a key of a word, for what is beside the one that acts.
func softButton(c *ui.Context, text, tip string) ui.Element {
	t := c.Theme()
	b := key(ui.Box(c.Key("soft:"+text)).Height(keyHeight).Padding(0, 14).Radius(radiusPill).Center().
		Cursor(ui.CursorPointer).Label(text).Tooltip(tip).Shrink(0), t)
	b.Children(func() { ui.Text(c, text).FontSize(textSmall).NoWrap().PassThrough() })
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
		t.Background, t.Surface = ui.Hex("#17181C"), ui.Hex("#212228")
		t.SurfaceHover, t.SurfacePressed = ui.Hex("#2C2E35"), ui.Hex("#383A42")
		t.Border = ui.Hex("#2F3139")
		t.Text, t.TextMuted = ui.Hex("#ECEDF1"), ui.Hex("#9195A1")
		t.Accent, t.AccentHover, t.AccentPressed = ui.Hex("#7D89FF"), ui.Hex("#909AFF"), ui.Hex("#6A76F0")
		t.Danger = ui.Hex("#FF6B6B")
	} else {
		g := groundNow()
		// MyGo's own fields, selects and steppers are drawn on Surface
		// within Border: white within a hairline, as the app's (fieldFace).
		t.Background, t.Surface = ui.Hex(g.leaf), ui.Hex("#FFFFFF")
		t.SurfaceHover, t.SurfacePressed = ui.Hex("#EEEFF3"), ui.Hex("#E3E5EA")
		t.Border = ui.Hex("#DFE1E6")
		t.Text, t.TextMuted = ui.Hex("#15161A"), ui.Hex("#6B6E78")
		t.Accent, t.AccentHover, t.AccentPressed = ui.Hex("#4C5BF5"), ui.Hex("#3E4CE6"), ui.Hex("#3240CC")
		t.Danger = ui.Hex("#D93F45")
	}
	t.AccentText = ui.Hex("#FFFFFF")
	// Scroll bars are thin and faint until the pointer is on them.
	t.ScrollbarStyle = ui.ScrollbarStyle{ThumbWidth: 4, TrackWidth: 10, Thumb: t.Text.Alpha(0.13), Hover: t.Text.Alpha(0.3), Active: t.Text.Alpha(0.4)}
	t.Success = ui.Hex("#30A46C")
	t.Radius = 8
	t.Selection = t.Accent.Alpha(0.22)
	t.Focus = t.Accent.Alpha(0.45)
	return &t
}

// cardColor is the fill of a card: white, or, dark, lighter than the
// tray it is in.
func cardColor(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.Hex("#17181C")
	}
	return ui.Hex("#FFFFFF")
}

// mapPalette are the colors maps take: coral, amber, green, blue, purple
// and rose, as bright as each other.
var mapPalette = []string{"#E8684A", "#E8A13A", "#3DAA7D", "#3B8FE0", "#8B6FE0", "#D95C8C"}

// tinted is a color as a light fill and as a deep ink to write on it: a
// chip of the color that reads.
func tinted(t *ui.Theme, col ui.Color) (bg, ink ui.Color) {
	if t.Dark {
		return col.Alpha(0.22), col.MixOklab(t.Text, 0.45)
	}
	return col.Alpha(0.14), col.MixOklab(t.Text, 0.5)
}

// tabGroup is a few tabs in a gray box, the one chosen raised on white,
// as a segmented control; it gives the one clicked, else the one chosen.
func tabGroup(c *ui.Context, key string, names []string, chosenTab int) int {
	t := c.Theme()
	out := chosenTab
	well(ui.Row(c.Key(key)).Padding(2).Gap(2).Radius(radiusPill).Shrink(0), t).Children(func() {
		for i, name := range names {
			on := i == chosenTab
			b := ui.Box(c.Key("tab:"+name)).Height(28).Padding(0, 14).Radius(radiusPill).Center().Cursor(ui.CursorPointer).Label(name).
				Background(t.Text.Alpha(0))
			hoverLook(b)
			if !on && b.Hovered() {
				b.Background(t.Text.Alpha(0.05))
			}
			if b.Clicked() {
				out = i
			}
			b.Children(func() {
				if on {
					slidePill(c, key, radiusPill)
					b.ZIndex(-1) // under the others, which the pill slides behind
				}
				txt := ui.Text(c, name).FontSize(textSmall).PassThrough()
				if on {
					txt.FontWeight(700)
				} else {
					txt.TextColor(t.Text.MixOklab(t.TextMuted, 0.6))
				}
			})
		}
	})
	return out
}

// addButton is a button that adds a part to a page: as ghostButton, in
// the muted text, for a row of them is not what the page is about.
func addButton(c *ui.Context, text, tip string) ui.Element {
	t := c.Theme()
	b := ui.Box(c.Key("add:"+text)).Padding(5, 10).Radius(radiusPill).Cursor(ui.CursorPointer).Label(text).Tooltip(tip).Shrink(0).
		Background(t.Text.Alpha(0))
	hoverLook(b)
	col := t.TextMuted
	switch {
	case b.Pressed():
		b.Background(t.Text.Alpha(0.1))
		col = t.Text
	case b.Hovered():
		b.Background(t.Text.Alpha(0.06))
		col = t.Text
	}
	b.Children(func() { ui.Text(c, text).FontSize(textSmall).TextColor(col).PassThrough() })
	return b
}

// emptyState says that a page or a list has nothing yet: an icon, a line,
// a word on what to do, and, when act builds one, the key that does it.
func emptyState(c *ui.Context, key, icon, title, sub string, act func()) {
	t := c.Theme()
	ui.Column(c.Key("empty:"+key)).Padding(36, 20).Gap(6).AlignItems(ui.Center).FillWidth().
		Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{Y: 12}}).Children(func() {
		kubaiIcon(c, icon, 64, false).Margin(0, 0, 6)
		ui.Text(c, title).FontSize(textTitle).FontWeight(700).TextColor(ink2(t))
		if sub != "" {
			ui.Text(c, sub).FontSize(textSmall).TextColor(t.TextMuted).LineHeight(1.5).MaxWidth(420).Wrap().TextAlign(ui.Center)
		}
		if act != nil {
			ui.Box(c).Margin(10, 0, 0).Children(act)
		}
	})
}

// motionOff is set while nothing animates (the tests): what pulses is still.
var motionOff bool

// skeleton stands for lines being read or written by the AI: pale bars
// of the widths given (a part of the room each), which breathe.
func skeleton(c *ui.Context, key string, widths ...float32) {
	skeletonShapes(c, key, func(shade ui.Color) {
		for i, w := range widths {
			ui.Box(c.Key(i)).Height(11).WidthPercent(w * 100).Radius(6).Background(shade)
		}
	})
}

// skeletonShapes stands for what is being read or written, in its own
// shape: body builds pale shapes of the shade given, where and as large
// as what will come, and they breathe together. What comes then takes
// their places, and nothing moves.
func skeletonShapes(c *ui.Context, key string, body func(shade ui.Color)) ui.Element {
	t := c.Theme()
	col := ui.Column(c.Key("skeleton:"+key)).Gap(9).Padding(4, 0).FillWidth().Label("正在载入")
	lit := float32(1)
	if !motionOff {
		const beat = 900 * time.Millisecond
		now := time.Now()
		if (now.UnixMilli()/beat.Milliseconds())%2 == 1 {
			lit = 0.45
		}
		c.After(beat - time.Duration(now.UnixNano())%beat)
		lit = col.AnimateTo("breath", lit, ui.Animation{Duration: beat, NonMotion: true})
	}
	return col.Children(func() { body(t.Text.Alpha(0.08 * lit)) })
}

// emptyNote says, under a part's heading, that the part has nothing yet.
func emptyNote(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(textSmall).TextColor(c.Theme().TextMuted).Margin(2, 10, 10)
}

// modal is a dialog over the dimmed window, as ui.Modal's, in the app's
// look: large round corners, lifted well over the page.
func modal(c *ui.Context, key string, open *bool, fn func()) ui.Element {
	if narrowLayout && !smallModals[key] { // a page of its own on a phone (phonePage)
		return phonePage(c, key, open, fn)
	}
	t := c.Theme()
	return lifted(ui.Modal(c.Key(key), open, fn).Radius(radiusCard+2), t) // over the dimmed window, its edge drawn
}

// smallModals are the windows that stay windows on a phone: a few lines
// and keys, which fit one there. The others are pages (phonePage).
var smallModals = map[string]bool{"tour": true, "apk-update": true, "merge": true}

// modalRoom is how wide what a window holds is: at most most, 40 in from
// the window's sides; on a phone a page's width (phonePage), or a small
// window's 24 in. A width of the window less 80 left a page cut short of
// a phone's side (the user's screenshot of the search, 0.108.7).
func modalRoom(c *ui.Context, key string, most float32) float32 {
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
func modalClose(c *ui.Context, open *bool) {
	if narrowLayout {
		return
	}
	if iconButton(c, iconClose, "关闭", "关闭（Esc）", 28, true).Clicked() {
		*open = false
	}
}

// sheetsOpen are the phone's sheets' flags, by the sheet (sheet).
var sheetsOpen = map[string]*bool{}

// sheet is what is chosen, in a column at the leaf's right, a thin line
// between it and the page: the page beside it stays as it is, so that
// another row chosen shows in the same column. On a phone it rises from
// the window's foot over the page (mobile.Sheet), a finger pulling it
// down and away, which close takes; a clip, which is read at length,
// covers the page instead, under the way back to 收集 (phone.go).
func sheet(c *ui.Context, key string, width float32, close func(), body func()) {
	t := c.Theme()
	if narrowLayout && key != "clip-sheet" {
		// MyGo keeps a sheet's state by its flag's address: one flag a
		// sheet, open while it is built.
		open := sheetsOpen[key]
		if open == nil {
			open = new(bool)
			sheetsOpen[key] = open
		}
		*open = true
		mobile.Sheet(c, open, mobile.SheetOptions{Detents: []float32{0.92}, Label: "详情"}, func() {
			// The focus a sheet moves into it lands on it, not on its first
			// field, which would bring the keyboard up over what is read.
			ui.Column(c.Key(key)).Grow(1).Basis(0).MinHeight(0).FillWidth().Focusable().FocusRing(false).Children(body)
		})
		if !*open {
			close()
		}
		return
	}
	if narrowLayout {
		ui.Column(c.Key(key)).Absolute().Left(0).Top(0).Right(0).Bottom(0).ZIndex(12).Background(cardColor(t)).
			Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{X: 24}}).Children(func() {
			sheetBackTo(c, "收集", close) // a clip's: the one sheet that covers the page
			ui.Column(c.Key("body")).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(body)
		})
		return
	}
	sw, over := sheetWidth(c, key, width)
	if over { // a small window: over the page's right, its edge drawn, the page left as it is
		floated(ui.Column(c.Key(key)).Absolute().Top(0).Right(0).Bottom(0).Width(sw).ZIndex(12).Background(cardColor(t)), t).
			Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{X: 24}}).Children(body)
		return
	}
	ui.Column(c.Key(key)).Width(sw).Shrink(0).FillHeight().BorderWidth(0, 0, 0, 1).BorderColor(hairline(t)).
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
func sheetWidth(c *ui.Context, key string, width float32) (float32, bool) {
	w, _ := c.Size()
	if sw := min(width, w*0.4); w-12-sideBeside-sw >= pageLeast(key) {
		return sw, false
	}
	return min(width, w-12-sideBeside-40), true
}

// sheetTakes is the room a sheet of most width takes from the page
// beside it: none when it lies over the page.
func sheetTakes(c *ui.Context, key string, width float32) float32 {
	if sw, over := sheetWidth(c, key, width); !over {
		return sw
	}
	return 0
}

// field is a part of the settings: its name, small, over a white card
// that holds what body builds.
func field(c *ui.Context, title string, body func()) ui.Element {
	t := c.Theme()
	return ui.Column(c.Key("field:" + title)).Gap(8).FillWidth().Children(func() {
		partName(c, title).Margin(0, 6)
		raise(ui.Column(c.Key("card")).Padding(16, 18).Gap(12).Radius(radiusCard).FillWidth(), t).Children(body)
	})
}

// button is the system's button in the app's look: a pill.
func button(c *ui.Context, text string) ui.Element {
	b := ui.Button(c, text).Radius(radiusPill).Padding(0, 14).MinHeight(30)
	keyFace(b, c.Theme(), b.Hovered(), b.Pressed()) // a key's face, as the app's own (0.114)
	if narrowLayout {                               // a finger's: 36 high, as the phone's other keys
		b.MinHeight(36)
	}
	return b
}

// rowsField is a part of the settings whose card holds rows (setRow),
// one under another with a thin line between (setLine); note, if any, is
// said small under the card.
func rowsField(c *ui.Context, title, note string, body func()) ui.Element {
	t := c.Theme()
	return ui.Column(c.Key("field:" + title)).Gap(8).FillWidth().Children(func() {
		if title != "" {
			// A group's name, small and quiet, as a list's groups are named.
			ui.Text(c, title).FontSize(textCaption).FontWeight(700).LetterSpacing(0.3).TextColor(t.TextMuted).Margin(0, 6)
		}
		raise(ui.Column(c.Key("card")).Padding(4, 18).Radius(radiusCard).FillWidth(), t).Children(body)
		if note != "" {
			ui.Text(c, note).FontSize(textCaption).TextColor(t.TextMuted).LineHeight(1.5).Wrap().Margin(0, 8)
		}
	})
}

// setRow is a row of the settings: what it is, a word on it under its
// name, and at its end what sets it.
func setRow(c *ui.Context, title, sub string, control func()) {
	setRowSays(c, title, sub, "", control)
}

// setRowSays is setRow with what is wrong with what was written in it,
// said under its name as it is written (wrong == "" for nothing).
func setRowSays(c *ui.Context, title, sub, wrong string, control func()) {
	t := c.Theme()
	row := ui.Row(c.Key("row:"+title)).MinHeight(52).Padding(10, 0).Gap(16).AlignItems(ui.Center).FillWidth()
	name := float32(0)
	if narrowLayout { // on a phone, what sets it goes under its name where it has no room beside it
		row.Wrap()
		name = 150
	}
	row.Children(func() {
		ui.Column(c).Gap(2).Grow(1).Shrink(1).Basis(name).MinWidth(0).Children(func() {
			ui.Text(c, title).FontSize(textBody) // a row's name is read, not shouted: regular, its word under it muted
			switch {
			case wrong != "":
				ui.Text(c.Key("wrong"), wrong).FontSize(textSmall).TextColor(t.Danger).LineHeight(1.45).Wrap().
					Transition(ui.ElementTransition{Duration: motionQuick, Ease: easeDetent, Enter: &ui.Motion{Y: -4}})
			case sub != "":
				ui.Text(c, sub).FontSize(textSmall).TextColor(t.TextMuted).LineHeight(1.45).Wrap()
			}
		})
		if control != nil {
			keys := ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(0)
			if narrowLayout { // a few to a line, as the screen holds them
				keys.Wrap().GapY(8).Shrink(1).MinWidth(0)
			}
			keys.Children(control)
		}
	})
}

// setLine is the thin line between two rows of a card of the settings.
func setLine(c *ui.Context) {
	ui.Box(c).Height(1).FillWidth().Shrink(0).Background(hairline(c.Theme()))
}

// area is a box to write several lines in, in the app's look: a pale
// shade of the page with round corners, white with the accent's line and
// halo while written in, as the one bar is.
func area(c *ui.Context, value *string) ui.Element {
	t := c.Theme()
	in := ui.TextAreaBase(c, value).Padding(10, 12).Radius(radiusRow+2).FillWidth().LineHeight(1.5).FontSize(textBody).
		Background(cardColor(t)).Border(1, t.Text.Alpha(0.13))
	hoverLook(in)
	switch {
	case in.Focused():
		focusHalo(in.Background(cardColor(t)), t)
	case in.Hovered():
		in.BorderColor(t.Text.Alpha(0.24))
	}
	return in
}

// well is a track (of tabs, of a segmented control): a pale block, which
// the white pill chosen stands on.
func well(el ui.Element, t *ui.Theme) ui.Element {
	return el.Background(t.Text.Alpha(0.055))
}

// jewel is the key that acts: the accent, flat; a shade deeper under the
// pointer and when pressed.
func jewel(b ui.Element, t *ui.Theme, enabled bool) ui.Element {
	switch {
	case !enabled:
		return b.Background(t.Text.Alpha(0.14))
	case b.Pressed():
		return b.Background(t.AccentPressed)
	case b.Hovered():
		return b.Background(t.AccentHover)
	}
	return b.Background(t.Accent)
}

// escRest is where the focus goes when Escape is pressed while a field of
// a pane is written in (app.escLeave): the field is left, and the next
// Escape puts the pane away. MyGo takes the focus off a field only by
// giving it to another thing.
func (a *app) escRest(c *ui.Context) {
	rest := ui.Box(c.Key("esc-rest")).Size(0, 0).Focusable().FocusRing(false).Label("详情")
	if a.escLeave {
		a.escLeave = false
		rest.Focus()
	}
}
