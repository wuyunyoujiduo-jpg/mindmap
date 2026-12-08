package ghsync

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A move to another place: the old one synced and locked in the same
// commit, the new one made this folder's copy whatever it held.
func TestSwitchPlace(t *testing.T) {
	s1, old := setupDAV(t)
	s2, place := setupDAV(t)
	place.Repo += "-2" // another place: a state of its own
	a, b := t.TempDir(), t.TempDir()

	put(t, a, "项目.mindmap.json", `{"v":1}`)
	sync1(t, a, fresh(old, s1))
	sync1(t, b, fresh(old, s1))
	// b changes a map, and a takes it before it moves.
	put(t, b, "项目.mindmap.json", `{"v":2,"from":"b"}`)
	sync1(t, b, fresh(old, s1))

	// The new place holds what an earlier try left there.
	c := t.TempDir()
	put(t, c, "旧的.mindmap.json", "stale")
	put(t, c, "项目.mindmap.json", `{"v":0}`)
	sync1(t, c, fresh(place, s2))

	if Synced(a, place) || !Synced(a, old) {
		t.Fatal("Synced does not tell a place synced with from one not")
	}
	cfg := fresh(old, s1)
	cfg.Lock = Moving("OSS", "oss", "oss://bucket/MyMind", time.Date(2026, 12, 8, 9, 30, 0, 0, time.UTC))
	sync1(t, a, cfg)
	if read(a, "项目.mindmap.json") != `{"v":2,"from":"b"}` {
		t.Fatal("the old place was not synced first")
	}
	if read(a, movedFile) != "" {
		t.Fatal("the lock came down as a file")
	}
	look, err := Peek(context.Background(), "", fresh(old, s1))
	if err != nil || look.Moved == nil || look.Moved.To != "OSS" || look.Maps != 1 {
		t.Fatalf("peek of the old place: %+v %v", look, err)
	}

	if look, err := Peek(context.Background(), a, fresh(place, s2)); err != nil || look.There != 1 || look.Maps != 2 {
		t.Fatalf("peek of the new place: %+v %v", look, err)
	}
	cfg = fresh(place, s2)
	cfg.Replace, cfg.Switching = true, true
	res := sync1(t, a, cfg)
	if read(a, "旧的.mindmap.json") != "" || read(a, "项目.mindmap.json") != `{"v":2,"from":"b"}` {
		t.Fatalf("the new place's files were taken: %+v", res)
	}
	d := t.TempDir()
	sync1(t, d, fresh(place, s2))
	if read(d, "旧的.mindmap.json") != "" || read(d, "项目.mindmap.json") != `{"v":2,"from":"b"}` {
		t.Fatal("the new place is not this folder's copy")
	}

	// b, on the old place, is stopped and told where to.
	put(t, b, "项目.mindmap.json", `{"v":3,"from":"b"}`)
	_, err = Sync(context.Background(), b, fresh(old, s1), nil)
	var moved *MovedError
	if !errors.As(err, &moved) || moved.Moved.To != "OSS" || moved.Moved.Where != "oss://bucket/MyMind" {
		t.Fatalf("b was not stopped: %v", err)
	}
	if read(b, "项目.mindmap.json") != `{"v":3,"from":"b"}` {
		t.Fatal("a stopped sync touched the folder")
	}
	// b follows: a merge into the new place, its change kept.
	cfg = fresh(place, s2)
	cfg.Switching = true
	sync1(t, b, cfg)
	sync1(t, a, fresh(place, s2))
	if read(a, "项目.mindmap.json") != `{"v":3,"from":"b"}` {
		t.Fatalf("b's change did not come over: %q", read(a, "项目.mindmap.json"))
	}

	// Moving back to the old place lifts its lock.
	cfg = fresh(old, s1)
	cfg.Switching = true
	sync1(t, a, cfg)
	if look, _ := Peek(context.Background(), a, fresh(old, s1)); look.Moved != nil || look.There != 0 {
		t.Fatal("the lock stayed on a place moved back to")
	}
	sync1(t, b, fresh(old, s1))
}

func TestPeekEmpty(t *testing.T) {
	s, cfg := setupDAV(t)
	look, err := Peek(context.Background(), "", fresh(cfg, s))
	if err != nil || !look.Empty {
		t.Fatalf("%+v %v", look, err)
	}
	a := t.TempDir()
	put(t, a, "a.mindmap.json", "1")
	put(t, a, ".library/clips/c.json", "{}")
	sync1(t, a, fresh(cfg, s))
	look, err = Peek(context.Background(), "", fresh(cfg, s))
	if err != nil || look.Empty || look.Maps != 1 || look.Rest != 1 || look.At.IsZero() {
		t.Fatalf("%+v %v", look, err)
	}
}

// A file past a piece's size goes up and comes down a piece at a time,
// and a place's largest is its own.
func TestStreamLarge(t *testing.T) {
	s, cfg := setupDAV(t)
	a, b := t.TempDir(), t.TempDir()
	big := bytes.Repeat([]byte("0123456789abcdef"), (streamFrom+1<<20)/16)
	os.MkdirAll(filepath.Join(a, ".library/files"), 0o755)
	if err := os.WriteFile(filepath.Join(a, ".library/files/v.mp4"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	if res := sync1(t, a, fresh(cfg, s)); res.Pushed != 1 || len(res.Skipped) != 0 {
		t.Fatalf("pushed %+v", res)
	}
	sync1(t, b, fresh(cfg, s))
	got, _ := os.ReadFile(filepath.Join(b, ".library/files/v.mp4"))
	if !bytes.Equal(got, big) {
		t.Fatalf("came down %d bytes of %d", len(got), len(big))
	}
	left, _ := filepath.Glob(filepath.Join(b, ".library/files/.mymind-*.tmp"))
	if len(left) != 0 {
		t.Fatalf("left %v", left)
	}
	if cfg.Largest() != 1<<30 || (Config{Repo: "me/notes"}).Largest() != MaxFile {
		t.Fatal("largest")
	}
	if SizeWord(MaxFile) != "50MB" || SizeWord(1<<30) != "1GB" {
		t.Fatal(SizeWord(MaxFile), SizeWord(1<<30))
	}
}

func TestMovedErrorWords(t *testing.T) {
	e := &MovedError{Moved: Moved{To: "阿里云 OSS", By: "MacBook", At: time.Date(2026, 12, 8, 9, 30, 0, 0, time.Local)}}
	if w := e.Error(); !strings.Contains(w, "阿里云 OSS") || !strings.Contains(w, "暂停") {
		t.Fatal(w)
	}
}
