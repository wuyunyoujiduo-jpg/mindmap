package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// A clip's words (资料内容, 网页正文, 随记) and its note (我的备注) are
// edited as they show (0.109, the user's, after Incipit's editor: 收集's
// was a box of plain words): a heading, a list, bold as they are typed,
// a [[ or a # offering at the caret what it may be, the arrows and Enter
// choosing (caretOffers), and a bar of formats over what is selected
// (formatBar). A long one is written in a wide column of the page
// (clipWide). The words are kept as they were, plain (cliptext.go); a
// clip whose words would not come back the same, or that holds a secret,
// is edited in the field of plain words, as before, its secrets in their
// look.

// clipDoc is the document a field of a clip's details edits.
type clipDoc struct {
	id, src string // the clip, and its words as read or last written
	doc     *richtext.Document
	ver     uint64 // the document's version kept
	save    func() // keeps what changed in the document, at once

	caretPick // what a [[ or a # before the caret offers (richOffers)

	linking bool   // the bar of formats asks for a link's address
	address string // as it is typed
	typing  bool   // the address has the keyboard
}

// caretOffer is something a [[, a # or an @ offers: a link to something,
// or a tag; or what do does, where the words are plain (writeCard).
type caretOffer struct {
	name, where string
	link, tag   string
	do          func()
}

// label names the offer to assistive technology, and the tests.
func (o caretOffer) label() string {
	switch {
	case o.tag != "":
		return "用标签 " + o.tag
	case o.where == "引用":
		return "引用 " + o.name
	}
	return "链接到 " + o.name
}

// caretPick is what a [[, a # or an @ being written offers, wherever words
// are written (a clip's, a topic's note, the one bar): a list under the
// caret, the arrows moving in it, Enter and Tab taking one, Escape putting
// it away for that word (offerList). Before 0.109.1 the note and the bar
// offered a row of chips, clicked alone.
type caretPick struct {
	offers   []caretOffer
	offerOf  string // what they are of: "[[part", "#part" or "@part"
	pick     int    // the one the arrows are on
	away     string // what Escape put them away for
	from, to int    // where what one chosen replaces is
	focused  bool   // the words had the keyboard at the last frame
}

// offer sets what is offered for of, "" for nothing; what Escape put away
// stays away for that word.
func (p *caretPick) offer(of string, offers []caretOffer, from, to int) {
	was := p.offerOf
	p.offers, p.offerOf = nil, ""
	if of == "" || p.away == of {
		if of != p.away {
			p.away = "" // the word ended: the next is offered
		}
		return
	}
	if !strings.HasPrefix(of, "[[") && len(offers) == 0 {
		return // a # or an @ with nothing to offer yet: nothing to say
	}
	p.offers, p.offerOf, p.from, p.to = offers, of, from, to
	if of != was {
		p.pick = 0
	}
	p.pick = min(p.pick, max(len(offers)-1, 0))
}

// key takes the keys of the offers while they show; take is given the
// one chosen.
func (p *caretPick) key(k ui.Key, m ui.Modifiers, take func(i int)) bool {
	if p.offerOf == "" || m != 0 {
		return false
	}
	n := len(p.offers)
	switch k {
	case ui.KeyDown:
		if n > 0 {
			p.pick = (p.pick + 1) % n
		}
		return n > 0
	case ui.KeyUp:
		if n > 0 {
			p.pick = (p.pick + n - 1) % n
		}
		return n > 0
	case ui.KeyEnter, ui.KeyTab:
		if n == 0 {
			return false
		}
		take(p.pick)
		return true
	case ui.KeyEscape:
		p.away, p.offerOf = p.offerOf, ""
		return true
	}
	return false
}

// wordsField is a field of a clip's details its words are written in.
type wordsField struct {
	field              string // "text" or "note", as fieldText takes it
	key, label, hint   string
	stored             string // the clip's, as kept
	size               float32
	minLines, maxLines int
	tags               bool // a # offers the tags: what the field's words tag (a 随记's)
	wide               bool // in the wide column: as tall as it is given
	set                func(text string)
}

