package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/sharein"
)

type fakeInbox struct{ q []sharein.Shared }

func (f *fakeInbox) Take() []sharein.Shared {
	q := f.q
	f.q = nil
	return q
}

// What comes in from outside is kept in 收集, shown, and said with 撤销:
// a page from the browser's bookmark, words, a file dropped on the Dock's
// icon, and what a phone's share sheet gave.
func TestReceive(t *testing.T) {
	a, tt := newTestApp(t)
	a.cfg.LibraryManual = true // no page read
	n := len(a.lib.Clips)

	a.openURL("mymind://add?url=" + "https%3A%2F%2Fexample.com%2Fa" + "&title=%E4%B8%80%E7%AF%87%E6%96%87%E7%AB%A0&text=%E9%80%89%E4%B8%AD%E7%9A%84%E8%AF%9D")
	tt.Frame()
	c := a.lib.Find(a.libSel)
	if c == nil || c.Kind != library.KindLink || c.URL != "https://example.com/a" || c.Title != "一篇文章" || c.Note != "选中的话" || c.Source != "分享" {
		t.Fatalf("the page: %+v", c)
	}
	if a.place() != placeCollect || !strings.Contains(a.notice, "已收进收集") || a.noticeUndo == nil {
		t.Fatalf("place %d notice %q", a.place(), a.notice)
	}
	snapshot(t, tt, "share-in")
	a.noticeUndo()
	if a.lib.Find(c.ID) != nil {
		t.Fatal("撤销 left it")
	}

	a.openURL("mymind:add?text=" + "%E5%8F%A6%E4%B8%80%E5%8F%A5%20%23%E8%AF%BB%E4%B9%A6")
	if c := a.lib.Find(a.libSel); c == nil || c.Kind != library.KindText || c.Text != "另一句 #读书" || len(c.Tags) != 1 {
		t.Fatalf("the words: %+v", c)
	}
	a.openURL("mymind://delete?id=x")
	if !strings.Contains(a.notice, "不认识") {
		t.Fatalf("notice %q", a.notice)
	}

	// A phone's share sheet: a page as words and its title, and a file
	// copied for the app, removed once kept.
	dir := t.TempDir()
	f := filepath.Join(dir, "123", "照片.png")
	os.MkdirAll(filepath.Dir(f), 0o755)
	os.WriteFile(f, tinyPNG(t), 0o644)
	a.inbox = &fakeInbox{q: []sharein.Shared{
		{Text: "https://example.com/b", Subject: "第二篇"},
		{Files: []string{f}},
	}}
	a.takeShared()
	if _, err := os.Stat(f); !os.IsNotExist(err) {
		t.Fatal("the copy stayed")
	}
	if got := len(a.lib.Clips) - n; got != 3 {
		t.Fatalf("%d kept", got)
	}
	if c := a.lib.Find(a.libSel); c == nil || c.Kind != library.KindImage || c.Source != "分享" {
		t.Fatalf("the picture: %+v", c)
	}
	if _, err := os.Stat(filepath.Dir(f)); !os.IsNotExist(err) {
		t.Fatal("its folder stayed")
	}
	if len(a.inbox.Take()) != 0 {
		t.Fatal("taken twice")
	}
}

// A phone's icon held offers 记一条, 说一条 and 今天, each an address of the
// app's (sharein's shortcuts): each opens 今天, 记一条 with its bar open.
func TestPhoneShortcuts(t *testing.T) {
	a, tt := newTestApp(t)
	a.openURL("mymind://note")
	tt.Frame()
	if a.place() != placeToday || !a.barOpen {
		t.Fatalf("记一条: place %d, bar open %v", a.place(), a.barOpen)
	}
	a.barOpen = false
	a.showProjects()
	a.openURL("mymind://today")
	tt.Frame()
	if a.place() != placeToday || a.barOpen {
		t.Fatalf("今天: place %d, bar open %v", a.place(), a.barOpen)
	}
	a.openURL("mymind://voice") // no microphone here: 今天 all the same
	if a.place() != placeToday {
		t.Fatal("说一条 did not open 今天")
	}
}
