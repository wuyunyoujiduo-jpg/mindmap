package main

import (
	"context"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/voice"
)

// A thought said rather than typed, on a phone (0.110, the user's: a phone
// is where a thought comes on the way, with a hand free at most). The key
// of the microphone by the bar at the foot listens (internal/voice), and
// what is heard is written into the bar's words as it is heard, to be
// read, mended and kept as anything typed there: what a field will do
// with the words is said on it, and nothing is kept unseen.

// listening is the microphone's state: on, the words before it, what is
// heard, and what stops it.
type listening struct {
	on    bool
	base  string
	heard string
	stop  context.CancelFunc
}

// phoneListener is the recognizer of speech where there is one: Android.
func phoneListener() voice.Listener {
	if !onPhone {
		return nil
	}
	l, err := voice.NewListener()
	if err != nil || !l.Available() {
		return nil
	}
	return l
}

// listen starts hearing, or stops it.
func (a *app) listen() {
	if a.voice.on {
		a.voice.stop()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.voice = listening{on: true, base: a.homeDraft, stop: cancel}
	a.barOpen = true
	l := a.listener
	go func() {
		var fail error
		for h, err := range l.Listen(ctx) {
			if err != nil {
				fail = err
				break
			}
			a.post(func() { a.heard(h) })
		}
		a.post(func() {
			if !a.voice.on {
				return
			}
			a.voice.on = false
			if fail != nil && ctx.Err() == nil {
				a.tell(fail.Error())
			}
		})
	}()
}

// heard writes what was heard after the words there were.
func (a *app) heard(h voice.Heard) {
	if !a.voice.on {
		return
	}
	a.voice.heard = h.Text
	a.homeDraft = joinHeard(a.voice.base, h.Text)
	if h.Final {
		a.voice.on = false
		a.voice.stop()
		a.writeRefocus = "home-line"
	}
}

// joinHeard puts what was heard after the words there were, a space
// between them where the words end in a letter of a word.
func joinHeard(base, heard string) string {
	heard = strings.TrimSpace(heard)
	switch {
	case heard == "":
		return base
	case base == "" || strings.HasSuffix(base, "\n") || strings.HasSuffix(base, " "):
		return base + heard
	}
	return base + " " + heard
}

// micKey is the microphone's key by the bar: its line while it listens.
func (a *app) micKey() {
	c := ui.Current()
	if a.listener == nil {
		return
	}
	t := c.Theme()
	label, ink := "说一条随记", s.Palette.TextMuted
	if a.voice.on {
		label, ink = "停止听写", s.Palette.Accent
	}
	k := ui.Box().Key("mic").Style(s.Width(46), s.Height(46)).Style(s.Radius(radiusCard), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer), s.Background(blockFill(t))).Label(label)

	if a.voice.on {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		k.Style(s.Background(s.Palette.Accent.Alpha(0.14)))
	}
	hoverLook(k)
	press(k, 0.94)
	k.OnClick(func() {
		a.listen()
	})
	k.Children(func() { glyph(iconMic, 20, ink) })
}

// listeningLine says the microphone hears, over the bar, with what it has
// heard so far.
func (a *app) listeningLine() {
	if !a.voice.on {
		return
	}

	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	ui.Row().Key("listening").Style(s.Gap(8), s.Align(s.Center), s.Padding(0, 4), s.Width(s.Fill)).
		Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{Y: 8}}).Children(func() {
		ui.Box().Style(s.Width(8), s.Height(8)).Style(s.Radius(4), s.Background(s.Palette.Accent), s.NoShrink(true))
		ui.Text(cmpOr(a.voice.heard, "正在听…")).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.Shrink(1), s.MinWidth(0))
	})
}
