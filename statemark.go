package main

import (
	"hash/maphash"
	"math"
	"reflect"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// What a nudge may leave the keyed parts to tell (MyGo 1.0's way, 0.119).
//
// Before 0.119 every input made the whole window anew (bridge.go's
// catch-all), and a handler could change any field of the app's without
// saying so. A nudge makes anew only the parts whose keys changed; a part
// with a key reads only the hot fields below in it. So the app's fields
// are printed after each making (marks), and a nudge that finds one
// changed that is not hot is made a touch: all anew, as before. A field
// becomes hot as the parts that show it are given it in their keys.

// hotFields change at a nudge: the parts with keys follow them by their
// keys, or show them not.
var hotFields = map[string]bool{
	// What is chosen and written in, on the canvas (topicItem).
	"selected": true, "multi": true, "editing": true, "editText": true,
	"editComposing": true, "editFocus": true, "noteEditing": true,
	"reveal": true, "selImage": true, "selRel": true, "justFloated": true,
	"lensRoot": true,
	// The map's edits: its topics' rows follow them by their looks.
	"edits": true, "dirty": true, "changed": true, "lastEdit": true,
	"stepTopics": true, "prints": true, "printsOf": true, "printsAt": true,
	"hist": true, "noteDocs": true,
	// The camera: the topics' layer's pose, and what stands over them.
	"cams": true,
	// The pointer and the keys, read as events come, not shown.
	"pointer": true, "pressAt": true, "overCanvas": true, "mods": true,
	"relTo": true, "wheelLeft": true, "wheelAt": true, "outlineLetGo": true,
	// The outline's line with the focus: its items follow it (outlineItem).
	"outlineFocus": true, "outlineFocusWas": true,
	// Worked out as the views are made.
	"boxes": true, "progress": true, "vp": true, "drawn": true,
	"layered": true, "origin": true, "topicSites": true, "notice": true, "noticeAt": true, "noticeAct": true, "noticeUndo": true, "noticeToasted": true, "outlineSites": true, "lensShown": true, "lensQuiet": true,
	"summaryTopics": true, "canvas": true, "canvasBar": true,
	"layerS": true, "layerO": true, "boxNow": true, "drawnCam": true, "pending": true,
	"frameN": true, "winW": true, "winH": true, "lastTheme": true,
	"vidFrame": true, "grabLoop": true, "diaIDsKey": true, "diaIDsOf": true, "measured": true,
	"sideItems": true, "sideDrawn": true, "editW": true, "refs": true,
	// What is typed in a clip: its details follow it by themselves, the
	// wall by its count (libColumnKey), the left column by its look
	// (typedLook); its editor's own (clipDocs), as the note's.
	"clipTyping": true, "clipDocs": true,
	// The maps' list and the save's own (app.save): the parts that show
	// the list follow filesSaved, the head savedAt; a list read anew is
	// memo.scans, which the net follows. The rest is shown nowhere.
	"tree": true, "files": true, "filesSaved": true, "savedAt": true,
	"modTime": true, "base": true, "dirSeen": true,
	// The tick's own times, of when it last looked: shown nowhere.
	"checked": true, "index": true, "tasksLooked": true, "tasksGathered": true, "trayAt": true, "unsaved": true,
}

// marked are the apps whose fields are printed, and their prints as of
// the last making.
var marked = map[*app][]uint64{}

var markSeed = maphash.MakeSeed()

// markFields are the app's fields that are printed: all but the hot.
var markFields = func() []int {
	t := reflect.TypeFor[app]()
	var out []int
	for i := range t.NumField() {
		// An element is a handle of what was made (Ref), not the app's state.
		if f := t.Field(i); !hotFields[f.Name] && f.Type != reflect.TypeFor[ui.Element]() {
			out = append(out, i)
		}
	}
	return out
}()

// marks prints a's fields, one number each.
func (a *app) marks(into []uint64) []uint64 {
	v := reflect.ValueOf(a).Elem()
	into = into[:0]
	for _, i := range markFields {
		var h maphash.Hash
		h.SetSeed(markSeed)
		printValue(&h, v.Field(i), 2)
		into = append(into, h.Sum64())
	}
	return into
}

// heavy are what a print does not go into: the map's own tree (its
// topics' rows tell its changes by their looks), the history, and a
// list's scroll, which MyGo moves by itself: where it is changes as the
// views are made (the week's hours, scrolled to the hour), and every
// nudge of 今天's calendar was a touch, made all anew (TestPagesRest).
var heavy = map[reflect.Type]bool{
	reflect.TypeFor[model.Document](): true,
	reflect.TypeFor[model.File]():     true,
	reflect.TypeFor[model.Node]():     true,
	reflect.TypeFor[ui.ScrollState](): true,
}

func printValue(h *maphash.Hash, v reflect.Value, depth int) {
	var b [8]byte
	word := func(u uint64) {
		for i := range b {
			b[i] = byte(u >> (8 * i))
		}
		h.Write(b[:])
	}
	switch v.Kind() {
	case reflect.Bool:
		if v.Bool() {
			word(1)
		} else {
			word(0)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		word(uint64(v.Int()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		word(v.Uint())
	case reflect.Float32, reflect.Float64:
		word(math.Float64bits(v.Float()))
	case reflect.String:
		if v.CanAddr() && owned[(*string)(v.Addr().UnsafePointer())] > 0 {
			return // a field's words: the key of the part it is in (wordsOf)
		}
		h.WriteString(v.String())
	case reflect.Map:
		word(uint64(v.Pointer()))
		word(uint64(v.Len()))
		if depth > 0 && v.Len() <= 512 { // what is in it, in no order: a sum of its entries' prints
			var sum uint64
			it := v.MapRange()
			for it.Next() {
				var e maphash.Hash
				e.SetSeed(markSeed)
				printValue(&e, it.Key(), 0)
				printValue(&e, it.Value(), depth-1)
				sum += e.Sum64()
			}
			word(sum)
		}
	case reflect.Slice:
		word(uint64(v.Pointer()))
		word(uint64(v.Len()))
	case reflect.Chan, reflect.Func, reflect.UnsafePointer:
		word(uint64(v.Pointer()))
	case reflect.Pointer:
		word(uint64(v.Pointer()))
		if depth > 0 && !v.IsNil() && !heavy[v.Elem().Type()] { // a window's flag (windowFlag) is a *bool
			printValue(h, v.Elem(), depth-1)
		}
	case reflect.Interface:
		if v.IsNil() {
			word(0)
		} else if depth > 0 {
			printValue(h, v.Elem(), depth-1)
		}
	case reflect.Struct:
		if heavy[v.Type()] {
			return
		}
		for i := range v.NumField() {
			printValue(h, v.Field(i), depth)
		}
	case reflect.Array:
		for i := range v.Len() {
			printValue(h, v.Index(i), depth)
		}
	}
}

// markAll prints the fields of every app, as they are once made.
func markAll() {
	for a, m := range marked {
		marked[a] = a.marks(m)
	}
	globalMark = globalPrint()
}

// globalMark is the print of what the views keep of their own beyond the
// app's fields (globalPrint), as of the last making.
var globalMark uint64

// globalPrint prints what handlers set outside the app's fields and the
// views read: the dates picked, the windows and sheets shown, the
// circles just ticked, what waits. The focus followed (focusIn,
// focusHad) is hot: a part that shows it has it in its key.
func globalPrint() uint64 {
	var h maphash.Hash
	h.SetSeed(markSeed)
	for _, m := range []any{datePicks, picks, windowFlags, sheetsOpen, circleTicked, waits, tagColors} {
		printValue(&h, reflect.ValueOf(m), 2)
	}
	return h.Sum64()
}

// markTrace, set by a test, hears the fields a nudge found changed.
var markTrace func(fields []string)

// unmarkedChange tells whether a field that is not hot changed since the
// last making, of any app: then a nudge is a touch.
func unmarkedChange() bool {
	changed := globalPrint() != globalMark
	if changed && markTrace != nil {
		markTrace([]string{"(the views' own)"})
	}
	for a, m := range marked {
		now := a.marks(nil)
		if slices.Equal(now, m) {
			continue
		}
		changed = true
		if markTrace == nil {
			return true
		}
		markTrace(markNames(m, now))
	}
	return changed
}

// markNames are the fields whose prints differ in was and now.
func markNames(was, now []uint64) []string {
	t := reflect.TypeFor[app]()
	var names []string
	for k, i := range markFields {
		if k < len(was) && k < len(now) && now[k] != was[k] {
			names = append(names, t.Field(i).Name)
		}
	}
	return names
}