// clipWords is a field of a clip's words: rich where it can be, else the
// words plain with their secrets in their look; it reports whether it
// drew the keys of the clip's secrets.
func (a *app) clipWords(clip *library.Clip, w wordsField) (ui.Element, bool) {
	c := ui.Current()
	t := c.Theme()
	text, write := a.fieldText(clip, w.field, w.stored)
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if !write {
		// TODO(mygo 1.0): .FontSize(w.size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		el := ui.Text(text).Key(w.key+"-dots").Style(style.FontSize(w.size), style.LineHeight(1.55))
		a.secretKeys(clip)
		return el, true
	}
	if el, ok := a.clipRich(clip, w, text); ok {
		return el, false
	}
	// Written in without the marks of its secrets, which show in a look of
	// their own (secretField).
	f := a.secretField(text)
	text = f.shown
	// TODO(mygo 1.0): inlineArea no longer takes a context: give the key to the element it makes with .Key
	in := inlineArea(&text, w.size, w.minLines, w.maxLines, w.hint, w.label).Style(style.Margin(0, -8))
	if w.wide {
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
		in.Style(style.Grow(1)).Style(style.Margin(0))
	}
	// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
	if in.Changed() {
		_, caret := in.TextSelection()
		full := f.typed(text, caret)
		w.set(full)
		a.clipTyped(clip, w.field)
		a.fieldTyped(clip, w.field, full, clipField(clip, w.field))
		f = a.secretField(full)
	}
	a.typedLeft(clip, w.field, in)
	a.styleSecrets(in, w.field, f, t)
	a.markKey(clip, w.field, in, f, func(full string) {
		w.set(full)
		a.saveClip(clip)
	})
	return in, false
}

// clipField is a clip's field as it is now.
func clipField(clip *library.Clip, field string) string {
	if field == "note" {
		return clip.Note
	}
	return clip.Text
}

// richFits tells whether words are edited as rich text: they come back
// the same, and hold no secret, which the field of plain words shows in
// its look and marks.
func (a *app) richFits(text string) bool {
	if strings.Contains(text, "⟦") || library.HasSecret(text) {
		return false
	}
	if f := a.secretField(text); len(f.parts) > 0 || len(library.Found(f.shown)) > 0 {
		return false
	}
	return clipRichOK(text, a.refLabel)
}

// refLabel is a link's name, as the words of a clip show it.
func (a *app) refLabel(link string) string {
	_, label := a.linkLabel(link)
	return label
}

