package takein

import (
	"bytes"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// looksFlomo tells whether an HTML file is flomo's export: a list of
// memos, each a time and its content.
func looksFlomo(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return bytes.Contains(data, []byte(`class="memo"`)) && bytes.Contains(data, []byte(`class="time"`))
}

// readFlomo reads flomo's export: each memo a note, its time, its words
// as Markdown and its pictures, which are in the folder beside the file.
func readFlomo(path string) (*Export, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	doc, err := html.Parse(f)
	if err != nil {
		return nil, err
	}
	e := &Export{From: "flomo"}
	dir := filepath.Dir(path)
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && hasClass(n, "memo") {
			if note, ok := flomoMemo(n, dir); ok {
				e.Notes = append(e.Notes, note)
			}
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	// flomo lists the newest first: kept the oldest first, the newest is
	// at the head of 收集 as it was there.
	slices.Reverse(e.Notes)
	return e, nil
}

func flomoMemo(m *html.Node, dir string) (Note, bool) {
	var n Note
	for c := m.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			continue
		}
		switch {
		case hasClass(c, "time"):
			if t, ok := parseTime(strings.TrimSpace(textOf(c))); ok {
				n.Created = t
			}
		case hasClass(c, "content"):
			n.Text = strings.TrimSpace(markdownOf(c))
		case hasClass(c, "files"):
			eachImage(c, func(src string) {
				if u, err := url.PathUnescape(src); err == nil {
					src = u
				}
				p := filepath.Join(dir, filepath.FromSlash(src))
				if _, err := os.Stat(p); err == nil {
					n.Files = append(n.Files, p)
				}
			})
		}
	}
	for i := range n.Files {
		if n.Text != "" {
			n.Text += "\n"
		}
		n.Text += FileMark(i)
	}
	return n, n.Text != ""
}

func hasClass(n *html.Node, class string) bool {
	for _, a := range n.Attr {
		if a.Key == "class" && slices.Contains(strings.Fields(a.Val), class) {
			return true
		}
	}
	return false
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func eachImage(n *html.Node, do func(src string)) {
	if n.Type == html.ElementNode && n.Data == "img" {
		if src := attr(n, "src"); src != "" && !strings.Contains(src, "://") {
			do(src)
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		eachImage(c, do)
	}
}

func textOf(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

// markdownOf writes a memo's HTML as Markdown: paragraphs a line each,
// lists, bold, struck, code, quotes, and a link's words with its address.
func markdownOf(n *html.Node) string {
	var b strings.Builder
	var walk func(n *html.Node, list string, depth int)
	inline := func(n *html.Node, walkKids func()) {
		mark := map[string]string{"strong": "**", "b": "**", "em": "*", "i": "*", "s": "~~", "del": "~~", "code": "`", "mark": "=="}[n.Data]
		b.WriteString(mark)
		walkKids()
		b.WriteString(mark)
	}
	walk = func(n *html.Node, list string, depth int) {
		kids := func(list string, depth int) {
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c, list, depth)
			}
		}
		switch n.Type {
		case html.TextNode:
			b.WriteString(n.Data)
			return
		case html.ElementNode:
		default:
			kids(list, depth)
			return
		}
		switch n.Data {
		case "p", "div", "h1", "h2", "h3", "h4":
			if n.Data[0] == 'h' {
				b.WriteString(strings.Repeat("#", int(n.Data[1]-'0')) + " ")
			}
			kids(list, depth)
			b.WriteString("\n")
		case "br":
			b.WriteString("\n")
		case "ul", "ol":
			kids(n.Data, depth+1)
		case "li":
			b.WriteString(strings.Repeat("  ", max(depth-1, 0)))
			if list == "ol" {
				i := 1
				for s := n.PrevSibling; s != nil; s = s.PrevSibling {
					if s.Type == html.ElementNode && s.Data == "li" {
						i++
					}
				}
				b.WriteString(itoa(i) + ". ")
			} else {
				b.WriteString("- ")
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.ElementNode && (c.Data == "p" || c.Data == "div") {
					for g := c.FirstChild; g != nil; g = g.NextSibling {
						walk(g, list, depth)
					}
					continue
				}
				if c.Type == html.ElementNode && (c.Data == "ul" || c.Data == "ol") {
					b.WriteString("\n")
				}
				walk(c, list, depth)
			}
			if !strings.HasSuffix(b.String(), "\n") {
				b.WriteString("\n")
			}
		case "blockquote":
			start := b.Len()
			kids(list, depth)
			quoted := strings.TrimRight(b.String()[start:], "\n")
			s := b.String()[:start]
			b.Reset()
			b.WriteString(s)
			b.WriteString("> " + strings.ReplaceAll(quoted, "\n", "\n> ") + "\n")
		case "a":
			start := b.Len()
			kids(list, depth)
			words := b.String()[start:]
			if href := attr(n, "href"); href != "" && href != words && strings.Contains(href, "://") {
				b.WriteString(" " + href)
			}
		case "strong", "b", "em", "i", "s", "del", "code", "mark":
			inline(n, func() { kids(list, depth) })
		case "img", "script", "style":
		default:
			kids(list, depth)
		}
	}
	walk(n, "", 0)
	return b.String()
}

func itoa(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	return itoa(i/10) + string(rune('0'+i%10))
}
