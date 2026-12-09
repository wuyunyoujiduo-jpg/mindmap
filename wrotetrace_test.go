package main

import (
	"fmt"
	"hash/maphash"
	"os"
	"reflect"
	"runtime"
	"strings"
)

// MINDMAP_WROTE=<a field of the app's> go test -run <a test> . finds what
// a test's "written and not said" names: at each wrote it prints which
// of the field's own fields changed since the one before, and the two
// places, the write that was not said being between them (0.120: the
// words of a field let go as the page was made anew, wordsAnew).
func init() {
	field := os.Getenv("MINDMAP_WROTE")
	if field == "" {
		return
	}
	sf, ok := reflect.TypeFor[app]().FieldByName(field)
	if !ok {
		panic("MINDMAP_WROTE: the app has no field " + field)
	}
	prints, at := map[*app][]uint64{}, map[*app]string{}
	wroteHook = func() {
		for a := range printed {
			f := reflect.ValueOf(a).Elem().FieldByIndex(sf.Index)
			if f.Kind() == reflect.Pointer {
				f = f.Elem()
			}
			var ps []uint64
			names := []string{field}
			if f.Kind() == reflect.Struct {
				names = nil
				for i := range f.NumField() {
					ps = append(ps, wrotePrint(f.Field(i)))
					names = append(names, field+"."+f.Type().Field(i).Name)
				}
			} else {
				ps = append(ps, wrotePrint(f))
			}
			here := wroteStack(4)
			if was := prints[a]; was != nil {
				for i := range ps {
					if ps[i] != was[i] {
						fmt.Printf("WROTE %p %s changed after%s\n --- and before%s\n", a, names[i], at[a], here)
					}
				}
			}
			prints[a], at[a] = ps, here
		}
	}
	checkHook = func(where string, fields []string) {
		fmt.Println("NOT SAID", where, fields, wroteStack(4))
	}
}

func wrotePrint(v reflect.Value) uint64 {
	var h maphash.Hash
	h.SetSeed(markSeed)
	printValue(&h, v, 1)
	return h.Sum64()
}

// wroteStack is where wrote was called from, a dozen calls up.
func wroteStack(skip int) string {
	pcs := make([]uintptr, 12)
	fr := runtime.CallersFrames(pcs[:runtime.Callers(skip, pcs)])
	var b strings.Builder
	for {
		f, more := fr.Next()
		fmt.Fprintf(&b, "\n   %s:%d", strings.TrimPrefix(f.Function, "github.com/wuyunyoujiduo-jpg/mindmap."), f.Line)
		if !more {
			return b.String()
		}
	}
}
