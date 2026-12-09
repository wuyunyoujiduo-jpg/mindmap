package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/takein"
)

// The notes of another app taken into 收集 (0.110, the user's: what was
// kept in flomo, Obsidian or Notion stayed there, and 收集 began empty):
// their exports as they leave them (internal/takein), each note a 随记
// with its time, its tags and its pictures, a picture a clip of its own
// linked where it was, a link between two notes a link between their
// 随记. Nothing is given to the AI (some thousand notes, each a question
// and its price); pictures are read here (ocr.go). One 撤销 takes all of
// it back.

// askImportNotesFile asks for an export that is a file: flomo's HTML,
// Notion's zip, a Markdown file.
func (a *app) askImportNotesFile() {
	defer wrote(inServices)
	a.plat.OpenFile("导入 flomo、Notion 导出的笔记", []string{"html", "htm", "zip", "md", "markdown"}, func(path string) {
		if path != "" {
			a.importNotes(path)
		}
	})
}

// askImportNotesFolder asks for an export that is a folder: an Obsidian
// vault, a Notion or flomo export unzipped, any folder of Markdown.
func (a *app) askImportNotesFolder() {
	defer wrote(inServices)
	a.plat.PickFolder(func(dir string) {
		if dir != "" {
			a.importNotes(dir)
		}
	})
}

// takenIn is an export read, and its files copied into the library,
// away from the window.
type takenIn struct {
	from   string
	notes  []takein.Note
	copies [][]*library.Copied // a note's files, nil for one that could not be copied
}

// importNotes reads an export and keeps its notes in 收集.
func (a *app) importNotes(path string) {
	a.tell("正在读取导出的笔记…")
	lib := a.lib
	a.async(func() (any, error) {
		defer wrote(inLib | inMemo)
		e, err := takein.Read(path)
		if err != nil {
			return nil, err
		}
		defer e.Close()
		in := takenIn{from: e.From, notes: e.Notes, copies: make([][]*library.Copied, len(e.Notes))}
		for i, n := range e.Notes {
			for _, f := range n.Files {
				c, err := lib.CopyFile(f, "导入 "+e.From)
				if err != nil {
					c = nil
				}
				in.copies[i] = append(in.copies[i], c)
			}
		}
		return in, nil
	}, func(v any, err error) {
		if err != nil {
			a.tell("导入失败：" + err.Error())
			return
		}
		a.keepTakenIn(v.(takenIn))
	})
}

// keepTakenIn keeps the notes read: files first, so that a note's words
// link to them; the notes with the IDs they were given, so that one links
// to another kept after it.
func (a *app) keepTakenIn(in takenIn) {
	defer wrote(inLib | inMemo)
	now := a.now()
	// A note of a name kept by an import before is that one: its words
	// differ by the links to the others, each given an ID anew.
	source := "导入 " + in.from
	had := map[string]string{}
	for _, c := range a.lib.Clips {
		if c.Source == source && c.Title != "" {
			had[c.Title+"\x00"+c.Created.Format(time.RFC3339)] = c.ID
		}
	}
	ids := make([]string, len(in.notes))
	there := make([]bool, len(in.notes))
	for j, n := range in.notes {
		ids[j] = library.NewID()
		if id, ok := had[n.Title+"\x00"+n.Created.Format(time.RFC3339)]; ok && n.Title != "" {
			ids[j], there[j] = id, true
		}
	}
	var added []string
	moved := map[string]string{} // an ID given, and the ID of the clip it is already
	kept, same, pictures := 0, 0, 0
	for j, n := range in.notes {
		if there[j] {
			for _, cp := range in.copies[j] {
				if cp != nil {
					cp.Drop()
				}
			}
			same++
			continue
		}
		files := make([]string, len(n.Files))
		for i, cp := range in.copies[j] {
			if cp == nil {
				continue
			}
			c, err := a.lib.AddCopied(cp, now)
			var dup *library.DuplicateError
			switch {
			case errors.As(err, &dup):
				files[i] = dup.Clip.ID
			case err == nil:
				files[i] = c.ID
				added = append(added, c.ID)
				pictures++
				a.enqueueClip(c.ID, false) // its words read here, no AI asked
			}
		}
		text := takein.Replace(n.Text, func(i int) string {
			if i < len(files) && files[i] != "" {
				return "<" + clipScheme + files[i] + ">"
			}
			return ""
		}, func(k int) string {
			return "<" + clipScheme + ids[k] + ">"
		})
		// A 随记 shows its words, not a title: a note's name heads them,
		// unless they begin with it already.
		if n.Title != "" && text != n.Title && !strings.HasPrefix(text, "# "+n.Title) {
			text = "# " + n.Title + "\n" + text
		}
		c := &library.Clip{ID: ids[j], Kind: library.KindText, Title: n.Title, Text: text, Source: source, Created: n.Created}
		c.Tags = memoTags(library.Mask(text))
		for _, t := range n.Tags {
			if !slices.Contains(c.Tags, t) {
				c.Tags = append(c.Tags, t)
			}
		}
		err := a.lib.Add(c, now)
		var dup *library.DuplicateError
		switch {
		case errors.As(err, &dup):
			same++
			// Kept already under another ID: the links to it are to that
			// one, or they led nowhere (0.114.1).
			if dup.Clip.ID != ids[j] {
				moved[ids[j]] = dup.Clip.ID
			}
		case err != nil:
			a.tell("导入时出错：" + err.Error())
		default:
			added = append(added, c.ID)
			kept++
		}
	}
	if len(moved) > 0 {
		for _, id := range added {
			c := a.lib.Find(id)
			if c == nil || c.Kind != library.KindText {
				continue
			}
			text := c.Text
			for from, to := range moved {
				text = strings.ReplaceAll(text, "<"+clipScheme+from+">", "<"+clipScheme+to+">")
			}
			if text != c.Text {
				c.Text = text
				_ = a.lib.Save(c, now)
			}
		}
	}
	a.noteLibraryWrite()
	if kept+pictures == 0 {
		if same > 0 {
			a.tell(fmt.Sprintf("这 %d 条笔记都已经在收集里了", same))
		} else {
			a.tell("没有导入任何笔记")
		}
		return
	}
	a.showLibrary()
	a.libSel = ""
	msg := fmt.Sprintf("从 %s 导入了 %d 条笔记", in.from, kept)
	if pictures > 0 {
		msg += fmt.Sprintf("、%d 张图片或文件", pictures)
	}
	if same > 0 {
		msg += fmt.Sprintf("（%d 条已经有了）", same)
	}
	a.tellUndo(msg, func() {
		defer wrote(inLib | inMemo)
		for _, id := range added {
			if _, err := a.lib.Trash(id, a.now()); err == nil {
				a.clipGone(id)
			}
		}
		a.libSel = ""
		a.noteLibraryWrite()
		a.emptyTrashLater()
	})
}
