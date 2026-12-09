package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/atomicfile"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/ghsync"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/versions"
)

// Sync with GitHub: the maps folder, maps and library alike, kept in step
// with a private repository of the user's, so that other computers have
// them too (internal/ghsync). Once set up it runs by itself, every few
// minutes: what changed here since goes up together, and what changed on
// other computers comes down. Before 0.101.3 a change went up fifteen
// seconds after it: GitHub counts the calls of an account, and the user
// asked for one round every five minutes with all of it.

const (
	syncEvery = 5 * time.Minute // a round: the changes here, and other computers'
	syncRetry = 2 * time.Minute // after a failure
)

func (a *app) syncConfig() ghsync.Config {
	cfg := a.syncConfigFor(a.syncKind())
	// A move not yet ended well: its round again (syncswitch.go).
	switch a.cfg.SyncMoving {
	case movingLatest:
		cfg.Replace, cfg.Switching = true, true
	case movingJoin:
		cfg.Switching = true
	}
	return cfg
}

// syncConfigFor is the sync's to the place of kind, as the settings have
// it: the one synced with, or one shown to move to.
func (a *app) syncConfigFor(kind string) ghsync.Config {
	cfg := ghsync.Config{Repo: ghsync.Clean(a.cfg.SyncRepo), Branch: a.cfg.SyncBranch, Token: ghsync.Clean(a.cfg.SyncToken), API: a.cfg.GitHubAPI}
	// The state is told apart by the address: a sync to another place
	// starts from what both have, nothing deleted (ghsync's state).
	switch kind {
	case syncDAV:
		url := strings.TrimRight(ghsync.Clean(a.cfg.SyncDAV), "/")
		user, pw := ghsync.Clean(a.cfg.SyncDAVUser), strings.TrimSpace(a.cfg.SyncDAVPassword)
		cfg = ghsync.Config{Repo: "webdav:" + url, Store: a.keptStore("webdav\x00"+url+"\x00"+user+"\x00"+pw, func() ghsync.Store {
			return ghsync.WebDAV(url, user, pw, nil)
		})}
	case syncOSS:
		url := strings.TrimRight(ghsync.Clean(a.cfg.SyncOSS), "/")
		key, secret := ghsync.Clean(a.cfg.SyncOSSKey), strings.TrimSpace(a.cfg.SyncOSSSecret)
		repo := "oss:" + url
		if at, err := ghsync.ParseOSS(url); err == nil { // with https:// or without, one place
			repo = "oss:" + at.Host + "/" + at.Prefix
		}
		cfg = ghsync.Config{Repo: repo, Store: a.keptStore("oss\x00"+url+"\x00"+key+"\x00"+secret, func() ghsync.Store {
			return ghsync.OSS(url, key, secret, nil)
		})}
	}
	// The AI agents' skills, kept in ~/.agents/skills, which the agents
	// read and so cannot be in the maps folder, go with the maps, at the
	// path they had when they were in it.
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		cfg.Mounts = map[string]string{".skills": skillsStore(home)}
	}
	cfg.State = syncStatePath(a.dir)
	cfg.Same = sameMap
	return cfg
}

// keptStore is the store reached as of says, kept from round to round
// while that does not change: what it read and wrote, each named by its
// content, is not read again. A store made at every round read its base's
// tree, its parent and nine commits back anew, some twenty requests a
// round of an edit, and 坚果云's half hour ran out (0.117).
func (a *app) keptStore(of string, make func() ghsync.Store) ghsync.Store {
	defer wrote(inSync)
	if a.syncStore == nil || a.syncStoreOf != of {
		a.syncStore, a.syncStoreOf = make(), of
	}
	return a.syncStore
}

// syncStatePath is where the sync keeps what it remembers of the maps
// folder dir: in the app's own folder, by a hash of the folder's path,
// as the maps' versions are. It was in the folder itself
// (.sync/github.json), and went wherever the folder went: a backup put
// back, or a folder a cloud keeps on two computers, brought one
// computer's memory of its last sync to another state of the files, and
// the next sync pulled over them. "" when the app has no folder of its
// own, and the state stays where it was.
func syncStatePath(dir string) string {
	p := configPath()
	if p == "" || dir == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(p), "sync", folderKey(dir)+".json")
}

// folderKey names a folder by a hash of its path.
func folderKey(dir string) string {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	h := sha1.Sum([]byte(filepath.Clean(dir)))
	return hex.EncodeToString(h[:8])
}

// syncAdoptState moves the state a sync before 0.105.2 kept in the maps
// folder to where it is kept now, the once: the first time this version
// runs, with a sync set up, for the folder it has then. So no one syncs
// anew from nothing; and a state found in a folder later is not this
// computer's memory of it, and is not taken.
func (a *app) syncAdoptState() {
	defer wrote(inCfg)
	if a.cfg.SyncStateOut || a.dir == "" {
		return
	}
	state := syncStatePath(a.dir)
	if state == "" {
		return
	}
	if a.syncReady() {
		ghsync.Adopt(a.dir, state)
	}
	a.cfg.SyncStateOut = true
	a.cfg.save()
}