// clipRich edits a clip's words as rich text, and reports false where
// they are not to be (richFits).
func (a *app) clipRich(clip *library.Clip, w wordsField, text string) (ui.Element, bool) {
	c := ui.Current()
	if a.clipDocs == nil {
		a.clipDocs = map[string]*clipDoc{}
	}
	d := a.clipDocs[w.key]
	// Being written in, it stays rich: a password typed is a secret once
	// the field is left, and the words are read again then.
	held := d != nil && d.id == clip.ID && d.src == text && d.focused
	if !held {
		if ok, _ := a.same("rich:"+w.key, text, func() any { return a.richFits(text) }).(bool); !ok {
			return ui.Element{}, false
		}
		if d == nil || d.id != clip.ID || d.src != text {
			read := parseClipText(text, a.refLabel)
			d = &clipDoc{id: clip.ID, src: text, doc: richtext.NewDocument(read)}
			d.doc.SetSelection(read.Len(), read.Len()) // typing goes on at the end
			d.ver = d.doc.Version()
			a.clipDocs[w.key] = d
		}
	}
	d.save = func() {
		v := d.doc.Version()
		if v == d.ver {
			return
		}
		if a.picturesOut(d.doc) {
			v = d.doc.Version()
		}
		d.ver = v
		words := clipTextOf(d.doc.Text(), a.refLabel)
		if words == d.src {
			return
		}
		d.src = words
		w.set(words)
		a.clipTyped(clip, w.field)                                   // kept when the typing pauses (collecttyped.go)
		a.fieldTyped(clip, w.field, words, clipField(clip, w.field)) // as kept: sealed, it may be another
	}
	a.richOffers(d.doc, &d.caretPick, w.tags, clip.ID)
	var ed, at ui.Element
	wrap := ui.Column().Key(w.key+"-wrap").Style(style.Width(style.Fill), style.Margin(0, -8))
	if w.wide {
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
		wrap.Style(style.Grow(1)).Style(style.Margin(0))
	}
	wrap.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		ed = richtext.Editor(c.Key(w.key), d.doc, richtext.EditorOptions{
			Label: w.label, Placeholder: w.hint, Font: ui.Font{Size: w.size, LineHeight: 1.5},
			// A link goes where the app's links go: a topic, a map, a clip,
			// a page of the web.
			OnLink:   func(url string) { a.later(func() { a.openLink(url) }) },
			TagStyle: func(_ string, s *ui.Span) { s.Color = style.Palette.Accent },
			OnKey:    func(k ui.Key, m ui.Modifiers) bool { return a.caretKey(d, k, m) },
			Theme:    &richtext.Theme{Link: style.Palette.Accent},
			// A #tag typed shows as one at once, as one chosen does: the
			// words were tagged by it already (memoText), and a tag that
			// turned blue only when the details opened again read as one
			// not taken.
			Spans: func(_ int, st richtext.ParagraphStyle, spans []ui.Span) []ui.Span {
				if !w.tags || st.CodeBlock {
					return spans
				}
				return tagSpans(spans, style.Palette.Accent)
			},
			SpansVersion: 1,
		}).Style(style.Width(style.Fill))
		// In inlineArea's look: nothing round the words until the pointer
		// is over them, white in the accent's line while written in.
		ed.Style(style.Radius(radiusRow)).Style(style.MinHeight(0)).Style(style.Background(style.Palette.Text.Alpha(0))).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Accent.Alpha(0))).Transition(easeLook)
		switch {
		case ed.Focused():
			ed.Style(style.Background(style.Palette.Background)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Accent.Alpha(0.6)))
		case ed.Hovered():
			ed.Style(style.Background(style.Palette.Text.Alpha(0.05)))
		}
		if w.wide {
			ed.Style(style.Grow(1)).Style(style.Basis(0)).Style(style.MinHeight(160)).Style(style.Background(style.Palette.Text.Alpha(0))).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Accent.Alpha(0)))
		} else {
			line := w.size * 1.5
			h, ok := d.doc.ContentHeight()
			if !ok { // its first frame: a line a paragraph, as it will about be
				h = 16
				for range d.doc.Text().Paragraphs() {
					h += line
				}
			}
			ed.Style(style.Height(min(max(h, line*float32(w.minLines)+16), line*float32(w.maxLines)+16)))
		}
		// The caret, for what shows by it.
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if r, ok := d.doc.CaretRect(); ok {
			// TODO(mygo 1.0): .Left(r.X) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Top(r.Y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			at = ui.Box().Key(w.key+"-caret").Style(style.Position(style.Absolute), style.Left(r.X), style.Top(r.Y)).Style(style.Width(1), style.Height(r.H)).PassThrough(true)
		}
	})
	d.save()
	d.focused = ed.Focused()
	a.typedLeft(clip, w.field, ed)
	if !d.focused {
		d.offerOf = ""
		if !d.typing {
			d.linking = false
		}
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if at != (ui.Element{}) && (d.focused || d.linking) {
		switch {
		case d.offerOf != "":
			a.caretOfferList(w.key, d, at)
		case !w.wide:
			if anchor, caret := d.doc.Selection(); anchor != caret || d.linking {
				ui.Overlay(func() {
					bar := a.formatBar(w.key+"-fmt", d, func() { a.markRich(clip, w, d) })
					// Away from what is selected: over it selected upward,
					// under it selected down.
					if caret > anchor {
						// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .AttachTo is not in 1.0: see docs/ui/migration.md
						bar.AttachTo(at, style.AnchorBottomLeft, style.AnchorTopLeft).Style(style.Margin(8, 0))
					} else {
						// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
						bar.AttachTo(at, style.AnchorTopLeft, style.AnchorBottomLeft).Style(style.Margin(8, 0))
					}
				})
			}
		}
	}
	return wrap, true
}

// picturesOut takes the pictures pasted into a clip's words out of them
// (a topic's note copied, its pictures with it): a clip's words are words,
// and a picture there was dropped as they were kept. Each is kept as a
// clip of its own, a link to it in its place; one with no file to keep is
// said so. It reports whether the words changed.
func (a *app) picturesOut(doc *richtext.Document) bool {
	type pic struct {
		at   int
		path string
	}
	var pics []pic
	text := doc.Text()
	for at, run := range text.Runs(0, text.Len()) {
		if att := run.Attributes.Attachment; att != nil {
			path := ""
			if file, ok := strings.CutPrefix(att.URL, assetScheme); ok && a.path != "" {
				path = filepath.Join(model.AssetsDir(a.path), file)
			}
			pics = append(pics, pic{at, path})
		}
	}
	if len(pics) == 0 {
		return false
	}
	anchor, caret := doc.Selection()
	kept, lost := 0, 0
	for i := len(pics) - 1; i >= 0; i-- { // from the last, so that the places before stay
		p := pics[i]
		doc.SetSelection(p.at, p.at+1)
		cl, err := (*library.Clip)(nil), error(nil)
		if p.path != "" {
			cl, err = a.addClipFile(p.path, "粘贴")
		}
		if p.path == "" || err != nil {
			doc.Insert(richtext.NewText(""))
			lost++
			continue
		}
		link := clipScheme + cl.ID
		doc.Insert(richtext.NewText("").Append(a.refLabel(link), richtext.Attributes{Link: link}))
		kept++
	}
	n := doc.Text().Len()
	doc.SetSelection(min(anchor, n), min(caret, n))
	switch {
	case kept > 0 && lost == 0:
		a.tell(fmt.Sprintf("%d 张图片另存成了图片资料，文字里留了链接", kept))
	case kept > 0:
		a.tell(fmt.Sprintf("%d 张图片另存成了图片资料，%d 张找不到原文件，没有收进来", kept, lost))
	default:
		a.tell("文字里放不了图片，这张找不到原文件，没有收进来；可以把图片直接拖进收集")
	}
	return true
}

