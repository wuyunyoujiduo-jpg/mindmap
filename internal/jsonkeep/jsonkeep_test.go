package jsonkeep

import (
	"encoding/json"
	"testing"
)

type thing struct {
	ID    string   `json:"id"`
	Kids  []*thing `json:"kids,omitempty"`
	Skip  string   `json:"-"`
	Plain int
	extra Extra
}

type thingFields thing

func (t *thing) UnmarshalJSON(b []byte) (err error) {
	t.extra, err = Unmarshal(b, (*thingFields)(t))
	return err
}

func (t thing) MarshalJSON() ([]byte, error) { return Marshal(thingFields(t), t.extra) }

func TestKeptAsItWas(t *testing.T) {
	in := `{"id":"a","Plain":1,"zz":{"q":[1,{"r":2}]},"kids":[{"id":"b","yy":[1,2]},{"id":"c"}],"-":3}`
	var v thing
	if err := json.Unmarshal([]byte(in), &v); err != nil {
		t.Fatal(err)
	}
	if v.ID != "a" || v.Plain != 1 || len(v.Kids) != 2 || v.Kids[0].ID != "b" {
		t.Fatalf("not read: %+v", v)
	}
	if len(v.extra) != 2 || len(v.Kids[0].extra) != 1 || v.Kids[1].extra != nil {
		t.Fatalf("unknown: %v %v %v", v.extra, v.Kids[0].extra, v.Kids[1].extra)
	}
	v.ID = "A"
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"A","kids":[{"id":"b","Plain":0,"yy":[1,2]},{"id":"c","Plain":0}],"Plain":1,"-":3,"zz":{"q":[1,{"r":2}]}}`
	if string(out) != want {
		t.Fatalf("\n got %s\nwant %s", out, want)
	}
	// Indented, as files are kept.
	if _, err := json.MarshalIndent(v, "", "  "); err != nil {
		t.Fatal(err)
	}
}

func TestEmptyAndNull(t *testing.T) {
	var v *thing
	if err := json.Unmarshal([]byte(`null`), &v); err != nil || v != nil {
		t.Fatal(err)
	}
	b, err := Marshal(struct{}{}, Extra{"x": json.RawMessage(`1`)})
	if err != nil || string(b) != `{"x":1}` {
		t.Fatalf("%s %v", b, err)
	}
}
