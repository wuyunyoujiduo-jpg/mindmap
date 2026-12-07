package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
)

// writeCard is the card to write a note in, the one bar open and 收集's:
// a white card, the one thing outlined in the accent while written in, with
// what a note can take under the words, as flomo's: a tag (those used
// last are offered as one is written), a picture, bold, a list with
// points or with numbers, another note to refer to (offered after an @),
// and a key that keeps it.
type writeCard struct {
	key, label, placeholder string
	draft                   *string
	enterSaves              bool   // Enter keeps it and Shift+Enter breaks the line; else ⌘Enter keeps it
	sendLabel               string // the label of the key that keeps it
	fileLabel               string // the label of the tool that takes a picture or a file
	save                    func()
	paste                   func(text string) bool // what is pasted, when it is not text
	reads                   func()                 // what the card says of the words, after the tools
	lines                   int                    // the lines it shows empty: 2 when zero
	focused                 func()                 // told while it is written in
	esc                     func()                 // told when Escape is pressed in it
	over                    bool                   // it lies over the page: lifted
	inline                  bool                   // one line with its tools at its end, growing down as it is written
}

func (a *app) writeCard(w writeCard) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Border(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	box := ui.Column().Key(w.key).Style(style.Radius(radiusCard), style.Padding(10, 10, 8, 14), style.Gap(2), style.Width(style.Fill), style.NoShrink(true), style.Background(cardColor(t)), style.BorderWidth(1.5), style.BorderColor(style.Palette.
		Text.Alpha(0))).Transition(easeLook)
	if w.inline {
		// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .MinHeight is an attribute now: put s.MinHeight(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		box.Style(style.Radius(radiusPill)).Style(style.Padding(2.5, 4.5, 2.5, 12.5)).Style(style.Gap(0)).Style(style.MinHeight(36)).Style(style.Justify(style.Center))
	}
	if w.over {
		// It floats: come forward from the line it was, its edge drawn.
		// TODO(mygo 1.0): .NoShadow is an attribute now: put s.NoShadow(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		floated(box.NoShadow(), t).Transition(ui.ElementTransition{Animation: &springMove,
			Enter: &ui.Motion{Y: -4, Scale: 0.97}})
	}
	// What a #, an @ or a [[ at the words' end offers: a list under the
	// card, as at a caret in a clip's words (offerList).
	if a.writePicks == nil {
		a.writePicks = map[string]*caretPick{}
	}
	p := a.writePicks[w.key]
	if p == nil {
		p = &caretPick{}
		a.writePicks[w.key] = p
	}
	a.writeOffers(p, *w.draft)
	offering := p.offerOf != ""
	take := func(i int) {
		if i < 0 || i >= len(p.offers) {
			return
		}
		o, d := p.offers[i], *w.draft
		if p.from < 0 || p.from > len(d) {
			return
		}
		switch {
		case o.tag != "":
			*w.draft = d[:p.from] + o.tag + " "
		default:
			if a.writeRefs == nil {
				a.writeRefs = map[string]string{}
			}
			written := "[[" + o.name + "]]"
			if o.where == "引用" {
				written = "@" + o.name
			}
			a.writeRefs[written] = "<" + o.link + ">"
			*w.draft = d[:p.from] + written + " "
		}
		p.offerOf, p.offers = "", nil
		a.writeRefocus = w.key
	}
	box.Children(func() {
		lines := 2
		if w.lines > 0 {
			lines = w.lines
		}
		keep := false
		input := func() {
			in := ui.TextAreaBase(w.draft).Lines(lines, 6).
				Placeholder(w.placeholder).Key(w.key+"-input").
				Style(style.FontSize(textTitle), style.LineHeight(1.5), style.Width(style.Fill)).Label(w.label)
			if w.inline {
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Basis is an attribute now: put s.Basis(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .FontSize is an attribute now: put s.FontSize(…) in the element's Style, given a signal or a function of the state
				in.Style(style.FontSize(textBody)).Style(style.Grow(1)).Style(style.Basis(0)).Style(style.MinWidth(60)).Style(style.Margin(0, 0, 4.5))
			}
			if w.paste != nil {
				in.OnPaste(w.paste)
			}
			if !w.over { // what floats is told by its flat edge (lifted)
				captureFocus(box, in)
			}
			if w.focused != nil && in.Focused() {
				w.focused()
			}
			p.focused = in.Focused()
			// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
			in.HandleInput(func(ev ui.InputEvent) bool {
				return ev.Kind == ui.InputKeyDown && p.key(ev.Key, ev.Mods, take)
			})
			// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
			if w.esc != nil && !offering && in.Shortcut(0, ui.KeyEscape) {
				w.esc()
			}
			if a.writeRefocus == w.key {
				a.writeRefocus = ""
				// TODO(mygo 1.0): .Focus() gives the focus once and returns nothing in 1.0 (called every frame, it kept it): in a view, .AutoFocus(); from a handler, el.Focus()
				in.Focus()
			}
			keep = in.Shortcut(ui.Cmd, ui.KeyEnter)
			if w.enterSaves {
				in.HandleInput(func(ev ui.InputEvent) bool {
					if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEnter && ev.Mods&ui.Shift == 0 {
						a.later(w.save)
						return true
					}
					return false
				})
			}
		}
		text := strings.TrimSpace(*w.draft)
		size := float32(32)
		if w.inline {
			size = 28
		}
		tools := func() {
			tool := func(key, mark string, ic icon, tip string, click func()) {
				// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := ui.Box().Key(key).Style(style.Width(size), style.Height(size)).Style(style.Radius(radiusPill), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer), style.Background(style.Palette.
					Text.Alpha(0))).Label(key).Tooltip(tip)

				hoverLook(b)
				ink := style.Palette.TextMuted
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if b.Hovered() {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					b.Style(style.Background(style.Palette.Text.Alpha(0.05)))
					ink = style.Palette.Text
				}
				// TODO(mygo 1.0): this handler changes a.writeRefocus, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					click()
					a.writeRefocus = w.key // writing goes on
				})
				b.Children(func() {
					if mark != "" {
						ui.Text(mark).Style(style.FontSize(16), style.FontWeight(700), style.TextColor(ink)).PassThrough(true)
					} else {
						glyph(ic, 17, ink)
					}
				})
			}
			line := func(lead string) { // a new line beginning so, or the first
				d := *w.draft
				if d != "" && !strings.HasSuffix(d, "\n") {
					d += "\n"
				}
				*w.draft = d + lead
			}
			add := func(s string) { *w.draft = strings.TrimRight(*w.draft, " ") + " " + s }
			tool("加标签", "#", 0, "加一个 #标签：会列出最近用过的", func() { add("#") })
			tool(w.fileLabel, "", iconImage, "收一张图片或一个文件（也可以直接粘贴或拖进来）", func() {
				a.plat.OpenFile("选择图片或文件", nil, func(path string) {
					if path != "" {
						a.dropClips([]string{path})
					}
				})
			})
			if !w.inline {
				ui.Box().Style(style.Width(1), style.Height(16), style.Margin(0, 4), style.Background(hairline(t)))
			}
			tool("加粗", "B", 0, "加粗：在要加粗的字前后各加一次（**粗体**）", func() { *w.draft += "**" })
			tool("圆点列表", "", iconLevels, "列表：每行一个点", func() { line("- ") })
			tool("编号列表", "1.", 0, "编号列表：1. 2. 3.", func() {
				n := 1
				for _, l := range strings.Split(*w.draft, "\n") {
					if numberedLine.MatchString(l) {
						n++
					}
				}
				line(fmt.Sprintf("%d. ", n))
			})
			if !w.inline {
				ui.Box().Style(style.Width(1), style.Height(16), style.Margin(0, 4), style.Background(hairline(t)))
			}
			tool("引用", "[[", 0, "链接到随记、资料、导图、导图里的主题或 AI 技能：写 [[ 再写几个字，从列出的里面选", func() { add("[[") })
			if a.listener != nil && w.key == "home-line" { // a phone's (voice.go)
				label := "说一条随记"
				if a.voice.on {
					label = "停止听写"
				}
				tool(label, "", iconMic, "说出来，听到的写进来", a.listen)
			}
		}
		reads := func() {
			if w.reads != nil {
				w.reads()
			}
		}
		sendKey := func() {
			// What it does, not the key that does it too: the keys are the
			// cheat sheet's (shortcuts), and a phone has none.
			// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			send := ui.Box().Key("send").Style(style.Width(52-(32-size)*2), style.Height(size)).Style(style.NoShrink(true), style.Radius(radiusPill), style.Align(style.Center), style.Justify(style.Center), style.Background(style.Palette.
				Text.Alpha(0.12))).Label(w.sendLabel).Tooltip(cmpOr(w.sendLabel, "记下")).
				Transition(easeLook)
			press(send, 0.94)
			if text != "" {
				jewel(send, t, true).Style(style.Cursor(style.CursorPointer))
				// TODO(mygo 1.0): this handler changes keep, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				send.OnClick(func() {
					keep = true
				})
				press(send, 0.94)
			}
			send.Children(func() { glyph(iconSend, 16, style.Hex("#FFFFFF")) })
		}
		if w.inline {
			// One row, the tools at the foot of the words as these grow;
			// what is offered for a tag or a reference comes under it.
			ui.Row().Key("tools").Style(style.Gap(2), style.Align(style.End), style.Width(style.Fill)).Children(func() {
				input()
				ui.Row().Key("reads").Style(style.Height(size), style.Align(style.Center), style.NoShrink(true)).Children(reads)
				tools()
				ui.Box().Style(style.Width(4))
				sendKey()
			})
		} else {
			input()
			ui.Row().Key("tools").Style(style.Gap(6), style.Align(style.Center), style.Width(style.Fill), style.Wrap(true), style.GapY(4)).Children(func() {
				tools()
				reads()
				ui.Spacer()
				sendKey()
			})
		}
		if keep && text != "" {
			a.later(w.save)
		}
	})
	if p.focused && p.offerOf != "" {
		a.offerList(w.key, p, func(list ui.Element) ui.Element {
			return list.AttachTo(box, style.AnchorBottomLeft, style.AnchorTopLeft).Style(style.Margin(6, 0))
		}, take)
	}
}

