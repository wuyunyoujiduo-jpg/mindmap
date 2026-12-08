# Android

Code: `phone.go`, `phonesettings.go`, `apkupdate.go`, `resume.go`, `internal/apkinstall`, `internal/resumecover`. What the user's first looks on a phone taught is among the corrections in `CLAUDE.md`.

- Android (0.107, the user's: "mygo 支持移动端了 帮我搞个android"), by MyGo
  0.10's phones: the same app, the window the screen. A window narrower
  than `compactWidth` is laid out as a phone's (`phone.go`,
  `narrowLayout`, set by `view` each frame for what has no app at hand):
  the places at the window's foot (`phoneTabs`, on the card's white
  with the chosen one's short accent bar over its icon since 0.116.2,
  as a desktop's chosen row has its bar; 今天, 项目 and 收集: 技能 is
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
- What a phone has that a computer has not (0.115, the user's "移动端能不能
  有独立的特殊功能"; checked in the code first: the share sheet,
  `internal/sharein`, and the voice, `internal/voice`, were there): the
  icon held on the home screen lists 记一条, 说一条 and 今天 (sharein's
  `Shortcuts`, dynamic shortcuts set as the inbox is made), each a
  mymind:// address `openURL` takes (`TestPhoneShortcuts`).

- The emulator's device check (0.115.0, `tools/device/android.sh`) found
  the app "not responding" after taps and on a shortcut: the emulator's
  own load (one minute's load 35, the CPU 89% in the kernel, mostly its
  graphics composer and allocator), the system, Google's services and its
  input dispatcher not responding with it; the app's main thread at 0%,
  waiting on its picture shown. In a Tester the app draws no frame idle,
  the tour open or closed by a tap (0 frames in 5 s). A freeze there is
  not taken for the app's without the same on a phone. The script keeps
  the whole crash (`crash.txt`), the freezes' lines (`fatal.txt`) and the
  ANR files' names; no `adb root`, which hung the run.

- The widget on the home screen (0.116.0, `homeboard.go`,
  `internal/homewidget`): a native module whose Kotlin holds an
  `AppWidgetProvider` (`TodayWidget`) and its own manifest and `res/`,
  which Gradle merges into the app's, the module being a library of the
  app's build. The system draws a widget when the app is not running, so
  what the app gives (`Board.Show`, a head and lines) is kept in the
  app's SharedPreferences (`mymind_home_widget`) and the provider draws
  from them. The app gives today's words (`boardText`: `dueToday`, late
  first, six lines and a count) at the tick's two seconds, only when they
  changed (`TestHomeBoardShowsToday`); a tap opens mymind://today, its ＋
  mymind://note, as the icon's shortcuts. A day that turns while the app
  is away is shown as the app left it, till it is opened. The device
  check prints the provider as `dumpsys appwidget` lists it.

- A start is said in the log by its steps (0.116.0, `logStart`: 读好设置和导图,
  系统就绪, 第一帧, each with the milliseconds since the process began), so
  that a slow start on a phone is told by 导出诊断信息 where it goes: the
  emulator's took some twenty seconds, which a phone has not been seen to.

- The emulator itself went offline twice as the app opened (0.116.0's
  device checks), and the same build ran through on a third: its own
  fault, as 0.115.1 ran through beside it. The script now calls each adb
  under a limit (`timeout -k`, by adb's path: timeout cannot run the
  shell's `command`), keeps the log as it is written (`live-app.txt`,
  `live-end.txt`) and the runner's load every five seconds (`pulse.txt`),
  so that a run whose emulator goes away still tells what it did.