// sameMap tells whether two files of two names are one map, renamed: by
// the IDs of its first canvas and central topic (ghsync.Config.Same).
func sameMap(from, to string, old, renamed []byte) bool {
	if !strings.HasSuffix(from, model.Ext) || !strings.HasSuffix(to, model.Ext) {
		return false
	}
	a, err := model.Parse(old)
	if err != nil {
		return false
	}
	b, err := model.Parse(renamed)
	if err != nil {
		return false
	}
	return a.Sheets[0].ID == b.Sheets[0].ID && a.Sheets[0].Root.ID == b.Sheets[0].Root.ID
}

// followSynced follows the maps the sync merged into another name (a map
// renamed on one computer and changed on the other): what this computer
// keeps by their paths, the open map among it, and the pictures either
// side added under the old name meanwhile, which go to the new one's
// folder. The files themselves the sync has moved.
func (a *app) followSynced(dir string, renamed map[string]string) {
	for from, to := range renamed {
		from, to := filepath.Join(dir, filepath.FromSlash(from)), filepath.Join(dir, filepath.FromSlash(to))
		a.versions.Join(from, to)
		if entries, err := os.ReadDir(model.AssetsDir(from)); err == nil {
			_ = os.MkdirAll(model.AssetsDir(to), 0o755)
			for _, e := range entries {
				dst := filepath.Join(model.AssetsDir(to), e.Name())
				if _, err := os.Stat(dst); err != nil {
					_ = os.Rename(filepath.Join(model.AssetsDir(from), e.Name()), dst)
				}
			}
			_ = os.Remove(model.AssetsDir(from)) // when nothing is left in it
		}
		was := a.modTime
		a.followed(func(p string) string {
			if p == from {
				return to
			}
			return p
		})
		if a.path == to {
			// The open map is of the file as it was before the merge: read
			// again, or merged with what was changed here since, as a file
			// changed outside is (tick).
			a.modTime = was
		}
	}
}

// openMapGone takes the open map whose file the sync removed, with no
// new name to follow (followSynced): deleted on the other computer. Not
// changed here, it is closed, as a map deleted here is, and a version of
// it is kept; changed here, it is saved under its name, and the next sync
// sends it back (deleted there, changed here: kept).
func (a *app) openMapGone(dir string, written []string) {
	defer wrote(inMap)
	if a.path == "" || a.file == nil {
		return
	}
	rel, err := filepath.Rel(dir, a.path)
	if err != nil || !slices.Contains(written, filepath.ToSlash(rel)) {
		return
	}
	if _, err := os.Lstat(a.path); !errors.Is(err, fs.ErrNotExist) {
		return
	}
	name := mapName(a.path)
	if a.dirty || a.conflict || a.editing != "" {
		a.commitEditIfAny()
		a.conflict = false
		a.save() // the file gone, nothing to merge with: written whole
		a.tell(fmt.Sprintf("「%s」在另一台电脑上删了，这边改过，已留下", name))
		return
	}
	a.keepVersion(versions.BeforeExternal) // to find it by, as it was here
	a.path, a.file, a.doc = "", nil, nil
	a.refreshFiles()
	if len(a.files) > 0 {
		_ = a.open(a.files[0].Path)
	}
	a.tell(fmt.Sprintf("「%s」在另一台电脑上删了", name))
}

// mergeMapVersions merges a map changed on two computers, topic by topic
// (model.Merge), for the sync: two files of one map were two to compare
// by eye, which no one can. What both changed is this computer's, and
// its clashes are asked after (mergeAsk), as git asks.
func mergeMapVersions(p string, base, local, remote []byte) ([]byte, []model.Clash, bool) {
	if !strings.HasSuffix(p, model.Ext) {
		return nil, nil, false
	}
	var b *model.File
	if base != nil {
		var err error
		if b, err = model.Parse(base); err != nil {
			return nil, nil, false
		}
	}
	l, err := model.Parse(local)
	if err != nil {
		return nil, nil, false
	}
	r, err := model.Parse(remote)
	if err != nil {
		return nil, nil, false
	}
	m, clashes := model.Merge(b, l, r)
	data, err := m.Marshal()
	if err != nil {
		return nil, nil, false
	}
	if _, err := model.Parse(data); err != nil {
		return nil, nil, false
	}
	return data, clashes, true
}

