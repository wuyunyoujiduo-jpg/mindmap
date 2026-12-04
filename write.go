package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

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

func (a *app) writeCard(c *ui.Context, w writeCard) {
	t := c.Theme()
	box := ui.Column(c.Key(w.key)).Radius(radiusCard).Padding(10, 10, 8, 14).Gap(2).FillWidth().Shrink(0).
		Background(cardColor(t)).Border(1.5, t.Text.Alpha(0)).Transition(easeLook)
	if w.inline {
		box.Radius(radiusPill).Padding(2.5, 4.5, 2.5, 12.5).Gap(0).MinHeight(36).Justify(ui.Center)
	}
	if w.over {
		// It floats: come forward from the line it was, its edge drawn.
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
			in := ui.TextAreaBase(c.Key(w.key+"-input"), w.draft).Lines(lines, 6).
				Placeholder(w.placeholder).FontSize(textTitle).LineHeight(1.5).FillWidth().Label(w.label)
			if w.inline {
				in.FontSize(textBody).Grow(1).Basis(0).MinWidth(60).Margin(0, 0, 4.5)
			}
			if w.paste != nil {
				in.OnPaste(w.paste)
			}
			if !w.over { // what floats is told by its shadow, not by a line
				captureFocus(c, box, in)
			}
			if w.focused != nil && in.Focused() {
				w.focused()
			}
			p.focused = in.Focused()
			in.HandleInput(func(ev ui.InputEvent) bool {
				return ev.Kind == ui.InputKeyDown && p.key(ev.Key, ev.Mods, take)
			})
			if w.esc != nil && !offering && in.Shortcut(0, ui.KeyEscape) {
				w.esc()
			}
			if a.writeRefocus == w.key {
				a.writeRefocus = ""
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
				b := ui.Box(c.Key(key)).Size(size, size).Radius(radiusPill).Center().Cursor(ui.CursorPointer).Label(key).Tooltip(tip).
					Background(t.Text.Alpha(0))
				hoverLook(b)
				ink := t.TextMuted
				if b.Hovered() {
					b.Background(t.Text.Alpha(0.05))
					ink = t.Text
				}
				if b.Clicked() {
					click()
					a.writeRefocus = w.key // writing goes on
				}
				b.Children(func() {
					if mark != "" {
						ui.Text(c, mark).FontSize(16).FontWeight(700).TextColor(ink).PassThrough()
					} else {
						glyph(c, ic, 17, ink)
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
				ui.Box(c).Width(1).Height(16).Margin(0, 4).Background(hairline(t))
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
				ui.Box(c).Width(1).Height(16).Margin(0, 4).Background(hairline(t))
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
			send := ui.Box(c.Key("send")).Size(52-(32-size)*2, size).Shrink(0).Radius(radiusPill).Center().Label(w.sendLabel).Tooltip(cmpOr(w.sendLabel, "记下")).
				Background(t.Text.Alpha(0.12)).Transition(easeLook)
			press(send, 0.94)
			if text != "" {
				jewel(send, t, true).Cursor(ui.CursorPointer)
				if send.Clicked() {
					keep = true
				}
				press(send, 0.94)
			}
			send.Children(func() { glyph(c, iconSend, 16, ui.Hex("#FFFFFF")) })
		}
		if w.inline {
			// One row, the tools at the foot of the words as these grow;
			// what is offered for a tag or a reference comes under it.
			ui.Row(c.Key("tools")).Gap(2).AlignItems(ui.End).FillWidth().Children(func() {
				input()
				ui.Row(c.Key("reads")).Height(size).AlignItems(ui.Center).Shrink(0).Children(reads)
				tools()
				ui.Box(c).Width(4)
				sendKey()
			})
		} else {
			input()
			ui.Row(c.Key("tools")).Gap(6).AlignItems(ui.Center).FillWidth().Wrap().GapY(4).Children(func() {
				tools()
				reads()
				ui.Spacer(c)
				sendKey()
			})
		}
		if keep && text != "" {
			a.later(w.save)
		}
	})
	if p.focused && p.offerOf != "" {
		a.offerList(c, w.key, p, func(list ui.Element) ui.Element {
			return list.AttachTo(box, ui.AnchorBottomLeft, ui.AnchorTopLeft).Margin(6, 0)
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
func (a *app) noteText(c *ui.Context, text string, size float32, lines int) {
	t := c.Theme()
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
		markdownView(c.Key("marked"), body, size)
	default:
		ui.Text(c, body).FontSize(size).LineHeight(1.65).Wrap().MaxLines(lines).FillWidth()
	}
	for _, cl := range refs {
		b := ui.Row(c.Key("ref:" + cl.ID)).Gap(6).AlignItems(ui.Center).Cursor(ui.CursorPointer).Label("前往引用 " + refName(cl)).Tooltip("打开这条")
		ink := t.TextMuted
		if b.Hovered() {
			ink = t.Accent
		}
		if b.Clicked() {
			a.later(func() {
				a.openList(kindAll, "")
				a.libSel = cl.ID
			})
		}
		b.Children(func() {
			ui.Text(c, "↗").FontSize(textSmall).TextColor(ink)
			ui.Text(c, cl.Label()).FontSize(textSmall).TextColor(ink).SingleLine().Shrink(1).MinWidth(0)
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
		b := ui.Row(c.Key("ref:" + link)).Gap(6).AlignItems(ui.Center).Cursor(ui.CursorPointer).Label("前往链接 " + label).Tooltip(tip)
		ink := t.TextMuted
		if b.Hovered() {
			ink = t.Accent
		}
		if b.Clicked() {
			a.later(func() { a.openLink(link) })
		}
		b.Children(func() {
			ui.Text(c, "↗").FontSize(textSmall).TextColor(ink)
			ui.Text(c, label).FontSize(textSmall).TextColor(ink).SingleLine().Shrink(1).MinWidth(0)
		})
	}
}

// noteMarked tells a note with marks to show by: bold, or a list.
var noteMarked = regexp.MustCompile(`\*\*[^*\n]+\*\*|(?m)^(- |\d+\. )`)
