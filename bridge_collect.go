package main

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
)

// areaOf is area with what a text area's own type sets (its lines, its
// words before anything is written), which come before its style in 1.0.
func areaOf(value *string, set func(t *ui.TextAreaElement)) ui.Element {
	c := ui.Current()
	t := themeNow(c)
	el := textAreaBase(value)
	set(el)
	in := el.Style(s.Padding(10, 12), s.Radius(radiusRow+2), s.Width(s.Fill), s.LineHeight(1.5), s.FontSize(textBody), s.Background(cardColor(t)), s.BorderWidth(1), s.BorderColor(s.Palette.Text.Alpha(0.13)))
	hoverLook(in)
	in.Style(s.Hover(s.BorderColor(s.Palette.Text.Alpha(0.24))), s.Focused(s.Background(cardColor(t)), s.BorderWidth(1.5), s.BorderColor(t.Accent)))
	return in
}

// paintText writes str at x, y in size and col, as Painter.Text did before
// 1.0.
func paintText(p *ui.Painter, x, y float32, str string, size float32, col s.Color) {
	l := p.ShapeText(str, s.FontSize(size), 0)
	p.Text(l, x, y, col)
}

// spanColor is a span's look, its text in col.
func spanColor(st s.Attr, col s.Color) s.Attr { return s.Of(st, s.TextColor(col)) }

// focusIn is whether the element followed by each id has the focus
// (keepFocus).
var focusIn = map[string]bool{}

// focusKey is what has the focus of those keepFocus follows, as a key of
// the parts that show it.
func focusKey() any {
	var in []string
	for id, on := range focusIn {
		if on {
			in = append(in, id)
		}
	}
	slices.Sort(in)
	return [2]any{strings.Join(in, "\x00"), focusField} // and the field written in (keepField)
}

// keepFocus follows the focus of el, as the element of id, and gives it
// back as the view is made anew, as the fields' is (keepField): an editor
// of rich text, made anew with the view at each key, would lose it. It
// tells whether it has the focus.
func keepFocus(el ui.Element, id string) bool {
	stale := madeAnew()
	onFocus(el, func(in bool) {
		if stale() {
			return // the element left as it was made anew
		}
		if building {
			// Moved by the making itself: a window made anew over it
			// takes the focus, and the one it replaced gave it back. Made
			// anew for that, the views would move it again, frame after
			// frame (the tour over 今天's field, 0.115).
			focusIn[id] = in
			return
		}
		if focusIn[id] != in {
			focusIn[id] = in
			nudge() // read by what is made at each change, not by keyed parts
		}
	})
	if focusIn[id] {
		el.AutoFocus(ui.FocusOptions{PreventScroll: true}) // given back
	}
	return focusIn[id]
}

// stableText is a string kept for key while the app runs: a field of
// words made from what the view computes (a clip's words without the
// marks of its secrets) is bound to it, not to a variable of the view,
// whose address is new each time the view is made, which would make the
// field new too and take its focus (bridge.go keeps a field by the
// address of its string).
var stableText = map[string]*string{}

// menuOpen is whether the menu of key, drawn in the window (a phone's,
// PopoverMenuButton), shows: kept while the app runs, as the button made
// anew as the press is let go would close it.
func menuOpen(key string) *ui.Signal[bool] {
	sig := menusOpen[key]
	if sig == nil {
		sig = ui.NewSignal(false)
		menusOpen[key] = sig
	}
	return sig
}

var menusOpen = map[string]*ui.Signal[bool]{}

// withMenu makes el a menu button that build fills: the system's menu on
// a desktop, and on a phone one drawn in the window (phoneMenuLook), open
// as long as menuOpen(key) says, key being el's alone among the buttons
// shown. A phone's plain Menu, drawn in the window too (view's
// SetMenuPresentation), was closed by its button made anew as the tap
// let go: 新建, every ⋯ and every ▾ of a menu did nothing on a phone, a
// finger's tap and a click alike (0.117.3, the taps' sweep).
func withMenu(el ui.Element, key string, build func(m *ui.Menu)) ui.Element {
	if onPhone {
		return el.PopoverMenuButton(build, phoneMenuLook(key))
	}
	return el.Menu(menuTakesPress(build))
}

// stableStr is key's kept string, set to v.
func stableStr(key, v string) *string {
	p := stableText[key]
	if p == nil {
		p = new(string)
		stableText[key] = p
	}
	*p = v
	return p
}

// selectionOf is the selection in the field of *v, as runes from start
// to end: the caret where they are equal.
func selectionOf(v *string) (int, int) {
	defer wrote(inLib)
	if st := fields[v]; st != nil && st.el != nil && st.el.Valid() {
		return st.el.TextSelection()
	}
	return 0, 0
}

// typedText is what the field of *v holds as the user types, set in *v
// too: in a field's OnChange, *v may not have followed it yet.
func typedText(v *string) string {
	defer wrote(inLib)
	defer wroteAt(v)
	if st := fields[v]; st != nil {
		*v = st.sig.Peek()
	}
	return *v
}

// followDoc makes the views anew as a rich text's words or its selection
// change, which its editor changes itself: what shows by them (the keys
// of a selection, what is offered at the caret) follows, as each frame
// made it before 1.0.
// docSelection is d's selection as the views are made: read once, on
// purpose, followDoc making them anew as it changes.
func docSelection(d *richtext.Document) (anchor, caret int) {
	ui.Untrack(func() struct{} { ; anchor, caret = d.Selection(); return struct{}{} })
	return
}

func followDoc(d *richtext.Document, keyed bool) {
	v := ui.Untrack(d.Version) // as it is made: the effect follows it after
	from, to := 0, 0
	ui.Untrack(func() struct{} { ; from, to = d.Selection(); return struct{}{} })
	ui.Effect(func() {

		nv := d.Version()
		nf, nt := d.Selection()
		if nv != v || nf != from || nt != to {
			v, from, to = nv, nf, nt
			if keyed { // the parts that show it have its version and caret in their keys (noteDocKey)
				nudge()
			} else {
				touch()
			}
		}
	})
}