// mergeConflictCopies merges into their maps the copies syncs before
// 0.100 kept beside a map changed on two computers, "AI (GitHub 冲突 …)":
// with no version both came from, what is in either is kept, and what
// differs is asked (mergeAsk). The map's version before is kept, the copy
// goes to the trash, and the toast takes it back.
func (a *app) mergeConflictCopies() {
	defer wrote(inServices)
	type undo struct {
		path, copy  string
		was, copied []byte
	}
	var done []undo
	for _, fi := range a.files {
		orig, ok := ghsync.CopyOf(fi.Path)
		if !ok || a.conflict && orig == a.path {
			continue
		}
		if _, err := os.Stat(orig); err != nil {
			continue // the map is gone: the copy is a map of its own
		}
		if orig == a.path && a.dirty {
			a.save()
		}
		was, err1 := os.ReadFile(orig)
		copied, err2 := os.ReadFile(fi.Path)
		if err1 != nil || err2 != nil {
			continue
		}
		// When each was: this computer's last change, and the conflict's,
		// which the copy's name says.
		var when ghsync.MergeInfo
		if info, err := os.Stat(orig); err == nil {
			when.LocalAt = info.ModTime()
		}
		when.RemoteAt = copyTime(fi.Path)
		merged, clashes, ok := mergeMapVersions(orig, nil, was, copied)
		if !ok {
			continue
		}
		if f, err := model.Parse(was); err == nil {
			_, _ = a.versions.Save(orig, f, versions.BeforeMerge, "", a.now())
		}
		if err := writeFile(orig, merged); err != nil {
			continue
		}
		if err := a.plat.Trash(fi.Path); err != nil {
			_ = os.Remove(fi.Path)
		}
		a.removeMapMeta(fi.Path)
		done = append(done, undo{orig, fi.Path, was, copied})
		a.askMerge(orig, clashes, when)
	}
	if len(done) == 0 {
		return
	}
	a.refreshFiles()
	opened := slices.ContainsFunc(done, func(u undo) bool { return u.path == a.path })
	if opened {
		a.reload()
	}
	msg := fmt.Sprintf("「%s」在两台电脑上改过的两份，已合成一张", mapName(done[0].path))
	if len(done) > 1 {
		msg = fmt.Sprintf("%d 张导图在两台电脑上改过的两份，已各合成一张", len(done))
	}
	a.tellUndo(msg, func() {
		defer wrote(inSync)
		for _, u := range done {
			_ = writeFile(u.path, u.was)
			_ = writeFile(u.copy, u.copied)
		}
		a.refreshFiles()
		if opened {
			a.reload()
		}
		a.merges = slices.DeleteFunc(a.merges, func(m *mergeAsk) bool {
			return slices.ContainsFunc(done, func(u undo) bool { return u.path == m.path })
		})
		a.saveMerges()
	})
}

// copyTime is when a sync kept a conflict copy, as its name says.
func copyTime(p string) time.Time {
	base := filepath.Base(p)
	i := strings.LastIndex(base, "(GitHub 冲突 ")
	if i < 0 {
		return time.Time{}
	}
	rest := base[i+len("(GitHub 冲突 "):]
	if len(rest) < len("2006-01-02 1504") {
		return time.Time{}
	}
	at, err := time.ParseInLocation("2006-01-02 1504", rest[:len("2006-01-02 1504")], time.Local)
	if err != nil {
		return time.Time{}
	}
	return at
}

// writeFile writes data to path through a file renamed over it.
func writeFile(path string, data []byte) error {
	return atomicfile.Write(path, data, 0o644)
}

// syncReady tells whether where to sync is set: a repository and a
// token, or a WebDAV folder with its account and password.
func (a *app) syncReady() bool {
	return a.dir != "" && a.syncReadyFor(a.syncKind())
}

// syncReadyFor tells whether the place of kind is set.
func (a *app) syncReadyFor(kind string) bool {
	switch kind {
	case syncDAV:
		return a.cfg.SyncDAV != "" && a.cfg.SyncDAVUser != "" && a.cfg.SyncDAVPassword != ""
	case syncOSS:
		return a.cfg.SyncOSS != "" && a.cfg.SyncOSSKey != "" && a.cfg.SyncOSSSecret != ""
	}
	return a.cfg.SyncRepo != "" && a.cfg.SyncToken != ""
}

// syncDAV and syncOSS are SyncKind's WebDAV and 阿里云 OSS; davDefault
// the folder offered, 坚果云's.
const (
	syncDAV    = "webdav"
	syncOSS    = "oss"
	syncGitHub = "github"
	davDefault = "https://dav.jianguoyun.com/dav/MyMind"
)

// syncKind is where the sync goes: syncDAV, syncOSS or syncGitHub.
func (a *app) syncKind() string {
	switch {
	case a.cfg.SyncKind == syncOSS:
		return syncOSS
	case a.onDAV():
		return syncDAV
	}
	return syncGitHub
}

// onDAV tells whether the sync is to WebDAV: as chosen, or, with nothing
// chosen, unless a GitHub repository was set before there was a choice.
func (a *app) onDAV() bool {
	return a.cfg.SyncKind == syncDAV || a.cfg.SyncKind == "" && a.cfg.SyncRepo == ""
}

