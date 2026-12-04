// Package voice hears speech on a phone and writes it down: Android's
// SpeechRecognizer, in Chinese, the microphone asked for the first time
// (MyMind's voice.go). It is a native module of MyGo, its Kotlin in
// kotlin/; elsewhere NewListener returns errors.ErrUnsupported.
package voice

import (
	"context"
	"iter"
)

// Heard is what was heard so far: Final once the speaker paused and
// it is what was said.
type Heard struct {
	Text  string
	Final bool
}

// Listener hears speech.
//
//mygo:native
//mygo:mainthread
type Listener interface {
	// Available tells whether the phone has a recognizer of speech.
	Available() bool
	// Listen hears speech until a pause, or until ctx is canceled: what
	// is heard so far as it is heard, and last what was said, Final.
	// The microphone is asked for first when the app may not use it.
	Listen(ctx context.Context) iter.Seq2[Heard, error]
}