// writeOffers finds what the words' end offers in a card to write: a
// [[ begun the things to link to, a # the tags used last, an @ the clips
// named so.
func (a *app) writeOffers(p *caretPick, draft string) {
	if part, at, ok := linkBegun(draft); ok {
		p.offer("[["+part, a.linkCaretOffers(part, ""), at, len(draft))
		return
	}
	if part, ok := beingWritten(draft, "#"); ok {
		var offers []caretOffer
		for _, tag := range a.recentTags(part, 6) {
			offers = append(offers, caretOffer{name: "#" + tag, where: "标签", tag: tag})
		}
		p.offer("#"+part, offers, len(draft)-len(part), len(draft))
		return
	}
	if part, ok := beingWritten(draft, "@"); ok {
		var offers []caretOffer
		for _, cl := range a.clipsNamed(part, 5) {
			offers = append(offers, caretOffer{name: refName(cl), where: "引用", link: clipScheme + cl.ID})
		}
		p.offer("@"+part, offers, len(draft)-len(part)-1, len(draft))
		return
	}
	p.offer("", nil, 0, 0)
}

var numberedLine = regexp.MustCompile(`^\d+\. `)

// beingWritten tells whether a draft ends in a word begun with mark (a #
// or an @) and not yet finished, with no space after it, and gives what
// follows the mark.
func beingWritten(draft, mark string) (string, bool) {
	i := strings.LastIndex(draft, mark)
	if i < 0 || strings.ContainsAny(draft[i:], " \n\t　") {
		return "", false
	}
	return draft[i+len(mark):], true
}

