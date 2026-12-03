package library

import (
	"encoding/json"
	"strings"
	"testing"
)

// A field of a clip that a newer version wrote is written back as it was
// when the clip is changed and kept again.
func TestClipUnknownFieldsKept(t *testing.T) {
	var c Clip
	if err := json.Unmarshal([]byte(`{"id":"x","kind":"note","text":"字","color":"#fff","links":[1,2],"created":"2026-01-01T00:00:00Z","updated":"2026-01-01T00:00:00Z"}`), &c); err != nil {
		t.Fatal(err)
	}
	c.Text = "改过"
	out, err := json.MarshalIndent(&c, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"color": "#fff"`, `"links": [`, `"改过"`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("%s lost:\n%s", want, out)
		}
	}
	if strings.Count(string(out), `"text"`) != 1 {
		t.Fatalf("text twice:\n%s", out)
	}
}
