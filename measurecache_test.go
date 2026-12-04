package main

import (
	"bytes"
	"encoding/gob"
	"os"
	"testing"
	"time"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/atomicfile"
)

// The sizes of the titles measured are kept for the next launch, which
// reads them before the first map is drawn; sizes that are not as the
// fonts now make them (the system's changed) are all dropped.
func TestMeasuredKept(t *testing.T) {
	a, tt := newTestApp(t)
	cache := os.Getenv("XDG_CACHE_HOME")
	tt.Frame()
	if len(a.measured) == 0 {
		t.Fatal("nothing measured")
	}
	n := len(a.measured)
	a.keepMeasured(a.now()) // fewer than a hundred new: not yet
	if _, err := os.Stat(measuredPath()); err == nil {
		t.Fatal("written for a few")
	}
	a.measuredKept = n - 100
	a.keepMeasured(a.now().Add(time.Minute)) // not in the window's first minutes
	if _, err := os.Stat(measuredPath()); err == nil {
		t.Fatal("written as the window opened")
	}
	a.keepMeasured(a.now().Add(3 * time.Minute))
	if _, err := os.Stat(measuredPath()); err != nil {
		t.Fatal(err)
	}

	// The next launch.
	b, tt2 := newTestApp(t)
	t.Setenv("XDG_CACHE_HOME", cache)
	b.loadMeasured()
	if b.measuredKept < n || len(b.measureCheck) != 3 {
		t.Fatalf("read %d of %d, %d to check", b.measuredKept, n, len(b.measureCheck))
	}
	tt2.Frame()
	if len(b.measured) < n {
		t.Fatalf("dropped: %d", len(b.measured))
	}

	// Fonts changed: what was kept is not what they make.
	data, _ := os.ReadFile(measuredPath())
	var f measuredFile
	if err := gob.NewDecoder(bytes.NewReader(data)).Decode(&f); err != nil {
		t.Fatal(err)
	}
	for i := range f.Entries {
		f.Entries[i].W += 7
	}
	var buf bytes.Buffer
	_ = gob.NewEncoder(&buf).Encode(f)
	if err := atomicfile.Write(measuredPath(), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	c, tt3 := newTestApp(t)
	t.Setenv("XDG_CACHE_HOME", cache)
	c.measured = nil
	c.loadMeasured()
	tt3.Frame()
	for k, v := range c.measured {
		for _, e := range f.Entries {
			if e.key() == k && v[0] == e.W {
				t.Fatalf("%q kept at %v", k.text, v)
			}
		}
	}
}
