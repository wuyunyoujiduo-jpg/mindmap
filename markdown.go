package main

import (
	"html"
	"regexp"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The AI answers in Markdown, which its chat shows formatted: headings,
// lists, quotes, code, tables and rules, with bold, italic, struck,
// code and linked text within lines.

// mdBlock is a block of a Markdown text.
type mdBlock struct {
	kind  string // "p", "h", "li", "ol", "quote", "code", "table", "hr"
	level int    // a heading's level; a list item's indent
	mark  string // an ordered item's number
	text  string
	rows  [][]string // a table's, the header first
}

var (
	mdHeading  = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	mdBullet   = regexp.MustCompile(`^(\s*)[-*+]\s+(.*)$`)
	mdOrdered  = regexp.MustCompile(`^(\s*)(\d+)[.)]\s+(.*)$`)
	mdRule     = regexp.MustCompile(`^\s*(?:(?:-\s*){3,}|(?:\*\s*){3,}|(?:_\s*){3,})$`)
	mdTableSep = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?\s*$`)
	// mdIndent is spaces written as entities at a line's start, as a
	// text pasted from a converter keeps a list item's second line:
	// "&#32;&#32;都要有出处". It is the item's, not a paragraph of its own.
	mdIndent = regexp.MustCompile(`^(?:&#32;|&#x20;|&nbsp;|&#160;|\s)+`)
)

// parseMarkdown splits a Markdown text into blocks.
func parseMarkdown(src string) []mdBlock {
	var blocks []mdBlock
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	para := func(text string) {
		if n := len(blocks); n > 0 && blocks[n-1].kind == "p" {
			blocks[n-1].text += "\n" + text
			return
		}
		blocks = append(blocks, mdBlock{kind: "p", text: text})
	}
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			blocks = append(blocks, mdBlock{kind: "gap"})
		case strings.HasPrefix(trimmed, "```"):
			lang := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(trimmed, "```")))
			var code []string
			for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```"); i++ {
				code = append(code, lines[i])
			}
			blocks = append(blocks, mdBlock{kind: "code", mark: lang, text: strings.Join(code, "\n")})
		case mdRule.MatchString(line):
			blocks = append(blocks, mdBlock{kind: "hr"})
		case mdHeading.MatchString(trimmed):
			m := mdHeading.FindStringSubmatch(trimmed)
			blocks = append(blocks, mdBlock{kind: "h", level: len(m[1]), text: m[2]})
		case mdBullet.MatchString(line):
			m := mdBullet.FindStringSubmatch(line)
			blocks = append(blocks, mdBlock{kind: "li", level: len(m[1]) / 2, text: m[2]})
		case mdOrdered.MatchString(line):
			m := mdOrdered.FindStringSubmatch(line)
			blocks = append(blocks, mdBlock{kind: "ol", level: len(m[1]) / 2, mark: m[2] + ".", text: m[3]})
		case strings.HasPrefix(trimmed, ">"):
			text := strings.TrimSpace(strings.TrimPrefix(trimmed, ">"))
			if n := len(blocks); n > 0 && blocks[n-1].kind == "quote" {
				blocks[n-1].text += "\n" + text
			} else {
				blocks = append(blocks, mdBlock{kind: "quote", text: text})
			}
		case strings.HasPrefix(trimmed, "|") && i+1 < len(lines) && mdTableSep.MatchString(lines[i+1]):
			b := mdBlock{kind: "table", rows: [][]string{tableCells(trimmed)}}
			for i += 2; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|"); i++ {
				b.rows = append(b.rows, tableCells(strings.TrimSpace(lines[i])))
			}
			i--
			blocks = append(blocks, b)
		default:
			if ind := mdIndent.FindString(trimmed); ind != "" {
				// Indented by entities: the second line of the list item it
				// follows straight on; else a paragraph, the spaces gone (a
				// first line indented after a list is no part of it).
				rest := strings.TrimSpace(trimmed[len(ind):])
				if k := len(blocks) - 1; k >= 0 && (blocks[k].kind == "li" || blocks[k].kind == "ol") {
					sep := ""
					if t := blocks[k].text; t != "" && rest != "" && t[len(t)-1] < 0x80 && rest[0] < 0x80 {
						sep = " " // words of a script that spaces them
					}
					blocks[k].text += sep + rest
					continue
				}
				trimmed = rest
			}
			para(trimmed)
		}
	}
	// Blank lines only separate blocks.
	var out []mdBlock
	for _, b := range blocks {
		if b.kind != "gap" {
			out = append(out, b)
		}
	}
	return out
}

func tableCells(line string) []string {
	line = strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|")
	cells := strings.Split(line, "|")
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return cells
}

// mdSpanStyle is how a run of a line is styled.
type mdSpanStyle struct {
	bold, italic, strike, code, link bool
}

var mdInline = regexp.MustCompile("\\\\[!-/:-@\\[-`{-~]|`[^`]+`|\\*\\*[^*]+\\*\\*|__[^_]+__|~~[^~]+~~|\\[[^\\]]+\\]\\([^)]+\\)|\\*[^*\\s][^*]*\\*")

// inlineSpans styles the runs of a line: **bold**, *italic*, ~~struck~~,
// `code` and [links](url), which show their text; a backslash before a
// punctuation mark, as \_, shows the mark as it is.
func inlineSpans(text string, size float32, color, accent, codeBg style.Color, base mdSpanStyle) []ui.Span {
	var spans []ui.Span
	add := func(s string, st mdSpanStyle) {
		if !st.code {
			s = html.UnescapeString(s) // &#32;, &amp;, &nbsp;: as a page shows them
		}
		if s == "" {
			return
		}
		sp := ui.Span{Text: s, Style: style.Of(style.FontSize(size), style.TextColor(color), style.Italic(st.italic), style.Strikethrough(st.strike))}
		if st.bold {
			sp.Weight = 700
		}
		if st.code {
			sp.Font, sp.Size, sp.Background = "monospace", size-1, codeBg
		}
		if st.link {
			sp.Color, sp.Underline = accent, true
		}
		spans = append(spans, sp)
	}
	last := 0
	for _, m := range mdInline.FindAllStringIndex(text, -1) {
		add(text[last:m[0]], base)
		tok := text[m[0]:m[1]]
		st := base
		switch {
		case strings.HasPrefix(tok, "\\"):
			add(tok[1:], base)
		case strings.HasPrefix(tok, "`"):
			st.code = true
			add(tok[1:len(tok)-1], st)
		case strings.HasPrefix(tok, "**"), strings.HasPrefix(tok, "__"):
			st.bold = true
			spans = append(spans, inlineSpans(tok[2:len(tok)-2], size, color, accent, codeBg, st)...)
		case strings.HasPrefix(tok, "~~"):
			st.strike = true
			spans = append(spans, inlineSpans(tok[2:len(tok)-2], size, color, accent, codeBg, st)...)
		case strings.HasPrefix(tok, "["):
			st.link = true
			add(tok[1:strings.Index(tok, "]")], st)
		default:
			st.italic = true
			spans = append(spans, inlineSpans(tok[1:len(tok)-1], size, color, accent, codeBg, st)...)
		}
		last = m[1]
	}
	add(text[last:], base)
	return spans
}

