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
- 阿里云 OSS (0.117, the user's, after 坚果云 refused a round for the
  half hour's requests: "直接用阿里云的oss咋样呢？"): `internal/ghsync/oss.go`,
  the same `davStore` with `objects` set: no folders (MKCOL), no If-Match
  on a PUT (OSS takes none; the read-back after catches a race), what it
  refuses said by its XML `<Code>` (`ossSays`), and a refusal for too
  many requests waited a minute, not 坚果云's half hour. Each request is
  signed by OSS's V4 (`ossSign`, no SDK): its signatures are checked
  against those of 阿里云's own SDK (`TestOSSSignature`; the canonical
  request has a blank line after the headers' block *and* one for the
  additional headers, which the first try missed). The address is the
  bucket's own domain, a folder after it (`ParseOSS`: the region from
  `oss-<region>`, an internal or accelerated domain refused), `Repo`
  "oss:"+host+"/"+folder whether https:// is written or not. An address
  that is not a bucket's makes a store that says so at each request
  (`bad`): a nil store would have been taken for GitHub. The AccessKey is
  a RAM user's, allowed the bucket alone, as the settings say.
- The choice named 坚果云 is named WebDAV since 0.117 (the user's: "坚果云如果是
  通用的webDAV 就把名字改了呢"): 坚果云's address is still the one offered,
  and its 应用密码 is said, and its link shown, only where the address is
  坚果云's; a 401 says so only for 坚果云 (`DavError`).
- Requests (0.117): the store is kept from round to round while the
  place and the key are the same (`keptStore`, `syncStore`), with the
  commits and trees it read or wrote (`keepCommit`, `keepTree`, a few
  kept, each named by its content), and `prune` finds the commit eight
  back among `Before` in one read. A round of one edit was some twenty
  requests (the folders made, the base's tree, the parent and nine
  commits back read anew), and with the phone's rounds on turning (0.116)
  坚果云's 600 a half hour ran out; it is now seven or eight
  (`TestOSSTwoDevices`), an idle round one, the HEAD read.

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

## Moving to another place (0.118.4)

- A choice of where in the settings only shows that place's fields
  (`syncView`); a move from a place synced with is asked for (换过去…)
  and confirmed in a window (`syncswitch.go`) that says its steps and
  what the new place holds (`ghsync.Peek`: its maps, its other files,
  who synced last and when, and how many of its files this device has
  not, which the move takes out). A place not yet set up is chosen at
  once. The user's rule: "切换存储要保证当前是最新的，然后切换后以当前本地
  为最新进行同步", and "其他节点最好有个锁，禁止同步".
- So a move is two rounds. One with the place left, which leaves a lock
  in its own commit (`Config.Lock`, the hidden `.mindmap-moved`: where
  to, by which device and when, the address but never a key). Then one
  with the new place with `Config.Replace`: the place's tree taken as
  the base, so what differs here goes up and what is there alone is
  taken out (still in the place's history). `config.SyncMoving` keeps
  the second round's kind through a failure or a restart, so the round
  tried again is the same one.
- A device that finds the lock stops (`ghsync.MovedError`,
  `a.syncMoved`): no round by itself, 同步暂停 at its foot, a card in the
  settings with the place it went to, and 去换过去, its address filled
  from the lock. Its move merges (`movingJoin`): the new place is the
  latest already. So does a device never synced with the place it
  leaves (`ghsync.Synced`), one setting up, and a move whose first round
  failed and was told to go on (不先同步，直接合并). `Config.Switching`
  lifts a lock found on a place moved back to.
- Size (the user's "为啥大于50m不能同步呢"): 50 MB is GitHub's alone
  now; WebDAV and OSS take up to 1 GB (`Config.Largest`, `StoreMax`), a
  file of 8 MB and more sent and read a piece at a time, hashed on the
  way (`putFile`, `getFile`, `fileSHA`), never whole in memory. A file
  that changes while it is sent is taken off the place and waits for
  the next round (`errChanged`); one that comes cut short is not
  written, and stops the round as a blob does (`localError` tells the
  disk's failure, a file left unwritten, from the network's).
