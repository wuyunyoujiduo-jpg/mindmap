//go:build !darwin

package screenshot

// WatchMenus is macOS's: elsewhere global shortcuts reach the app with
// menus open.
func WatchMenus() {}

func closeMenus() {}

// KeysAllowed, RequestKeys, HotKeyFired and ListenShotKey are macOS's.
func KeysAllowed() bool            { return true }
func RequestKeys()                 {}
func HotKeyFired()                 {}
func LateHotKey() bool             { return false }
func ListenShotKey(string, func()) {}