// recentTags are the tags of the notes and clips, those used last first,
// that begin with part: n at most.
func (a *app) recentTags(part string, n int) []string {
	var out []string
	for _, cl := range a.clipsByTime() {
		for _, tag := range cl.Tags {
			if len(out) < n && strings.HasPrefix(tag, part) && tag != part && !slices.Contains(out, tag) {
				out = append(out, tag)
			}
		}
	}
	return out
}

// clipsNamed are the notes and clips kept last whose name has part in
// it: n at most.
func (a *app) clipsNamed(part string, n int) []*library.Clip {
	var out []*library.Clip
	for _, cl := range a.clipsByTime() {
		if len(out) < n && strings.Contains(strings.ToLower(refName(cl)), strings.ToLower(part)) {
			out = append(out, cl)
		}
	}
	return out
}

// clipsByTime are the notes and clips, those kept last first: as the
// library holds them (it was a copy of them all, sorted again, at every
// letter typed after a # or a [[).
func (a *app) clipsByTime() []*library.Clip { return a.lib.Clips }

// refName is the name a clip is referred to by in a note: its label,
// short, with no space, for the name ends where a space is.
func refName(cl *library.Clip) string {
	name := strings.Join(strings.Fields(refToken.ReplaceAllString(cl.Label(), "")), "")
	if r := []rune(name); len(r) > 16 {
		name = string(r[:16])
	}
	return name
}