// syncWhere names where the sync keeps the files, for its words.
func (a *app) syncWhere() string { return a.placeName(a.syncKind()) }

// placeName names the place of kind, for the words.
func (a *app) placeName(kind string) string {
	switch kind {
	case syncDAV:
		return ghsync.DAVName(a.cfg.SyncDAV)
	case syncOSS:
		return ghsync.OSSName
	}
	return "GitHub"
}

// syncDue starts a sync when one is due; tick calls it.
func (a *app) syncDue() {
	defer wrote(inSync)
	a.syncAdoptState()
	if a.mergesOf != a.dir { // what waited to be asked when the app closed
		a.mergesOf = a.dir
		a.loadMerges()
	}
	if !a.syncReady() || a.cfg.SyncOff || a.syncBusy || a.restoring || a.syncMoved != nil {
		return
	}
	now := a.now()
	if now.Before(a.syncHold) {
		return
	}
	wait := syncEvery
	if a.syncErr != "" {
		wait = syncRetry
	}
	if a.syncTried.IsZero() || now.Sub(a.syncTried) >= wait { // just started, or a round is due
		a.syncNow()
	}
}

// syncTurnGap is the least time between rounds that the app's coming
// back or going away starts (syncOnTurn): an app switched to and from
// all day on a desktop would send a round each time.
const syncTurnGap = time.Minute

// syncOnTurn starts a round as the app is come back to, for what the
// other devices did meanwhile, and as a phone's app is put away, for what
// was done on it: written on the Mac, the phone opened showed it only
// at its next round, up to five minutes on (0.115.2). Not a round after
// each change: the user's (0.101.3), for the calls each costs.
func (a *app) syncOnTurn() {
	if !a.syncReady() || a.cfg.SyncOff || a.syncBusy || a.restoring || a.syncMoved != nil {
		return
	}
	now := a.now()
	if now.Before(a.syncHold) || !a.syncTried.IsZero() && now.Sub(a.syncTried) < syncTurnGap {
		return
	}
	a.syncNow()
}

// syncNow syncs, in the background.
func (a *app) syncNow() {
	if !a.syncReady() {
		return
	}
	a.syncRound(a.syncConfig(), nil)
}

// syncRound syncs with cfg's place, in the background, and calls after,
// when not nil, with how it ended: a move's rounds (syncswitch.go) are
// two, each told.
func (a *app) syncRound(cfg ghsync.Config, after func(ghsync.Result, error)) {
	defer wrote(inSync)
	if a.dir == "" || a.syncBusy || a.restoring { // never over a folder half put back
		return
	}
	a.syncAdoptState()
	// What is being edited goes too; but not a save that would merge a
	// file changed outside under a title being typed (tick's rule).
	if a.dirty && !a.conflict && (a.editing == "" || modTime(a.path).Equal(a.modTime)) {
		a.save()
	}
	a.keepTyped() // and what was typed in a clip's details
	a.syncBusy, a.syncTried, a.syncMsg = true, a.now(), "正在同步…"
	dir, run, post := a.dir, a.syncRun, a.post
	kept, now := a.versions, a.now()
	var mu sync.Mutex
	type found struct {
		clashes []model.Clash
		when    ghsync.MergeInfo
	}
	clashes := map[string]found{}
	cfg.Merge = func(p string, base, local, remote []byte, when ghsync.MergeInfo) ([]byte, bool) {
		data, cl, ok := mergeMapVersions(p, base, local, remote)
		if !ok {
			return nil, false
		}
		full := filepath.Join(dir, filepath.FromSlash(p))
		// The map as it was here is kept, to go back to: a map not open,
		// merged, had no version of before, and a topic the other computer
		// deleted, left alone here, was gone with nothing to find it by.
		if f, err := model.Parse(local); err == nil {
			_, _ = kept.Save(full, f, versions.BeforeMerge, "", now)
		}
		if len(cl) > 0 {
			mu.Lock()
			clashes[full] = found{cl, when}
			mu.Unlock()
		}
		return data, true
	}
	a.async(func() (any, error) {
		return run(context.Background(), dir, cfg, func(msg string) { post(func() { defer wrote(inSync); a.syncMsg = msg }) })
	}, func(v any, err error) {
		defer wrote(inServices | inCfg | inLib | inSync | inMemo)
		a.syncBusy, a.syncMsg = false, ""
		byHand := a.syncByHand
		a.syncByHand = false
		res, _ := v.(ghsync.Result)
		if after != nil {
			defer after(res, err)
		}
		var moved *ghsync.MovedError
		if errors.As(err, &moved) {
			// The place was left for another: this device stops, and
			// says where to (syncswitch.go).
			a.syncMoved = &moved.Moved
		}
		if err == nil && cfg.Switching && a.cfg.SyncMoving != "" { // the move's round ended well
			a.cfg.SyncMoving = ""
			a.cfg.save()
		}
		if err != nil {
			a.syncErr = err.Error() // stays said where the sync is, until it is mended
			// GitHub's calls used up: not tried again till they are
			// counted anew, each try a call refused.
			a.syncHold = ghsync.RetryAfter(err)
		} else {
			a.syncErr, a.syncAt, a.syncLast, a.syncHold = "", a.now(), res, time.Time{}
			if byHand && len(res.Conflicts) == 0 {
				if res.Synced() {
					a.tell(fmt.Sprintf("已同步：下载 %d 个、上传 %d 个文件", res.Pulled, res.Pushed))
				} else {
					a.tell("已同步，已经是最新的")
				}
			}
		}
		// What follows is of what the sync did, whether or not it ended
		// well: a sync that failed after files came left them unread by
		// the app, the maps' list and the library as they were before.
		a.followSynced(dir, res.Renamed)
		a.openMapGone(dir, res.Written)
		if len(res.Written) > 0 {
			// The maps and the library read what came, as they do
			// any change made outside the app.
			a.refreshFiles()
			a.checkLibrary()
			// A password set or changed on the other computer, and clips
			// it kept before it had one.
			a.vault.Reload()
			if a.vaultSweep() > 0 {
				a.noteLibraryWrite()
			}
		}
		mu.Lock()
		for _, p := range res.Merged {
			full := filepath.Join(dir, filepath.FromSlash(p))
			a.askMerge(full, clashes[full].clashes, clashes[full].when)
		}
		mu.Unlock()
		switch n := len(res.Merged); {
		case n == 1:
			a.tell(fmt.Sprintf("「%s」在两台电脑上都改了，已按主题合并", mapName(res.Merged[0])))
		case n > 1:
			a.tell(fmt.Sprintf("%d 张导图在两台电脑上都改了，已按主题合并", n))
		}
		if n := len(res.Conflicts); n > 0 {
			a.tell(fmt.Sprintf("同步时 %d 个文件在两台电脑上都改了：两份都保留了，另一份名字带「GitHub 冲突」", n))
		}
		a.mergeConflictCopies()
	})
}

