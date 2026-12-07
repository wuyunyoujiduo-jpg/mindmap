# The computer: screenshots, windows, speed, the system

Code: `internal/screenshot`, `diag.go`, `internal/alarms`, `measurecache.go`.

- Screenshots are the app's own (`internal/screenshot`), on OneShot's way:
  every display frozen under a window of its own (`session.go`), a panel
  so that it shows over full-screen apps without activating the app, a region
  framed there with handles and marked up in colors, the toolbar by it.
  macOS may keep those windows below the menu bar: the shot is drawn offset
  by where the window really is (`screenShot.off`). The pixels of a display
  are macOS's `screencapture`'s (`capture_darwin.go`); the rest is the app's.
  Global shortcuts reach the app with a menu open (`menus_darwin.go`; and,
  as macOS hands them over only once the menu closes, the keyboard's state
  is watched while a menu of the app is open, `watchKeysUnderMenu`, which
  needs no permission; the listener of `keytap_darwin.go` needs 输入监控),
  and the shot closes that menu once taken.
  Each step goes to `screenshot.log`, shown in its folder from the menu.
## What 0.105.2 left to keep to

- Every frame: nothing reads the disk nor walks every map
  (`shellperf_test.go`, `mapsperf_test.go` count it).
- 0.110.1, the computer's (the user's "针对pc端进行优化"): measured
  first, a map of 3330 topics (`stressmap_test.go`, MINDMAP_STRESS=1)
  and 收集 of 5000 clips (`stress_test.go`) at a computer's sizes: a
  frame of either is a few milliseconds, the first after opening some
  hundred and fifty here, which is the shaping of every title once. What
  was wrong was the window at its least, 900 points: what is chosen ran
  out of it (`sheetWidth`, `DESIGN.md`'s A page). The Dock's icon has the
  menu bar icon's menu, and today's count when the settings ask
  (`config.DockBadge`; the taskbar's on Windows).
- 0.112, the computer's again (the user's "先集中在pc端" of a list):
  the timed reminders of the week handed to macOS as they change
  (`internal/alarms`, Swift's UserNotifications with a calendar trigger,
  identifiers `mymind.alarm|task:<key>`; `handAlarms`, `alarmsAhead`,
  `alarms.json`, so that the app shows none twice), to come though the
  app is closed; a notification's ID says what it was of and a click
  opens it (`openNotified`); 登录时打开 (`SetOpenAtLogin`); the log kept
  beside the settings and what ends the app in crash.log
  (`diag.go`, `debug.SetCrashOutput`), said as it opens next, and
  导出诊断信息, numbers and switches, never content; the screenshot's
  steps timed in its log. The tests run on a Mac and Windows in CI
  (`desktop-tests.yml`, with a release and a build run by hand, blocking
  nothing): a test's home is set by `homeAt` (HOME, USERPROFILE,
  APPDATA, LOCALAPPDATA and the cache), a font named by the settings is
  drawn only where this computer has it (`drawnFont`: CoreText hung on
  one to download, Kaiti SC), and what the system's video player does
  is waited for by time (`framesTill`). The 7th item of that list, all
  overdue to today, was there already (已逾期's 顺延到今天).