- A row of the settings whose keys are a link and a field (`setRowSays`)
  ran past its card on a phone: the keys' row wrapped only when held to
  the row's width (`MaxWidth(Fill)`), and now puts the link over the
  field where the two have no room together (0.117, OSS's 地址 and
  AccessKey ID; 坚果云's 应用密码 ran 4 past). `TestSyncWithOSS` checks
  the card's edge, which `TestPhoneAudit`'s screen edge does not.
- The drawer took no tap (0.117.1, the user's: "android 点设置按钮没反应"):
  `mobile.Drawer` is a layer over the window, outside the root's input,
  and was not `observed` (bridge.go): a press in it was not seen held,
  the views were made anew under the finger, and the row pressed was
  gone at the release. A pointer's click, pressed and let go in one
  frame, still worked, so the tests by `tt.Click` passed; a finger, or a
  press held a few frames, did nothing. `TestPhoneDrawerTap` taps its
  rows with a finger. `TestPhoneTaps` (MINDMAP_TAPS=1) had listed every
  row of the drawer since 0.115 and was read as noise at 0.117.0: what it
  lists of a place is looked at, not counted against the run before.
  What it lists still: figures and the place shown (nothing to do), and a
  row's swiped keys (完成, 明天), hidden under the row its tap hits.
- What a keyboard composes goes with the focus (0.117.2, the user's: "手机端
  的accessKey 填写了 一失去焦点数据就没了"): MyGo's `textEdit.blur` empties
  the composition as the focus leaves, before any handler of the app's
  (`setFocus`, then `onFocus(false)`), and the field's value holds none
  of it. An Android keyboard that suggests holds the word being typed as
  a composition until a space: all of an AccessKey, the last English
  word of a line. A field of a key, an address or an account is
  `asTyped` (bridge.go: `Autocorrect(false)`, no capitals), and the
  keyboard then gives each letter as typed; 记下 and the AI's 发送
  `KeepFocus` and take what is composed first (`commitTyping`: a
  selection set commits it). The views are not made anew while a
  keyboard composes (`fieldsBefore`), so such a key takes a tap with no
  words seen. Other fields, a topic's title on the canvas among them,
  still lose a word held as they lose the focus: MyGo's to mend (a
  browser commits a composition on blur). `TestPhoneKeysTypedAsIs`,
  `TestPhoneSaveWhileComposing` (`tt.Tester.Compose`). The phone never
  downloaded with OSS chosen for this: its AccessKey ID was never kept.
- `TestPhoneTaps` is steady and runs in CI (0.117.3; it listed a hundred
  lines that moved from run to run, read as noise twice). What made it
  move: a tap's change kept on the disk (a task ticked) and package maps
  of what is open (`menusOpen`, `datePicks`, `sheetsOpen`, `picks`,
  `circleTicked`) outlived an app into the next; each tap is now of a
  fresh app, `newTestApp` empties those maps. What it read wrong: a
  change to a map not open (重复 每天 in a task's detail) showed in no
  word, so the maps on the disk and each element's chosen state are in
  what it compares; a page's keys under another (今天 under the
  settings, 收集's under a clip) were tapped through it, so a state
  names the one under it, whose keys, by name, are tapped there; a group
  that holds keys was tapped in the room between two. What rightly does
  nothing is listed in `rightly`, each with why, and the counts by
  `countShown`. What it then found, all real:
  - Every key with a `Menu` did nothing on a phone (新建, every ⋯ and ▾:
    任务菜单, 资料菜单, 导图颜色, 切换导图, 开始时间, 重复方式, 提醒时间),
    a finger's tap and a click alike: a phone's menus are drawn in the
    window (`SetMenuPresentation`), and one was closed by its key made
    anew as the tap let go. `withMenu` (bridge_collect.go) gives a
    phone's the kept `Open` of `phoneMenuLook`, as 更多 had had since
    0.108 alone. A key of a menu is the element's own among those shown
    (a row's path, a clip's id): one key shared opens them all.
  - No item of a phone's menu did anything to a finger, 更多's neither,
    only to a click of one frame: a press in the menu is not seen
    (`ObserveInput` sees nothing of what an element opens), so it was
    not `held` and the views were made anew under the finger, the row
    with them. While a phone's menu shows the views wait (`menuShows`, 20
    s at most), and are made as it goes (`menuGone`).
    `TestPhoneMenusByFinger`.
  - `iconButton` off (撤销 with nothing to undo) was only faded: it is
    `Disabled` now, its look kept (`DimDisabled(false)`).