// syncLabel says how the sync stands, in a few words.
func (a *app) syncLabel() string {
	switch {
	case a.syncBusy:
		return "同步中…"
	case a.syncMoved != nil:
		return "同步暂停"
	case a.syncErr != "":
		return "同步失败"
	case !a.syncAt.IsZero():
		return "已同步 " + a.syncAt.Format("15:04")
	}
	return "未同步"
}

// openSyncSettings opens the settings at the sync's tab.
func (a *app) openSyncSettings() { a.openSettingsAt("同步") }

// syncFootOrNil is the sync's line as a column's foot, or none while there
// is no sync.
func (a *app) syncFootOrNil() func() {
	if !a.syncReady() {
		return nil
	}
	return func() { a.syncFoot() }
}

// syncFoot is the sidebar's line on the sync, which opens its settings.
func (a *app) syncFoot() {
	defer wrote(inSync)
	c := ui.Current()
	if !a.syncReady() {
		return
	}
	t := themeNow(c)
	col := s.Palette.TextMuted
	if a.syncErr != "" && a.syncMoved == nil {
		col = s.Palette.Danger
	}
	tip := a.syncErr
	if tip == "" {
		switch a.syncKind() {
		case syncDAV:
			tip = "导图和收集的资料同步到" + a.syncWhere() + "：" + a.cfg.SyncDAV
		case syncOSS:
			tip = "导图和收集的资料同步到" + a.syncWhere() + "：" + a.cfg.SyncOSS
		default:
			tip = "导图和收集的资料同步到 GitHub：" + a.cfg.SyncRepo
		}
	}
	b := ui.Row().Key("sync-foot").Style(s.Padding(5, 8), s.Gap(5), s.Radius(6), s.Align(s.Center), s.Cursor(s.CursorPointer)).
		Label("同步状态").Tooltip(tip)
	b.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.06))))
	b.OnClick(func() {
		a.later(a.openSyncSettings)
	})
	b.Children(func() {
		// A dot that says how it stands, green, red or still gray, and the
		// words in the monospace (0.114's look).
		switch {
		case a.syncBusy:
			liveDot("busy", s.Palette.Accent)
		default:
			dot := s.Palette.Success
			switch {
			case a.syncMoved != nil:
				dot = faint(t)
			case a.syncErr != "":
				dot = s.Palette.Danger
			case a.syncAt.IsZero():
				dot = faint(t)
			}
			ui.Box().Style(s.Width(9), s.Height(9)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).PassThrough(true).Children(func() {
				ui.Box().Style(s.Width(6), s.Height(6)).Style(s.Radius(3), s.Background(dot)).PassThrough(true)
			})
		}
		mono(ui.Text(a.syncLabel()).Style(s.FontSize(11), s.TextColor(col), s.NoWrap(true)).PassThrough(true))
	})
}

