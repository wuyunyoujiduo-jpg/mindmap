package main

import (
	"testing"
)

// Typed in a field, a pause is a save: a new map's name follows the
// central topic to the end of the typing, not the letters of the first
// pause, and then stays.
func TestMapNameFollowsTheTypingToItsEnd(t *testing.T) {
	a, _ := newTestApp(t)
	a.newMap()
	root := a.file.Sheets[0].Root
	key := "title:" + root.ID
	a.mutate(key, func() { root.Title = "2027" })
	a.save()
	a.mutate(key, func() { root.Title = "202701" })
	a.lastEdit = "" // a click elsewhere ends the typing (stepEnds)
	a.save()
	if mapName(a.path) != "202701" {
		t.Fatalf("named %q, not after the whole title", mapName(a.path))
	}
	a.mutate(key, func() { root.Title = "一月迭代" })
	a.save()
	if mapName(a.path) != "202701" {
		t.Fatalf("typed again later, renamed to %q", mapName(a.path))
	}
}
