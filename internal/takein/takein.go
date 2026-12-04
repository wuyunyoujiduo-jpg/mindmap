// Package takein reads the notes other apps export, as their exports leave
// them, to be kept in MyMind's 收集 (notesimport.go): flomo's HTML, an
// Obsidian vault, a Notion export in Markdown (a folder or its zip), or
// any folder of Markdown files. Each note is its words, in Markdown, with
// what it shows of a file and what it links to of another note marked in
// them, for the app to put its own links in their place.
package takein

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// Note is one note of an export.
type Note struct {
	// Title is its name, for a note that has one (a file's), else "".
	Title string
	// Text is its words in Markdown. A file it shows stands in it as
	// FileMark(i), i its index in Files; a note it links to as
	// NoteMark(j), j that note's index in the export.
	Text string
	// Tags are those its export gives apart from its words (Obsidian's
	// and Notion's front matter); the #tags in its words are its words'.
	Tags []string
	// Created is when it was written, as the export says, else its file's
	// time.
	Created time.Time
	// Files are the files it shows, in the export's folder.
	Files []string
}

// Export is the notes of one export, and what it was.
type Export struct {
	// From is the app: flomo, Obsidian, Notion, or Markdown.
	From  string
	Notes []Note
	// tmp is where a zip was opened, removed by Close.
	tmp string
}

// Close removes what reading the export left: a zip's files, once the
// app has copied those it keeps.
func (e *Export) Close() {
	if e.tmp != "" {
		os.RemoveAll(e.tmp)
	}
}

// The marks in a note's words: of a character no text has (the private
// use area), not to be read as words.
const (
	markOpen  = ""
	markClose = ""
)

// FileMark stands for the i-th of a note's files in its words.
func FileMark(i int) string { return fmt.Sprintf("%sfile:%d%s", markOpen, i, markClose) }

// NoteMark stands for a link to the j-th note of the export.
func NoteMark(j int) string { return fmt.Sprintf("%snote:%d%s", markOpen, j, markClose) }

var marks = regexp.MustCompile(markOpen + `(file|note):(\d+)` + markClose)

// Replace puts, in place of each mark of text, what file or note gives
// for the index it marks.
func Replace(text string, file, note func(i int) string) string {
	return marks.ReplaceAllStringFunc(text, func(m string) string {
		sub := marks.FindStringSubmatch(m)
		var i int
		fmt.Sscan(sub[2], &i)
		if sub[1] == "file" {
			return file(i)
		}
		return note(i)
	})
}

// ErrNothing is an export with no note found.
var ErrNothing = errors.New("没有找到笔记：选 flomo 导出的 HTML、Notion 导出的 zip 或文件夹，或者 Obsidian 的库")

// Read reads the export at path: a file (flomo's .html, Notion's .zip, a
// Markdown file) or a folder.
func Read(path string) (*Export, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	var e *Export
	switch {
	case !info.IsDir() && strings.EqualFold(filepath.Ext(path), ".zip"):
		e, err = readZip(path)
	case !info.IsDir() && isHTML(path):
		e, err = readFlomo(path)
	case !info.IsDir():
		e, err = readMarkdown(filepath.Dir(path), []string{path})
	default:
		e, err = readFolder(path)
	}
	if err != nil {
		return nil, err
	}
	if len(e.Notes) == 0 {
		e.Close()
		return nil, ErrNothing
	}
	return e, nil
}

func isHTML(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".html" || ext == ".htm"
}

// readZip opens a zip (Notion's export, or flomo's folder zipped) in a
// folder of its own, and reads that.
func readZip(path string) (*Export, error) {
	tmp, err := os.MkdirTemp("", "mymind-import-")
	if err != nil {
		return nil, err
	}
	if err := unzip(path, tmp, 0); err != nil {
		os.RemoveAll(tmp)
		return nil, err
	}
	e, err := readFolder(tmp)
	if err != nil {
		os.RemoveAll(tmp)
		return nil, err
	}
	e.tmp = tmp
	return e, nil
}

