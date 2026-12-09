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
	hint                    string                 // a faint line under the words while there are none: what the field takes
}

func (a *app) writeCard(w writeCard) {
	defer wrote(inLib)
	c := ui.Current()
	t := themeNow(c)
	box := ui.Column().Key(w.key).Style(style.Radius(radiusCard+2), style.Padding(14, 14, 10, 18), style.Gap(2), style.Width(style.Fill), style.NoShrink(true), style.Background(cardColor(t)), style.BorderWidth(1.5), style.BorderColor(style.Palette.
		Text.Alpha(0))).Style(easeLook)
	if w.inline {
		box.Style(style.Radius(radiusPill)).Style(style.Padding(2.5, 4.5, 2.5, 12.5)).Style(style.Gap(0)).Style(style.MinHeight(36)).Style(style.Justify(style.Center))
	}
	if w.over {
		// It floats: come forward from the line it was, its edge drawn.
		floated(box.Style(style.Shadow(style.BoxShadow{})), t)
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
		defer wrote(inLib)
		defer wroteAt(w.draft)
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
		save := func() {
			commitTyping(w.draft)
			if strings.TrimSpace(*w.draft) != "" {
				w.save()
				touch()
			}
		}
		input := func() {
			defer wrote(inLib)
			field := textAreaBase(w.draft).Lines(lines, 6).Placeholder(w.placeholder)
			if w.paste != nil {
				field.OnPaste(w.paste)
			}
			in := field.Key(w.key+"-input").
				Style(style.FontSize(15), style.LineHeight(1.6), style.Width(style.Fill)).Label(w.label)
			if w.inline {
				in.Style(style.FontSize(textBody)).Style(style.Grow(1)).Style(style.Basis(0)).Style(style.MinWidth(60)).Style(style.Margin(0, 0, 4.5))
			}
			if !w.over { // what floats is told by its flat edge (lifted)
				captureFocus(box, in)
			}
			focused := fieldFocused(w.draft)
			if w.focused != nil && focused {
				w.focused()
			}
			p.focused = focused
			// The keys of what is offered come first (OnKey runs the last
			// given first: given after Return's, this one).
			if w.enterSaves {
				in.OnKey(func(ev ui.KeyEvent) bool {
					if ev.Key == ui.KeyEnter && ev.Mods&ui.Shift == 0 {
						a.later(w.save)
						touch()
						return true
					}
					return false
				})
			}
			in.OnKey(func(ev ui.KeyEvent) bool {
				if p.key(ev.Key, ev.Mods, take) {
					touch()
					return true
				}
				return false
			})
			if w.esc != nil && !offering {
				in.OnShortcut(0, ui.KeyEscape, func() {
					defer touch()
					w.esc()
				})
			}
			if a.writeRefocus == w.key {
				a.writeRefocus = ""
				sendFocus(w.draft, in) // ⌘J over the canvas too

			}
			in.OnShortcut(ui.Cmd, ui.KeyEnter, save)
		}
		text := strings.TrimSpace(*w.draft)
		size := float32(28)
		if w.inline {
			size = 28
		}
		tools := func() {
			tool := func(key, mark string, ic icon, tip string, click func()) {
				b := ui.Box().Key(key).Style(style.Width(size), style.Height(size)).Style(style.Radius(radiusPill), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer), style.Background(style.Palette.
					Text.Alpha(0))).Label(key).Tooltip(tip)

				hoverLook(b)
				b.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.05))))
				// Quiet till pointed at: in the ink and bold they were a row of
				// black marks over the words, which the user found no
				// invitation to write (0.118.2).
				ink := faint(t)
				if hovered(b) {
					ink = ink2(t)
				}
				b.OnClick(func() {
					defer wrote(inLib)
					click()
					a.writeRefocus = w.key // writing goes on
					touch()
				})
				b.Children(func() {
					switch {
					case mark == "B":
						ui.Text(mark).Style(style.FontSize(14), style.FontWeight(600), style.TextColor(ink)).PassThrough(true)
					case mark != "":
						mono(ui.Text(mark).Style(style.FontSize(13), style.TextColor(ink)).PassThrough(true))
					default:
						glyph(ic, 15, ink)
					}
				})
			}
			line := func(lead string) {
				defer wroteAt(w.draft) // a new line beginning so, or the first
				d := *w.draft
				if d != "" && !strings.HasSuffix(d, "\n") {
					d += "\n"
				}
				*w.draft = d + lead
			}
			add := func(s string) { defer wroteAt(w.draft); *w.draft = strings.TrimRight(*w.draft, " ") + " " + s }
			tool("加标签", "#", 0, "加一个 #标签：会列出最近用过的", func() { add("#") })
			tool(w.fileLabel, "", iconImage, "收一张图片或一个文件（也可以直接粘贴或拖进来）", func() {
				defer wrote(inServices)
				a.plat.OpenFile("选择图片或文件", nil, func(path string) {
					if path != "" {
						a.dropClips([]string{path})
					}
				})
			})
			tool("加粗", "B", 0, "加粗：在要加粗的字前后各加一次（**粗体**）", func() { defer wroteAt(w.draft); *w.draft += "**" })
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
			// Small and pale while there is nothing to keep: a gray block
			// as large as a key weighed on an empty card.
			send := ui.Box().Key("send").Style(style.Width(size+6), style.Height(size)).Style(style.NoShrink(true), style.Radius(radiusPill), style.Align(style.Center), style.Justify(style.Center), style.Background(blockFill(t))).Label(w.sendLabel).Tooltip(cmpOr(w.sendLabel, "记下")).
				Style(easeLook)
			press(send, 0.94)
			// A keyboard may hold the words still (an English word Gboard
			// gives at a space), which go with the focus: the field keeps
			// it, and save takes them (commitTyping). The views are not made
			// anew while it composes (fieldsBefore), so the key takes a tap
			// with no words seen too, and save leaves an empty line be.
			send.KeepFocus().OnClick(save)
			if text != "" {
				jewel(send, t, true).Style(style.Cursor(style.CursorPointer))
				press(send, 0.94)
			}
			send.Children(func() {
				if text != "" {
					glyph(iconSend, 14, style.Hex("#FFFFFF"))
				} else {
					glyph(iconSend, 14, faint(t))
				}
			})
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
			if w.hint != "" && text == "" {
				ui.Text(w.hint).Style(style.FontSize(textCaption), style.LineHeight(1.5), style.TextColor(faint(t)))
			}
			// The tools at the left, quiet; at the right what the words are
			// kept as, by the key that keeps them.
			ui.Row().Key("tools").Style(style.Gap(2), style.Align(style.Center), style.Width(style.Fill), style.Wrap(true), style.GapY(4), style.Margin(8, 0, 0)).Children(func() {
				tools()
				ui.Spacer()
				reads()
				ui.Box().Style(style.Width(4))
				sendKey()
			})
		}
	})
	if p.focused && p.offerOf != "" {
		a.offerList(w.key, p, box, ui.Placement{Offset: 6}, take)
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
	defer wrote(inLib | inMemo)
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
	defer wrote(inLib)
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
	defer wrote(inLib | inMemo)
	var refs []*library.Clip
	for _, m := range clipRef.FindAllStringSubmatch(text, -1) {
		if cl := a.lib.Find(m[1]); cl != nil && !slices.Contains(refs, cl) {
			refs = append(refs, cl)
		}
	}
	body := strings.TrimSpace(refToken.ReplaceAllString(text, ""))
	switch {
	case body == "":
	case noteHasMarks(body): // as noteMarked tells, read off the text (memos.go)
		markdownView(body, size)
	default:
		ui.Text(body).Style(style.FontSize(size), style.LineHeight(1.65), style.MaxLines(lines), style.Width(style.Fill))
	}
	for _, cl := range refs {
		b := ui.Row().Key("ref:"+cl.ID).Style(style.Gap(6), style.Align(style.Center), style.Cursor(style.CursorPointer)).Label("前往引用 " + refName(cl)).Tooltip("打开这条")
		b.Style(style.TextColor(style.Palette.TextMuted), style.Hover(style.TextColor(style.Palette.Accent)))
		b.OnClick(func() {
			a.later(func() {
				defer wrote(inLib)
				a.openList(kindAll, "")
				a.libSel = cl.ID
			})
		})
		b.Children(func() {
			defer wrote(inLib | inMemo)
			ui.Text("↗").Style(style.FontSize(textSmall))
			ui.Text(cl.Label()).Style(style.FontSize(textSmall), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
		})
	}
	// The topics, maps and skills it links to, each going there.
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
		b.Style(style.TextColor(style.Palette.TextMuted), style.Hover(style.TextColor(style.Palette.Accent)))
		b.OnClick(func() {
			a.later(func() { a.openLink(link) })
		})
		b.Children(func() {
			ui.Text("↗").Style(style.FontSize(textSmall))
			ui.Text(label).Style(style.FontSize(textSmall), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
		})
	}
}

// noteMarked tells a note with marks to show by: bold, or a list.
var noteMarked = regexp.MustCompile(`\*\*[^*\n]+\*\*|(?m)^(- |\d+\. )`)