// clipRef is a reference to a clip in a note's text: <clip:id>.
var clipRef = regexp.MustCompile(`<clip:([^>\s]+)>`)

// resolveRefs writes the references chosen in a draft (@name) as they are
// kept (<clip:id>), and forgets them.
func (a *app) resolveRefs(text string) string {
	for name, token := range a.writeRefs {
		text = strings.ReplaceAll(text, name, token)
	}
	a.writeRefs = nil
	return text
}

// noteText shows a note's words: as they are, or, where they are marked
// (bold, lists), as the marks say; the notes it refers to are under the
// words, each going to its note.
func (a *app) noteText(text string, size float32, lines int) {
	var refs []*library.Clip
	for _, m := range clipRef.FindAllStringSubmatch(text, -1) {
		if cl := a.lib.Find(m[1]); cl != nil && !slices.Contains(refs, cl) {
			refs = append(refs, cl)
		}
	}
	body := strings.TrimSpace(refToken.ReplaceAllString(text, ""))
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch {
	case body == "":
	case noteHasMarks(body): // as noteMarked tells, read off the text (memos.go)
		// TODO(mygo 1.0): markdownView no longer takes a context: give the key to the element it makes with .Key
		markdownView(body, size)
	default:
		ui.Text(body).Style(style.FontSize(size), style.LineHeight(1.65), style.MaxLines(lines), style.Width(style.Fill))
	}
	for _, cl := range refs {
		b := ui.Row().Key("ref:"+cl.ID).Style(style.Gap(6), style.Align(style.Center), style.Cursor(style.CursorPointer)).Label("前往引用 " + refName(cl)).Tooltip("打开这条")
		ink := style.Palette.TextMuted
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if b.Hovered() {
			ink = style.Palette.Accent
		}
		b.OnClick(func() {
			a.later(func() {
				a.openList(kindAll, "")
				a.libSel = cl.ID
			})
		})
		b.Children(func() {
			ui.Text("↗").Style(style.FontSize(textSmall), style.TextColor(ink))
			ui.Text(cl.Label()).Style(style.FontSize(textSmall), style.TextColor(ink), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
		})
	}
	// The topics, maps and skills it links to, each going there.
	// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	for _, link := range tokenLinks(text) {
		tip := "打开导图里的这一处"
		switch {
		case strings.HasPrefix(link, skillScheme):
			tip = "打开这个技能"
		case !strings.HasPrefix(link, nodeScheme):
			continue
		}
		_, label := a.linkLabel(link)
		b := ui.Row().Key("ref:"+link).Style(style.Gap(6), style.Align(style.Center), style.Cursor(style.CursorPointer)).Label("前往链接 " + label).Tooltip(tip)
		ink := style.Palette.TextMuted
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if b.Hovered() {
			ink = style.Palette.Accent
		}
		b.OnClick(func() {
			a.later(func() { a.openLink(link) })
		})
		b.Children(func() {
			ui.Text("↗").Style(style.FontSize(textSmall), style.TextColor(ink))
			ui.Text(label).Style(style.FontSize(textSmall), style.TextColor(ink), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
		})
	}
}

// noteMarked tells a note with marks to show by: bold, or a list.
var noteMarked = regexp.MustCompile(`\*\*[^*\n]+\*\*|(?m)^(- |\d+\. )`)
