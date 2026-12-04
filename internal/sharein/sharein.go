// Package sharein receives what other apps share to MyMind on Android: the
// system's share sheet lists the app (an activity of its own, in
// kotlin/src/main/AndroidManifest.xml), which keeps what it was given in
// the app's folder and brings the app forward, where Take hands it over
// (MyMind's share.go). It is a native module of MyGo, its Kotlin in
// kotlin/; elsewhere NewInbox returns errors.ErrUnsupported.
package sharein

// Shared is one thing another app shared.
type Shared struct {
	// Text is the words given, or a web address.
	Text string
	// Subject is the title the other app gave, as a page's.
	Subject string
	// Files are copies of the files given, in the app's folder: kept,
	// they are to be removed.
	Files []string
}

// Inbox is what was shared and not yet taken.
//
//mygo:native
//mygo:mainthread
type Inbox interface {
	// Take is what was shared since it was last taken, the oldest first;
	// it is forgotten as it is taken.
	Take() []Shared
}
