# Sync, the disk and backups

Code: `sync.go`, `internal/ghsync`, `mergeask.go`; `internal/atomicfile`, `internal/jsonkeep`; `backup.go`, `restore.go`.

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
- WebDAV, 坚果云's first (0.115, the user's: "接入坚果云如何？ github作为可选的一个存储配置？"):
  `internal/ghsync/webdav.go`, a `Store` the same sync runs on, the
  three-way merge and its state as GitHub's. The folder is a store as
  git's: `objects/<blob sha>`, `trees/<sha>` (gzip JSON of the paths),
  `commits/<id>` (the tree, the parent, up to 400 ancestors in
  `Before`) and `HEAD`. A sync moves HEAD from what it read (If-Match
  where the server keeps ETags), then reads it back: 坚果云 and
  x/net/webdav ignore If-Match, so two writers may race, and the one
  overwritten finds at its next round that its commit is not among
  HEAD's ancestors (`descends`) and starts from what both have, nothing
  deleted (`TestWebDAVMovedWhileSyncing`). Trees older than eight
  commits are pruned. 坚果云 limits the requests of a while (429/503):
  `LimitError{By}`, the round waits as for GitHub's hour. Its password
  is the 应用密码 (第三方应用管理), not the login's: a 401 says so. The
  settings choose 坚果云 or GitHub (`SyncKind`; "" keeps GitHub where a
  repository was set before 0.115, else 坚果云), the address offered
  `davDefault`; the state is told apart by `Repo`, "webdav:"+address, so
  a change of place merges the two, deleting nothing.

## What 0.105.2 left to keep to

- Sync: a folder that has none of the files remembered, by name or by
  content, is another folder, and nothing is deleted for it
  (`state.strange`); a folder made as it is opened forgets the memory at
  its path (`openDir`). The open map is merged with what changed its
  file, topic by topic (`mergeOutside`, `a.base`), never under a title
  being typed; the bar that asks which to keep whole is for what cannot
  be merged. A map's code folder is each computer's own
  (`config.Projects`, `projectOf`); what keeps a path follows a rename
  by `pathFollowers`.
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
- A round also as the app is come back to, and as a phone's is put away
  (`syncOnTurn`, 0.116.0), at most one a minute (`syncTurnGap`): written
  on the Mac, the phone opened showed it only at its next round, up to
  five minutes on. Still no round after each change (the user's, 0.101.3).