// mdColors are the colors a Markdown text shows in: its words, what is
// quieter (a list's marks, a quote), its links, the ground of its code,
// and the lines of its quotes and tables.
type mdColors struct{ text, muted, accent, code, line style.Color }

// markdownView shows a Markdown text at the font size, in the theme's
// colors.
func markdownView(src string, size float32) {
	markdownIn(src, size, mdColors{style.Palette.Text, style.Palette.TextMuted, style.Palette.Accent, style.Palette.Text.Alpha(0.08), style.Palette.Border})
}

// markdownIn shows a Markdown text at the font size in colors of its
// own, as on a slide, whose ground is not the theme's; its gaps and
// indents grow with a size larger than a page's text.
func markdownIn(src string, size float32, col mdColors) {
	c := ui.Current()
	t := c.Theme()
	u := max(1, size/13) // how much larger than a page's text
	line := func(text string, size float32, color style.Color, bold bool) ui.Element {
		spans := inlineSpans(text, size, color, col.accent, col.code, mdSpanStyle{bold: bold})
		if len(spans) == 0 {
			spans = []ui.Span{{Text: " ", Style: style.FontSize(size)}}
		}
		return ui.Spans(spans).Style(style.Wrap(true)).Selectable()
	}
	ui.Column().Style(style.Gap(6*u), style.Width(style.Fill)).Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, b := range parseMarkdown(src) {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c := c.Key(i)
			switch b.kind {
			case "h":
				hs := size + max(0, float32(4-b.level))*u
				line(c, b.text, hs, col.text, true).Style(style.Margin(4*u, 0, 0))
			case "li", "ol":
				mark := "•"
				if b.kind == "ol" {
					mark = b.mark
				}
				// TODO(mygo 1.0): .Padding(float32(b.level) * 14 * u) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row(c).Style(style.Gap(6*u), style.Padding(0, 0, 0, float32(b.level)*14*u)).Children(func() {
					// TODO(mygo 1.0): .TextColor(col.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(c, mark).Style(style.FontSize(size), style.TextColor(col.muted), style.NoShrink(true))
					line(c, b.text, size, col.text, false).Style(style.Grow(1))
				})
			case "quote":
				// TODO(mygo 1.0): .BorderColor(col.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box(c).Style(style.Padding(2*u, 0, 2*u, 10*u), style.BorderColor(col.line), style.Width(style.Fill), style.BorderWidth(0, 0, 0, 3*u)).Children(func() {
					line(c, b.text, size, col.muted, false)
				})
			case "code":
				// TODO(mygo 1.0): .Background(col.code) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box(c).Style(style.Padding(8*u, 10*u), style.Radius(6*u), style.Background(col.code), style.Width(style.Fill)).Children(func() {
					// TODO(mygo 1.0): ui.RichText(func() { … }) is made of the elements inside it in 1.0: give runs as data with ui.Spans(spans)
					ui.RichText(c, highlight(b.text, b.mark, size-1, t)...).Style(style.Font("monospace"), style.Wrap(true)).Selectable()
				})
			case "hr":
				ui.Divider(c)
			case "table":
				// TODO(mygo 1.0): .Border(col.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column(c).Style(style.Radius(6*u), style.BorderWidth(1), style.BorderColor(col.line), style.Width(style.Fill)).Children(func() {
					for r, row := range b.rows {
						rr := ui.Row(c.Key(r)).Style(style.Padding(4*u, 8*u), style.Gap(8*u))
						if r == 0 {
							// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
							rr.Style(style.Background(col.code))
						}
						rr.Children(func() {
							for k, cell := range row {
								line(c.Key(k), cell, size-1, col.text, r == 0).Style(style.Grow(1)).Style(style.Basis(0))
							}
						})
					}
				})
			default:
				line(c, b.text, size, col.text, false)
			}
		}
	})
}

// markdownPlain is a Markdown text as its words alone, a block a line:
// for where a few lines of it show small, as on a slide's card.
func markdownPlain(src string) string {
	var lines []string
	for _, b := range parseMarkdown(src) {
		text := b.text
		switch b.kind {
		case "hr", "table":
			continue
		case "code":
		default:
			var s strings.Builder
			for _, sp := range inlineSpans(b.text, 12, style.Color{}, style.Color{}, style.Color{}, mdSpanStyle{}) {
				s.WriteString(sp.Text)
			}
			text = s.String()
		}
		if b.kind == "li" || b.kind == "ol" {
			text = "· " + text
		}
		if text = strings.TrimSpace(text); text != "" {
			lines = append(lines, text)
		}
	}
	return strings.Join(lines, "\n")
}
