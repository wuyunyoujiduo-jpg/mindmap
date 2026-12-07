// Package homewidget is MyMind's widget on Android's home screen: today's
// tasks, a tap away from the app's 今天, and a ＋ that opens 记一条 (the
// addresses mymind://today and mymind://note, as the icon's shortcuts
// open). The app gives it what to show as today's tasks change; the
// widget keeps it, for the system draws widgets when the app is not
// running. It is a native module of MyGo, its Kotlin in kotlin/;
// elsewhere NewBoard returns errors.ErrUnsupported.
package homewidget

// Board is what the widgets on the home screen show.
//
//mygo:native
//mygo:mainthread
type Board interface {
	// Show keeps what the widgets show, a head and lines of text, and
	// draws those on the home screen anew.
	Show(head string, body string) error
}
