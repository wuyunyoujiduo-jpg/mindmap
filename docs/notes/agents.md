# Agents and 技能

Code: `mcp.go`, `internal/mcp`, `hook.go`, `agents.go`; `skillsview.go`, `skillrows.go`, `skilldetail.go`, `skillsplan.go`, `skilllinks.go`, `internal/skills`.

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
  and a folder. A folder is moved by `rename`, tried again on Windows a
  few times: a rename there is refused while something has a file of it
  open for a moment (a virus scanner reading what was just written and
  read), and a copy taken in alongside was left unlinked for it on CI's
  (`TestSkillsTakeAll`, 0.116.2, and again after it). The 0.6 s of waits
  of 0.116.2 were too few, and what came after them was worse: the
  folder, not renamed, was copied and deleted, the delete took what was
  not held and failed on what was, and the tool's skill was left half
  deleted and unlinked (the whole of it in the trash). Now the waits are
  2.75 s in all (`windowsWaits`, `retried`), the delete is waited for as
  the rename is, and what it could not finish is undone: what it took is
  put back from the copy, and the copy goes (`moveDir`, `copyTree`'s
  missing). `TestAdoptWaitsOutWindows` and
  `TestMoveDirPutsBackWhatItCannotDelete` refuse as Windows does on any
  system (`osRename`, `osRemoveAll`, `onWindows`). The waits are on the
  window's work (`skillsBatch` runs there), seconds only where Windows
  refuses. Even 2.75 s were passed on CI's (0.117.6): a copy alike held
  past every wait stays a folder, nothing lost, and the taking in is
  done all the same; what was wrong was the notice, which said only
  links were left. `Adopt` now gives its way back with a `*skills.Left`
  naming those copies, and `skillsBatch` and `skillDo` say them (…正被占用，
  还没换成链接) in place of `onlyLinks`: the next scan finds them alike
  (Same) and offers, and on opening does, the links
  (`TestAdoptSaysWhatItLeft`, `TestSkillsBatchSaysWhatWasLeft`;
  `TestSkillsTakeAll` takes a folder left only where it was said, and
  then presses 一键优化 again, a second apart, as the user would, till
  the copy is a link: 0.117.10's CI held one, said it rightly, and the
  test's later checks of a clean end failed on it). Since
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