// richOffers finds what the [[ or the # just before the caret of a rich
// text offers: tags only where the words' tags are read (tags), and never
// the clip self.
func (a *app) richOffers(doc *richtext.Document, p *caretPick, tags bool, self string) {
	anchor, caret := doc.Selection()
	if anchor != caret || !p.focused {
		p.offer("", nil, 0, 0)
		return
	}
	text := doc.Text()
	start, _ := text.ParagraphRange(caret)
	before := text.Slice(start, caret).PlainText()
	if part, _, ok := linkBegun(before); ok {
		p.offer("[["+part, a.linkCaretOffers(part, self), caret-utf8.RuneCountInString(part)-2, caret)
	} else if part, ok := hashBegun(before); ok && tags {
		p.offer("#"+part, a.tagCaretOffers(part), caret-utf8.RuneCountInString(part)-1, caret)
	} else {
		p.offer("", nil, 0, 0)
	}
}

// linkCaretOffers are what [[part offers, but self.
func (a *app) linkCaretOffers(part, self string) []caretOffer {
	var out []caretOffer
	for _, o := range a.linkOffers(part, 7) {
		if len(out) < 6 && (self == "" || o.link != clipScheme+self) {
			out = append(out, caretOffer{name: o.name, where: o.where, link: o.link})
		}
	}
	return out
}

// tagCaretOffers are what #part offers: the tags begun so, and a new one.
func (a *app) tagCaretOffers(part string) []caretOffer {
	var out []caretOffer
	for _, tag := range a.titleTagOffers(part) {
		where := "标签"
		if !slices.Contains(a.allTags(), tag) {
			where = "新标签"
		}
		out = append(out, caretOffer{name: "#" + tag, where: where, tag: tag})
	}
	return out
}

// richOffering tells whether offers show at a caret, of a clip's words,
// a note or the one bar:
// Escape is theirs then, and leaves nothing.
func (a *app) richOffering() bool {
	for _, d := range a.clipDocs {
		if d.focused && d.offerOf != "" {
			return true
		}
	}
	for _, d := range a.noteDocs {
		if d.focused && d.offerOf != "" {
			return true
		}
	}
	for _, p := range a.writePicks {
		if p.focused && p.offerOf != "" {
			return true
		}
	}
	return false
}

// tagSpans are a paragraph's spans with its #tags in the accent: each
// split where a tag begins and ends, its words the same. A tag begins a
// line or follows a space, as memoTag reads it.
func tagSpans(spans []ui.Span, accent style.Color) []ui.Span {
	var out []ui.Span
	prev := ' ' // the line's start is as a space
	for _, sp := range spans {
		text, rest := sp.Text, sp.Text
		at := 0
		for i, r := range text {
			if r == '#' && i >= at && unicode.IsSpace(prev) {
				if m := clipTagAt.FindString(text[i:]); len(m) > 1 {
					if i > at {
						part := sp
						part.Text = text[at:i]
						out = append(out, part)
					}
					tag := sp
					tag.Text, tag.Color = m, accent
					out = append(out, tag)
					at = i + len(m)
				}
			}
			prev = r
		}
		if rest = text[at:]; rest != "" || at == 0 {
			part := sp
			part.Text = rest
			out = append(out, part)
		}
	}
	return out
}

// hashBegun is the #word being written before the caret: after a # at
// the line's start or after a space, with no space nor mark since.
func hashBegun(before string) (string, bool) {
	i := strings.LastIndex(before, "#")
	if i < 0 {
		return "", false
	}
	if i > 0 {
		if r, _ := utf8.DecodeLastRuneInString(before[:i]); !unicode.IsSpace(r) {
			return "", false
		}
	}
	part := before[i+1:]
	if part != "" && clipTagAt.FindString(before[i:]) != before[i:] {
		return "", false
	}
	return part, true
}

