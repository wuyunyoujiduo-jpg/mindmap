package takein

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path, s string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFlomo(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "file", "2024-01-02", "a.png"), "png")
	write(t, filepath.Join(dir, "我的笔记.html"), `<html><body><div class="memos">
<div class="memo"><div class="time">2024-01-03 09:00:00</div><div class="content"><p>第二条 <strong>重要</strong> #工作</p><ul><li><p>一</p></li><li><p>二</p></li></ul></div><div class="files"></div></div>
<div class="memo"><div class="time">2024-01-02 08:30:00</div><div class="content"><p>第一条</p><p>看 <a href="https://example.com">这里</a></p></div><div class="files"><img src="file/2024-01-02/a.png"/></div></div>
</div></body></html>`)
	e, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if e.From != "flomo" || len(e.Notes) != 2 {
		t.Fatalf("%s %d", e.From, len(e.Notes))
	}
	first, second := e.Notes[0], e.Notes[1]
	if first.Created.Day() != 2 || first.Text != "第一条\n看 这里 https://example.com\n"+FileMark(0) || len(first.Files) != 1 {
		t.Fatalf("first %q %v", first.Text, first.Files)
	}
	if second.Text != "第二条 **重要** #工作\n- 一\n- 二" {
		t.Fatalf("second %q", second.Text)
	}
}

func TestObsidian(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, ".obsidian", "app.json"), "{}")
	write(t, filepath.Join(dir, "附件", "图.png"), "png")
	write(t, filepath.Join(dir, "读书", "卡片.md"), "---\ntags: [读书, 方法]\ncreated: 2023-05-06\n---\n# 卡片\n见 [[另一篇|那篇]] 和 [[不存在]]\n![[图.png]]\n")
	write(t, filepath.Join(dir, "另一篇.md"), "---\ntags:\n  - 想法\n---\n正文 ![](附件/图.png)\n")
	e, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if e.From != "Obsidian" || len(e.Notes) != 2 {
		t.Fatalf("%s %d", e.From, len(e.Notes))
	}
	other, card := e.Notes[0], e.Notes[1] // sorted by path: 另一篇 before 读书/
	if card.Title != "卡片" || strings.Join(card.Tags, ",") != "读书,方法" || card.Created.Year() != 2023 {
		t.Fatalf("card %+v", card)
	}
	if card.Text != "# 卡片\n见 "+NoteMark(0)+" 和 不存在\n"+FileMark(0) || len(card.Files) != 1 {
		t.Fatalf("card %q", card.Text)
	}
	if other.Text != "正文 "+FileMark(0) || strings.Join(other.Tags, ",") != "想法" {
		t.Fatalf("other %+v", other)
	}
	got := Replace(card.Text, func(i int) string { return "<file>" }, func(j int) string { return "<note>" })
	if got != "# 卡片\n见 <note> 和 不存在\n<file>" {
		t.Fatalf("replaced %q", got)
	}
}

func TestNotionZip(t *testing.T) {
	dir := t.TempDir()
	zpath := filepath.Join(dir, "Export.zip")
	f, _ := os.Create(zpath)
	z := zip.NewWriter(f)
	add := func(name, s string) {
		w, _ := z.Create(name)
		w.Write([]byte(s))
	}
	add("项目 0123456789abcdef0123456789abcdef.md", "# 项目\n\n见 [会议](%E9%A1%B9%E7%9B%AE%200123456789abcdef0123456789abcdef/%E4%BC%9A%E8%AE%AE%20fedcba9876543210fedcba9876543210.md)\n")
	add("项目 0123456789abcdef0123456789abcdef/会议 fedcba9876543210fedcba9876543210.md", "# 会议\n\n![](%E5%9B%BE.png)\n")
	add("项目 0123456789abcdef0123456789abcdef/会议 fedcba9876543210fedcba9876543210/../图.png", "bad")
	add("项目 0123456789abcdef0123456789abcdef/图.png", "png")
	add("../outside.md", "no")
	z.Close()
	f.Close()
	e, err := Read(zpath)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if e.From != "Notion" || len(e.Notes) != 2 {
		t.Fatalf("%s %+v", e.From, e.Notes)
	}
	proj, meet := e.Notes[0], e.Notes[1]
	if proj.Title != "项目" || proj.Text != "见 "+NoteMark(1) {
		t.Fatalf("project %+v", proj)
	}
	if meet.Title != "会议" || meet.Text != FileMark(0) || len(meet.Files) != 1 {
		t.Fatalf("meeting %+v", meet)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "outside.md")); err == nil {
		t.Fatal("written out of its folder")
	}
	tmp := e.tmp
	e.Close()
	if _, err := os.Stat(tmp); !os.IsNotExist(err) {
		t.Fatal("left")
	}
}