// unzip writes a zip's files under dir: within it alone, and Notion's
// zips within the zip opened too (a large export is zips in a zip).
func unzip(path, dir string, depth int) error {
	r, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, f := range r.File {
		name := filepath.FromSlash(f.Name)
		to := filepath.Join(dir, name)
		if !strings.HasPrefix(to, filepath.Clean(dir)+string(filepath.Separator)) {
			continue // ../ out of the folder
		}
		if f.FileInfo().IsDir() {
			os.MkdirAll(to, 0o755)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		in, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(to)
		if err != nil {
			in.Close()
			return err
		}
		_, err = io.Copy(out, in)
		in.Close()
		out.Close()
		if err != nil {
			return err
		}
		if depth == 0 && strings.EqualFold(filepath.Ext(to), ".zip") {
			sub := strings.TrimSuffix(to, filepath.Ext(to))
			if err := unzip(to, sub, depth+1); err == nil {
				os.Remove(to)
			}
		}
	}
	return nil
}

// readFolder tells what the folder is an export of, and reads it.
func readFolder(dir string) (*Export, error) {
	var mds, htmls []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // what cannot be read is left
		}
		if d.IsDir() {
			if p != dir && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules") {
				return filepath.SkipDir // .obsidian, .trash, .git
			}
			return nil
		}
		switch strings.ToLower(filepath.Ext(p)) {
		case ".md", ".markdown":
			mds = append(mds, p)
		case ".html", ".htm":
			htmls = append(htmls, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, h := range htmls {
		if looksFlomo(h) {
			return readFlomo(h)
		}
	}
	return readMarkdown(dir, mds)
}

// notionID is the ID Notion puts after a page's name in its files'.
var notionID = regexp.MustCompile(`\s+[0-9a-f]{32}$`)

// readMarkdown reads Markdown files: an Obsidian vault, Notion's export or
// any folder of them.
func readMarkdown(dir string, files []string) (*Export, error) {
	sort.Strings(files)
	e := &Export{From: "Markdown"}
	if _, err := os.Stat(filepath.Join(dir, ".obsidian")); err == nil {
		e.From = "Obsidian"
	}
	notion := 0
	for _, f := range files {
		if notionID.MatchString(strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))) {
			notion++
		}
	}
	if notion > 0 && notion*2 >= len(files) {
		e.From = "Notion"
	}
	// Every file of the folder by its name, as Obsidian's links name
	// them, and by its path, as Markdown's do.
	byName := map[string]string{}
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			if d != nil && d.IsDir() && p != dir && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if _, ok := byName[strings.ToLower(d.Name())]; !ok {
			byName[strings.ToLower(d.Name())] = p
		}
		return nil
	})
	notes := map[string]int{} // a note's file, and its name without .md, to its index
	for i, f := range files {
		notes[filepath.Clean(f)] = i
		base := strings.ToLower(strings.TrimSuffix(filepath.Base(f), filepath.Ext(f)))
		if _, ok := notes[base]; !ok {
			notes[base] = i
		}
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		info, _ := os.Stat(f)
		n := Note{Title: strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))}
		if info != nil {
			n.Created = info.ModTime()
		}
		if e.From == "Notion" {
			n.Title = notionID.ReplaceAllString(n.Title, "")
		}
		body := strings.ReplaceAll(string(data), "\r\n", "\n")
		body = frontMatter(body, &n)
		if e.From == "Notion" {
			body = notionHead(body, n.Title)
		}
		n.Text = strings.TrimSpace(linksIn(body, filepath.Dir(f), byName, notes, &n))
		if n.Text == "" && len(n.Files) == 0 {
			n.Text = n.Title
		}
		e.Notes = append(e.Notes, n)
	}
	return e, nil
}

// frontMatter takes the front matter off a note's words, keeping its
// tags and when it was made; it returns the rest.
func frontMatter(body string, n *Note) string {
	if !strings.HasPrefix(body, "---\n") {
		return body
	}
	end := strings.Index(body[4:], "\n---")
	if end < 0 {
		return body
	}
	head, rest := body[4:4+end], body[4+end+4:]
	key := ""
	for _, line := range strings.Split(head, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "- ") && key == "tags" {
			n.Tags = appendTag(n.Tags, strings.TrimPrefix(t, "- "))
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok || strings.HasPrefix(line, " ") {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		switch key {
		case "tags", "tag":
			key = "tags"
			v = strings.Trim(v, "[]")
			for _, t := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' }) {
				n.Tags = appendTag(n.Tags, t)
			}
		case "created", "date", "created_at", "创建时间":
			if t, ok := parseTime(strings.Trim(v, `"'`)); ok {
				n.Created = t
			}
		}
	}
	return strings.TrimLeft(rest, "\n")
}