// caretKey takes the keys of the offers at a clip's caret.
func (a *app) caretKey(d *clipDoc, k ui.Key, m ui.Modifiers) bool {
	return d.key(k, m, func(i int) { a.later(func() { a.takeOffer(d, i) }) })
}

// takeOffer puts offer i in the place of the [[ or the # it was offered
// for in a clip's words: a link, named as the words show it, or a tag.
func (a *app) takeOffer(d *clipDoc, i int) {
	a.takeRich(d.doc, &d.caretPick, i, a.refLabel, nil, d.save)
}

// takeRich puts offer i of p in the place of what it was offered for in
// a rich text: a link (named by name, written as link has it, when given)
// or a tag, a space after it.
func (a *app) takeRich(doc *richtext.Document, p *caretPick, i int, name func(link string) string, link func(string) string, save func()) {
	if i < 0 || i >= len(p.offers) || p.from < 0 || p.to > doc.Text().Len() || p.from > p.to {
		return
	}
	o := p.offers[i]
	doc.SetSelection(p.from, p.to)
	if o.link != "" {
		named, to := o.name, o.link
		if name != nil {
			named = name(o.link)
		}
		if link != nil {
			to = link(o.link)
		}
		doc.Insert(richtext.NewText("").Append(named, richtext.Attributes{Link: to}).Append(" ", richtext.Attributes{}))
	} else {
		doc.Insert(richtext.NewText("").Append("#"+o.tag, richtext.Attributes{Tag: o.tag}).Append(" ", richtext.Attributes{}))
	}
	p.offerOf, p.offers = "", nil
	if save != nil {
		save()
	}
}

// caretOfferList shows the offers at a clip's caret.
func (a *app) caretOfferList(key string, d *clipDoc, at ui.Element) {
	a.offerList(key, &d.caretPick, func(list ui.Element) ui.Element {
		return list.AttachTo(at, style.AnchorBottomLeft, style.AnchorTopLeft).Style(style.Margin(6, 0))
	}, func(i int) { a.later(func() { a.takeOffer(d, i) }) })
}

// offerList shows what p offers, placed by place (by the caret, under a
// field), the one the arrows are on lit, a click taking one.
func (a *app) offerList(key string, p *caretPick, place func(list ui.Element) ui.Element, take func(i int)) {
	c := ui.Current()
	t := c.Theme()
	ui.Overlay(func() {
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		list := lifted(place(ui.Column().Key(key+"-offers")).
			Style(style.Width(300)).Style(style.Padding(5)).Style(style.Gap(1)).Style(style.Radius(radiusPill)).Style(style.Background(cardColor(t))).KeepFocus().
			Transition(ui.ElementTransition{Enter: &ui.Motion{Y: -4}, Animation: &springMove}), t)
		list.Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(p.offers) == 0 {
				ui.Text("没有找到可以链接的：换个词，随记、资料、导图、主题和技能都能搜").Style(style.FontSize(textCaption), style.TextColor(faint(t)), style.Padding(6, 8))
				return
			}
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, o := range p.offers {
				on := i == p.pick
				// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Key(fmt.Sprint("offer", i)).Style(style.Height(32), style.Padding(0, 9), style.Gap(8), style.Radius(radiusSmall), style.Align(style.Center), style.Cursor(style.CursorPointer), style.Background(style.Palette.
					Text.Alpha(0))).KeepFocus().Label(o.label()).Tooltip(o.where + "：" + o.name)
				hoverLook(row)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				switch {
				case on:
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					row.Style(style.Background(style.Palette.Accent.Alpha(0.12)))
				case row.Hovered():
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					row.Style(style.Background(style.Palette.Text.Alpha(0.05)))
				}
				row.Children(func() {
					ink := style.Palette.Text
					if on {
						ink = style.Palette.Accent
					}
					ui.Text(o.name).Style(style.FontSize(textSmall), style.TextColor(ink), style.SingleLine(true), style.Grow(1), style.Shrink(1), style.MinWidth(0)).PassThrough(true)
					ui.Text(o.where).Style(style.FontSize(textCaption), style.TextColor(faint(t)), style.NoWrap(true), style.MaxWidth(110), style.SingleLine(true)).PassThrough(true)
				})
				row.OnClick(func() {
					take(i)
				})
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if !narrowLayout { // a phone has no arrows
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				ui.Text("↑↓ 选择 · 回车选中 · Esc 收起").Style(style.FontSize(textCaption), style.TextColor(faint(t))).Style(style.Padding(4, 9, 2))
			}
		})
	})
}

