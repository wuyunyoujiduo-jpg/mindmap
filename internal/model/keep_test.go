package model

import (
	"encoding/json"
	"strings"
	"testing"
)

// What a newer version wrote, a field this one knows not, on the file, a
// canvas, a topic, its task, a summary's topic or a floating topic, is
// written back as it was, after the map was changed.
func TestUnknownFieldsKept(t *testing.T) {
	in := `{
  "version": 2,
  "future": {"a": [1, "}"]},
  "sheets": [{
    "id": "c1", "title": "画布", "newCanvas": true,
    "root": {
      "id": "r", "title": "中心", "mood": "晴",
      "children": [
        {"id": "a", "title": "甲", "task": {"status": "todo", "energy": 3},
         "summary": {"label": "总", "topic": {"id": "s", "title": "总", "glow": 1}}},
        {"id": "b", "title": "乙\"}", "children": [{"id": "c", "title": "丙", "weight": 0.5}]}
      ]
    },
    "floating": [{"id": "f", "title": "浮", "pinned": "yes", "pos": {"x": 1, "y": 2}}]
  }]
}`
	f, err := Parse([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	d := f.Sheets[0]
	d.Root.Children[1].Title = "改过" // changed, as a map is
	d.Root.Children = append([]*Node{NewNode("新的")}, d.Root.Children...)
	out, err := f.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"future": {`, `"}"`, `"newCanvas": true`, `"mood": "晴"`, `"energy": 3`, `"glow": 1`, `"weight": 0.5`, `"pinned": "yes"`, `"改过"`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("%s lost:\n%s", want, out)
		}
	}
	if !json.Valid(out) {
		t.Fatalf("not JSON:\n%s", out)
	}
	// Read again, by the same, it is the same.
	g, err := Parse(out)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := g.Marshal()
	if string(again) != string(out) {
		t.Fatalf("not the same written twice:\n%s\n%s", out, again)
	}
	// The fields it knows are not kept twice.
	if strings.Count(string(out), `"title": "中心"`) != 1 || strings.Count(string(out), `"status"`) != 1 {
		t.Fatalf("a field written twice:\n%s", out)
	}
}

// A file of version 1, a single map, keeps its root's unknown fields
// as it becomes a canvas, and no "root" beside the canvases.
func TestUnknownFieldsOfVersionOne(t *testing.T) {
	f, err := Parse([]byte(`{"version":1,"root":{"id":"r","title":"中心","mood":"晴","children":[{"id":"a","title":"甲","x":1}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	out, _ := f.Marshal()
	s := string(out)
	if !strings.Contains(s, `"mood": "晴"`) || !strings.Contains(s, `"x": 1`) || strings.Contains(s, `"root": {
    "id"`) {
		t.Fatalf("%s", s)
	}
	if strings.Count(s, `"root"`) != 1 {
		t.Fatalf("root twice:\n%s", s)
	}
}

// A file with nothing unknown is written as before.
func TestNothingUnknownWrittenAsBefore(t *testing.T) {
	f := keepFile()
	got, _ := f.Marshal()
	want, _ := json.MarshalIndent(fileJSON(*f), "", "  ")
	if string(got) != string(want)+"\n" {
		t.Fatal("written otherwise")
	}
}

// A map merged from two computers keeps what a newer version wrote on a
// topic and a canvas, and a change to it on one side is merged as any.
func TestUnknownFieldsMerged(t *testing.T) {
	base, err := Parse([]byte(`{"version":2,"sheets":[{"id":"c","title":"画布","shade":1,"root":{"id":"r","title":"中心","children":[{"id":"a","title":"甲","mood":"晴","task":{"status":"todo","energy":3}}]}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	ours, _ := Parse(must(base.Marshal()))
	theirs, _ := Parse(must(base.Marshal()))
	ours.Node("a").Title = "甲改"
	theirs.Node("a").extra["mood"] = json.RawMessage(`"雨"`)
	theirs.Node("a").Note = "备注"
	merged, clashes := Merge(base, ours, theirs)
	if len(clashes) != 0 {
		t.Fatalf("clashes: %v", clashes)
	}
	out := string(must(merged.Marshal()))
	for _, want := range []string{`"甲改"`, `"备注"`, `"mood": "雨"`, `"energy": 3`, `"shade": 1`} {
		if !strings.Contains(out, want) {
			t.Errorf("%s lost:\n%s", want, out)
		}
	}
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}
