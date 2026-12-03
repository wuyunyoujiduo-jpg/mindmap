package main

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/richtext"
)

// A clip's words are edited as they show (cliprich.go): a line led by "# "
// a heading, by "- " an item, **words** bold, a link a link, as the user
// types them, and kept as the same plain words, which a card, the search
// and the AI read as they always did. The rich text editor's own Markdown
// was no such thing: it escaped a_b and #标签 into a\_b and \#标签, made
// two lines one and dropped the spaces a line began with. So the clip's
// words are read here a line a paragraph, and written back as they were
// read, nothing added; a clip whose words would not come back the same is
// edited as plain words, as before (clipRichOK).

// clipLink is a link of a thought's words, as refToken keeps it.
var clipLink = regexp.MustCompile(`^<((?:clip|mindmap|skill):[^>\n]+)>`)

// mdLink is a link of Markdown, [words](address).
var mdLink = regexp.MustCompile(`^\[([^\]\n]+)\]\(([^()\s]+)\)`)

// bareURL is an address written as it is.
var bareURL = regexp.MustCompile(`^https?://[^\s<>"'，。；！？、）】」』]+`)

// clipTagAt is a #tag at the start of what is left, as memoTag finds it.
var clipTagAt = regexp.MustCompile(`^#[^\s#，。,.!！?？;；:：、（）()\[\]{}"'“”<>]+`)

var (
	lineHeading = regexp.MustCompile(`^(#{1,6}) `)
	lineTask    = regexp.MustCompile(`^((?:  )*)- \[([ xX])\] `)
	lineBullet  = regexp.MustCompile(`^((?:  )*)- `)
	lineNumber  = regexp.MustCompile(`^((?:  )*)(\d{1,3})\. `)
	lineQuote   = regexp.MustCompile(`^> `)
)

// parseClipText is the rich text of a clip's words; label names a link.
func parseClipText(s string, label func(link string) string) richtext.Text {
	var paras []richtext.Paragraph
	lines := strings.Split(s, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if strings.HasPrefix(line, "```") { // a block of code, as it is
			end := -1
			for j := i + 1; j < len(lines); j++ {
				if strings.HasPrefix(lines[j], "```") {
					end = j
					break
				}
			}
			if end > i && strings.TrimSpace(line) == "```" && strings.TrimSpace(lines[end]) == "```" {
				for _, l := range lines[i+1 : end] {
					paras = append(paras, richtext.Paragraph{Style: richtext.ParagraphStyle{CodeBlock: true}, Runs: []richtext.Run{{Text: l}}})
				}
				i = end
				continue
			}
		}
		var st richtext.ParagraphStyle
		rest := line
		if m := lineHeading.FindStringSubmatch(line); m != nil {
			st.Heading, rest = len(m[1]), line[len(m[0]):]
		} else if m := lineTask.FindStringSubmatch(line); m != nil {
			st.List, st.Indent, st.Checked, rest = richtext.Tasks, len(m[1])/2, m[2] != " ", line[len(m[0]):]
		} else if m := lineBullet.FindStringSubmatch(line); m != nil {
			st.List, st.Indent, rest = richtext.Bullets, len(m[1])/2, line[len(m[0]):]
		} else if m := lineNumber.FindStringSubmatch(line); m != nil {
			st.List, st.Indent, rest = richtext.Numbers, len(m[1])/2, line[len(m[0]):]
		} else if lineQuote.MatchString(line) {
			st.Quote, rest = true, line[2:]
		}
		paras = append(paras, richtext.Paragraph{Style: st, Runs: parseClipInline(rest, label)})
	}
	return richtext.TextOf(paras...)
}

// parseClipInline is the runs of a line's words.
func parseClipInline(s string, label func(link string) string) []richtext.Run {
	var runs []richtext.Run
	var plain strings.Builder
	flush := func() {
		if plain.Len() > 0 {
			runs = append(runs, richtext.Run{Text: plain.String()})
			plain.Reset()
		}
	}
	add := func(text string, a richtext.Attributes) {
		flush()
		runs = append(runs, richtext.Run{Text: text, Attributes: a})
	}
	for i := 0; i < len(s); {
		rest := s[i:]
		prev, _ := utf8.DecodeLastRuneInString(s[:i])
		atWord := i == 0 || unicode.IsSpace(prev)
		switch {
		case rest[0] == '<':
			if m := clipLink.FindStringSubmatch(rest); m != nil {
				add(label(m[1]), richtext.Attributes{Link: m[1]})
				i += len(m[0])
				continue
			}
		case rest[0] == '[':
			if m := mdLink.FindStringSubmatch(rest); m != nil && !refScheme(m[2]) {
				add(m[1], richtext.Attributes{Link: m[2]})
				i += len(m[0])
				continue
			}
		case rest[0] == 'h':
			if m := bareURL.FindString(rest); m != "" && atWordStart(s, i) {
				add(m, richtext.Attributes{Link: m})
				i += len(m)
				continue
			}
		case rest[0] == '#' && atWord:
			if m := clipTagAt.FindString(rest); m != "" {
				add(m, richtext.Attributes{Tag: m[1:]})
				i += len(m)
				continue
			}
		case rest[0] == '`':
			if j := strings.IndexByte(rest[1:], '`'); j > 0 {
				add(rest[1:1+j], richtext.Attributes{Code: true})
				i += j + 2
				continue
			}
		case strings.HasPrefix(rest, "**"):
			if j := strings.Index(rest[2:], "**"); j > 0 && trimmed(rest[2:2+j]) {
				add(rest[2:2+j], richtext.Attributes{Weight: 700})
				i += j + 4
				continue
			}
		case strings.HasPrefix(rest, "~~"):
			if j := strings.Index(rest[2:], "~~"); j > 0 && trimmed(rest[2:2+j]) {
				add(rest[2:2+j], richtext.Attributes{Strikethrough: true})
				i += j + 4
				continue
			}
		case rest[0] == '*' && !wordRune(prev):
			if j := strings.IndexByte(rest[1:], '*'); j > 0 && trimmed(rest[1:1+j]) && !strings.Contains(rest[1:1+j], "*") {
				after, _ := utf8.DecodeRuneInString(rest[2+j:])
				if !wordRune(after) {
					add(rest[1:1+j], richtext.Attributes{Italic: true})
					i += j + 2
					continue
				}
			}
		}
		r, size := utf8.DecodeRuneInString(rest)
		plain.WriteRune(r)
		i += size
	}
	flush()
	return runs
}