// markRich makes the part of a clip's words selected in its rich field a
// secret, as markSecret does in the field of plain words: where it is in
// the words is found by two signs put in its place a moment, taken out
// again. The words are then edited plain, the part in its look.
func (a *app) markRich(clip *library.Clip, w wordsField, d *clipDoc) {
	anchor, caret := d.doc.Selection()
	lo, hi := min(anchor, caret), max(anchor, caret)
	chosen := d.doc.Text().Slice(lo, hi).PlainText()
	if lo == hi || strings.Contains(chosen, "\n") {
		a.tell("一次设一行里的一段为密码")
		return
	}
	const open, shut = "\uE000", "\uE001" // of the private use: no text has them
	d.doc.Insert(richtext.NewText(open + chosen + shut))
	words := []rune(clipTextOf(d.doc.Text(), a.refLabel))
	d.doc.Undo()
	d.doc.SetSelection(anchor, caret)
	d.ver = d.doc.Version()
	from, to := slices.Index(words, []rune(open)[0]), slices.Index(words, []rune(shut)[0])
	if from < 0 || to < from {
		return
	}
	shown := string(words[:from]) + string(words[from+1:to]) + string(words[to+1:])
	d.focused = false // read again: plain, the secret in its look
	a.markSecret(secretField{shown: shown}, mark{id: clip.ID, field: w.field, from: from, to: to - 1}, func(full string) {
		w.set(full)
		a.saveClip(clip)
	})
}

// A format of the bar: its icon, its name and what it does to the
// selection; on tells whether the selection has it.
type wordFormat struct {
	ic   icon
	name string
	do   func(d *richtext.Document)
	on   func(f richtext.Formatting) bool
}

var (
	charFormats = []wordFormat{
		{iconBold, "粗体", (*richtext.Document).ToggleBold, func(f richtext.Formatting) bool { return f.Bold == richtext.FormatOn }},
		{iconItalic, "斜体", (*richtext.Document).ToggleItalic, func(f richtext.Formatting) bool { return f.Italic == richtext.FormatOn }},
		{iconStrike, "删除线", (*richtext.Document).ToggleStrikethrough, func(f richtext.Formatting) bool { return f.Strikethrough == richtext.FormatOn }},
		{iconCode, "行内代码", (*richtext.Document).ToggleCode, func(f richtext.Formatting) bool { return f.Code == richtext.FormatOn }},
	}
	lineFormats = []wordFormat{
		{iconHeading, "标题", func(d *richtext.Document) {
			if d.Formatting().Paragraph.Heading > 0 {
				d.SetHeading(0)
			} else {
				d.SetHeading(2)
			}
		}, func(f richtext.Formatting) bool { return f.Paragraph.Heading > 0 }},
		{iconBullets, "列表", func(d *richtext.Document) { d.ToggleList(richtext.Bullets) }, func(f richtext.Formatting) bool { return f.Paragraph.List == richtext.Bullets }},
		{iconTodo, "待办", func(d *richtext.Document) { d.ToggleList(richtext.Tasks) }, func(f richtext.Formatting) bool { return f.Paragraph.List == richtext.Tasks }},
		{iconQuote, "引用", (*richtext.Document).ToggleQuote, func(f richtext.Formatting) bool { return f.Paragraph.Quote }},
	}
)

