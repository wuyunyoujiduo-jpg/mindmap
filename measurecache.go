package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/atomicfile"
)

// The sizes of the texts measured (measureText) are kept in the app's
// cache between launches: a map of three thousand topics took some
// hundred and fifty milliseconds to its first frame, most of it the
// shaping of every title once, which a launch did again for each map.
// Read away from the window as it opens; a few of them measured again
// before they are used, and all dropped if one is not as it was (the
// system's fonts changed meanwhile); written now and then as more are
// measured.

// measureFormat is that of the file: another one is not read.
const measureFormat = 1

// measuredEntry is a text measured, as kept.
type measuredEntry struct {
	Text, Font string
	Size, Wrap float32
	Weight     int
	Italic     bool
	W, H       float32
}

// measuredFile is the file of the texts measured.
type measuredFile struct {
	Stamp   string
	Entries []measuredEntry
}

// userCacheDir is the system's folder of caches, the app's under it: a
// variable for the tests, which have it in a folder of their own on a Mac
// too, whose cache is under the home folder whatever the environment says.
var userCacheDir = os.UserCacheDir

func measuredPath() string {
	dir, err := userCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "MyMind", "measured.gob")
}

func measureStamp() string { return fmt.Sprint(measureFormat, " ", runtime.GOOS, " ", runtime.GOARCH) }

func (e measuredEntry) key() measureKey {
	return measureKey{text: e.Text, font: e.Font, size: e.Size, wrap: e.Wrap, weight: e.Weight, italic: e.Italic}
}

// loadMeasured reads the texts measured before, away from the window.
func (a *app) loadMeasured() {
	path := measuredPath()
	if path == "" {
		return
	}
	a.async(func() (any, error) {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, nil // none yet
		}
		var f measuredFile
		if gob.NewDecoder(bytes.NewReader(data)).Decode(&f) != nil || f.Stamp != measureStamp() {
			return nil, nil
		}
		return f.Entries, nil
	}, func(v any, _ error) {
		es, _ := v.([]measuredEntry)
		if len(es) == 0 {
			return
		}
		if a.measured == nil {
			a.measured = map[measureKey][2]float32{}
		}
		for _, e := range es {
			if _, ok := a.measured[e.key()]; !ok {
				a.measured[e.key()] = [2]float32{e.W, e.H}
			}
		}
		a.measuredKept = len(a.measured)
		// Three to measure again, from the start, the middle and the end.
		a.measureCheck = []measuredEntry{es[0], es[len(es)/2], es[len(es)-1]}
	})
}

// checkMeasured measures again the few texts kept that loadMeasured
// chose, and drops what was kept if any is not as it was.
func (a *app) checkMeasured() {
	c := ui.Current()
	if len(a.measureCheck) == 0 {
		return
	}
	check := a.measureCheck
	a.measureCheck = nil
	for _, e := range check {
		// TODO(mygo 1.0): c.MeasureText is gone: lay the text out with ui.ShapeText, or its spans with ui.ShapeRichText, and read its Width and Height
		w, h := c.MeasureText(e.Wrap, ui.Span{Text: e.Text, Style: s.Of(s.Font(e.Font), s.FontSize(e.Size), s.FontWeight(s.Weight(e.Weight)), s.Italic(e.Italic))})
		if abs32(w-e.W) > 0.5 || abs32(h-e.H) > 0.5 {
			a.measured, a.measuredKept = nil, 0 // measured anew, and kept so
			a.measureSaved = time.Time{}
			return
		}
	}
}

// keepMeasured writes the texts measured, away from the window, every two
// minutes at most and when a hundred more have been measured.
func (a *app) keepMeasured(now time.Time) {
	if len(a.measured) < a.measuredKept+100 || now.Sub(a.measureSaved) < 2*time.Minute {
		return
	}
	path := measuredPath()
	if path == "" {
		return
	}
	a.measureSaved, a.measuredKept = now, len(a.measured)
	f := measuredFile{Stamp: measureStamp(), Entries: make([]measuredEntry, 0, len(a.measured))}
	for k, v := range a.measured {
		f.Entries = append(f.Entries, measuredEntry{Text: k.text, Font: k.font, Size: k.size, Wrap: k.wrap, Weight: k.weight, Italic: k.italic, W: v[0], H: v[1]})
	}
	a.async(func() (any, error) {
		var b bytes.Buffer
		if err := gob.NewEncoder(&b).Encode(f); err != nil {
			return nil, err
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, err
		}
		return nil, atomicfile.Write(path, b.Bytes(), 0o644)
	}, func(any, error) {}) // a cache: not kept is measured again
}
