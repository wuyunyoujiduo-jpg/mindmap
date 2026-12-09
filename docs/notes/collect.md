# 收集: clips, secrets, the editor, what comes in

Code: `libview.go`, `clipdetail.go` (one clip's page, moved out at 0.119.3), `clips.go`, `memos.go`, `thumbs.go`, `video.go`, `internal/library`; `vault.go`, `internal/vault`; `cliprich.go`, `cliptext.go`; `share.go`, `ocr.go`, `voice.go`, `notesimport.go`, `calendar.go`.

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
  opened as shown and held while the part showing them lasts
  (`sweepVideos`, `held`). The user
  dropped one in and saw a random name and nothing of it. The AI sees
  it by a few of its pictures (`queueGrab`, `stepGrab`: a player in a
  Tester, which draws on the CPU, stepped a little at each of the
  window's frames so that the window goes on; in a queue of their own,
  the clip queue going on meanwhile, the time counted while the window
  shows, and a failure not kept). A card shows its poster, taken so
  and kept in the cache (`posterPath`), and a player only under the
  pointer. The wall makes only the cards in view and near it (0.120:
  each column a `ui.List` with `MadeWhileShown`, `wallColumn`; the card
  chosen kept made, `Keep`, for the keyboard to scroll to it; the rows
  given `wallRing` of room for the chosen card's ring, which a row cut):
  no 再显示 under it any more. A video's pictures are taken on a loop of
  the window's frames (`grabsGo`, `ui.OnFrame`), not after each region
  made.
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
## What 0.105.2 left to keep to

- 收集: a file deleted goes to `.library/.trash` and comes back by 撤销
  (`Trash`, `PutBack`); pictures are turned upright and bounded
  (`cardPicture`, `wholeRoom`); a panic of work off the window's thread
  is an error said (`guarded`).
## 0.106

- 长成分支 (`grow.go`): a branch grown from the clips of a tag. 收集
  gained no new thing: the user refused a second view of it and then
  any grouping (there are tags). The key is at the head only with a
  tag chosen; the AI's outline is read in the right column before
  anything is written; each topic links its clips, and its first the
  tag (`tag:name`), from which 已在「导图」 and 再长一次 are worked out.
- The notes of 收集 written as they come are 随记 (0.107.2, the user's:
  灵感 before, on the PC and the phone alike): the word of the UI,
  never 灵感 again; it is no category the AI gives (`clips.go`), the
  kind saying it already.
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
