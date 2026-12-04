// Package alarms hands the system the reminders to show at their time, so
// that they come though the app is closed (MyMind's reminders.go): on a
// Mac, UserNotifications' calendar triggers. It is a native module of
// MyGo, its Swift in swift/; elsewhere NewScheduler returns
// errors.ErrUnsupported, and the app reminds while it runs, as before.
package alarms

import "time"

// Alarm is a notification to show at a time.
type Alarm struct {
	// ID is the notification's: OnNotificationClick is given it, as for
	// one the app shows itself.
	ID          string
	Title, Body string
	At          time.Time
}

// Scheduler hands notifications to the system.
//
//mygo:native
type Scheduler interface {
	// Allowed tells whether the system shows the app's notifications,
	// asking the user the first time. Never on the window's thread.
	Allowed() (bool, error)
	// Set makes alarms the ones to come: those handed over before and
	// not among them are taken back, which a reminder ticked off or
	// moved is.
	Set(alarms []Alarm) error
}
