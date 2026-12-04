package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
)

// An Obsidian vault taken into 收集: a 随记 a note, its tags, its time, its
// picture a clip linked where it was, its link to another note a link to
// that 随记; nothing asked of the AI; again, nothing twice; 撤销 all.
func TestImportNotes(t *testing.T) {
	a, tt := newTestApp(t)
	a.cfg.LibraryManual = true
	dir := t.TempDir()
	put := func(p string, data []byte) {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755)
		os.WriteFile(filepath.Join(dir, p), data, 0o644)
	}
	put(".obsidian/app.json", []byte("{}"))
	put("图.png", tinyPNG(t))
	put("卡片.md", []byte("---\ntags: [读书]\ncreated: 2023-05-06\n---\n见 [[另一篇]] #方法\n![[图.png]]\n"))
	put("另一篇.md", []byte("另一篇的正文"))
	n := len(a.lib.Clips)
	a.importNotes(dir)
	tt.Frame()
	if got := len(a.lib.Clips) - n; got != 3 {
		t.Fatalf("%d kept: %q", got, a.notice)
	}
	if !strings.Contains(a.notice, "从 Obsidian 导入了 2 条笔记、1 张图片或文件") || a.noticeUndo == nil || a.place() != placeCollect {
		t.Fatalf("notice %q", a.notice)
	}
	var c, other *library.Clip
	pic := ""
	for _, cl := range a.lib.Clips {
		switch {
		case cl.Source == "导入 Obsidian" && cl.File != "":
			pic = cl.ID
		case cl.Title == "卡片":
			c = cl
		case cl.Title == "另一篇":
			other = cl
		}
	}
	if c == nil || other == nil || pic == "" {
		t.Fatalf("card %v other %v pic %q", c, other, pic)
	}
	if c.Text != "# 卡片\n见 <clip:"+other.ID+"> #方法\n<clip:"+pic+">" || c.Created.Year() != 2023 || strings.Join(c.Tags, ",") != "方法,读书" {
		t.Fatalf("card %+v", c)
	}
	if c.Organized != nil || len(a.libQueue) != 0 {
		t.Fatal("the AI asked")
	}
	tt.Frame()
	snapshot(t, tt, "import-notes")

	a.importNotes(dir)
	tt.Frame()
	if got := len(a.lib.Clips) - n; got != 3 || !strings.Contains(a.notice, "都已经在收集里了") {
		t.Fatalf("again: %d, %q", got, a.notice)
	}

	a.importNotes(dir)
	a.importNotes(filepath.Join(dir, "nothing"))
	if !strings.Contains(a.notice, "导入失败") {
		t.Fatalf("notice %q", a.notice)
	}
}

// The undo of an import takes all of it back.
func TestImportNotesUndo(t *testing.T) {
	a, tt := newTestApp(t)
	a.cfg.LibraryManual = true
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "一.md"), []byte("一"), 0o644)
	os.WriteFile(filepath.Join(dir, "二.md"), []byte("二"), 0o644)
	n := len(a.lib.Clips)
	a.importNotes(dir)
	tt.Frame()
	if len(a.lib.Clips) != n+2 {
		t.Fatalf("%d", len(a.lib.Clips)-n)
	}
	a.noticeUndo()
	if len(a.lib.Clips) != n {
		t.Fatalf("%d left", len(a.lib.Clips)-n)
	}
}