func appendTag(tags []string, t string) []string {
	t = strings.Trim(strings.TrimSpace(t), `"'#`)
	if t == "" || slices.Contains(tags, t) {
		return tags
	}
	return append(tags, t)
}

// notionHead takes off the heading Notion begins a page with, its name,
// which the note has as its title.
func notionHead(body, title string) string {
	if first, rest, _ := strings.Cut(body, "\n"); strings.TrimSpace(strings.TrimPrefix(first, "# ")) == title {
		return strings.TrimLeft(rest, "\n")
	}
	return body
}

var (
	wikiEmbed = regexp.MustCompile(`!\[\[([^\]|#]+)(?:#[^\]|]*)?(?:\|[^\]]*)?\]\]`)
	wikiLink  = regexp.MustCompile(`\[\[([^\]|#]+)(?:#[^\]|]*)?(?:\|([^\]]*))?\]\]`)
	mdImage   = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	mdLink    = regexp.MustCompile(`\[([^\]]*)\]\(([^)\s]+\.md)\)`)
)

// linksIn marks the files and notes a note's words show and link to:
// Obsidian's ![[file]] and [[note]], Markdown's ![…](file) and […](note.md).
// What names nothing of the export is left as it was written, or its
// words.
func linksIn(body, dir string, byName map[string]string, notes map[string]int, n *Note) string {
	file := func(p string) (string, bool) {
		if _, err := os.Stat(p); err != nil {
			return "", false
		}
		n.Files = append(n.Files, p)
		return FileMark(len(n.Files) - 1), true
	}
	body = wikiEmbed.ReplaceAllStringFunc(body, func(m string) string {
		name := strings.TrimSpace(wikiEmbed.FindStringSubmatch(m)[1])
		if j, ok := noteNamed(name, notes); ok {
			return NoteMark(j)
		}
		if p, ok := byName[strings.ToLower(filepath.Base(name))]; ok {
			if s, ok := file(p); ok {
				return s
			}
		}
		return m
	})
	body = mdImage.ReplaceAllStringFunc(body, func(m string) string {
		target := mdImage.FindStringSubmatch(m)[2]
		if strings.Contains(target, "://") {
			return m
		}
		if u, err := url.PathUnescape(target); err == nil {
			target = u
		}
		if s, ok := file(filepath.Join(dir, filepath.FromSlash(target))); ok {
			return s
		}
		if p, ok := byName[strings.ToLower(filepath.Base(target))]; ok {
			if s, ok := file(p); ok {
				return s
			}
		}
		return m
	})
	body = wikiLink.ReplaceAllStringFunc(body, func(m string) string {
		sub := wikiLink.FindStringSubmatch(m)
		if j, ok := noteNamed(strings.TrimSpace(sub[1]), notes); ok {
			return NoteMark(j)
		}
		return cmpOr(sub[2], sub[1])
	})
	body = mdLink.ReplaceAllStringFunc(body, func(m string) string {
		sub := mdLink.FindStringSubmatch(m)
		if strings.Contains(sub[2], "://") {
			return m
		}
		target := sub[2]
		if u, err := url.PathUnescape(target); err == nil {
			target = u
		}
		if j, ok := notes[filepath.Clean(filepath.Join(dir, filepath.FromSlash(target)))]; ok {
			return NoteMark(j)
		}
		if j, ok := noteNamed(strings.TrimSuffix(filepath.Base(target), ".md"), notes); ok {
			return NoteMark(j)
		}
		return sub[1]
	})
	return body
}

// noteNamed is the note a link names, by its file's name.
func noteNamed(name string, notes map[string]int) (int, bool) {
	name = strings.ToLower(strings.TrimSuffix(filepath.Base(name), ".md"))
	j, ok := notes[name]
	return j, ok
}

func cmpOr(s, def string) string {
	if strings.TrimSpace(s) != "" {
		return strings.TrimSpace(s)
	}
	return def
}

// parseTime reads a time as exports write it.
func parseTime(s string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02T15:04", "2006-01-02", "2006/01/02 15:04:05", "2006/01/02", "January 2, 2006 3:04 PM", "2006年1月2日 15:04"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