// syncSettings sets up the sync: where (坚果云's WebDAV, a bucket of
// 阿里云 OSS or a GitHub repository), how it is reached, and whether it
// runs by itself.
func (a *app) syncSettings() {
	kind, current := a.syncShown(), a.syncKind()
	where := "一个 WebDAV 网盘（坚果云、群晖、Nextcloud 等）的文件夹"
	switch kind {
	case syncOSS:
		where = "阿里云 OSS 的一个私有 Bucket"
	case syncGitHub:
		where = "你的一个私有 GitHub 仓库"
	}
	ui.Text("把导图和收集的资料同步到"+where+"：在这台设备上的修改会自动上传，其他电脑和手机的修改会自动下载。两边改了同一张导图时，会按主题自动合并。超过 "+ghsync.SizeWord(largestFor(kind))+" 的文件只留在本机。").
		Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	saveDrafts := func() {
		defer wrote(inCfg | inLib | inSync)
		repo := strings.Trim(ghsync.Clean(a.syncDrafts[0]), "/")
		repo = strings.TrimSuffix(strings.TrimPrefix(repo, "https://github.com/"), ".git")
		token := ghsync.Clean(a.syncDrafts[1])
		url := strings.TrimRight(ghsync.Clean(a.syncDrafts[2]), "/")
		user, pw := ghsync.Clean(a.syncDrafts[3]), strings.TrimSpace(a.syncDrafts[4])
		oss := strings.TrimRight(ghsync.Clean(a.syncDrafts[5]), "/")
		key, secret := ghsync.Clean(a.syncDrafts[6]), strings.TrimSpace(a.syncDrafts[7])
		c := &a.cfg
		if repo == c.SyncRepo && token == c.SyncToken && url == c.SyncDAV && user == c.SyncDAVUser && pw == c.SyncDAVPassword &&
			oss == c.SyncOSS && key == c.SyncOSSKey && secret == c.SyncOSSSecret {
			return
		}
		c.SyncRepo, c.SyncToken, c.SyncDAV, c.SyncDAVUser, c.SyncDAVPassword = repo, token, url, user, pw
		c.SyncOSS, c.SyncOSSKey, c.SyncOSSSecret = oss, key, secret
		a.syncDrafts[0], a.syncDrafts[2], a.syncDrafts[5] = repo, url, oss
		c.save()
		a.syncErr, a.syncCheck, a.syncTried = "", "", time.Time{}
	}
	a.syncMovedCard()
	rowsField("同步到", "", func() {
		// A choice only shows the place: a move from a place synced with
		// is asked for, and confirmed (syncswitch.go). One not yet set up
		// is chosen at once.
		says := "选一处，填好就开始同步"
		if a.syncReady() {
			says = spaced("现在同步到" + a.syncWhere() + "；点别的只是看，不会换")
		}
		setRowSays("存放在", says, "", func() {
			kinds := []string{syncDAV, syncOSS, syncGitHub}
			at := slices.Index(kinds, kind)
			ui.Row().Style(s.Width(240)).Children(func() {
				defer wrote(inCfg | inSync) // a row: segmented grows on a basis of 0 along it
				if i := segmented("sync-kind", "同步存放在", []string{"WebDAV", "阿里云 OSS", "GitHub"}, at); i != at {
					saveDrafts()
					a.syncCheck = ""
					switch {
					case a.syncReady():
						a.syncView = kinds[i]
						if kinds[i] == current {
							a.syncView = ""
						}
					default:
						a.syncView = ""
						a.cfg.SyncKind = kinds[i]
						a.cfg.save()
						a.syncErr, a.syncTried = "", time.Time{}
					}
				}
			})
		})
	})
	switch kind {
	case syncOSS:
		rowsField("阿里云 OSS", "Bucket 的读写权限选私有。AccessKey 用 RAM 用户的，只授权这个 Bucket 的读写，不要用主账号的。", func() {
			setRowSays("地址", "Bucket 概览页「外网访问」的域名，后面可以加文件夹", ghsync.OSSAddressWrong(a.syncDrafts[5]), func() {
				defer wrote(inSync)
				ui.Link("打开 OSS 控制台", "").Style(s.FontSize(textSmall)).OnClick(func() {
					defer wrote(inServices)
					a.plat.OpenURL("https://oss.console.aliyun.com/bucket")
				})
				asTyped(textInput(&a.syncDrafts[5])).Keyboard(ui.KeyboardURL).Placeholder("Bucket名.oss-cn-hangzhou.aliyuncs.com/MyMind").OnSubmit(func() { saveDrafts(); touch() }).Key("sync-oss").Label("OSS 地址").Style(s.Width(240)).
					OnPressOutside(func() { saveDrafts(); touch() })
			})
			setLine()
			setRowSays("AccessKey ID", "RAM 访问控制 → 用户 → 创建 AccessKey", "", func() {
				defer wrote(inSync)
				ui.Link("创建 AccessKey", "").Style(s.FontSize(textSmall)).OnClick(func() {
					defer wrote(inServices)
					a.plat.OpenURL("https://ram.console.aliyun.com/users")
				})
				asTyped(textInput(&a.syncDrafts[6])).Placeholder("LTAI…").OnSubmit(func() { saveDrafts(); touch() }).Key("sync-oss-key").Label("OSS AccessKey ID").Style(s.Width(240)).
					OnPressOutside(func() { saveDrafts(); touch() })
			})
			setLine()
			setRowSays("AccessKey Secret", "只存在这台设备上", "", func() {
				defer wrote(inSync)
				asTyped(textInput(&a.syncDrafts[7])).Password(true).Placeholder("创建时只显示一次").OnSubmit(func() { saveDrafts(); touch() }).Key("sync-oss-secret").Label("OSS AccessKey Secret").Style(s.Width(240)).
					OnPressOutside(func() { saveDrafts(); touch() })
			})
		})
	case syncDAV:
		// WebDAV, any server's, 坚果云's offered (the user's, 0.117: the
		// choice was named 坚果云 though it takes any).
		jianguo := strings.Contains(a.syncDrafts[2], "jianguoyun.com")
		rowsField("WebDAV", "坚果云、群晖、Nextcloud 这类网盘都可以，填它的 WebDAV 地址。坚果云的密码要用应用密码：坚果云网页版 → 账户信息 → 安全选项 → 第三方应用管理 → 添加应用。", func() {
			setRowSays("地址", "文件夹不在会自动建", davURLWrong(a.syncDrafts[2]), func() {
				defer wrote(inSync)
				asTyped(textInput(&a.syncDrafts[2])).Keyboard(ui.KeyboardURL).Placeholder(davDefault).OnSubmit(func() { saveDrafts(); touch() }).Key("sync-dav").Label("WebDAV 地址").Style(s.Width(240)).
					OnPressOutside(func() { saveDrafts(); touch() })
			})
			setLine()
			setRowSays("账号", "坚果云填登录用的邮箱或手机号", "", func() {
				defer wrote(inSync)
				asTyped(textInput(&a.syncDrafts[3])).Keyboard(ui.KeyboardEmail).Placeholder("you@example.com").OnSubmit(func() { saveDrafts(); touch() }).Key("sync-dav-user").Label("WebDAV 账号").Style(s.Width(240)).
					OnPressOutside(func() { saveDrafts(); touch() })
			})
			setLine()
			pwSays, pwHint := "只存在这台设备上", "WebDAV 的密码"
			if jianguo {
				pwSays, pwHint = "坚果云要用应用密码，只存在这台设备上", "应用密码，不是登录密码"
			}
			setRowSays("密码", pwSays, "", func() {
				defer wrote(inSync)
				if jianguo {
					ui.Link("创建应用密码", "").Style(s.FontSize(textSmall)).OnClick(func() {
						defer wrote(inServices)
						a.plat.OpenURL("https://www.jianguoyun.com/#/safety")
					})
				}
				asTyped(textInput(&a.syncDrafts[4])).Password(true).Placeholder(pwHint).OnSubmit(func() { saveDrafts(); touch() }).Key("sync-dav-password").Label("WebDAV 密码").Style(s.Width(240)).
					OnPressOutside(func() { saveDrafts(); touch() })
			})
		})
	default:
		rowsField("GitHub", "令牌用 Fine-grained 的：只选这个仓库，Contents 权限设为 Read and write。", func() {
			setRowSays("仓库", "先在 GitHub 新建一个空的私有仓库", syncRepoWrong(a.syncDrafts[0]), func() {
				defer wrote(inSync)
				ui.Link("新建仓库", "").Style(s.FontSize(textSmall)).OnClick(func() {
					defer wrote(inServices)
					a.plat.OpenURL("https://github.com/new")
				})
				asTyped(textInput(&a.syncDrafts[0])).Placeholder("用户名/仓库名").OnSubmit(func() { saveDrafts(); touch() }).Key("sync-repo").Label("同步仓库").Style(s.Width(240)).
					OnPressOutside(func() { saveDrafts(); touch() })
			})
			setLine()
			setRowSays("授权令牌", "只存在这台设备上", syncTokenWrong(a.syncDrafts[1]), func() {
				defer wrote(inSync)
				ui.Link("创建令牌", "").Style(s.FontSize(textSmall)).OnClick(func() {
					defer wrote(inServices)
					a.plat.OpenURL("https://github.com/settings/personal-access-tokens/new")
				})
				asTyped(textInput(&a.syncDrafts[1])).Password(true).Placeholder("github_pat_…").OnSubmit(func() { saveDrafts(); touch() }).Key("sync-token").Label("同步令牌").Style(s.Width(240)).
					OnPressOutside(func() { saveDrafts(); touch() })
			})
		})
	}
	can := a.syncDrafts[0] != "" && a.syncDrafts[1] != ""
	tell := "看看仓库和令牌对不对"
	switch kind {
	case syncDAV:
		can = a.syncDrafts[2] != "" && a.syncDrafts[3] != "" && a.syncDrafts[4] != ""
		tell = "看看地址、账号和密码对不对"
	case syncOSS:
		can = a.syncDrafts[5] != "" && a.syncDrafts[6] != "" && a.syncDrafts[7] != ""
		tell = "看看地址和 AccessKey 对不对"
	}
	if kind != current && a.syncReady() {
		a.syncSwitchCard(kind, can, saveDrafts)
		return
	}
	rowsField("同步", "", func() {
		ui.Column().Style(s.Padding(12, 0, 10)).Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				// Each shows its wait on itself, its words and width as they
				// were; what comes of it stays said under them.
				busyClick(busyKey("检查连接", tell, a.syncChecking, can, false), a.syncChecking, can, func() {
					saveDrafts()
					a.checkSync(kind)
				})
				// By the fields as written, as 检查连接: it saves them first.
				busyClick(busyKey("立即同步", "现在就和"+a.syncWhere()+"上的对一遍", a.syncBusy, can && a.dir != "", true), a.syncBusy, can && a.dir != "", func() {
					defer wrote(inSync)
					saveDrafts()
					a.syncByHand = true // its result is said, as it was asked for
					a.syncNow()
				})
			})
			a.syncCheckLine()
			auto := !a.cfg.SyncOff
			switchRow(&auto, "自动同步", "每 5 分钟一次：这段时间里的修改一起上传，其他电脑的修改一起下载。想马上同步就点「立即同步」", func() {
				defer wrote(inCfg)
				a.cfg.SyncOff = !auto
				a.cfg.save()
			})
			// How the last sync went.
			ui.Column().Style(s.Gap(4)).Children(func() {
				switch {
				case a.syncBusy:
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Spinner()
						ui.Text(a.syncMsg).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					})
				case a.syncMoved != nil: // said above, in its card
				case a.syncErr != "":
					ui.Text("同步失败："+a.syncErr).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
				case !a.syncAt.IsZero():
					r := a.syncLast
					msg := "上次同步 " + a.syncAt.Format("15:04")
					if r.Synced() {
						msg += fmt.Sprintf("：下载 %d 个、上传 %d 个、删除 %d 个文件", r.Pulled, r.Pushed, r.Deleted)
					} else {
						msg += "：已是最新"
					}
					ui.Text(msg).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				}
				if n := len(a.syncLast.Skipped); n > 0 {
					ui.Textf("%d 个文件超过 %s，没有同步：%s", n, ghsync.SizeWord(largestFor(current)), strings.Join(a.syncLast.Skipped, "、")).
						Style(s.FontSize(12), s.TextColor(s.Palette.Warning))
				}
				if n := len(a.syncLast.Unwritten); n > 0 {
					ui.Textf("%d 个文件在这台电脑上写不了（文件名这个系统不接受，或文件夹不让写），先留在%s上，其余的照常同步：%s", n, a.syncWhere(), strings.Join(a.syncLast.Unwritten, "、")).
						Style(s.FontSize(12), s.TextColor(s.Palette.Warning))
				}
			})
		})
	})
}

