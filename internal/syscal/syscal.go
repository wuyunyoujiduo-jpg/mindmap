// Package syscal reads the system's calendars, to show their events beside
// the tasks (MyMind's calendar.go): EventKit on macOS, the calendar
// provider on Android; read only, nothing written. It is a native module
// of MyGo, its Swift in swift/ and its Kotlin in kotlin/; elsewhere
// NewCalendars returns errors.ErrUnsupported.
package syscal

import "time"

// Event is one event of a calendar, or one of its times when it repeats.
type Event struct {
	ID    string
	Title string
	// Start and End are when it is; for one of the whole day, the local
	// midnights of its first day and of the day after its last.
	Start, End time.Time
	AllDay     bool
	// Calendar is the calendar's name, Color its color as #RRGGBB.
	Calendar string
	Color    string
	Location string
}

// Calendars are the system's calendars.
//
//mygo:native
type Calendars interface {
	// Access tells whether the app may read the calendars: when it may not
	// yet, and ask, the system asks the user, and Access waits for the
	// answer. Never on the window's thread.
	Access(ask bool) (bool, error)
	// Events are the events from from to to, of every calendar.
	Events(from, to time.Time) ([]Event, error)
}