// formatBar is the bar of formats: of the words, a link, then of the
// lines; or, the link asked for, the field of its address.
func (a *app) formatBar(key string, d *clipDoc, mark func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	f := d.doc.Formatting()
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	bar := lifted(ui.Row().Key(key).Style(style.Height(34), style.Padding(3), style.Gap(1), style.Radius(radiusPill), style.Align(style.Center), style.Background(cardColor(t))).KeepFocus().
		Transition(ui.ElementTransition{Enter: &ui.Motion{Y: 4, Scale: 0.98}, Animation: &springMove}), t)
	bar.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if d.linking {
			// TODO(mygo 1.0): ui.TextInputBase takes a signal in 1.0, not a pointer: keep d.address in a *ui.Signal and pass it
			in := ui.TextInputBase(&d.address).Placeholder("粘贴链接地址，回车确定").Key("address").Label("链接地址").
				Style(style.FontSize(textSmall), style.Width(240), style.Height(28), style.Padding(0, 8), style.Radius(radiusSmall)).AutoFocus()
			fieldFace(in, t)
			d.typing = in.Focused()
			// TODO(mygo 1.0): this handler changes d.address, d.typing, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			in.OnSubmit(func() {
				if u := strings.TrimSpace(d.address); u != "" {
					d.doc.SetLink(u)
					d.save()
				}
				d.linking, d.address, d.typing = false, "", false
			})
			formatKey(iconClose, "取消", false).OnClick(func() {
				d.linking, d.address, d.typing = false, "", false
			})
			return
		}
		for _, g := range charFormats {
			formatKey(g.ic, g.name, g.on(f)).OnClick(func() {
				g.do(d.doc)
				d.save()
			})
		}
		// TODO(mygo 1.0): this handler changes d.linking, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		formatKey(iconLink, "链接", f.Link != "").OnClick(func() {
			if f.Link != "" {
				d.doc.SetLink("") // the link taken away
				d.save()
			} else {
				d.linking = true
			}
		})
		// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(style.Width(1), style.Height(18)).Style(style.Margin(0, 3), style.Background(style.Palette.Text.Alpha(0.1)))
		for _, g := range lineFormats {
			formatKey(g.ic, g.name, g.on(f)).OnClick(func() {
				g.do(d.doc)
				d.save()
			})
		}
		// What is selected a password: in dots, and sealed with a second
		// password set (markSecret), as the field of plain words has it.
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if anchor, caret := d.doc.Selection(); mark != nil && anchor != caret {
			// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(style.Width(1), style.Height(18)).Style(style.Margin(0, 3), style.Background(style.Palette.Text.Alpha(0.1)))
			// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			k := ui.Box().Key("mark").Style(style.Height(28), style.Padding(0, 8), style.Radius(radiusSmall), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer), style.Background(style.Palette.
				Text.Alpha(0))).KeepFocus().
				Label("把选中的设为密码").Tooltip("选中的这一段会遮住；设了二次密码的话会加密保存")
			hoverLook(k)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			k.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.06))))
			press(k, 0.96)
			k.Children(func() {
				// TODO(mygo 1.0): .TextColor(style.Palette.Text.Alpha(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("设为密码").Style(style.FontSize(textSmall), style.TextColor(style.Palette.Text.Alpha(0.78)), style.NoWrap(true)).PassThrough(true)
			})
			k.OnClick(func() {
				a.later(mark)
			})
		}
	})
	return bar
}

// formatKey is a key of the bar of formats: its icon, lit on the
// accent's tint while the selection has it. It leaves the keyboard to the
// words.
func formatKey(ic icon, name string, on bool) ui.Element {
	// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.Box().Key(name).Style(style.Width(28), style.Height(28)).Style(style.Radius(radiusSmall), style.NoShrink(true), style.Cursor(style.CursorPointer), style.Background(style.Palette.
		Text.Alpha(0))).Label(name).Tooltip(name).
		KeepFocus()
	hoverLook(b)
	col := style.Palette.Text.Alpha(0.78)
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case on:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(style.Background(style.Palette.Accent.Alpha(0.12)))
		col = style.Palette.Accent
	case b.Pressed():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(style.Background(style.Palette.Text.Alpha(0.1)))
	case b.Hovered():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(style.Background(style.Palette.Text.Alpha(0.06)))
	}
	press(b, 0.92)
	b.Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, 15, ic, col) })
	return b
}

// wordsLabel is what stands for a clip's title while it has none: its
// label, without the marks of its words (a heading's #, a link's token),
// which the field would show as they are kept.
func wordsLabel(clip *library.Clip) string {
	label := clip.Label()
	if clip.Title != "" {
		return label
	}
	label = strings.Join(strings.Fields(refToken.ReplaceAllString(label, "")), " ")
	for _, re := range []*regexp.Regexp{lineHeading, lineTask, lineBullet, lineNumber, lineQuote} {
		if m := re.FindString(label); m != "" {
			label = label[len(m):]
			break
		}
	}
	return strings.NewReplacer("**", "", "~~", "", "`", "").Replace(label)
}

// wideKinds are the clips written in the wide column: those whose words
// are their own.
func wideKind(clip *library.Clip) bool {
	return clip.Kind == library.KindText || clip.Kind == library.KindLink
}

