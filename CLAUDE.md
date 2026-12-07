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
3. Check: `gofmt -l .`, `go vet ./...`, `go test ./...`,
   `GOOS=darwin GOARCH=arm64 go build -o /dev/null .`,
   `GOOS=windows go build -o /dev/null .`, `go tool mygo vet`; Android's
   (`GOOS=android`, cgo with the NDK's clang) is vetted by CI's test job,
   the NDK being out of this container's reach.
   UI snapshots: `MINDMAP_SNAPSHOTS=<dir> go test .`, then look at them.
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

- The UI's look is in `design.go` (sizes, helpers, the theme of
  `quietTheme`) and `icons.go` (icons drawn, not glyphs, so that they sit
  centered); `DESIGN.md` says it token by token and names its sources,
  to be read before the look is changed and changed with it: the style
  is Apple's (`DESIGN.apple.md`, from awesome-design-md), the icons of
  places and lists are Kubai Icons (`kubai.go`, drawn by
  `tools/kubai/gen.mjs`), what moves takes transitions.dev's lengths
  (`motion*` in `design.go`, and no other), and since 0.108.20 Incipit's
  ways (the user's choice): a spring for what moves (`springMove`,
  `springPress`), under the pointer lit in 90 ms and faded in 200
  (`hoverLook`; `easeLook` for what changes otherwise), and every list has its empty
  state (`emptyState`), what loads its `skeleton`, what was done its
  toast (`tell`; `tellUndo` where it can be taken back), and every wait
  its sign by `DESIGN.md`'s table (`wait.go`: `busyKey` on the key
  pressed, `jobsView` cards at the window's foot on the right (under the top row
  they lay over a page's keys) for work that can be
  counted, `stageLines` for work that cannot, all through `waitShown`). It is flat and exact. The user's references, in turn, were
  flomo, https://library.aimran.es/ and TickTick: TickTick's is the one
  for the style (and the user found shadows, gradients and glows wanting,
  two versions of them); the structure is the app's own, thought out from
  its functions, borrowing where a borrowing serves them and never copied.
  - The shell (`view.go`): the window is a quiet gray (`ground`, one of
    `grounds` chosen in the settings, `config.Ground`). One row at its top,
    on every page, a map's too (`topBar` in `places.go`): the left column's
    key, the switch of the places, 今天, 项目, 收集 and 技能, the one bar,
    the AI's spark, the screenshot's key, the search of everything, the settings. Under it one
    white leaf with round corners (`leaf`), everything else on it, cut
    into columns by thin lines: what of the place shows, the page, what is
    chosen.
  - The left column (`side.go`, `sidePane`, `sideRow`; put away by
    `config.HideTree`; a row's count a small tablet of one width,
    `sideCount`, white on the row chosen, on the danger's tint for what
    is late: bare faint figures read as left over, the user found) is
    the one way to narrow a page: 今天's lists, what
    waits for a place, and the maps to see the tasks of alone
    (`todaySide`); 项目's directory (`tree.go`, `mapTree`: folders that
    open and close and their maps, so that going from a map to another is
    one click; a map opened opens the folders it is in there and brings
    its row into view, `app.open`, `treeReveal`, and its bar names its
    folder under its name, a click on which shows that folder's maps:
    opened from elsewhere, where it is kept was not to be seen); in both, the maps starred stand first in a part of their
    own, 快捷访问, whether or not they have a task (the user asked for
    it at the head, apart, on 今天 too, where a click on one opens its
    map as in the directory, not its tasks; they stay in their folders
    with a star as well); 收集's kinds, ways to look back and the tags, the eighty most used (`libSide`): a kind,
    a tag and 星标, 未整理 or 含密钥 narrow together, each row chosen
    showing so, and the page says each as a chip with a ✕ of its own
    under its head, with how many are left (`libFilters`, `filterChip`;
    a page that said 随记和资料 (灵感和资料 before 0.107.2) over nothing found told the user nothing
    of why, and one ✕ for all the conditions left no way to take off
    one).
  - The one bar (`bar.go`, `oneBar`) is in the top row: one line until
    written in, then the card to write in with its tools (`write.go`,
    `writeCard`: a tag and a reference offered as they are written, a
    picture, bold, lists; a link is begun with [[, which offers thoughts,
    clips, maps and the topics of every map, and is kept as `<clip:id>`
    or `<mindmap:map#id>`, `refToken`, `noteText`; a node's note has
    the same [[, kept as a link of its Markdown, `noteLink`;
    what a [[, a # or an @ offers is one list under the caret or the
    card, wherever words are written, the arrows, Enter and Escape its
    keys, `caretPick`, `offerList`; what is linked to says so in turn, `refIndex`:
    `wikilinks.go`),
    floating forward of the page, its edge drawn (`floated`), so that
    nothing moves. A tag on it says what the words are kept as, a thought
    or a task, and a click changes it (`barTask`: on 今天 a plain line is
    a task). It keeps a thought, a task
    (and how it repeats), a link; shows what there is already as it is
    written; asks the AI after a ?.
  - What is chosen (a task, a clip) is in a column at the leaf's right
    (`sheet`); a map's topic has its panel there.
  - The AI floats (`aiFloat` in `view.go`): a window at the foot of the
    window on the right, called from the spark of the top row, over
    whatever page shows and taking no room from it; the user asked whether
    a floating window suited it, and it does, the leaf having three
    columns already.
  - On the leaf a lone card is a pale block (`raise`, `blockFill`),
    things of a kind are cards apart, white with a hairline (`wallCard`), a
    card on a block is white with a hairline (`paper`), a list is rows with a thin
    line under each (`listCardRow`, the tasks' rows), a field is a pale
    block that turns white in the accent's line when written in
    (`captureBox`, `area`, `focusHalo`). Nothing has a shadow; what
    floats over the page has a line of 1 at its edge on white instead
    (`lifted`, `floated`, `surfaceLine`: the canvas's bars, popups,
    `modal`, the bar open), Incipit's, the user's choice at 0.108.20. Corners are small and alike (`radiusPill` is 9, not a
    pill). The key that acts is the accent, flat (`jewel`, `inkButton`,
    `accentButton`); other keys a shade (`key`, `textKey`); a track of tabs
    a pale block (`well`) with a white pill that slides to what is chosen
    (`slidePill`, a `Match` transition, behind the others' words). Type
    does the ranking: a page's name large and bold (`pageHead`), a
    part's name small and bold (`trayHead`), words on things small and
    gray. The settings are rows in pale blocks, a name and a word on it at
    the left, what sets it at the right (`rowsField`, `setRow`, `setLine`,
    `switchRow`; `field` for what is not rows); the system's buttons take
    the app's corners (`button`). The app is light, dark or as the
    system is by the settings' first rows (`config.Appearance`,
    `SetAppearance`, MyGo's `Theme.SetSource`).
  - 今天 (`taskspage.go`, `tasksView`): as a list it is one column read
    down (`todayWidth`), headed by the list's name and the line to add a
    task (`tasksAdd`); under today's list, cut from it by a band the
    page's width, what waits for a place as a few lines (`waitingBand`,
    `waitingLine`: the user found the cards there crowding the tasks, and
    chose lines; in a wide window it is a column beside the tasks,
    `waitingRail`, for half the window stood empty; with a task of the
    list chosen it is under the tasks again and the list takes the room
    up to the details: the user found it wrong as a column between a
    task and its details, and then a blank there). What waits is the
    inbox's tasks and the clips the user asked to place later
    (`Clip.ToPlace`, 稍后归位 in a clip's details, 标为待归位 in its menu):
    a clip is at home in 收集 and waits for nothing by itself. Before
    0.88 every clip of the week waited, and the page read as a debt;
    the user chose this: projects are kept in maps, what is collected
    in 收集, and a link joins the two where one serves the other, not
    everything collected flowing into a map at last. Its cards are the left column's list 等着归位
    (`homeWaiting`), each card saying a place by its words alone, with
    no AI asked (`nearPlace`, which must share a word with it,
    `sharesWord`); AI 归位 for better; what waits is cards that stand apart, white
    with a hairline (`wallCard`: pale blocks on white were ugly, the user
    found, and then one gray ground under white cards a slab); a card is clean, a click opens it, and
    what can be done with it is one menu, under the key at its corner (a
    phone has no other) and under the pointer's other key (`waitingMenu`;
    a row of keys at each card's foot was too much, the user found).
    A thought and a task stay each what it is, a clip and a topic, and
    one is made of the other by a link (`convert.go`: `clipToTask`,
    `taskToMemo`; a task's details read the thoughts it links to,
    `taskThoughts`). The week and the month show tasks
    on their days, and those that repeat (`model.Repeat`, `repeatProp`,
    `parseRepeat`) faint on the days they come again (`taskGhost`). A
    task's state, priority and day are set with `segmented` and `dateProp`.
    A task may have a span of its day (`Task.Time`, `EndTime`,
    `timeProp`, `parseClock`: 明天 9点到10点半 开会), which the week shows
    as hours (`weektime.go`, the user's, 0.103, after TickTick's and
    Feishu's: the hours down the left, a band of the whole day's tasks
    over them, timed tasks blocks on their hours side by side where they
    meet, `lanes`, now a line across today, the Chinese calendar's day by
    each date, `lunar.go`, and the solar terms, `solarterm.go`: the
    almanacs' formula with its known misses of 2001 to 2100, the sun's
    place elsewhere; China's holidays and the weekend days worked for
    them marked 休 and 班, `holidays.go`: the app has no such data and
    is not to guess it (the user, 0.105), so each year's notice is read
    from holiday-cn once a day and kept, a year not out being Monday to
    Friday and said so; 法定工作日 among the repeats,
    `model.RepeatWorkday`, `model.Workday`; the week from Monday or
    Sunday, `config.WeekFromSunday`, `weekOf`, the settings' 日历; and the day alone as hours, 日 among the tabs,
    `hoursView`). What is done there is done there, the user asked, all
    at once (0.104: a version a part was one too many): a press on a
    blank hour writes a task there, drawn down of the hours drawn over
    (`hourPick`, `hourDraft`); the band's blank a task of the day; a
    block's foot drawn is when it ends (`hourStretch`); a task dragged
    shows where it would go and dropped goes to it (`moveTaskWhen`, with
    its 撤销); ← and → turn the days, a day's tasks of the whole day first and
    then by their time (`byTime`), and which is when it reminds, set newly. How it
    repeats is TickTick's, which the user named (0.102): by the year
    too, by dates of the month or its Nth weekday, ending on a day or
    after so many times, counted from the day done (`model.Repeat`).
    A task may have a time of its day to remind at, chosen or written,
    in its line too (明天 9点 写周报, `parseRemind`; `Task.Remind`,
    `remindProp`, `reminders.go`: a notification of its own, and one a
    day of what is due and late in every map). 本周回顾 (`review.go`)
    is the week looked back on, and those before it: done, late, kept,
    with no AI asked, and copied as a report (`weekReport`).
    The search of everything finds tasks, ticked off and put on tomorrow
    in its list (`paletteItem.task`).
    A project chosen in the left column shows all of its tasks not done,
    by when (`tasksOfMap`), with the way to its map, and nothing that
    waits: that is of no one project. The projects there are the maps
    with a task to do, those starred first, then by when they were
    opened last, six and the rest under 全部项目 (`sideMaps`); never the
    inbox, a list above; each its dot with, round it, how far it is, and at
    its end its count, which under the pointer gives way to the key to
    its map (`sideRowTrail`). A ring, a count and an arrow in a row at
    the end were three marks, and not good to look at, the user found;
    and a desktop need not be as a phone is, the user said: what a
    pointer shows may wait for the pointer here. Their counts and
    the lists' are one count (`countsAsTask`); with a project chosen no
    list shows as chosen; what is late has a list of its own while
    there is any (`tasksLate`).
  - 项目 (`projectsView`): the maps as cards, each with the map drawn
    small as its face (`drawMapFace`) and a ring for its tasks, white
    with a hairline as every card of a kind (`wallCard`); with the
    left column put away, the folders are a row of pills (`projFolder`).
    A map opened has its own bar under the top row; the canvas's bar at
    its foot has the key that shows some tasks alone, the rest dimmed
    (`taskFilterKey`, in the menu 视图 too: the top bar had no room for
    it in a narrow window, which CI's wider fonts told); on the canvas the
    center is in the ink, the main topics on a pastel of their branch's
    color, those below on a faint tint (the scheme 明亮 of `style.go`).
    There is no whiteboard, and is not to be (the user asked, 0.93, and
    chose this): a fourth kind of thing would ask at every thought where
    it goes. What a tree cannot hold is a floating topic (`annotate.go`),
    made handy instead: dragged out of the tree and back into it, made
    by the canvas's menu, of a clip too (`DESIGN.md`'s Hands).
  - 图解 (`diagram.go`, `diagramview.go`, `internal/diagram`): a topic's
    branch drawn by the AI to be understood by, in the canvas's place
    (`viewDiagram`): a flow in lanes, the states of a thing, a table of
    what is decided when, and the nouns of the matter (名词), read three
    ways under the diagram (`diaWays`): 讲一遍, told a step a sentence;
    拿例子走一遍, a case the AI chose lighting the same way on each kind;
    考我, the table's results covered, and what was missed asked back
    from 今天 three days on (`diaLine`). The user asked for it (0.96): a
    tree says what is under what, and not what comes after what, turns
    into what, or is decided when. A set is a view of the map, not a
    fourth kind of thing (as the whiteboard would have been): drawn from
    a topic, each box saying in the right column the topics it came from,
    a click going back to them; telling when they changed since
    (`branchSeen`, `diaChanges`); drawn again, never edited by hand (the
    line 让 AI 改图 tells the AI how). What the map leaves unsaid the AI
    marks and does not decide (`Gap`). Kept beside the library, in
    `.library/diagrams/`, a file a topic by the topic's ID, on whichever
    canvas of the map it is (the user: a map has several canvases, and
    they are to work); a noun's places are looked up as it is shown, on
    every canvas (`mentions`). The layout is the app's own
    (`internal/diagram/layout.go`: a grid, routes round the boxes, and a
    row a step when one would cross a box, `Crossed`; a flow with no
    lanes has its longest way as its first column, `sideLanes`). Its
    steps are one calm blue on every map (`diaBlue`): in the topic's own
    color a step read as an end refused or reached. A noun is looked at
    on the diagrams too, what speaks of it lit (`nounLight`); with nothing
    chosen the right column says what to look at next, what is unsaid and
    the cases, not the tabs again; a jump to a topic leaves the way back
    on its toast; a branch cut and pasted keeps its set (`carryDias`);
    the arrows go from box to box (`diaMove`). It was tried on a real
    project's rules (ERGORA's), which is where a document in Markdown
    came to be imported as one, and a folder of them as one map, a canvas
    a document (`internal/formats/document.go`, `importFolder`). Its way
    in is a tab of the map, with 导图, 大纲 and 看板 (`mainViews`,
    `showView`): a key among the topic's was not seen, the user found;
    with no set to show it is its own first page (`diaHome`), which draws
    the topic chosen and lists the map's sets. Under the map's tabs its
    head is one quiet row (`diaHead`): the topic, the kinds as words, the
    one shown on the accent's tint. A flow shows as a drawing or as steps
    (`diaSteps`, `Graph.Steps`): its main way a step a line, numbered, and
    the other ways out of a step said by it in words, a way back a number
    to go to and not a line to follow. The user asked whether a drawing
    whose arrows crossed could be mended or was the wrong form: it was
    the form, for a drawing says every "then" with a line and it is the
    ways back that cross them; as steps the order says "then" for
    nothing. A flow with two or more ways back or leaps shows so by
    itself (`stepsSuit`), and either by a key at its corner. A kind is
    saved as a picture, and a set put among its canvas's slides, a slide
    a kind after its topic's (`diaFigure`, which draws a kind bare, with
    nothing to press, scaled to what holds it; `diaImage`, `slidesFor`,
    `Set.Present`). Its draft
    is https://claude.ai/artifact/QMRCCAAu3tW9ni6CcVkRaL. Checks across
    maps are not built: the user put them off.
  - 收集 (`libview.go`): notes and clips, a wall of cards that
    stand apart on the white page, each white with a hairline
    (`wallCard`; the user found one gray ground under them a slab); its 回顾 shows a
    few old notes in place (`memos.go`). A card's picture is read away
    from the window's work and small (`thumbs.go`, `filePicture`): read
    whole as the cards were first drawn, a wall of screenshots held the
    window still the first time 收集 was opened, and a map of pictures
    when it was opened (the canvas's take the same way, `thumbnail`).
    Nothing that reads a file or decodes a picture belongs in a frame.
    What looks like a key or a password in what is kept (`library.Mask`,
    `Clip.Secret`) is in dots on cards, lines, titles and cards to share,
    and in what goes to an AI; a clip's details show it when asked
    (`secretShown`), and the left column lists the clips that hold one
    (含密钥, `secretCat`). A video is a file clip of a video's ending
    (`video.go`, `isVideo`), shown as one: its first picture on its card,
    playing without sound under the pointer, a player in its details and
    larger over the window, a kind of its own in the left column while
    there is one; the players are the system's (MyGo's `ui/video`),
    opened as shown and closed a frame after (`sweepVideos`). The user
    dropped one in and saw a random name and nothing of it. The AI sees
    it by a few of its pictures (`queueGrab`, `stepGrab`: a player in a
    Tester, which draws on the CPU, stepped a little at each of the
    window's frames so that the window goes on; in a queue of their own,
    the clip queue going on meanwhile, the time counted while the window
    shows, and a failure not kept). A card shows its poster, taken so
    and kept in the cache (`posterPath`), and a player only under the
    pointer: the wall builds all its cards.
    What the AI writes of a clip is as long as what it was made of
    (`applyOrganized`, `summaryLen`, `analysisLen`), and never what it
    does not know (`dropFiller`: a sentence of the AI's answer at a time,
    narrow, never of what the user wrote); the details show the user's content and
    note first, the summary above a long content, and fold the analysis
    and the words it is found by (`foldKey`): the user found a line kept
    and a page of the AI's words under it.
    The thoughts that name a clip and those it names
    are in its details (`clipMentions`). What is collected is 收集's (the
    word of the UI, never 资料库), and is on a map by a topic's link.
  - Color is kept for small things that mean something: each map has its
    own (`mapcolor.go`), shown as a dot or as a pastel with a deep ink
    (`tinted`); a kind of clip has its own. The accent is for what acts,
    what is chosen, links and the AI's spark.
  - The words of the UI are of no one device (记下, never 回车记下): a
    phone is to come.
  A page is drawn first as an interactive draft (an HTML artifact; the
  structure's is https://claude.ai/artifact/J4Ngp4MFp9B7KnLVJhiavb, the
  style's https://claude.ai/artifact/PrnAB6DckyndB9iRduA9bN), then built
  to it, its snapshot held beside the draft: the draft uses only what
  MyGo has (stacked and inset shadows, transitions, poses, the system's
  fonts). Things move as in the drafts (`design.go`: `easeLook` for colors
  and shadows, `rowMotion` for rows that come and go, `press` for what
  gives under the pointer, a card that opens with it (`wallCard`),
  `easeDetent` the curve, `cubic-bezier(.22,1,.36,1)`); nothing may move what
  is under the pointer away from it on a click, as a part opening on
  focus would. The tests run with no motion (`app.noMotion`).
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
- The app's icon is drawn by `tools/icon/`; `resources/icon.png` is the
  desk (`tools/icon/desk.py`: a white note on the app's violet-blue, three lines
  each led by a dot of a map's color, the last ticked, the AI's spark), and
  `appicons/` the icons to choose in the settings (the desk, the vivid note
  of `vivid.py` in three colors, the knowledge cards of `bold.py`, the
  orbit), with their menu bar icons (`tray.py`).
- The semantic search model is a plugin downloaded from the public
  `mindmap-models` repository (`plugin.go`).
- Auto-updates: `mygo.json`'s `updates` and MyGo's updater plugin. Releases
  sign the update files and publish them (`.github/publish-updates.sh`) to
  `mindmap-models`' release `desktop-latest`, which apps read from
  github.com with no API call (`updates.url`); no `desktop-v<version>` is
  made any more (0.105.2: apps before 0.30.1 go by the last one, whose
  files the pruning keeps). After the manifests, the archives and deltas no
  manifest names are removed, fifty a release (`.github/prune-updates.sh`;
  the workflow Prune updates lists them, and deletes when asked). The secrets `MYGO_UPDATER_PRIVATE_KEY` and
  `RELEASES_TOKEN` are the GitHub environment `mymind`'s.
- macOS builds are per chip, `darwin/arm64` and `darwin/amd64`, a disk
  image each; each updates from its own manifest. A release builds
  Apple silicon alone unless the workflow is run with `all: true`, which
  builds Intel's and Windows' too: without it now and then, those stay
  at an old version (Intel's and Windows' stood at 0.33.1 until 0.111, the user's "全部做"; the user asked for the Mac's alone, 2026-11). The Windows installer is named by MyGo, its case changed since: the workflow takes it in any case.
- Agents (`internal/mcp`, `mcp.go`): a project has one map, found by the
  repository an agent works in (`projectMap`: the map whose `Project` is
  that repository, a worktree's too, or whose `Repo` is its origin, as
  on the user's other computer; made when there is none). What agents
  write without being told where goes under the map's 待整理 (`capture`,
  `log_session`'s todos) and into its log (`model.File.Log`: sessions,
  decisions, tasks, edits); a decision is whole as a clip tagged 决策
  (`log_decision`). The map's structure stays the user's. Claude Code's
  hooks, and Codex's and Grok Build's, which are kept as its are
  (`MyMind hook start|stop`, `hook.go`, installed by the window's 装上,
  `agentTools`; Codex's and Grok Build's were written from what is
  published of them, with neither tool at hand to try) give the brief as a session begins and ask for `log_session` when
  the code changed. Writers hold the folder's lock (`lock.go`).
  The agents' skills are 技能, the fourth place, after 收集
  (`skillsview.go`, `internal/skills`, the user's, 0.99; a list of 今天
  at first, which the user moved: it is not of the day): which
  agents there are (a table, `tools.json`, published on its own by the
  workflow agent-tools and fetched once a day, `skillsTableURL`, and an
  agent the table lacks found by `~/.name/skills/*/SKILL.md`, but for
  `~/.agents/skills`, the tools' common place and no tool (`shared`:
  it stood as an agent named agents, the user saw), whose skills are
  Codex's, which reads it; one found
  since last seen said on the page, `skillsFresh`), each skill every
  session's or a plugin's, and what is wrong with it. A skill taken in
  is kept once, in the maps folder's `.skills` (`~/.mymind-skills` with
  none), synced by ghsync, and the agents' folders hold links to it (a
  junction on Windows): the user asked for one copy and not one an agent
  and a folder. Since
  0.100.7 (the user's choice) the store is `~/.agents/skills`, the
  agents' common place (`skillsStore`), which Codex reads itself
  (`Env.Reads`, a copy `Native`: no link, which would have it read a
  skill twice) and the others by links; what MyMind keeps of its own
  beside it (put away, turned off: a skill turned off must leave a folder
  Codex reads) is `~/.agents/.mymind` (`Env.Keep`). A project's skills,
  in its repository, are not looked at nor touched (the user's choice:
  the repository's to keep), and the code that knew them is gone
  (0.106.2, the user's). The
  store goes with the maps by a mount of the sync (`Config.Mounts`, at
  `.skills`, the path it had), and the maps folder's `.skills` of before
  is moved there as a folder is opened (`skillsMigrate`, `Migrate`,
  before any sync), the links mended by `Repair`. What each
  computer linked is in `.skills/_machines`, which the other offers.
  A tool's own skills, which it installs and updates (`Bundled`: the
  table's `bundled` folders, Codex's `.system`; a link into the tool's
  install, `bundledBy`; or as the user marks, `config.SkillsMarked`), are
  shown and left alone as a plugin's are (`Entry.ReadOnly`): never taken
  in, mended nor counted among 要处理, for the tool would put back what
  was changed, the user asked (0.100.4).
  What was taken in is given back (`skills.GiveBack`: each link a folder
  of its own again, MyMind's copy put away), one by one (其实是工具自带的,
  which marks it too): 全部收进's 撤销 was lost when an update restarted
  the app, the user found. A card at the page's head offering the last
  batch back (`LastTaken`), which stayed three days, the user did not
  want (0.100.6): what puts things back losing nothing is done as the
  app opens (`skillsTidyOnOpen`: one marked a tool's own given back, a
  copy alike linked again; links whose folder moved are mended by every
  scan, `Repair`), said in a toast with 撤销.
  Everything done to the folders has its way back (`skills.Undo`). What
  is to do with no judgment is one key at the page's head, 一键优化, its
  parts said under it (`skillsPlanned`: what is given back as the app
  opens, links to nothing out, take all in, what another computer
  linked, a new tool's links), one 撤销 for all; what is for the user to
  judge is sent to 要处理: one by one was too slow, the user found, with
  seventy skills in sixteen tools, and then a card a kind too many keys. Its left column
  narrows by one row at a time, a part or a tool (`skillsSide`: 全局 and
  Claude Code chosen together, two chips over the list, were one kind of
  condition said twice, the user found, 0.100.8), the tools with no
  skill folded: sixteen cards on the page were too many to take in.
  A topic links to a skill as to a clip (`skilllinks.go`, the user's,
  0.100.8): a link `skill:name`, by its folder's name, made by 链接到技能…
  of the topic's links, by [[ in a note, a thought or a task's line
  (`addTask` makes a line's links the task's), and from the skill
  (引用到导图…); the skill's details say what names it (`skillUses`), and
  an agent reading the map is told the link is the skill to do that
  topic with (`internal/mcp`'s instructions). Codex's
  and the others' folders are as their documentation says (`Checked`
  is Claude Code's alone).
  The app shows the logs as AI 动态, a list of 今天's left column
  (`agents.go`, `agentsView`): by day and project, each entry opened by a
  click and taken back by its menu (`takeBack`, with its way back); with
  a project chosen, that project's whole record. What came since it was
  last looked at (`config.AgentsSeen`) is counted on its row and said in
  a line on 今天 (`agentsLine`).
- The secrets of 收集 are sealed (`internal/vault`, `vault.go`, the
  user's, 0.101): asked for a password manager after 1Password's, the
  user chose this of it: what looks like a key or a password
  (`library.SealIn`, the patterns of `Mask`) is kept and synced sealed
  by a second password, and stays in 收集, found under 含密钥; no fifth
  place, and no keychain of one system's, for the other computer, not a
  Mac's perhaps, is to read it. A pair of keys: the public one seals as
  a clip is written (`Library.write`, an agent's too), nothing asked;
  the private one, locked by the password and by a recovery code
  (Argon2id), is asked for to see, copy or change a secret, once for a
  while (`withVault`, `vaultLockAfter`). A secret sealed is a token in
  its text, ⟦mm1.key.data⟧: the clip in memory is as its file, so that
  nothing reads a secret by the way; the details open it for the clip
  shown (`fieldText`) and hold what is typed as typed (`drafts`). The
  password is changed with the one now or the code, and the code is new
  with it (the user's); the key stays, so nothing is sealed again. What
  no rule tells from a word is sealed whole from its menu (整条加密,
  `Clip.Locked`), and not given to the AI; or the part of it chosen in
  the details is said to be one (`markKey`: a key under the field while
  a part is chosen, and the field's menu), put between marks,
  ⟦密:ttc13!⟧ (`library.MarkOpen`, `marked`), which stay round the
  secret or its token so that it is one still when shown and kept
  again. No field shows the marks (`library.Marks`, `secretField`): the
  text is written in without them, the parts they hold in the accent,
  bold, as what the rules find is, and follow what is typed
  (`moveParts`: in a part is of it, at its ends is not); the caret in
  one offers 不再当作密码. The user read ⟦密:…⟧ round a password in the
  field and found it strange (0.101.4): MyGo's fields style runs by
  color and weight alone (`TextRanges`), so the look is that and no
  tinted block. The marks are the app's alone to write, of signs no text has:
  first they were ||, to be typed too, and the user asked at once what
  became of words written so already; they would have been hidden, a
  rule not seen nor refused, as every #word a tag had been. The user had a line of an address, a name and a short password
  and asked how to hide it: there was no way, and 整条加密 was not in the
  menu with no password set, where it now leads to setting one (0.101.1).
  The secrets of a text are found in it as it is and replaced at once
  (`eachSecret`): put one by one, a token's letters were searched by
  the next rule. The keys' files
  (`.library/vault/`) are never deleted, a vault turned off is marked so
  (`TurnOff`): another computer may have sealed with a key meanwhile;
  two set up apart leave two keys, each opening its own; a copy is kept
  on the computer (`Spare`). The primitives are x/crypto's (NaCl's
  anonymous box, secretbox), none of the app's making. Not sealed: a
  file or a picture itself, a link's address, a map's topics, and what
  GitHub's history has of before. Its draft is
  https://claude.ai/artifact/8hvLab7D1yKyG8urBNzA71.
- Sync with GitHub: `internal/ghsync` (a three-way merge over the REST API,
  state beside the settings, `sync/<hash of the folder's path>.json`,
  `syncStatePath`: in the folder it went where the folder went, a backup
  put back or a cloud's copy, and the next sync pulled over the files),
  wired in `sync.go`. GitHub counts the
  calls of a user, all tokens together, 5000 an hour, and a file sent is
  a call: a sync of many files that failed began again at the first, and
  could take every hour's calls without ever ending, so that the
  releases, which publish by a token of the same account, were refused
  (0.100.7, 0.100.8, 0.101.1; the user asked what took them, and this is
  what the code showed, not seen on the user's computer). It goes on from
  where it stopped (`state.Sent`), leaves the account `Reserve` calls,
  and waits for the hour to be counted anew (`LimitError`, `RetryAfter`,
  `app.syncHold`). And, the user's (0.101.3): a round every five minutes
  with all that changed, not a sync fifteen seconds after each change
  (`syncEvery`, `syncDue`); and the texts of a round go up in the call
  that makes the commit's tree, however many (`treeEntry.Content`,
  `inline`), a blob's call being left to what is no text. A round of
  edits is four calls. A file that comes down is still a call. A map changed on
  both computers is merged topic by topic against the version both came
  from (`model.Merge`, by `Config.Merge`), and where both changed one
  field each its own way a window asks which to keep, as git does
  (`mergeask.go`, `Clash`, `TakeTheirs`), saying where the topic is, what
  it was when the two agreed, and when and on which computer each side
  last changed the map (`ghsync.MergeInfo`): two values alone were two to
  guess between, the user found; two files of one map, the
  copy syncs before 0.100 kept, were two to compare by eye, which the
  user could not, and are folded into their map (`mergeConflictCopies`).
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
- A reading of the whole (0.105.1, the user's: what is broken, at odds,
  slow or no longer needed) mended what was sure and left the rest in
  `docs/审查清单.md`, by part, each with where it is and how it was shown:
  to be read before a part is worked on, and its entries taken out as
  they are mended. What it taught, to keep to: what cannot be read is not
  gone (the sync, the backup: a file locked or a folder that is a link
  was read as deleted, and deleted elsewhere); what a field shows of a
  thing kept is saved only where it was typed in, for the thing may have
  changed meanwhile (`tasks.titleWas`); what an AI or an agent reads of
  收集 is masked where it is made (`library.Brief`, `Full`), not by each
  that asks; and a walk told to leave a branch must not leave the rest
  (`model.Diff`'s `tops`).
- 0.105.2 mended the list of that reading, by part, each batch read again
  by another before it went. What it left to keep to, beside the above:
  - Sync: a folder that has none of the files remembered, by name or by
    content, is another folder, and nothing is deleted for it
    (`state.strange`); a folder made as it is opened forgets the memory at
    its path (`openDir`). The open map is merged with what changed its
    file, topic by topic (`mergeOutside`, `a.base`), never under a title
    being typed; the bar that asks which to keep whole is for what cannot
    be merged. A map's code folder is each computer's own
    (`config.Projects`, `projectOf`); what keeps a path follows a rename
    by `pathFollowers`.
  - 今天: a line is read by `readTaskLine` alone (`taskline.go`), for the
    preview and for what is kept. A word of repeating needs no space
    after it, and is none where the next character makes another word of
    it (工作日报, 每天都…, 每周一次): the user's lines have no spaces. What
    is to do, late and done are one count everywhere (`countsAsTask`,
    `late`, `doneOn`); a day changed anywhere says so with 撤销
    (`moveTaskDay`); reminders are said once a day and kept
    (`reminded.json`).
  - 收集: a file deleted goes to `.library/.trash` and comes back by 撤销
    (`Trash`, `PutBack`); pictures are turned upright and bounded
    (`cardPicture`, `wholeRoom`); a panic of work off the window's thread
    is an error said (`guarded`).
  - Maps: a cut pasted in its own map keeps its IDs, in another is a copy
    (`clipFrom`); a move to another map is undone on both sides, by its
    step of the history (`movedOut`); a toast's 撤销 is of that one thing
    (`undoTopic`, `stepBack`), never a bare `a.undo`; a summary left with
    no child becomes a child (`settleSummaries`, on open too). The outline
    is a `ui.List`; a topic's page costs what it shows (`refIndex` a map,
    `relatedPause`); the steps kept are bounded (`histBytes`). The word of
    the UI is 主题, never 节点 (which is for what a model reads), and 关联线.
  - AI: each question brings the map, and the one before keeps a line in
    its place (`dropSnapshot`); a stream ends by ninety seconds of silence,
    not by a time (`watchIdle`).
  - Every frame: nothing reads the disk nor walks every map
    (`shellperf_test.go`, `mapsperf_test.go` count it).
- 0.106 built four drafts the user chose of a list of ways to see what
  is known (https://claude.ai/artifact/J3GLNjaCpkmJFV5q7aguv7), each
  corrected first:
  - 镜头 (`lens.go`): a map colored another way, nothing moving: 分支
    as it is, 新旧, 来源, 进度, each one hue by steps. It is a row of
    small words on the canvas with its name first, a mark and bold small
    letters and a hairline, then the choices: a white bar on the accent's
    tint read as a second row of tabs, and the name set as the choices
    as one more of them, the user found. What a lens adds is never
    inside a topic (`lensCount`). A topic keeps when it last changed
    (`Node.Changed`, told by prints once a step, `model.Prints`;
    `File.Dated` for those of before), which is not content and is
    merged without asking.
  - 对比 (`diacompare.go`): 图解's fifth kind, options side by side. A
    cell the map does not speak of is a dashed 导图里没说; the AI judges
    nothing (`diagram.Verdict` drops a row that does) and its telling is
    the cells' own words. 我的倾向 is the one thing on a set written by
    hand, a mark beside the table by the option's name (`Set.Lean`), kept
    across a redraw. A version before it may write it away.
  - 长成分支 (`grow.go`): a branch grown from the clips of a tag. 收集
    gained no new thing: the user refused a second view of it and then
    any grouping (there are tags). The key is at the head only with a
    tag chosen; the AI's outline is read in the right column before
    anything is written; each topic links its clips, and its first the
    tag (`tag:name`), from which 已在「导图」 and 再长一次 are worked out.
  - Days of rest (`restDay`, `restFill`): the ground says rest, in the
    week's column, the month's cell, a list's heading and the small
    calendar; marks, 休 and 班, are for exceptions alone, an ordinary
    weekend none. Gray in a calendar means rest and nothing else: today
    is a breath of the accent (`todayFill`), a day of another month
    faint figures. The small calendar is the app's own (`datepick.go`),
    MyGo's having no way to mark a day.
- 0.106.1: 项目's cards by when each map last changed, starred or not
  (`projectFiles`; the user's: a star keeps a map at the head of 快捷访问,
  not of 项目). The release's scripts run under the Mac's bash 3.2,
  which takes the first byte of a character not ASCII for part of a name:
  a name before Chinese is written in braces, `${name}`
  (`tools/check-release.sh` refuses it otherwise; the pruning stopped so
  on 0.106.0's release).
- Android (0.107, the user's: "mygo 支持移动端了 帮我搞个android"), by MyGo
  0.10's phones: the same app, the window the screen. A window narrower
  than `compactWidth` is laid out as a phone's (`phone.go`,
  `narrowLayout`, set by `view` each frame for what has no app at hand):
  the places at the window's foot (`phoneTabs`; 今天, 项目 and 收集: 技能 is
  the computers', the user's, 0.107.1, and a phone neither scans for
  the agents nor shows them, `onPhone`, `showSkills`), the left column a
  drawer over the page (`phoneDrawer`, `mobile.Drawer`, gone once what it
  narrows to changes, `drawerSubject`), what is chosen and a topic's
  panel over the page under ‹ 返回 (`sheet`'s close, `sheetBack`,
  `panelSheet`), heads stacked, pages 16 in (`pagePad`); `DESIGN.md`'s A
  phone. What a phone has not is left out by `onPhone`: the updater, the
  shortcuts of the system, the screenshot, the tray (`desktopReady`). The
  data is the app's own folder (Android sets HOME to it), shared with the
  computers by the sync. The workflow's `android` job builds an arm64
  .apk for a release or a run by hand, and `android-publish` puts it on
  the release, and on mindmap-models' desktop-latest with `android.json`
  (its version, its section of CHANGELOG.md, its address on the release,
  its SHA-256; and as MyMind.apk, which 0.107.0 linked to). Android has
  no updater, so the app updates half by itself (0.107.1, the user's,
  `apkupdate.go`): a look at `android.json` once a day, a window with
  what is new, the package downloaded as a card of the long work and
  checked, and the system's installer opened on it (`internal/apkinstall`,
  a native module of MyGo in Kotlin; the permission
  REQUEST_INSTALL_PACKAGES in `mygo.json`); the user allows 安装未知应用
  once, sent there by `AllowInstall`, and the installer opens as the app
  is come back to (`App.OnActivate`, which a phone's resume is). A
  package installs over the app only when signed by the same key: it is
  `.github/android-upload.sealed`, in the repository sealed to the
  updates' Ed25519 key (`tools/androidkey`: NaCl's anonymous box, the
  key taken as X25519, as age does), opened by the workflow with
  `MYGO_UPDATER_PRIVATE_KEY`; the user asked for it to be set up, and
  GitHub's secrets cannot be written from here. The environment's
  `ANDROID_KEYSTORE`, `ANDROID_KEYSTORE_PASSWORD` and `ANDROID_KEY_ALIAS`
  come first if ever set. 0.107.0 was signed by a debug key made anew,
  and is uninstalled once. The adaptive icon is `tools/icon/android.py`'s.
  Tried in snapshots at 390×844 (`TestPhoneLayout`, `TestApkUpdate`),
  not yet on a phone. 0.108 built the phone's pages to their draft,
  https://claude.ai/artifact/5ySnmjspG48dmg8MpwcwLt (the user's, after
  0.107's pages fitted from the desktop's): `DESIGN.md`'s A phone, token
  by token; its settings, a list of the parts each
  a page (`phonesettings.go`), 0.108.6, after the user's screenshot of
  the desktop's tabs wrapped over a phone's page.
- The notes of 收集 written as they come are 随记 (0.107.2, the user's:
  灵感 before, on the PC and the phone alike): the word of the UI,
  never 灵感 again; it is no category the AI gives (`clips.go`), the
  kind saying it already.
- What is kept on the disk (0.108.17–19, after Incipit, which the user
  pointed to): every file of the user's is written beside, flushed,
  renamed over and its folder flushed (`internal/atomicfile`), and a
  change is saved after a pause of 0.8 s but at most 5 s on
  (`autosaveMost`). A field a newer version wrote is kept by an older one
  and written back (`internal/jsonkeep`: the map's file alone has
  methods, its bytes walked once beside what was read, `model/keep.go`;
  a clip's; through a merge too). The day's backup is on by default,
  beside the settings (`defaultBackupDir`; a phone's only where chosen),
  read back whole once written (`checkBackup`), and put back from the
  settings' 恢复 (`restore.go`, `putBack`): the folder as the backup was,
  the sync's memory and the skills left, the folder of before backed up
  first, which 撤销 puts back.
- 收集's editor (0.109, the user's, after Incipit's: 收集's was a box of
  plain words): a clip's words and its note are edited as they show
  (`cliprich.go`, `clipRich`), and kept as the same plain words
  (`cliptext.go`: `parseClipText`, `clipTextOf`), never the rich text
  editor's own Markdown, which escaped a_b and #标签 and joined lines;
  words that would not come back the same, or hold a secret, are edited
  plain as before (`richFits`), and a part selected is made a secret
  from the bar (`markRich`); a picture pasted in is kept as a clip of
its own, linked where it was (`picturesOut`), and a #tag typed is in
the accent at once (`tagSpans`). A [[ or a # offers at the caret, the
  arrows, Enter and Escape theirs (`caretOffers`, `caretKey`); a
  selection has its bar of formats (`formatBar`); 展开写 writes a 随记
  or a page's words in a wide column (`clipWide`); `DESIGN.md`'s A
  clip's words.
- 0.110, what comes from elsewhere and the device's own (the user's "按顺序
  全部做完" of a list of what could be better), each a native module of
  MyGo, Swift on a Mac and Kotlin on Android, tried by a build of CI (the
  workflow run by hand without release) before it went, this container
  having neither toolchain:
  - In (`share.go`): Android's share sheet lists 收进 MyMind
    (`internal/sharein`: an activity of its own in the library's manifest,
    which copies what it is given into the app's folder, queues it in a
    file and brings the app forward; `takeShared` as the app opens and is
    come back to); on a computer `mymind://add?url=&title=&text=`
    (`urlSchemes`, `OnOpenURL`), which a bookmark of the browser opens
    (`shareMark`, copied from the settings' 资料整理), and files dropped
    on the Dock's icon (`fileAssociations` as a viewer, `OnOpenFile`).
    What comes is kept at once in 收集, its source 分享, shown and said
    with 撤销 (`receive`); those before the window wait for it.
  - A picture's words read on the Mac by Vision (`ocr.go`,
    `internal/ocr`), offline, in the clips' queue before the AI and
    without it, once (`Clip.Scanned`); those kept before, once, as the app
    opens (`scanOld`). A phone reads none: the Mac's come with the sync.
  - A thought said on a phone (`voice.go`, `internal/voice`: Android's
    SpeechRecognizer in Chinese, RECORD_AUDIO asked from the activity and
    looked for until given): the key of the microphone by the bar at the
    foot, and in its tools; what is heard is written into the bar's words
    as it is heard, kept only as anything typed there is. A phone with no
    recognizer (many sold in China) has no key.
  - The notes of flomo, Obsidian and Notion taken into 收集
    (`notesimport.go`, `internal/takein`: flomo's HTML, a vault, Notion's
    Markdown or its zip): a 随记 a note, its title its heading, its time,
    tags and pictures (a clip each, linked where it was), a link between
    notes a link between 随记; no AI asked; a note of a name imported
    before is that one; one 撤销 for all. From the menu 文件, the search
    of everything and the settings' 资料整理.
  - The system calendars' events on the week's and the day's hours
    (`calendar.go`, `internal/syscal`: EventKit with its usage strings and
    entitlement in the module's plists, the calendar provider on Android),
    read only and quieter than the tasks, off until the settings' 日历
    turns it on and the system allows it; read again after five minutes
    (`calendarStale`).
- 0.110.1, the computer's (the user's "针对pc端进行优化"): measured
  first, a map of 3330 topics (`stressmap_test.go`, MINDMAP_STRESS=1)
  and 收集 of 5000 clips (`stress_test.go`) at a computer's sizes: a
  frame of either is a few milliseconds, the first after opening some
  hundred and fifty here, which is the shaping of every title once. What
  was wrong was the window at its least, 900 points: what is chosen ran
  out of it (`sheetWidth`, `DESIGN.md`'s A page). The Dock's icon has the
  menu bar icon's menu, and today's count when the settings ask
  (`config.DockBadge`; the taskbar's on Windows).
- 0.111, the computer's again (the user's "全部做" of four): a map in a
  window of its own (`mapwindow.go`, `OpenMapWindow`, from a map's menu
  in the directory and the map's name): a second app of the same folder
  in the process, of the map alone, its settings a copy never written
  (`config.readOnly`), none of the folder's work (`a.second` in `tick`);
  a place asked for there shows in the main window (`secondKeep`,
  `toMain`); the menu's map items go to the window they are chosen in
  (`mapItem`, `appOf`), the rest to the main one, shown. Two windows of
  one map follow each other by the reading of what changed outside,
  quietly where a window of the app wrote it (`windowWrote`,
  `byWindow`). Not tried on a Mac: this container has none. The sizes
  of titles measured are kept for the next launch (`measurecache.go`,
  checked against the fonts by three as it opens), first written two
  minutes after it; the week's and month's chips tighten in narrow days
  (`chipTight`, `daysTight`).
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
- 0.112.1, the AI and all the projects (`aiprojects.go`, the user's
  "先做第2条" of a reading from the app's aims, the user saying it is
  mainly for their own use): the AI found other maps by a word and read
  one (`search_maps`, `read_map`) and had nothing to say which projects
  were stuck by. `list_projects` is every map with its tasks counted,
  `list_tasks` the tasks of all of them, answered by the app as the
  library's tools are; asked on 今天 or 项目 a question brings the
  projects (`aiOnProjects`, `projectsSnapshot`; it brought what 收集
  holds), in a conversation of its own (`chatKey`). The figures are the
  pages' (`taskItems`, `countsAsTask`, `late`, `doneAt`), never counted
  another way; a map's last change is its topics' (`Node.Changed`), its
  file's being the sync's. It proposes no edit there: a map is changed
  with the map open.
- The user writes in Chinese; the app's texts are Chinese.
