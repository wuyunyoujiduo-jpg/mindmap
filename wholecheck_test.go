package main

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The check of the parts made by their keys (MINDMAP_WHOLE=1): after each
// frame of a test, what the window shows (its access tree: roles, names,
// values, states and boxes) is held beside what it shows made all anew.
// A part whose key does not follow what it shows stays as it was, and
// the two differ: the test and the lines that differ are told at the
// end. It is what keeps the views right as the whole remake goes
// (docs/notes/mygo1.md).
var (
	wholeCheck = os.Getenv("MINDMAP_WHOLE") != ""
	wholeDiffs = map[string][]string{}
	inWhole    bool
)

func TestMain(m *testing.M) {
	undeclaredCheck = true // what the app writes and does not say fails the test (state.go)
	code := m.Run()
	if wholeCheck {
		names := make([]string, 0, len(wholeDiffs))
		for n := range wholeDiffs {
			names = append(names, n)
		}
		slices.Sort(names)
		for _, n := range names {
			fmt.Fprintf(os.Stderr, "WHOLE %s: %d frames differ\n", n, len(wholeDiffs[n]))
			for _, d := range wholeDiffs[n][:min(3, len(wholeDiffs[n]))] {
				fmt.Fprintf(os.Stderr, "%s\n", d)
			}
		}
		if len(names) > 0 && code == 0 {
			code = 1
		}
	}
	os.Exit(code)
}

// accessDump is what the window shows, a line an element.
func (t *tester) accessDump() []string {
	var out []string
	for _, it := range t.AccessAll() {
		b := it.Bounds
		if b.W == 0 && b.H == 0 { // not laid out (a list's row out of view): where is a guess
			b.X, b.Y = 0, 0
		}
		out = append(out, fmt.Sprintf("%v %q %q %v%v %.0f,%.0f %.0fx%.0f", it.Role, it.Name, it.Value, it.Checked, it.Selected, b.X, b.Y, b.W, b.H))
	}
	return out
}

// checkWhole holds the window as the keys made it beside it made anew.
func (t *tester) checkWhole() {
	if !wholeCheck || inWhole || held() || fieldsBefore() || wholeSkip[wholeTest()] { // not while an input method composes, as the app
		return
	}
	inWhole = true
	defer func() { inWhole = false }()
	// What is on its way (a result posted, a frame asked) comes in
	// first, by the keys, as the app's next frame would take it: the
	// whole made anew would take it too, and the two would differ by it.
	for i := 0; i < 4 && (t.FrameRequested() || redrawPosted.Load()); i++ {
		flushAsked()
		t.Tester.Frame()
	}
	kept := t.accessDump()
	redrawNow()
	t.Tester.Frame()
	t.Tester.Frame()
	t.settle()
	for i := 0; i < 4 && (t.FrameRequested() || redrawPosted.Load()); i++ {
		flushAsked()
		t.Tester.Frame()
	}
	anew := t.accessDump()
	if slices.Equal(kept, anew) {
		return
	}
	var lines []string
	for i := range max(len(kept), len(anew)) {
		var k, n string
		if i < len(kept) {
			k = kept[i]
		}
		if i < len(anew) {
			n = anew[i]
		}
		if k != n {
			lines = append(lines, "  kept: "+k+"\n  anew: "+n)
			if len(lines) == wholeLines {
				break
			}
		}
	}
	name := wholeTest()
	_, file, line, _ := runtime.Caller(2)
	wholeDiffs[name] = append(wholeDiffs[name], fmt.Sprintf(" at %s:%d\n%s", file[strings.LastIndex(file, "/")+1:], line, strings.Join(lines, "\n")))
}

var wholeLines = func() int {
	if n, err := strconv.Atoi(os.Getenv("MINDMAP_WHOLE_LINES")); err == nil {
		return n
	}
	return 3
}()

// wholeTest is the test being run, by the stack.
func wholeTest() string {
	name := "?"
	pc := make([]uintptr, 64)
	frames := runtime.CallersFrames(pc[:runtime.Callers(2, pc)])
	for {
		f, more := frames.Next()
		if i := strings.Index(f.Function, ".Test"); i >= 0 && !strings.Contains(f.Function[i:], ".func") {
			name = f.Function[i+1:]
		}
		if !more {
			break
		}
	}
	return name
}

// wholeSkip are the tests the check would fail by itself: they count the
// work and the frames, which its whole made anew adds to, or the focus,
// which a whole made anew takes away for a frame (a field left: kept).
var wholeSkip = map[string]bool{
	"TestActionBudgets": true, "TestShellFramesWorkNothingOut": true, "TestLiveDotRests": true,
	"TestPagesRest": true, "TestTypingIsKeptAfterAPause": true,
}
