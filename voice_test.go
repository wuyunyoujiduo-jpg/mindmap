package main

import (
	"context"
	"errors"
	"iter"
	"strings"
	"testing"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/voice"
)

type fakeListener struct {
	heard []voice.Heard
	err   error
}

func (f *fakeListener) Available() bool { return true }

func (f *fakeListener) Listen(ctx context.Context) iter.Seq2[voice.Heard, error] {
	return func(yield func(voice.Heard, error) bool) {
		for _, h := range f.heard {
			if ctx.Err() != nil || !yield(h, nil) {
				return
			}
		}
		if f.err != nil {
			yield(voice.Heard{}, f.err)
		}
	}
}

// A thought said on a phone is written into the bar's words as it is
// heard, after what was typed, and kept only as anything typed there is.
func TestVoiceNote(t *testing.T) {
	was := onPhone
	onPhone = true
	defer func() { onPhone = was }()
	a, tt := newTestApp(t)
	tt.SetSize(390, 844)
	posted := make(chan func(), 16)
	a.post = func(fn func()) { posted <- fn }
	drain := func() {
		for {
			fn := <-posted
			fn()
			if !a.voice.on {
				for len(posted) > 0 {
					(<-posted)()
				}
				return
			}
		}
	}
	a.listener = &fakeListener{heard: []voice.Heard{{Text: "明天"}, {Text: "明天下午买菜"}, {Text: "明天下午买菜", Final: true}}}
	a.goToday()
	tt.Frame()
	if err := tt.Click("说一条随记"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	if !a.voice.on || !a.barOpen {
		t.Fatal("not listening")
	}
	tt.Frame()
	snapshot(t, tt, "phone-voice")
	drain()
	if a.homeDraft != "明天下午买菜" || a.voice.on {
		t.Fatalf("draft %q on %v", a.homeDraft, a.voice.on)
	}
	tt.Frame()
	if len(a.lib.Clips) != 0 {
		t.Fatal("kept unseen")
	}

	// After words typed, and a failure said.
	a.homeDraft = "记一下"
	a.listener = &fakeListener{heard: []voice.Heard{{Text: "电话"}}, err: errors.New("语音识别要联网，网络不通")}
	a.listen()
	drain()
	if a.homeDraft != "记一下 电话" || !strings.Contains(a.notice, "联网") {
		t.Fatalf("draft %q notice %q", a.homeDraft, a.notice)
	}
}