// syncRepoWrong says what is wrong with a repository's name as it is
// written, or nothing: it is told at the field, not after a failed sync.
func syncRepoWrong(repo string) string {
	repo = strings.TrimSpace(repo)
	switch {
	case repo == "":
		return ""
	case strings.Contains(repo, "github.com"):
		return "只写「用户名/仓库名」，不用整个网址"
	case !syncRepoForm.MatchString(repo):
		return "格式是「用户名/仓库名」，中间一个斜杠"
	}
	return ""
}

var syncRepoForm = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$`)

// davURLWrong says what is wrong with a WebDAV address as it is written.
func davURLWrong(url string) string {
	url = strings.TrimSpace(url)
	switch {
	case url == "":
		return ""
	case !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://"):
		return "地址以 https:// 开头"
	case strings.Contains(url, "jianguoyun.com") && !strings.Contains(url, "/dav"):
		return "坚果云的地址是 https://dav.jianguoyun.com/dav/ 加文件夹名"
	}
	return ""
}

// syncTokenWrong says what is wrong with a token as it is written.
func syncTokenWrong(token string) string {
	token = strings.TrimSpace(token)
	switch {
	case token == "":
		return ""
	case strings.ContainsAny(token, " \t\n"):
		return "令牌里不该有空格，可能多复制了内容"
	case !strings.HasPrefix(token, "github_pat_") && !strings.HasPrefix(token, "ghp_"):
		return "GitHub 的令牌以 github_pat_ 或 ghp_ 开头"
	}
	return ""
}