// clipWide is a clip written in a wide column of the page, in the place of
// the wall and the details: its title and its words, large, the bar of
// formats at the foot with how long it is. 收起 goes back to the details.
func (a *app) clipWide(clip *library.Clip) {
	c := ui.Current()
	t := c.Theme()
	shut := func() { a.collect.wide = "" }
	ui.Column().Key("clip-wide:"+clip.ID).Style(style.Grow(1), style.MinWidth(0)).Label("展开写").Children(func() {
		ui.Row().Key("wide-head").Style(style.Height(48), style.Padding(0, 16), style.Gap(10), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			back := ui.Row().Key("wide-back").Style(style.Height(30), style.Padding(0, 8), style.Gap(4), style.Radius(radiusSmall), style.Align(style.Center), style.Cursor(style.CursorPointer), style.Background(style.Palette.
				Text.Alpha(0))).Label("回到收集")
			hoverLook(back)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			back.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.06))))
			back.Children(func() {
				glyph(iconBack, 14, style.Palette.TextMuted)
				ui.Text("收集").Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted)).PassThrough(true)
			})
			// TODO(mygo 1.0): this handler changes a.libSel, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			back.OnClick(func() {
				shut()
				a.libSel = ""
			})
			kind := clipKindLabel(clip)
			if isMemo(clip) {
				kind = "随记"
			}
			// TODO(mygo 1.0): .TextColor(clipColor(clip.Kind)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(kind).Style(style.FontSize(textCaption), style.FontWeight(style.Bold), style.TextColor(clipColor(clip.Kind)), style.NoWrap(true))
			kept := "已保存"
			if a.waitsTyped(clip.ID) {
				kept = "保存中…"
			}
			ui.Text(clip.Created.Format("01-02 15:04")+" · "+kept).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.NoWrap(true))
			ui.Box().Style(style.Grow(1))
			// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			out := ui.Row().Key("wide-out").Style(style.Height(30), style.Padding(0, 10), style.Gap(6), style.Radius(radiusSmall), style.Align(style.Center), style.Cursor(style.CursorPointer), style.Background(style.Palette.
				Text.Alpha(0))).Label("收起").Tooltip("回到详情（Esc）")
			hoverLook(out)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			out.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.06))))
			out.Children(func() {
				glyph(iconCollapse, 15, style.Palette.TextMuted)
				ui.Text("收起").Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted)).PassThrough(true)
			})
			// TODO(mygo 1.0): c.Shortcut is gone: use ui.Shortcut(mods, key, func() { … })
			esc := !a.richOffering() && c.Shortcut(0, ui.KeyEscape) // the offers at the caret go first
			if esc && c.FocusTakesText() {                          // out of the words first; the next closes
				esc, a.escLeave = false, true
			}
			a.escRest()
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if out.Clicked() || esc {
				shut()
			}
		})
		// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0.06)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(style.Height(1), style.NoShrink(true), style.Background(style.Palette.Text.Alpha(0.06)))
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Row().Key("wide-body").Style(style.Grow(1), style.Basis(0), style.MinHeight(0), style.Justify(style.Center), style.Align(style.Stretch)).Style(style.Padding(32, 24, 76)).Children(func() {
			ui.Column().Key("wide-column").Style(style.Width(680), style.MaxWidth(100000), style.Shrink(1), style.MinWidth(0), style.Gap(8)).Children(func() {
				a.lineField(t, clip, "title", clip.Title, func(title *string) ui.Element {
					// TODO(mygo 1.0): inlineInput no longer takes a context: give the key to the element it makes with .Key
					return inlineInput(title, textHeadline+3, true, wordsLabel(clip), "资料标题")
				}, func(title string) {
					title = strings.ReplaceAll(title, "\n", " ")
					clip.Title = title
					a.clipTyped(clip, "title")
					a.fieldTyped(clip, "title", title, clip.Title)
				})
				w := wordsField{field: "text", key: "wide-text", label: "资料内容", stored: clip.Text, size: 17,
					minLines: 8, maxLines: 400, tags: clip.Kind == library.KindText, wide: true,
					set: func(text string) { memoText(clip, text) }}
				if clip.Kind == library.KindLink {
					w.label, w.hint, w.tags = "网页正文", "把网页正文粘贴到这里", false
					w.set = func(text string) { clip.Text = text }
				}
				a.clipWords(clip, w)
			})
		})
		// At the foot: the bar of formats, and how long it is.
		ui.Row().Key("wide-foot").Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(18), style.Gap(14), style.Justify(style.Center), style.Align(style.Center)).Children(func() {
			words := clip.Text
			if d := a.clipDocs["wide-text"]; d != nil && d.id == clip.ID {
				a.formatBar("wide-fmt", d, nil)
				words = d.doc.Text().PlainText() // the words as they show, without their marks
			}
			n := 0
			for _, r := range words {
				if !unicode.IsSpace(r) {
					n++
				}
			}
			ui.Textf("%d 字", n).Style(style.FontSize(textCaption), style.TextColor(faint(t)), style.NoWrap(true))
		})
	})
}
