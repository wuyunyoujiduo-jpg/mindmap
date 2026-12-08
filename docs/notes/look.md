# The look and the shell

Code: `design.go`, `icons.go`, `view.go`, `side.go`, `bar.go`, `write.go`; `DESIGN.md` says the look token by token.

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
  `config.HideTree`; a row's count two mono digits, `sideCount`, in the
  accent on the row chosen and the danger for what is late: since 0.114's
  draft, which the user chose, no longer the small tablets that bare
  faint figures had been replaced with) is
  the one way to narrow a page: 今天's lists, what
  waits for a place, and the maps to see the tasks of alone
  (`todaySide`); 项目's directory (`tree.go`, `mapTree`: folders that
  open and close and their maps, so that going from a map to another is
  one click; drawn as 今天's column since 0.116.1, `treeRow`: a chevron,
  a map's square, hairlines of what hangs from a folder, the row chosen
  on the accent's tint with its bar, heads in small mono, `treeHead`;
  the lavender folders, a bold black name on a gray block and dots of
  color were 「没有克制科技感」 to the user; at 0.116.2, asked for 收集's
  column and 「全局」 to follow, every left column took its row
  (`sideRowSub`: `treeRowTall`, `sideName`), the small keys the gray
  of `keyInk`, a phone's foot and settings the bar and the numbers, and
  the colored emoji went for line icons: `TestSidesLook`'s snapshots
  hold 今天's, 收集's and 技能's columns; a map opened opens the folders it is in there and brings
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
  nothing moves. Open, it invites words (0.118.2, draft
  https://claude.ai/artifact/RDnLCBxwL8muZJ6TdfSxD9; the user found it
  "让人没有输入的欲望": the tools a row of black bold marks, a gray
  block for a send key, 记为 among the tools): the words at 15, a faint
  line under them while there are none says what else it takes
  (`barHint`); the tools at the left in the faint ink, # 1. [[ in the
  mono, no rules between them, the ink2 when pointed at; at the right
  what the words are kept as (`kindChip`: a thought in the muted words,
  a task or a link in the accent on its tint) by a small send key, pale
  till there are words, then the accent. Closed, it is a pale block with
  no outline (`blockFill`, darker under the pointer), a faint pencil, the
  words muted and ⌘J in the faint mono at its end; a hairline round it, a
  plus in the accent and two keycaps (⌘K the palette's) read as a box of
  controls. A tag on it says what the words are kept as, a thought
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

Back and forward (⌘[ ⌘], `nav.go`, 0.113): where the window is, a
`spot`, is seen once a frame (`navTick`, after `tick`); a change of the
place, map, sheet, view, clip, list or task shown is a step, a topic
chosen on the canvas is not, but a jump to another topic of the map is
(`goToNode` calls `navJump`). A spot gone (a map deleted, a clip put
away) is passed over. In 前往's menu and the palette.
- 0.114 made the whole look 克制的科技感 from a draft the user chose
  (`DESIGN.md`'s head says what): mono figures, the figure strip, hairline
  keys and fields, the chosen as the accent's tint with an edge bar. What
  it taught: MyGo's own widgets take their fill from the theme's Surface,
  so the theme's Surface is white and its Border a hairline, and the
  stock `ui.Segmented` draws its chosen part with a shadow, so the app's
  `segmented` stands in for it everywhere (in a column, inside a row: it
  grows on a basis of 0). A strip under the head of 今天 took the room the
  week's and the month's grids need (`TestHoursMakeTasks`): those views
  say their figures on the head's line. `liveDot` breathes three times
  and is still (0.116.0): it looped, and 今天 with one drew every frame
  while it showed, some sixty a second idle (`TestLiveDotRests`).
- A window's head is `modalHead` (0.115.1): its name at `textWindow` (17,
  bold; the windows had 16 to 18, each its own), the keys that act on the
  whole after it, its ✕ at the end (`modalClose`), none on one answered
  by its keys (合并, the vault's). Its edge is the hairline whatever has
  the keys: ⌘? gave the shortcuts the focus ring, an edge of the accent
  (`modal` sets `FocusRing(false)`). What a window holds is `modalRoom`
  wide, on a phone's small window too: the screen less 80, the dialog
  being 40 in from its sides with a padding of 20; the update's key ran
  past it at the screen less 48 (`windowHolds`, `TestApkUpdate`). The
  shortcuts are as wide as whole columns fill, not the window's width.

Every page is drawn as a draft first, then built to it (the user, 0.117.4:
「所有页面都设计草稿图优化 在实现……你先设计草稿图 会好看点」). The
history window was the first of that round (draft
https://claude.ai/artifact/DoJaN34oeG4decbVhvNRaG): the window's head
holds its name, the map's dot and name, and how many are kept in the
monospace at its end, a hairline under; a list at the left grouped by day
(`historyDay`, mono heads), rows of `treeRowTall` with a mono time and why,
the chosen one tinted with the accent's bar as the left column's; at the
right when and why, the note, a `figureStrip` of 新增 / 删除 / 改动, the
changes under `partName`, and the window's one key (`accentButton`) at the
right of a foot under a hairline. A window's key that acts is at its foot's
right, its note at the left.

The settings (0.117.5, draft https://claude.ai/artifact/Y56F5XREVZWp3Pfy8oeS6W)
are the history window's frame: the head across the window (设置, then
`/ the part` in the faint monospace, ✕), a hairline under; the parts in a
column at the left with a hairline at its right, rows of 34 with their mono
number, the app's version at its foot; the part on the right in a scroll
with room at its right for the scrollbar, which lay over the cards. A group
of rows (`rowsField`) is a white card with a hairline, its name a
`partName`: no longer a pale block, as the user's rule of cards of a kind
on the leaf asks.

搜索全部 (0.117.6, draft https://claude.ai/artifact/8kr92okqg1oxGia6c967c2):
the field is the window's head, bare at 16 with the glyph before it and the
scopes (全部 ⌘K / 导图 ⌘P / 所有导图 ⌘⇧F, `paletteScopes`) at its end, a
hairline under; what is found stands under the head of its kind with how
many (`partName` and a mono count), the chosen row a list's (tint and bar),
a command's keys a `kbd`; the list is 340 high whatever it holds, so the
window, which a dialog centers, does not move as words are typed; the keys
at the foot as `kbd`s with the count at the right. A phone keeps
`searchBox` and no foot.

从模板新建 (0.117.7, draft https://claude.ai/artifact/35dWPQaDu22PvVuZCTwXad):
a card shows what the template is, its map small on a pale strip (the
center on the accent's tint, a stem, a bracket of its first five branches),
read once as the list is read (`template.heads`, `readTemplates`: the
user's own are loaded then, never in a frame); then its name, how many
branches in the mono, what it is for. A blank map is the last card (a hairline
round a +), a way in where a new map is looked for. The user's own templates have the ⋯ of every card (`withMenu`).

从文本生成导图 (0.117.8, draft https://claude.ai/artifact/BpqDBhRnUM9AYDCWpCoJV4):
the head says under which topic the words go (挂到, the map's dot, the
center's title); the field, with how many lines and characters under it in
the mono; the two ways it can be done are cards to choose (`fromTextWay`,
`fromTextIndent`), each saying what it does, as the rule of a field that
says what it will do with the words asks; with no AI the AI's card says
where its key is set and cannot be chosen. One key at the foot does the way
chosen. Cards side by side have `Basis(0)`; one under another on a phone
must not, or they are none tall.

密钥箱 (0.117.9, draft https://claude.ai/artifact/GDAZvEiZ89UdRXrLP8aJzq):
each of its windows has one head (`vaultHead`): the lock (`iconLock`) on
the accent's tint, the name, and where a password is set the two steps in
the mono under it (01 设密码 — 02 记下恢复码, the step it is at in the
accent); what it is for after. The fields under it; the foot under a
hairline (`vaultFoot`): the way aside at its left (忘了密码？用恢复码, the
checkbox 我已经存好了), the keys at its right. The code is one line of the
mono in a hairline's box, 复制 at its end: at 16 with its spacing it ran to
two lines in 400.

连接 AI 编程工具 (0.117.11, draft https://claude.ai/artifact/JJqJ2vSbcP5w1VqnN3ZkW8):
the head (its name, MCP in the faint mono) over a hairline; what an agent
connected does as four cells in figures (`mcpSteps`; on a phone four lines:
the cells one under another stood far taller than their words); the tools
of a terminal as rows in one hairline's box, 复制命令 and 装上 at each end;
the other tools' two ways under quiet tabs (`mcpTab`), one block to copy,
its 复制 at its corner. The block is as tall on either tab (`MinHeight`):
the window, centred, moved its tabs as the block's lines changed. The
maps' folder is the foot. A phone reaches it from 智能体's empty page, and
`TestPhoneAudit` has it now.

技能对比 (0.118, draft https://claude.ai/artifact/ATbiguZ8C3hUDLmPhrQLBs): the
skill's name in the mono is the head, "有两份不一样的" after it; how many
lines each copy alone has in figures (−n in the danger, +n in the accent);
the lines in a hairline's box, the marks in a column of their own, a run
left out said with its count (`skills.Changed` gives it in the gap's Text);
what 用这份 and 丢掉这份 each do said over the keys, the keys at the foot
(先不管 at its left). Not on a phone: 技能 is the computers'.

收工 (0.118, draft https://claude.ai/artifact/BY8sXPDQKhDAKxrfkmxCZL): the
head has the day in the faint mono and n / N; under it a segment a task
(`wrapStrip`), each in the color of what became of it (`wrapState.marks`:
done the success green, moved the accent, dropped and left grays), the one
shown in the ink. The task is a white card with a hairline; the choices are
tiles (3 a row, 2 on a phone) that say what each does, the days 明天 and
下周一 give in the mono; 先留着 is one of them. The foot (`wrapFoot`) keeps
the tally at its left. At the end the four counts are a `figureStrip`. A
phone reaches it from 搜索全部: `TestPhoneAudit` has it.

快捷键 (0.118, draft https://claude.ai/artifact/S6k2b1fi42y9WjNNrzXasX): the
head has the count of keys in the faint mono and a field (`searchBox`,
under the head on a phone) that keeps the lines whose words, keys or group
have what is typed, "没有这样的快捷键" when none (`cheatGroups`). The
groups are laid in three columns, each to the shortest so far
(`cheatColumns`: a wrapped row had left holes under short groups); a group
is its `partName` and count over a hairline, then its lines with no rule
between them: what a line does in a few words in the ink, more of it (where,
or a gesture's words) faint under it, the keys at the right in the muted
mono on `blockFill`, one cap each (`cheatParts` splits " / " and " 或 "),
with no outline. At 0.118.0 each key had a box and each line a rule, and
the words ran long: the user found it crowded and messy, 0.118.1. A line's
words are short (切换视图, 记下 / 换行) and the rest is the faint line
(`shortcuts`' third field). The list keeps one
height whatever the field keeps: it shrank and the window jumped, seen
in the real app (`tools/drive.sh`).

使用指南 (0.118, draft https://claude.ai/artifact/RVvnX1Apfn8bFakQS4EZZK):
the head is the vault's (a 36 px tile on the accent's tint, the title,
n / 3 in the faint mono, the ✕, which ends the tour as Esc does); under it
`tourSteps`, 01 导图 — 02 收集 — 03 AI in the mono, the one shown in the
accent. The points are lines with a hairline under each and a mono
number, not bullets (a bullet stood at the middle of a wrapped point).
The foot: 跳过 a `textKey`, what the card tries a `ghostButton`, 上一步
soft, 下一步 the accent. A phone keeps its keys one over another.

任务详情 (0.118.3, draft https://claude.ai/artifact/VNR5EABRqDRFpg2H19V1bU):
a task's details (and a topic's task in the map's panel) choose by quiet
words in a row (`propChip`, `propChoice`, `quietDrop`, `chipButton`): the
words muted, no box till pointed at, the one chosen on `chosen`'s tint in
the accent and 600; the row's name faint at 12 (`propRow`), the rows close
(gap 4). Every choice had a key with a line round it, the chosen ringed
and bold, and 状态 and 优先级 were `segmented` tracks: the user found the
whole a form, crowded (颜值即正义, 2026-12).

技能 (0.118.3, draft https://claude.ai/artifact/PZHTGN5nTxftsuyGN91FfC):
what the page offers to do (`skillsSuggest`) is a white card on its
hairline, not `raise`'s gray slab; each row has a dot of its weight (the
accent for what is done at once, danger for what needs the user), its
title at 600, and 一键优化 is the one key in the accent: the others are
`textKey`s (去看看 ›). A skill's state is a dot and its words, no line
round it (`statePill`). `busyKey` when not primary is quiet as a
`textKey` (no block till pointed at, the accent's breath under the
pointer): 重新扫描, 检查更新, 立即备份, 检查连接, 重画 all stood as gray
blocks by the heading.

The chosen of a quiet choice (0.118.3, the user's "配色不是很好看", on the
draft of 任务详情 with the accent's tint on six chosen in a column; draft
V2 at https://claude.ai/artifact/VNR5EABRqDRFpg2H19V1bU): ink at 600 on a
pale gray (`pickedFill`), no color of its own; color is kept for what
means something, a dot by the chosen (进行中 green, a priority its own).
A task's tags in a list are their words in their color with no ring
(`taskPills`), and a list's group titles are in the text's face, not the
mono's (Chinese in it, spaced, set 接下来 7 天 apart).

Color only where it means something (0.118.3, the user's yes to the
redrawn 任务详情: "按这个方向把剩下的页面都改完"; draft of 收集, the
topic's panel and the AI window
https://claude.ai/artifact/2D7BZMy74W1GwaVcKegmPY). The leaf is ink and
grays; a color stands for a thing (a kind, a tag, a priority, a state)
and is then a dot, not its words nor a ring. The accent is where one is
(the left column, the row chosen), the AI's spark and the one key to do
at once. So: `ghostButton`'s words are quiet ink, the accent's under the
pointer (thirty-five of them made blue words everywhere); a clip's kind
is its dot and its word in ink2, on the card, in the details and the
editor; `tagChip` is a pale gray pill with its dot, no ring, the chosen
ink at 600 on a deeper gray; a topic's path in the panel is muted words
with / between; 复制 and 重试 under an answer are `textKey`s.
