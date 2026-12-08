# 项目: maps, 图解, lenses

Code: `canvas.go`, `canvasnode.go`, `canvasedges.go`, `canvassheets.go`, `canvasstructure.go`, `app.go`, `appedit.go`, `appcamera.go`, `appsheets.go`, `places.go`, `tree.go`; `diagram.go`, `diagramview.go`, `diagraph.go`, `diapanel.go`, `diasteps.go`, `diafigure.go`, `internal/diagram`; `lens.go`, `mapwindow.go`.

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
## What 0.105.2 left to keep to

- Maps: a cut pasted in its own map keeps its IDs, in another is a copy
  (`clipFrom`); a move to another map is undone on both sides, by its
  step of the history (`movedOut`); a toast's 撤销 is of that one thing
  (`undoTopic`, `stepBack`), never a bare `a.undo`; a summary left with
  no child becomes a child (`settleSummaries`, on open too). The outline
  is a `ui.List`; a topic's page costs what it shows (`refIndex` a map,
  `relatedPause`); the steps kept are bounded (`histBytes`). The word of
  the UI is 主题, never 节点 (which is for what a model reads), and 关联线.
## 0.106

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
- 0.106.1: 项目's cards by when each map last changed, starred or not
  (`projectFiles`; the user's: a star keeps a map at the head of 快捷访问,
  not of 项目). The release's scripts run under the Mac's bash 3.2,
  which takes the first byte of a character not ASCII for part of a name:
  a name before Chinese is written in braces, `${name}`
  (`tools/check-release.sh` refuses it otherwise; the pruning stopped so
  on 0.106.0's release).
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

## 0.113

- A clip's card of 收集 drags with its Go value (`clipDrag`) and its
  title as text (`DragData`), which makes the drag the system's: a
  topic takes it in its own window and in a map's window
  (`dropClipOnNode`: a link to the clip, said with 撤销; one already
  linked is said so). The tester cannot end a system drag, so the test
  calls `dropClipOnNode`; not yet tried on a Mac.
- 问 AI 关于这个主题… heads a topic's AI submenu, also in the palette
  (`askAboutTopic`): the AI opens on the topic's subtree, its field
  focused, its empty state offering questions of that topic
  (`topicAsks`).

## A map put in the trash (0.118.4)

- From the left column (its menu, ⌫ on its row) a map goes at once and
  the toast gives 撤销 (`deleteMap`, `trash.go`): the window that asked
  first was found slow ("左侧点击删除 弹出确认框 整个过程很慢呢"), and the
  app's rule is to say so and give the way back. 撤销 needs where the
  system put it (`TrashKept`, MyGo's `TrashItemResult`), and puts back
  the map, its pictures' folder and the app's own files of it (its
  analysis, its sets of 图解), read aside before they go. A folder,
  with its maps, is still asked. A phone has no trash: there it fails
  as before.
