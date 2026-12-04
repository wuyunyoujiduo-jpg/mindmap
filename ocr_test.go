package main

import (
	"errors"
	"testing"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
)

type fakeReader struct {
	words string
	err   error
	read  int
}

func (f *fakeReader) Read(string) (string, error) {
	f.read++
	return f.words, f.err
}

// A picture's words are read on the computer as it is kept, with no AI,
// are its text, found by the search, and read once; those kept before are
// read once too, and a failure is not tried again.
func TestPictureWords(t *testing.T) {
	a, tt := newTestApp(t)
	a.cfg.LibraryManual = true
	r := &fakeReader{words: " 发票号 12345\nInvoice "}
	a.reader = r
	c, err := a.addClipImage(tinyPNG(t), "粘贴")
	if err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if c = a.lib.Find(c.ID); c.Text != "发票号 12345\nInvoice" || !c.Scanned || r.read != 1 || a.libWorking != "" {
		t.Fatalf("read %d: %+v", r.read, c)
	}
	if hits := a.lib.Search("发票号", nil); len(hits) == 0 || hits[0].Clip.ID != c.ID {
		t.Fatalf("not found by its words: %+v", hits)
	}
	a.scanOld()
	if r.read != 1 {
		t.Fatal("read again")
	}

	// One kept before the app read pictures, and one it cannot read.
	r.words, r.err = "", errors.New("坏图")
	old, _ := a.lib.AddData([]byte("not a png"), "旧.png", library.KindImage, "拖入", a.now())
	if old.Scanned {
		t.Fatal("scanned as kept")
	}
	a.scanOld()
	if old = a.lib.Find(old.ID); !old.Scanned || old.Text != "" || r.read != 2 {
		t.Fatalf("read %d: %+v", r.read, old)
	}
	a.scanOld()
	if r.read != 2 || len(a.libQueue) != 0 || a.orgTotal != 0 {
		t.Fatalf("read %d, queue %d, total %d", r.read, len(a.libQueue), a.orgTotal)
	}
}
