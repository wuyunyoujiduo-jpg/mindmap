package main

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestPhoneKeysTypedAsIs: the fields of a key, an address or an account
// ask an on-screen keyboard for no suggestions (asTyped). A keyboard that
// suggests holds a word as a composition, which MyGo drops as the field
// loses the focus: the user's AccessKey ID, typed on the phone, was gone
// with a tap elsewhere (0.117.2). The Tester composes whatever the
// traits, so the drop is shown, then the traits that keep a keyboard
// from it are looked for on each field.
func TestPhoneKeysTypedAsIs(t *testing.T) {
	was := onPhone
	onPhone = true
	defer func() { onPhone = was }()
	a, tt := newTestApp(t)
	a.noMotion = false
	tt.Resize(390, 844)
	tt.SetInsets(47, 0, 34, 0)
	step := func(n int) {
		for range n {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
	}
	at := func(name string) ui.Point {
		for _, e := range tt.AccessAll() {
			if e.Name == name {
				return ui.Point{X: e.Bounds.X + e.Bounds.W/2, Y: e.Bounds.Y + e.Bounds.H/2}
			}
		}
		t.Fatalf("no %q: %q", name, tt.Texts())
		return ui.Point{}
	}
	tap := func(p ui.Point) {
		tt.FingerDown(p)
		step(6)
		tt.FingerUp(p)
		step(20)
	}
	a.cfg.SyncKind = syncOSS
	a.openSyncSettings()
	step(20)

	// What the keyboard composes and has not given goes with the focus.
	tap(at("OSS AccessKey ID"))
	tt.Tester.Compose("LTAI5tTest", 10)
	step(10)
	tap(ui.Point{X: 200, Y: 160})
	if a.syncDrafts[6] != "" {
		t.Logf("MyGo keeps a composition as the field loses the focus now (%q): asTyped's reason is gone, its traits stay right", a.syncDrafts[6])
	}

	// const 2 is platform.AutocorrectOff, 1 CapitalizeNone: internal,
	// not to be named from here.
	for _, f := range []struct {
		kind  string
		names []string
	}{
		{syncDAV, []string{"WebDAV 地址", "WebDAV 账号", "WebDAV 密码"}},
		{syncGitHub, []string{"同步仓库", "同步令牌"}},
		{syncOSS, []string{"OSS 地址", "OSS AccessKey ID", "OSS AccessKey Secret"}},
	} {
		kind, names := f.kind, f.names
		a.cfg.SyncKind = kind
		touch()
		step(10)
		for _, name := range names {
			tap(at(name))
			tr := tt.TextInputState().Traits
			if !tr.Secure && (tr.Autocorrect != 2 || tr.Capitalize != 1) {
				t.Errorf("%s: a keyboard may suggest and compose (autocorrect %d, capitalize %d)", name, tr.Autocorrect, tr.Capitalize)
			}
		}
	}

	// Typed as it is, the key is kept as the focus goes (OSS is chosen,
	// the last above).
	tap(at("OSS AccessKey ID"))
	tt.Type("LTAI5tTest")
	tap(ui.Point{X: 200, Y: 160})
	if a.syncDrafts[6] != "LTAI5tTest" {
		t.Errorf("the key typed went with the focus: %q", a.syncDrafts[6])
	}
}

// TestPhoneSaveWhileComposing: 记下 tapped while the keyboard holds the
// last word (Gboard gives an English word at a space) keeps it: the key
// keeps the focus and takes the composition (commitTyping). It went with
// the focus, and a line of one word had no key to tap at all.
func TestPhoneSaveWhileComposing(t *testing.T) {
	was := onPhone
	onPhone = true
	defer func() { onPhone = was }()
	for _, c := range []struct{ typed, held, want string }{
		{"", "milk", "milk"},
		{"buy ", "eggs", "buy eggs"},
	} {
		a, tt := newTestApp(t)
		tt.Resize(390, 844)
		tt.SetInsets(47, 0, 34, 0)
		a.goPlace(placeCollect)
		tt.Frame()
		if err := tt.Click("记一条随记或任务"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Frame()
		n := len(a.lib.Clips)
		if c.typed != "" {
			tt.Type(c.typed)
			tt.Frame()
		}
		tt.Tester.Compose(c.held, len(c.held))
		tt.Frame()
		if err := tt.Click("记下"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		var got []string
		for _, cl := range a.lib.Clips {
			got = append(got, cl.Text)
		}
		if len(a.lib.Clips) != n+1 || !slices.Contains(got, c.want) {
			t.Errorf("%q held as 记下 was tapped: clips %q, draft %q", c.want, got, a.homeDraft)
		}
	}
}
