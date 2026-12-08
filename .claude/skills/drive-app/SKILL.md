---
name: drive-app
description: Run the real MyMind app and drive it with MyGo's agent tool, mygo-automation (read its elements, click, type, take a screenshot of the real window). Use it after any change to what the app shows or does, to see it in the built app and not only in `go test`'s snapshots, and whenever asked to run, try or look at the app.
---

# Driving the real app (mygo-automation)

MyGo's `plugins/automation` lets an agent drive the built app from
outside, as a screen reader sees it. The app links it only under the tag
`e2e` (`automation_e2e.go`); release builds never have it. Read
`docs/notes/mygo1.md` ("Driving the real app") for what was learnt.

## Start it

```bash
DRIVE_DIR=<a folder in the scratchpad> tools/drive.sh
```

It installs GTK 4 and Chinese fonts on a fresh Linux container, builds
the app with `-tags e2e` and the `mygo-automation` command into that
folder, starts the app on a fresh home of its own (under Xvfb where there
is no screen) and prints `MYGO_AUTOMATION=<socket>`, where the command
is, the log, and how to stop it.

## Drive it

```bash
export MYGO_AUTOMATION=<socket>
A=<folder>/mygo-automation
$A open
$A key Escape --settle            # the tour of a fresh home
$A snapshot -i                    # the elements that act, with key=
$A click 'key="key:设置"' --settle
$A fill key=vault-pass "abcd1234" --settle
$A screenshot <folder>/shot.png   # then look at it with Read
```

`$A skills` prints the command's own guide.

- The app's views are made anew at each redraw (`bridge.go`), so a ref
  such as `@e7` goes stale at once. Act by `key=`: the app's keys are
  `ink:<text>`, `accent:<text>`, `ghost:<text>`, `soft:<text>`,
  `key:<label>`, `settings-tab:<name>` and the fields' own (`vault-pass`).
  Quote a key with a colon: `'key="ink:下一步"'`.
- Prefer `click` (the pointer, as the user does) to `press`: `press`, a
  screen reader's action, did nothing on a settings tab.
- The app's standard error (the log) carries MyGo's dev checks, such as
  "reads a signal outside any binding": read it after a run, and mend
  what it names unless the read is on purpose (`docs/notes/mygo1.md`).
- Stop the app when done (the line `drive.sh` printed).

## What to do with it

After a change to a page or window: start the app, go to it as a person
would, screenshot it, and hold the shot beside the page's draft and the
`go test` snapshot. Say in the reply what was looked at in the real app.
