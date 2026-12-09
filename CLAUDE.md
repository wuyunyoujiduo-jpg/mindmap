# MyMind

A macOS-first desktop app, in Go on [MyGo](https://github.com/egoist/mygo)
(native UI): mind maps for managing projects, a library of clips organized
by AI, and an AI assistant.

## Every change

1. **Check MyGo first.** Run `tools/check-mygo.sh`; when a newer version is
   out, upgrade with `tools/check-mygo.sh -u`, read what it adds (its
   `docs/` in the module cache, `go doc github.com/egoist/mygo`) and use it
   where it helps. Note the upgrade in the commit message.
2. Make the change, matching the code around it.
   What it teaches of a part goes into that part's note in `docs/notes/`
   (the table under Notes), read before the part is worked on.
3. Check: `gofmt -l .`, `go vet ./...`, `go test ./...`,
   `GOOS=darwin GOARCH=arm64 go build -o /dev/null .`,
   `GOOS=windows go build -o /dev/null .`, `go tool mygo vet`,
   `go run ./tools/declwrites -check` (what writes the state says so,
   `docs/notes/mygo1.md`; without `-check` it mends the lines); Android's
   (`GOOS=android`, cgo with the NDK's clang) is vetted by CI's test job,
   the NDK being out of this container's reach.
   UI snapshots: `MINDMAP_SNAPSHOTS=<dir> go test .`, then look at them.
   The real app: `tools/drive.sh` starts it, and MyGo's agent tool
   `mygo-automation` drives it (clicks, types, screenshots the real
   window): a change to what the app shows is looked at there too, and
   its log's MyGo checks read (the user's wish, 0.117.11: the
   `drive-app` skill, `docs/notes/mygo1.md`).
4. Work on `main` (the user's choice: a branch left behind once shipped
   a version from an old base over a newer one). Before anything, fetch
   and start from `origin/main`, and check that `mygo.json`'s version is
   the one the update manifest serves. Commit, push to `main`, bump `version` in `mygo.json` (the
   third number for fixes and small changes, 0.25.0 → 0.25.1; the second
   only for a new feature of some size, 0.25.x → 0.26.0), add
   its section to `CHANGELOG.md` (in Chinese: the update window shows it),
   and release by running the `build` workflow with `release: true`. The
   workflow refuses a release that is not from `main`, whose tag is there
   already, or whose version is not above the one served
   (`.github/preflight.sh`; `tools/check-release.sh` tries the release's
   scripts here).

## Notes

The notes of each part are in `docs/notes/`, moved out of this file at
0.112.2 (it had grown to 880 lines, read whole by every session). Before a
part is worked on, read its note; what a change teaches of a part is
written there, not here. This file keeps what holds for every change and
what the user's corrections taught.

| Part | Note |
| --- | --- |
| The look, the shell, the left column, the one bar, cards | `docs/notes/look.md`, with `DESIGN.md` |
| 今天: tasks, the week's hours, repeats, reminders | `docs/notes/today.md` |
| 项目: maps, the canvas, 图解, lenses, a map's own window | `docs/notes/maps.md` |
| 收集: clips, secrets, the editor, what comes in | `docs/notes/collect.md` |
| The AI assistant | `docs/notes/ai.md` |
| Agents (MCP, hooks) and 技能 | `docs/notes/agents.md` |
| Sync, what is kept on the disk, backups | `docs/notes/sync.md` |
| Releases, updates, builds per chip, the icon | `docs/notes/release.md` |
| The computer: screenshots, speed, the system's parts | `docs/notes/desktop.md` |
| Android | `docs/notes/phone.md` |
| MyGo 1.0 and the bridge (`bridge*.go`), what each part keeps to | `docs/notes/mygo1.md` |
| The reading of the whole, and what is left of it | `docs/notes/review.md`, `docs/审查清单.md` |

What holds everywhere:

- The app is mainly for the user's own use (2026-12): what the user's
  day gains comes before notarization, a tour for strangers, or Intel's
  and Windows' builds, which a release makes only with `all: true`.
- The words of the UI: 主题, never 节点; 收集, never 资料库; 随记, never
  灵感; 关联线; and of no one device (记下, never 回车记下).
- Nothing has a shadow; the look is flat and exact, TickTick's for the
  style, made 克制的科技感 at 0.114 (mono figures, hairline keys). A page is drawn first as a draft, then built to it, its
  snapshot held beside the draft (`docs/notes/look.md`).
- Nothing reads the disk, decodes a picture or walks every map in a
  frame (`shellperf_test.go`, `mapsperf_test.go`).
- What is to do, late and done are one count everywhere (`countsAsTask`,
  `late`, `doneOn`), the AI's too.
- What puts a thing away or changes it says so with 撤销.
- What cannot be read is not gone: the sync and the backup delete
  nothing for it.
- There are four places and three kinds of thing (a map's topic, a
  clip, a skill); no whiteboard, no fifth place: what the user wants as
  one is joined by a link.
- A file is kept under some 1400 lines: a part that outgrows it gets a
  file of its own (0.112.2 split six that ran to 2800).
- A claim of what the app lacks is checked in the code before it is
  made or built: two of five in a list of 2026-12 were there already.

- What the user's corrections taught, to design by (each cost a version
  to learn; the user asked that they be kept here):
  - Cards of one kind stand apart on the white leaf, each white with a
    hairline (`wallCard`: 收集's wall, what waits for a place). Not each
    a pale block of its own, which read as dull islands; and not white
    cards on one pale ground they share, which the user had asked for
    and then found one gray slab. A lone thing on the leaf (a field, a map's card) may be a
    pale block.
  - A card shows what it is, not what can be done with it. A click opens
    it; all that can be done is one menu, under a faint ⋯ at its corner
    and under the pointer's other key, the same menu (a phone has no
    other key, so the ⋯ stays). At most one key stands on a card, and
    only when it is the next thing to do (放过去 by a place offered).
    A row of keys on every card was too much.
  - What comes forward of the page was told by a shadow, not by a line
    round it: an outline over the page read as something in the way.
    At 0.108.20 the user chose Incipit's flat edge (a line of 1 and no
    shadow) for what floats, having seen it there: if it reads as in the
    way again, it is `lifted`'s and `floated`'s to change back.
  - When the user says a thing is good but has one fault, mend the fault
    and leave the thing: the bar open was liked, and was rebuilt as one
    line for covering the page, and had to be put back.
  - What a field will do with the words is said on it, and can be
    changed there (记为 随记 / 任务): a rule that decides silently is a
    way in the user cannot find.
  - Each main thing to do has its way in where it is looked for (the
    line to add a task on 今天's lists), though another way does it too.
  - What puts a thing away says so and gives the way back at once
    (撤销), and a way back later. The same for what is ticked off,
    moved or tagged (`tellUndo`; `DESIGN.md`'s Hands, with the keys:
    Escape, the arrows, ⌥⌘1–4, ⌘J, and what the left column takes when
    dropped on).
  - Two kinds of thing that the user wants as one stay each in its own
    store and are joined by a link, made of each other without loss.
  - Before a page is shipped, hold its snapshot beside the reference and
    go part by part: the ground, the card, the type's weight, the color
    of the small keys. The user does, and sees it at once.
  - A second level of tabs is not a second track with a pill under the
    first: the two read as one thing said twice, and were ugly, the user
    found of 图解's page. The level under is quiet words at the left, the
    one chosen on the accent's tint.
  - A page of a map has its way in among the map's tabs, where its
    views are looked for; a small key among a topic's is not found.
  - A row of tabs stays where it is whichever of them is chosen: what
    one view alone has beside them keeps its room in the others
    (`structureRoom`), the tabs are in the bar's middle with an end at
    each side (`toolbar`), and a column that comes and goes at the bar's
    end leaves them be (`away`). They jumped on a click of 图解 and of
    大纲, which the user saw at once (`TestViewTabsStay`). A width to
    keep a thing in place is measured, not a figure: one font's figure
    pushed the bar's keys out of it on CI's (`TestToolbarFitsNarrowWindow`).
  - What the app finds by its name and place (the inbox, `inboxPath`)
    says so in its menu and is neither renamed, moved nor deleted there:
    the user asked whether it could be, seeing that it could, and chose
    it to be always there, as where what has no place goes.
  - A menu is short: what is done every day at its head, the rest in a
    submenu of its kind, and what a key or a double click does that no
    one looks for here left out (`nodeMenu`; the user found some thirty
    rows too many). An item that does nothing seen where it is chosen is
    a fault: 管理标签… chose the page of a column that was put away.
  - What is written in grows where it is: on a phone the bar at the
    foot opens upward in place, the keyboard under it (`phoneBar`), not
    as a sheet over a dimmed page, which the user found not good to look
    at (0.108), as the one bar on a desktop opens over the page from its
    line.
  - A phone is tried with fingers, as the user tries it (0.108.1, the
    user's first look on a phone: the map took no finger, the settings
    ran past the screen, the tour spoke of keys). What a pointer does
    has its finger's way there (`fingerPan`, `carryTopic`,
    `TestPhoneMapFingers`: MyGo gives a finger's moves to an element
    that asks `Dragged` each frame, and a long press to one with a
    menu, which ends the press), a window is a page (`phonePage`), and
    every window and part of the settings is looked at as a phone has
    it (`TestPhoneSweep`, with `onPhone` set) before a version goes.
    As the app comes back from away it shows the picture it last had
    until it has drawn again (`resume.go`, `internal/resumecover`: taken
    by PixelCopy as the activity pauses, laid over the window, lifted by
    `coverTick` a few frames after, or by itself 1.5 s on): Android makes
    the surface anew, black till the first frame; the user asked for the
    last picture rather than a color (0.108.10).
    `TestPhoneAudit` (0.108.8, the user's: what the corrections of 0.108
    found one by one, looked for everywhere) goes through every page,
    window and part of the settings and fails on what runs past the
    screen, a word of a keyboard or a pointer, and what Android's back
    (Escape, then the Back key) does not go back from: a page or window
    new to a phone is added to it. `TestPhoneTaps` (MINDMAP_TAPS=1, the user's
    "相关都排查下" after 更多 did nothing on the phone, 0.108.12) taps
    every key of a phone's pages with a finger, motion on, and lists the
    taps that changed nothing; what opens from a tap is drawn outside the
    canvas, whose finger moves pan it (`phoneCanvasFoot` is
    `canvasView`'s), and a small thing tapped has a finger's room
    (`fingerRow`, `fingerPad`, `taskCheck`'s pad).
  - A tag is made where words are written, by #: in a topic's title too,
    offered under it as it is written and made one only when chosen (a
    click or Tab, `titleTagOffer`), else words of the title; on the
    canvas, in the right column and on the outline's lines alike (the
    user asked for the two after the first). A Tab taken for a tag is
    taken only while one is offered: the outline's Tab indents. A rule that
    made every #word a tag was one the user could not see nor refuse,
    and the tags went from sight while a title was edited: they show
    there, each taken off by a click.
- The user writes in Chinese; the app's texts are Chinese.