func atWordStart(s string, i int) bool {
	if i == 0 {
		return true
	}
	prev, _ := utf8.DecodeLastRuneInString(s[:i])
	return !wordRune(prev) || prev > unicode.MaxASCII
}

// wordRune tells whether r is a letter or a figure of a word written in
// Latin letters: *x* between two of them is no emphasis (2*3*4).
func wordRune(r rune) bool {
	return r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) || r == '_'
}

// trimmed tells whether s neither begins nor ends with a space.
func trimmed(s string) bool { return s != "" && strings.TrimSpace(s) == s }

func refScheme(link string) bool {
	return strings.HasPrefix(link, clipScheme) || strings.HasPrefix(link, nodeScheme) || strings.HasPrefix(link, skillScheme)
}

// clipTextOf is a clip's words as the rich text holds them, nothing
// added: what parseClipText reads back the same. label names a link, as
// parseClipText was given it.
func clipTextOf(t richtext.Text, label func(link string) string) string {
	var b strings.Builder
	number := map[int]int{} // the next figure of a list, by its level
	code := false           // within a block of code
	first := true
	for _, p := range t.Paragraphs() {
		st := p.Style
		if code && !st.CodeBlock {
			b.WriteString("\n```")
			code = false
		}
		if !first {
			b.WriteByte('\n')
		}
		first = false
		if st.CodeBlock {
			if !code {
				b.WriteString("```\n")
				code = true
			}
			for _, r := range p.Runs {
				b.WriteString(r.Text)
			}
			continue
		}
		if st.List != richtext.Numbers {
			clear(number)
		}
		indent := strings.Repeat("  ", st.Indent)
		switch {
		case st.Heading > 0:
			b.WriteString(strings.Repeat("#", min(st.Heading, 6)) + " ")
		case st.List == richtext.Tasks:
			mark := " "
			if st.Checked {
				mark = "x"
			}
			b.WriteString(indent + "- [" + mark + "] ")
		case st.List == richtext.Bullets:
			b.WriteString(indent + "- ")
		case st.List == richtext.Numbers:
			for l := range number {
				if l > st.Indent {
					delete(number, l)
				}
			}
			number[st.Indent]++
			b.WriteString(indent + strconv.Itoa(number[st.Indent]) + ". ")
		case st.Quote:
			b.WriteString("> ")
		}
		for _, r := range p.Runs {
			b.WriteString(runText(r, label))
		}
	}
	if code {
		b.WriteString("\n```")
	}
	return b.String()
}

// runText is a run's words with the marks of what it is.
func runText(r richtext.Run, label func(link string) string) string {
	s := strings.ReplaceAll(r.Text, string(richtext.ObjectReplacement), "") // a picture pasted: not kept in words
	a := r.Attributes
	if s == "" {
		return ""
	}
	switch {
	case a.Link != "" && refScheme(a.Link):
		// Its name is the app's (label): words typed by it, or in it, are
		// the user's, and kept round the link.
		if name := label(a.Link); name != "" && s != name {
			if i := strings.Index(s, name); i >= 0 {
				return s[:i] + "<" + a.Link + ">" + s[i+len(name):]
			}
		}
		return "<" + a.Link + ">"
	case a.Link != "" && strings.Contains(s, a.Link):
		// as written, with what was typed by it
	case a.Link != "":
		s = "[" + s + "](" + a.Link + ")"
	case a.Code:
		return "`" + s + "`"
	}
	// Marks go round the words, the spaces at their ends outside: ** a**
	// is no bold when read again.
	lead := s[:len(s)-len(strings.TrimLeft(s, " "))]
	s = strings.TrimLeft(s, " ")
	tail := s[len(strings.TrimRight(s, " ")):]
	s = strings.TrimRight(s, " ")
	if s == "" {
		return lead + tail
	}
	if a.Strikethrough {
		s = "~~" + s + "~~"
	}
	if a.Italic {
		s = "*" + s + "*"
	}
	if a.Bold() {
		s = "**" + s + "**"
	}
	return lead + s + tail
}

// clipRichOK tells whether a clip's words are edited as they show: read
// and written back, they are the same.
func clipRichOK(s string, label func(string) string) bool {
	return clipTextOf(parseClipText(s, label), label) == s
}
