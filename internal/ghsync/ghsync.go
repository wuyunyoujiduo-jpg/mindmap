// Package ghsync keeps a folder of maps and its library in step with a
// GitHub repository, through GitHub's REST API, without git.
//
// A sync is a three-way merge. The state file remembers, for each file,
// the version both sides had at the last sync (its git blob SHA). A file
// changed on one side only takes that side's version; changed on both, the
// two are merged with the version both came from where Config.Merge can
// (the maps, topic by topic), a clip's newer edit wins, and else the local
// one stays and the repository's is kept beside it as a copy. A file deleted on one side and changed
// on the other is kept, unless it was renamed (Config.Same), when the
// change is merged into its new name. What the merge takes from the
// repository is written into the folder; what it takes from the folder
// becomes one commit on the branch.
//
// What the sync remembers is this computer's memory of this folder, and
// is kept out of the folder (Config.State): in it, a backup put back or
// a folder a cloud carries brought one computer's memory to another
// state of the files, which were then read as changed in the repository
// alone, and what was restored was pulled over.
package ghsync

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/atomicfile"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"
)

// MaxFile is the size of the largest file synced: GitHub refuses files
// over 100 MB and warns over 50 MB.
const MaxFile = 50 << 20

// stateFile is where the folder's sync state was before 0.105.2, and is
// with no Config.State: in the folder, in a folder of it not synced.
const stateFile = ".sync/github.json"

// marker is the file that starts an empty repository; not synced.
const marker = ".mindmap-sync"

// Config is the repository to sync with, and the token to reach it.
type Config struct {
	Repo   string // owner/name
	Branch string // "" for main
	Token  string
	API    string // "" for https://api.github.com
	// Client is the HTTP client; nil for http.DefaultClient.
	Client *http.Client
	// Now is the clock, for the names of conflict copies; nil for time.Now.
	Now func() time.Time
	// Merge, when not nil, merges a file changed on both sides: the
	// version both came from (nil for none), the local one and the
	// repository's, and when each was; ok false leaves them to be kept
	// apart.
	Merge func(path string, base, local, remote []byte, when MergeInfo) (merged []byte, ok bool)
	// Mounts are folders outside the synced one kept in the repository
	// under a path of their own: by that path (".skills"), the folder on
	// this computer (~/.agents/skills, which the AI agents read, and so
	// cannot be in the maps folder). The repository is the same whichever
	// computer's folder it is.
	Mounts map[string]string
	// State is the file the sync keeps what it remembers in, on this
	// computer and out of the folder; "" for the folder's own
	// .sync/github.json, as before.
	State string
	// Same, when not nil, tells whether two files of two paths are one
	// thing renamed, by what they hold: a map by the IDs of its canvas and
	// central topic. With it, a file deleted on one side and changed on
	// the other, whose side that deleted it has a new file that is the
	// same, is merged into that (Merge) and not brought back.
	Same func(from, to string, old, renamed []byte) bool
	// Store, when not nil, is where the commits are kept in place of
	// GitHub (WebDAV): Repo then only tells its state from another's.
	Store Store
	// Replace syncs this folder as the latest (a move to another place,
	// switch.go): the place's files are taken as known, so that what
	// differs here is sent and what is there alone is taken out. Never
	// for a device joining a place, which merges.
	Replace bool
	// Lock, when not nil, is left in the commit of this sync: the place
	// is left for Lock's, and the other devices stop syncing with it.
	Lock *Moved
	// Switching is a sync of a device moving to this place: a lock found
	// is lifted, not obeyed (the device moves back to a place it left).
	Switching bool
	// meter is what GitHub says of the calls left, through one Sync.
	meter *meter
}

// where is what the sync is with, as the user knows it.
func (cfg Config) where() string {
	if cfg.Store != nil {
		return cfg.Store.Name()
	}
	return "GitHub"
}

// Reserve is how many of the hour's calls a sync leaves the token's user:
// GitHub counts them for the user, all tokens together (5000 an hour),
// and a sync of many files took them all, so that nothing else of the
// account went through, a release among them.
const Reserve = 500

// meter keeps what GitHub's answers say of the calls left to the token's
// user, and when they are counted anew.
type meter struct {
	mu    sync.Mutex
	known bool
	left  int
	reset time.Time
}

func (m *meter) note(h http.Header) {
	if m == nil {
		return
	}
	left, err := strconv.Atoi(h.Get("X-RateLimit-Remaining"))
	if err != nil {
		return
	}
	at, _ := strconv.ParseInt(h.Get("X-RateLimit-Reset"), 10, 64)
	m.mu.Lock()
	m.known, m.left, m.reset = true, left, time.Unix(at, 0)
	m.mu.Unlock()
}

// stop is the error that stops a sync for what is left, nil while there
// is enough: spared below Reserve, used up at none (a call alongside met
// the limit, and said 0 left).
func (m *meter) stop() *LimitError {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.known || m.left >= Reserve {
		return nil
	}
	return &LimitError{Reset: m.reset, Spared: m.left > 0}
}

// LimitError says the calls GitHub allows the token's user in an hour are
// used up, or (Spared) that the sync stopped short of using them up. The
// sync goes on after Reset, from where it was.
type LimitError struct {
	Reset  time.Time
	Spared bool
	By     string // a store's name (Store), "" for GitHub
}

func (e *LimitError) Error() string {
	when := "稍后"
	if !e.Reset.IsZero() {
		when = e.Reset.Local().Format("15:04") + " 后"
	}
	if e.By != "" {
		return e.By + " 限制了一段时间里的请求次数，" + when + "自动接着同步"
	}
	if e.Spared {
		return "这个 GitHub 账号这一小时的调用次数快用完了，剩下的留给别的用途，" + when + "自动接着同步"
	}
	return "这个 GitHub 账号这一小时的调用次数用完了（每小时 5000 次，整个账号共用），" + when + "自动接着同步"
}

// RetryAfter is when a sync that failed for GitHub's limit is worth
// trying again, zero for another failure.
func RetryAfter(err error) time.Time {
	var e *LimitError
	if errors.As(err, &e) {
		if e.Reset.IsZero() {
			return time.Now().Add(10 * time.Minute)
		}
		return e.Reset.Add(5 * time.Second)
	}
	return time.Time{}
}

// local is where a file of the repository, by its path, is on this
// computer: in the folder synced, or in the folder mounted at its path.
func (c Config) local(dir, p string) string {
	for prefix, d := range c.Mounts {
		if strings.HasPrefix(p, prefix+"/") {
			return filepath.Join(d, filepath.FromSlash(strings.TrimPrefix(p, prefix+"/")))
		}
	}
	return filepath.Join(dir, filepath.FromSlash(p))
}

// MergeInfo is when the versions merged were, to tell the user which is
// which: the last sync, which both had; the local file's last change; the
// repository's last commit of it, and the computer that made it, as its
// message names it ("" when not found).
type MergeInfo struct {
	BaseAt, LocalAt, RemoteAt time.Time
	RemoteFrom                string
}

func (c Config) branch() string {
	if c.Branch == "" {
		return "main"
	}
	return c.Branch
}

func (c Config) api() string {
	if c.API == "" {
		return "https://api.github.com"
	}
	return strings.TrimRight(c.API, "/")
}

// Result tells what a sync did.
type Result struct {
	Pulled, Pushed, Deleted int
	// Written are the local files the sync wrote or removed, slash
	// separated and relative to the folder.
	Written []string
	// Merged are the files changed on both sides and merged; Conflicts
	// those kept apart, the repository's as a copy; Skipped those too
	// large to sync.
	Merged, Conflicts, Skipped []string
	// Unwritten are the repository's files that could not be written or
	// removed here (a name this system refuses, a folder that may not be
	// written in): left as they are on both sides, and tried again.
	Unwritten []string
	// Renamed are the files that went under another name, by the name
	// they had: a map renamed on one computer and changed on the other,
	// merged into the new name (and among Merged), or renamed on the
	// other computer alone.
	Renamed map[string]string
	Commit  string
}

// Synced reports whether anything moved.
func (r Result) Synced() bool { return r.Pulled+r.Pushed+r.Deleted > 0 }

// Repo is what Check finds of the repository.
type Repo struct {
	FullName      string `json:"full_name"`
	Private       bool   `json:"private"`
	DefaultBranch string `json:"default_branch"`
	Permissions   struct {
		Push bool `json:"push"`
	} `json:"permissions"`
}

// Check reads the repository, to tell whether the token reaches it and
// may write to it.
func Check(ctx context.Context, cfg Config) (*Repo, error) {
	var r Repo
	if err := cfg.call(ctx, "GET", "", nil, &r); err != nil {
		return nil, cfg.explain(ctx, err)
	}
	if !r.Permissions.Push {
		return &r, errors.New("令牌能看到这个仓库，但不能写入：在 GitHub 编辑这个令牌，Repository permissions → Contents 选 Read and write")
	}
	return &r, nil
}

// explain says why the repository was not found: GitHub answers 404, not
// 403, for a private repository the token may not reach, so that whether
// it exists is not told. The token's account tells which it is.
func (cfg Config) explain(ctx context.Context, err error) error {
	var e *apiError
	if status(err) != 404 || errors.As(err, &e) && e.Object {
		return err
	}
	var me struct{ Login string }
	if cfg.request(ctx, "GET", "/user", nil, &me) != nil || me.Login == "" {
		return err
	}
	owner, _, _ := strings.Cut(cfg.Repo, "/")
	if !strings.EqualFold(owner, me.Login) {
		return fmt.Errorf("令牌属于 %s，找不到 %s：检查仓库名是否写对", me.Login, cfg.Repo)
	}
	// The repositories the token reaches, which a fine-grained token's
	// list is limited to.
	var repos []struct {
		FullName string `json:"full_name"`
	}
	seen := "看不到任何仓库"
	if cfg.request(ctx, "GET", "/user/repos?per_page=100&affiliation=owner", nil, &repos) == nil && len(repos) > 0 {
		var names []string
		for _, r := range repos {
			if strings.EqualFold(r.FullName, cfg.Repo) {
				// It is listed, yet not found: the name differs in a way
				// not seen, as a character that does not show.
				return fmt.Errorf("令牌能访问 %s，但 GitHub 按填写的名字找不到它：把仓库名删掉重新输入一次", r.FullName)
			}
			names = append(names, r.FullName)
		}
		seen = "只能看到：" + strings.Join(names, "、")
	}
	return fmt.Errorf("令牌（%s）有效，但没有授权访问 %s，%s。在 GitHub 编辑这个令牌（Settings → Developer settings → Fine-grained tokens）："+
		"Repository access 选「Only select repositories」并勾上这个仓库（仓库在令牌之后新建的，要再勾一次），"+
		"Repository permissions → Contents 选 Read and write", me.Login, cfg.Repo, seen)
}

// Clean takes out of a repository's name or a token what pasting brings
// along and does not show: spaces, line breaks, zero-width characters.
func Clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) || !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, s)
}

// Included tells whether a file of the folder, by its slash-separated
// relative path, is synced: maps, their assets, the library and the
// skills of the AI agents (.skills, internal/skills), but not what can be
// made again, as the library's vectors, nor hidden files (the skills'
// trash among them).
func Included(rel string) bool {
	// On Windows a name of the repository with a backslash or a colon is
	// no file's name: joined to the folder, a\..\..\x leaves it.
	if runtime.GOOS == "windows" && strings.ContainsAny(rel, `\:`) {
		return false
	}
	parts := strings.Split(rel, "/")
	for i, p := range parts {
		if strings.HasPrefix(p, ".") && !(i == 0 && (p == ".library" || p == ".skills") && len(parts) > 1) {
			return false
		}
	}
	base := parts[len(parts)-1]
	for _, p := range parts { // what a skill's program installs, made again
		if p == "node_modules" || p == "__pycache__" {
			return false
		}
	}
	switch {
	case rel == ".library/vectors.json", strings.HasSuffix(base, ".tmp"), base == "Thumbs.db", base == "desktop.ini":
		return false
	}
	return true
}

// state is what the last sync left.
type state struct {
	Repo   string            `json:"repo"`
	Branch string            `json:"branch"`
	Commit string            `json:"commit"`
	Tree   string            `json:"tree,omitempty"` // the commit's tree, not asked for again
	Base   map[string]string `json:"base"`           // path → blob SHA both sides had
	// Hashes are the local files' SHAs, by their size and time, so that
	// unchanged files are not read again.
	Hashes map[string]cached `json:"hashes"`
	At     time.Time         `json:"at"`
	// Sent are the blobs a sync uploaded and did not commit, for it did
	// not end: the next does not upload them again. A sync of many files
	// that failed at the last began again at the first, each a call.
	Sent map[string]bool `json:"sent,omitempty"`
	// Exec are the files the repository says may be run (mode 100755), as
	// of Commit: a skill's script came to the other computer as a text.
	Exec map[string]bool `json:"exec,omitempty"`
}

type cached struct {
	Size int64     `json:"size"`
	Mod  time.Time `json:"mod"`
	SHA  string    `json:"sha"`
}

// statePath is the file the state of dir's sync is kept in.
func (cfg Config) statePath(dir string) string {
	if cfg.State != "" {
		return cfg.State
	}
	return filepath.Join(dir, filepath.FromSlash(stateFile))
}

// Adopt moves the state a sync before 0.105.2 kept in the folder to
// state, where it is kept now, when there is none there yet: so that
// the first sync after is not one of two sides that know nothing of each
// other. Moved, not copied: left in the folder it would go on with it,
// to another computer. It reports whether it did.
func Adopt(dir, state string) bool {
	old := filepath.Join(dir, filepath.FromSlash(stateFile))
	data, err := os.ReadFile(old)
	if err != nil || state == "" {
		return false
	}
	if _, err := os.Stat(state); err == nil {
		return false
	}
	if writeAtomic(state, data) != nil {
		return false
	}
	_ = os.Remove(old)
	_ = os.Remove(filepath.Dir(old)) // the folder, when nothing else is in it
	return true
}

func loadState(dir string, cfg Config) *state {
	s := &state{}
	if data, err := os.ReadFile(cfg.statePath(dir)); err == nil {
		_ = json.Unmarshal(data, s)
	}
	if s.Repo != cfg.Repo || s.Branch != cfg.branch() {
		// Another repository: nothing is known in common.
		s = &state{Repo: cfg.Repo, Branch: cfg.branch(), Hashes: s.Hashes}
	}
	if s.Base == nil {
		s.Base = map[string]string{}
	}
	if s.Hashes == nil {
		s.Hashes = map[string]cached{}
	}
	return s
}

// strange tells whether the folder scanned has none of the files the
// state remembers of it, of three or more, by their names and by what
// is in them (files moved to other names, a folder renamed, are the
// folder still): those of the folder itself, not of what is mounted in
// it, which has its own place.
func (s *state) strange(local map[string]string, mounts map[string]string) bool {
	here := map[string]bool{}
	for _, sha := range local {
		here[sha] = true
	}
	known := 0
	for p, sha := range s.Base {
		if here[sha] {
			return false
		}
		mounted := false
		for prefix := range mounts {
			mounted = mounted || strings.HasPrefix(p, prefix+"/")
		}
		if mounted || p == marker {
			continue
		}
		if _, here := local[p]; here {
			return false
		}
		known++
	}
	return known >= 3
}

func (s *state) save(dir string, cfg Config) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(cfg.statePath(dir), data)
}

// blobSHA is git's SHA of a file's content.
func blobSHA(data []byte) string {
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", len(data))
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

// scan finds the folder's files and their SHAs, and the mounted
// folders', under their paths.
// exec are those that may be run (none on Windows, which has no such bit).
func scan(dir string, s *state, mounts map[string]string, largest int64) (files map[string]string, skipped []string, held, exec map[string]bool, err error) {
	files, held, exec = map[string]string{}, map[string]bool{}, map[string]bool{}
	hashes := map[string]cached{}
	// What cannot be read is not gone: it is as it was when both sides
	// last agreed, so that the sync neither deletes it from the repository
	// (and then from the other computer) nor sends it. A file locked by
	// another program, a folder whose permission was lost, a file the
	// cloud has not brought down were all read as deleted. Such a path is
	// held: this round leaves it be on both sides (syncOnce).
	asBefore := func(rel string, dir bool) {
		if !dir {
			held[rel] = true
			if sha, ok := s.Base[rel]; ok {
				files[rel] = sha
			}
			return
		}
		for path, sha := range s.Base {
			if strings.HasPrefix(path, rel+"/") {
				files[path], held[path] = sha, true
			}
		}
	}
	walk := func(root, prefix string, top bool) error {
		// A folder that is a link is walked where it leads: WalkDir does
		// not follow its root, and found such a folder empty.
		if r, err := filepath.EvalSymlinks(root); err == nil {
			root = r
		}
		return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			rel, _ := filepath.Rel(root, p)
			rel = filepath.ToSlash(rel)
			if rel == "." {
				if err != nil && prefix != "" { // a folder mounted, not read: all of it as before
					asBefore(prefix, true)
					return nil
				}
				return err // the folder itself not read: no sync, rather than one of nothing
			}
			if prefix != "" {
				rel = prefix + "/" + rel
			}
			if err != nil {
				if !errors.Is(err, fs.ErrNotExist) {
					asBefore(rel, d == nil || d.IsDir())
				}
				return nil
			}
			if d.IsDir() {
				if _, mounted := mounts[rel]; top && mounted { // its own folder is elsewhere
					return filepath.SkipDir
				}
				if !Included(rel + "/x") {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.Type().IsRegular() || !Included(rel) {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				if !errors.Is(err, fs.ErrNotExist) {
					asBefore(rel, false)
				}
				return nil
			}
			if info.Size() > largest {
				skipped = append(skipped, rel)
				return nil
			}
			if runtime.GOOS != "windows" && info.Mode()&0o111 != 0 {
				exec[rel] = true
			}
			if c, ok := s.Hashes[rel]; ok && c.Size == info.Size() && c.Mod.Equal(info.ModTime()) {
				files[rel], hashes[rel] = c.SHA, c
				return nil
			}
			sha, err := fileSHA(p, info.Size()) // a piece at a time: a video of a gigabyte
			if err != nil {
				if !errors.Is(err, fs.ErrNotExist) {
					asBefore(rel, false)
				}
				return nil
			}
			files[rel], hashes[rel] = sha, cached{info.Size(), info.ModTime(), sha}
			return nil
		})
	}
	err = walk(dir, "", true)
	for prefix, d := range mounts {
		switch _, e := os.Stat(d); {
		case e == nil && err == nil:
			err = walk(d, prefix, false)
		case e != nil && !errors.Is(e, fs.ErrNotExist): // there, and not to be looked at
			asBefore(prefix, true)
		case e != nil && mountKnown(s, prefix):
			// Not there, though its files were synced: a link to a disk
			// not mounted, a folder moved. Read as empty, every skill was
			// deleted from the repository and the other computers; it is
			// held as it was, as what cannot be read (0.114.1).
			asBefore(prefix, true)
		}
	}
	s.Hashes = hashes
	return files, skipped, held, exec, err
}

// mountKnown tells whether the last sync had files of a mounted folder.
func mountKnown(s *state, prefix string) bool {
	for p := range s.Base {
		if strings.HasPrefix(p, prefix+"/") {
			return true
		}
	}
	return false
}

// Sync merges the folder dir and the repository, as the package says.
// progress, when not nil, is told what is being done.
func Sync(ctx context.Context, dir string, cfg Config, progress func(string)) (Result, error) {
	if progress == nil {
		progress = func(string) {}
	}
	if cfg.meter == nil {
		cfg.meter = &meter{}
	}
	var res Result
	// A file is said once though two tries each did something with it: a
	// map merged, the branch moved, and merged again was told as two maps.
	add := func(to *[]string, more []string) {
		for _, p := range more {
			if !slices.Contains(*to, p) {
				*to = append(*to, p)
			}
		}
	}
	for attempt := 0; ; attempt++ {
		r, err := syncOnce(ctx, dir, cfg, progress)
		res.Pulled += r.Pulled
		res.Pushed += r.Pushed
		res.Deleted += r.Deleted
		add(&res.Written, r.Written)
		add(&res.Merged, r.Merged)
		add(&res.Conflicts, r.Conflicts)
		res.Skipped, res.Unwritten, res.Commit = r.Skipped, r.Unwritten, r.Commit
		for from, to := range r.Renamed {
			if res.Renamed == nil {
				res.Renamed = map[string]string{}
			}
			res.Renamed[from] = to
		}
		// Another device pushed in between: merge again with its commit.
		if errors.Is(err, errMoved) && attempt < 3 {
			continue
		}
		return res, err
	}
}

var errMoved = errors.New("同步的时候另一台电脑也在上传，这一轮没传上去，下一轮接着同步")

// How a file changed on both sides came out.
const (
	mergeApart     = iota // not merged: the two are kept apart
	mergeDone             // merged into the folder
	mergeLater            // it changed again meanwhile: left for the next sync
	mergeUnwritten        // merged, and the folder would not take it
)

func syncOnce(ctx context.Context, dir string, cfg Config, progress func(string)) (Result, error) {
	var res Result
	now := time.Now
	if cfg.Now != nil {
		now = cfg.Now
	}
	dir = filepath.Clean(dir)
	s := loadState(dir, cfg)
	progress("正在检查本地文件…")
	local, skipped, held, lexec, err := scan(dir, s, cfg.Mounts, cfg.Largest())
	if err != nil {
		return res, err
	}
	res.Skipped = skipped
	// What a sync wrote and worked out is kept though it fails: the files
	// it wrote are told (the app reads them), and the hashes the scan
	// made are not made again. A first sync of a large folder that failed
	// while pulling read and hashed every file anew two minutes later.
	var mu sync.Mutex // of what the files' work, a few at a time, writes
	var written []string
	wrote := func(paths ...string) {
		mu.Lock()
		written = append(written, paths...)
		mu.Unlock()
	}
	var rebased [][3]string // a file renamed here as the repository has it: from, to, the blob there
	fail := func(err error) (Result, error) {
		res.Written = written
		for _, r := range rebased {
			delete(s.Base, r[0])
			s.Base[r[1]] = r[2]
		}
		for _, p := range written {
			delete(s.Hashes, p)
		}
		_ = s.save(dir, cfg)
		return res, err
	}
	// A folder that has none of the files it had at the last sync is not
	// that folder gone empty, as far as can be told: it is another folder
	// at its path, or a disk that is not there. Nothing is then known in
	// common, and the two sides are put together, nothing deleted. (Who
	// did empty the folder gets the files back, and deletes them where
	// they are meant to be gone.)
	if s.strange(local, cfg.Mounts) {
		s.Commit, s.Tree, s.Base, s.Sent, s.Exec = "", "", map[string]string{}, nil, nil
	}

	progress("正在读取" + cfg.where() + "上的文件…")
	// Not found here is the repository or the token, which explain tells
	// apart; a blob or a tree not found later is not.
	head, err := cfg.head(ctx)
	if err != nil {
		return fail(cfg.explain(ctx, err))
	}
	if head == "" { // an empty repository, or no such branch yet
		if head, err = cfg.start(ctx); err != nil {
			return fail(cfg.explain(ctx, err))
		}
	}
	var remote map[string]string
	var rexec map[string]bool // the repository's files that may be run
	var tree string
	if cfg.Store != nil && s.Commit != "" && head != s.Commit {
		// A store whose last commit can be written over: one that does not
		// come from this computer's last is two computers' writes crossed,
		// and what the other side lacks of here was not deleted there.
		if ok, err := cfg.Store.descends(ctx, head, s.Commit); err != nil {
			return fail(err)
		} else if !ok {
			s.Commit, s.Tree, s.Base, s.Sent = "", "", map[string]string{}, nil
		}
	}
	if head == s.Commit {
		remote, rexec = s.Base, s.Exec // unchanged since the last sync
	} else {
		if remote, rexec, tree, err = cfg.tree(ctx, head); err != nil {
			return fail(err)
		}
	}
	// The lock of a place left (switch.go): obeyed, or lifted by a device
	// moving here. It is never a file of the folder.
	lockSHA := remote[movedFile]
	if lockSHA != "" {
		remote = maps.Clone(remote)
		delete(remote, movedFile)
		if !cfg.Switching {
			return fail(cfg.movedError(ctx, lockSHA))
		}
	}
	// This folder the latest: the place's files as though both had them.
	if cfg.Replace && head != s.Commit {
		s.Base, s.Exec = maps.Clone(remote), maps.Clone(rexec)
	}

	// The merge.
	paths := map[string]bool{}
	for _, m := range []map[string]string{s.Base, local, remote} {
		for p := range m {
			paths[p] = true
		}
	}
	var pull, push, unlink, drop []string // drop: delete in the repository
	merged := map[string]string{}
	keep := func(p, sha string) {
		if sha != "" {
			merged[p] = sha
		}
	}
	type conflict struct{ path, base, local, remote string }
	var conflicts []conflict
	// again is set when a path was left as it was though the repository
	// has another version of it: the commit is then not remembered as
	// read, so that the next sync reads the repository anew and sees it.
	// (Remembered, with the path's base moved to the repository's, the
	// file here read as changed here alone once it could be read again,
	// and was sent over the other computer's work.)
	again := false
	leave := func(p string) {
		mu.Lock()
		defer mu.Unlock()
		if b := s.Base[p]; b != "" {
			merged[p] = b
		} else {
			delete(merged, p)
		}
		again = true
	}
	// A path that cannot be written here is left, and said: one such path
	// (a name this system refuses, a folder that may not be written in)
	// failed the whole sync at the pull, each time, and nothing went up.
	unwritten := func(p string) {
		leave(p)
		mu.Lock()
		res.Unwritten = append(res.Unwritten, p)
		mu.Unlock()
	}
	var goneHere, goneThere []string // deleted on one side, changed on the other
	for p := range paths {
		if slices.Contains(skipped, p) {
			keep(p, remote[p])
			continue
		}
		b, l, r := s.Base[p], local[p], remote[p]
		if held[p] { // not read this round: neither sent, pulled nor deleted
			keep(p, b)
			again = again || r != b
			continue
		}
		switch {
		case l == r:
			keep(p, l)
		case l == b: // changed in the repository only
			if r == "" {
				unlink = append(unlink, p)
			} else {
				pull = append(pull, p)
				keep(p, r)
			}
		case r == b: // changed here only
			if l == "" {
				drop = append(drop, p)
			} else {
				push = append(push, p)
				keep(p, l)
			}
		case l == "": // deleted here, changed there: kept
			pull = append(pull, p)
			keep(p, r)
			goneHere = append(goneHere, p)
		case r == "": // deleted there, changed here: kept
			push = append(push, p)
			keep(p, l)
			goneThere = append(goneThere, p)
		default:
			conflicts = append(conflicts, conflict{p, b, l, r})
			keep(p, l)
		}
	}
	slices.Sort(pull)
	slices.Sort(push)
	slices.Sort(goneHere)
	slices.Sort(goneThere)

	// The blobs read before they are pulled, to tell a rename: not asked
	// for twice.
	fetched := map[string][]byte{}
	blob := func(sha string) ([]byte, error) {
		mu.Lock()
		data, ok := fetched[sha]
		delete(fetched, sha)
		mu.Unlock()
		if ok {
			return data, nil
		}
		return cfg.blob(ctx, sha)
	}
	// baseOf is the version both had, nil for none: one the repository
	// has no more (made anew, its history rewritten) is none, not a
	// failure of every sync from then on.
	baseOf := func(sha string) ([]byte, error) {
		if sha == "" {
			return nil, nil
		}
		old, err := cfg.blob(ctx, sha)
		if status(err) == 404 {
			return nil, nil
		}
		return old, err
	}

	// A file deleted on one side and changed on the other is kept, which
	// is right of a file deleted. But a map renamed is deleted under one
	// name and new under another (and a map is renamed by a change of its
	// central topic): the old name came back with the other computer's
	// changes, and the map was two. Where the side that deleted it has a
	// new file that is the same thing (Config.Same: a map of the same
	// IDs), the other's changes are merged into that, and the old name
	// goes.
	if cfg.Same != nil && cfg.Merge != nil && len(goneHere)+len(goneThere) > 0 {
		var newHere, newThere []string
		for p := range paths {
			if s.Base[p] != "" || held[p] || slices.Contains(skipped, p) {
				continue
			}
			switch l, r := local[p], remote[p]; {
			case l != "" && r == "":
				newHere = append(newHere, p)
			case l == "" && r != "":
				newThere = append(newThere, p)
			}
		}
		slices.Sort(newHere)
		slices.Sort(newThere)
		const most = 40 // a first sync is no rename: not every new file is read for one
		taken := map[string]bool{}
		without := func(list []string, p string) []string {
			return slices.DeleteFunc(list, func(x string) bool { return x == p })
		}
		renamed := func(from, to string) {
			if res.Renamed == nil {
				res.Renamed = map[string]string{}
			}
			res.Renamed[from] = to
			res.Merged = append(res.Merged, to)
		}
		when := func(here, there string) MergeInfo {
			w := MergeInfo{BaseAt: s.At}
			if info, err := os.Stat(cfg.local(dir, here)); err == nil {
				w.LocalAt = info.ModTime()
			}
			w.RemoteAt, w.RemoteFrom = cfg.lastCommit(ctx, head, there)
			return w
		}
		// Renamed here to q, changed there as p.
		for _, p := range goneHere {
			if len(newHere) > most {
				break
			}
			var theirs []byte
			for _, q := range newHere {
				if taken[q] || path.Ext(q) != path.Ext(p) {
					continue
				}
				mine, err := os.ReadFile(cfg.local(dir, q))
				if err != nil || blobSHA(mine) != local[q] {
					continue
				}
				if theirs == nil {
					if theirs, err = cfg.blob(ctx, remote[p]); err != nil {
						return fail(err)
					}
					fetched[remote[p]] = theirs
				}
				if !cfg.Same(p, q, theirs, mine) {
					continue
				}
				old, err := baseOf(s.Base[p])
				if err != nil {
					return fail(err)
				}
				out, ok := cfg.Merge(q, old, mine, theirs, when(q, p))
				if !ok {
					break // kept as two, as before
				}
				taken[q] = true
				pull = without(pull, p)
				delete(fetched, remote[p])
				if !unchanged(cfg.local(dir, q), local[q]) { // changed while syncing: both wait
					leave(p)
					leave(q)
					push = without(push, q)
					break
				}
				if err := writeFile(cfg.local(dir, q), out, false); err != nil {
					leave(p)
					unwritten(q)
					push = without(push, q)
					break
				}
				wrote(q)
				delete(merged, p)
				drop = append(drop, p)
				renamed(p, q)
				break
			}
		}
		// Renamed there to q, changed here as p.
		for _, p := range goneThere {
			if len(newThere) > most {
				break
			}
			mine, err := os.ReadFile(cfg.local(dir, p))
			if err != nil || blobSHA(mine) != local[p] {
				continue
			}
			for _, q := range newThere {
				if taken[q] || path.Ext(q) != path.Ext(p) {
					continue
				}
				theirs, ok := fetched[remote[q]]
				if !ok {
					if theirs, err = cfg.blob(ctx, remote[q]); err != nil {
						return fail(err)
					}
					fetched[remote[q]] = theirs
				}
				if !cfg.Same(p, q, mine, theirs) {
					continue
				}
				old, err := baseOf(s.Base[p])
				if err != nil {
					return fail(err)
				}
				out, ok := cfg.Merge(q, old, mine, theirs, when(p, q))
				if !ok || !holdable(q) || !writable(cfg.local(dir, q)) {
					break // kept as two, as before
				}
				taken[q] = true
				pull, push = without(pull, q), without(push, p)
				delete(fetched, remote[q])
				if !unchanged(cfg.local(dir, p), local[p]) { // changed while syncing: both wait
					leave(p)
					leave(q)
					break
				}
				if err := writeFile(cfg.local(dir, q), out, rexec[q]); err != nil {
					leave(p)
					unwritten(q)
					break
				}
				_ = os.Remove(cfg.local(dir, p))
				emptied(filepath.Dir(cfg.local(dir, p)), cfg.root(dir, p))
				wrote(p, q)
				rebased = append(rebased, [3]string{p, q, remote[q]})
				delete(merged, p)
				push = append(push, q)
				slices.Sort(push)
				renamed(p, q)
				break
			}
		}
	}

	// From the repository.
	if len(pull) > 0 {
		progress(fmt.Sprintf("正在下载 %d 个文件…", len(pull)))
	}
	pulled := map[string]bool{}
	if err := cfg.each(ctx, pull, func(p string) error {
		// What was written stays, and is not asked for again: a download
		// stopped goes on from where it was by itself.
		if err := cfg.meter.stop(); err != nil {
			return err
		}
		full := cfg.local(dir, p)
		if !holdable(p) || !writable(full) { // told before it is asked for: no call for it
			unwritten(p)
			return nil
		}
		mu.Lock()
		_, got := fetched[remote[p]]
		mu.Unlock()
		if big, ok := cfg.streams(); ok && !got && !strings.HasSuffix(p, ".json") {
			// What is not merged comes a piece at a time, a video too.
			if !unchanged(full, local[p]) {
				leave(p)
				return nil
			}
			var local *localError
			switch err := big.getFile(ctx, remote[p], full, rexec[p]); {
			case errors.As(err, &local):
				unwritten(p)
				return nil
			case err != nil:
				return err
			}
			wrote(p)
			mu.Lock()
			pulled[p] = true
			mu.Unlock()
			return nil
		}
		data, err := blob(remote[p])
		if err != nil {
			return err
		}
		if !unchanged(full, local[p]) {
			leave(p) // changed while syncing: the next sync takes it, against what both had
			return nil
		}
		if err := writeFile(full, data, rexec[p]); err != nil {
			unwritten(p)
			return nil
		}
		wrote(p)
		mu.Lock()
		pulled[p] = true
		mu.Unlock()
		return nil
	}); err != nil {
		return fail(err)
	}
	res.Pulled = len(pulled)
	// A map only renamed on the other computer comes as a file deleted
	// and a new one: said in Renamed too, so that what this computer
	// keeps by the old name (the map open, its versions) follows it. Both
	// files are as the repository has them; nothing is merged.
	var came []string // new there, pulled
	if cfg.Same != nil {
		for q := range pulled {
			if s.Base[q] == "" && local[q] == "" {
				came = append(came, q)
			}
		}
		slices.Sort(came)
	}
	const mostCame = 40 // a first sync is no rename: not every new file is read for one
	cameData := map[string][]byte{}
	sameAs := func(p string, old []byte) string {
		for _, q := range came {
			if path.Ext(q) != path.Ext(p) {
				continue
			}
			data, ok := cameData[q]
			if !ok {
				data, _ = os.ReadFile(cfg.local(dir, q))
				cameData[q] = data
			}
			if data != nil && cfg.Same(p, q, old, data) {
				return q
			}
		}
		return ""
	}
	for _, p := range unlink {
		full := cfg.local(dir, p)
		if !unchanged(full, local[p]) {
			leave(p)
			continue
		}
		var old []byte
		if len(came) > 0 && len(came) <= mostCame && slices.ContainsFunc(came, func(q string) bool { return path.Ext(q) == path.Ext(p) }) {
			old, _ = os.ReadFile(full)
		}
		if err := os.Remove(full); err != nil && !errors.Is(err, fs.ErrNotExist) {
			// Not removed, it is as it was: forgotten, the next sync read
			// it as new here and sent back what the other computer deleted.
			unwritten(p)
			continue
		}
		emptied(filepath.Dir(full), cfg.root(dir, p))
		wrote(p)
		res.Deleted++
		if old != nil {
			if q := sameAs(p, old); q != "" {
				if res.Renamed == nil {
					res.Renamed = map[string]string{}
				}
				res.Renamed[p] = q
				came = slices.DeleteFunc(came, func(x string) bool { return x == q })
			}
		}
	}
	// A file the repository says may be run, here too: one that came
	// before its mode did, or whose mode alone changed.
	if runtime.GOOS != "windows" {
		for p := range rexec {
			if local[p] != "" && !lexec[p] && !held[p] && !pulled[p] && merged[p] != "" {
				if info, err := os.Stat(cfg.local(dir, p)); err == nil {
					_ = os.Chmod(cfg.local(dir, p), runnable(info.Mode().Perm()))
				}
			}
		}
	}

	for _, c := range conflicts {
		data, err := cfg.blob(ctx, c.remote)
		if err != nil {
			return fail(err)
		}
		full := cfg.local(dir, c.path)
		if newer, ok := newerClip(full, c.path, data); ok {
			if newer { // the repository's edit of the clip is the newer
				if err := writeFile(full, data, rexec[c.path]); err != nil {
					unwritten(c.path)
					continue
				}
				merged[c.path] = c.remote
				res.Pulled++
				wrote(c.path)
			} else {
				push = append(push, c.path)
			}
			continue
		}
		how, err := cfg.merge(ctx, dir, c.path, c.local, data, head, s.At, func() ([]byte, error) { return baseOf(c.base) })
		if err != nil {
			return fail(err)
		}
		switch how {
		case mergeDone:
			res.Merged = append(res.Merged, c.path)
			wrote(c.path)
			push = append(push, c.path)
			continue
		case mergeLater:
			// Edited while it was merged: as it is, against what both had,
			// the next time. Kept apart as a conflict instead, the copy was
			// then merged with no version both came from: what was deleted
			// came back, and every difference was asked about.
			leave(c.path)
			continue
		case mergeUnwritten:
			unwritten(c.path)
			continue
		}
		cp := conflictCopy(c.path, now())
		if err := writeFile(cfg.local(dir, cp), data, false); err != nil {
			unwritten(c.path)
			continue
		}
		res.Conflicts = append(res.Conflicts, c.path)
		wrote(cp)
		merged[cp] = c.remote
		push = append(push, c.path, cp)
	}

	// To the repository. A file that may be run here and is not said so
	// there goes up as its mode alone: the blob is there.
	var modes []string
	if runtime.GOOS != "windows" {
		for p := range lexec {
			if !rexec[p] && !held[p] && local[p] != "" && local[p] == remote[p] && merged[p] == local[p] {
				modes = append(modes, p)
			}
		}
		slices.Sort(modes)
	}
	exec := map[string]bool{} // what the repository says may be run, after this sync
	for p := range rexec {
		if merged[p] != "" {
			exec[p] = true
		}
	}
	extra := cfg.lockEntries(lockSHA)
	if len(push)+len(drop)+len(modes)+len(extra) > 0 {
		progress(fmt.Sprintf("正在上传 %d 个文件…", len(push)))
		entries := slices.Clone(extra)
		if s.Sent == nil {
			s.Sent = map[string]bool{}
		}
		// The blobs the branch has are not sent again: a map renamed took
		// its pictures' folder along, and each picture was uploaded anew
		// under its new path, a call each.
		have := map[string]bool{}
		for _, sha := range remote {
			have[sha] = true
		}
		sentN := 0
		big, streams := cfg.streams()
		if err := cfg.each(ctx, push, func(p string) error {
			// A large file goes a piece at a time, under the SHA it was
			// scanned with; changed since, it waits for the next round.
			if n := sizeOf(cfg.local(dir, p)); streams && n >= streamFrom && local[p] != "" {
				sha := local[p]
				run := lexec[p] || rexec[p]
				mu.Lock()
				sent := s.Sent[sha] || have[sha]
				mu.Unlock()
				if !sent {
					switch err := big.putFile(ctx, sha, cfg.local(dir, p), n); {
					case errors.Is(err, errChanged), errors.Is(err, fs.ErrNotExist):
						leave(p)
						return nil
					case err != nil:
						return err
					}
				}
				mu.Lock()
				s.Sent[sha] = true
				entries = append(entries, treeEntry{Path: p, SHA: &sha, Exec: run})
				merged[p], exec[p] = sha, run
				sentN++
				mu.Unlock()
				return nil
			}
			data, err := os.ReadFile(cfg.local(dir, p))
			if err != nil {
				leave(p) // gone or not to be read since it was scanned: the next sync
				return nil
			}
			sha := blobSHA(data)
			// Once said to be run, a file stays so: no computer takes it back.
			run := lexec[p] || rexec[p]
			if inline(data) { // with the tree, no call of its own
				text := string(data)
				mu.Lock()
				entries = append(entries, treeEntry{Path: p, Content: &text, Exec: run})
				merged[p], exec[p] = sha, run
				sentN++
				mu.Unlock()
				return nil
			}
			mu.Lock()
			sent := s.Sent[sha] || have[sha]
			mu.Unlock()
			if !sent {
				if err := cfg.meter.stop(); err != nil {
					return err
				}
				if sha, err = cfg.putBlob(ctx, data); err != nil {
					return err
				}
			}
			mu.Lock()
			s.Sent[sha] = true
			entries = append(entries, treeEntry{Path: p, SHA: &sha, Exec: run})
			merged[p], exec[p] = sha, run
			sentN++
			mu.Unlock()
			return nil
		}); err != nil {
			return fail(err)
		}
		for _, p := range modes {
			sha := local[p]
			entries = append(entries, treeEntry{Path: p, SHA: &sha, Exec: true})
			exec[p] = true
		}
		for _, p := range drop {
			entries = append(entries, treeEntry{Path: p})
			delete(exec, p)
		}
		if len(entries) > 0 {
			if tree == "" {
				tree = s.Tree
			}
			if tree == "" {
				if tree, err = cfg.treeOf(ctx, head); err != nil {
					return fail(err)
				}
			}
			commit, made, err := cfg.commit(ctx, head, tree, entries, message(sentN+len(modes), len(drop)))
			if err != nil {
				if c := status(err); c == 404 || c == 422 {
					s.Sent = nil // a blob kept from before is gone: all are sent again
				}
				return fail(err)
			}
			if err := cfg.move(ctx, head, commit); err != nil {
				return fail(err)
			}
			head, tree = commit, made
			res.Pushed, res.Deleted = sentN, res.Deleted+len(drop)
		}
	}
	res.Commit = head
	res.Written = written

	if tree != "" || head != s.Commit {
		s.Tree = tree
	}
	s.Commit, s.Base, s.Exec, s.At, s.Sent = head, merged, exec, now(), nil
	if len(s.Exec) == 0 {
		s.Exec = nil
	}
	if again {
		s.Commit = "" // the repository is read anew next time
	}
	// The files written are hashed again next time.
	for _, p := range res.Written {
		delete(s.Hashes, p)
	}
	return res, s.save(dir, cfg)
}

// holdable tells whether this system can hold a file of the path: on
// Windows not one with a part that ends in a dot or a space (it drops
// them without a word, and the file written is another's), that has what
// its names may not, or that is a device's name.
func holdable(p string) bool { return holdableOn(runtime.GOOS, p) }

func holdableOn(goos, p string) bool {
	if goos != "windows" {
		return true
	}
	for _, part := range strings.Split(p, "/") {
		if part == "" || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") ||
			strings.ContainsAny(part, `<>:"|?*\`) || strings.ContainsFunc(part, func(r rune) bool { return r < 32 }) {
			return false
		}
		name, _, _ := strings.Cut(strings.ToUpper(part), ".")
		switch name {
		case "CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
			"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
			return false
		}
	}
	return true
}

// writable tells whether a file can be written at the path, by making
// its folder and an empty file beside where it goes.
func writable(full string) bool {
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return false
	}
	tmp := full + ".sync.tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return false
	}
	f.Close()
	os.Remove(tmp)
	return true
}

// root is the folder a path of the repository is in here: the folder
// synced, or the one mounted at its path.
func (c Config) root(dir, p string) string {
	for prefix, d := range c.Mounts {
		if strings.HasPrefix(p, prefix+"/") {
			return filepath.Clean(d)
		}
	}
	return dir
}

// emptied removes the folders the sync left empty by removing a file, d
// and those above it, up to root: a folder renamed or deleted on one
// computer stayed on the other, empty, and showed among the projects. A
// folder that was empty before is not come to, and one with anything in
// it but what the system leaves there stays.
func emptied(d, root string) {
	for ; d != root && strings.HasPrefix(d, root+string(filepath.Separator)); d = filepath.Dir(d) {
		entries, err := os.ReadDir(d)
		if err != nil {
			return
		}
		for _, e := range entries {
			if n := e.Name(); e.IsDir() || n != ".DS_Store" && n != "Thumbs.db" && n != "desktop.ini" {
				return
			}
		}
		for _, e := range entries {
			_ = os.Remove(filepath.Join(d, e.Name()))
		}
		if os.Remove(d) != nil {
			return
		}
	}
}

func message(pushed, dropped int) string {
	host, _ := os.Hostname()
	m := fmt.Sprintf("MyMind 同步：%d 个文件", pushed)
	if dropped > 0 {
		m += fmt.Sprintf("，删除 %d 个", dropped)
	}
	if host != "" {
		m += "（" + host + "）"
	}
	return m
}

// unchanged tells whether a local file still has the SHA it was scanned
// with ("" for none).
func unchanged(full, sha string) bool {
	data, err := os.ReadFile(full)
	if err != nil {
		return sha == ""
	}
	return blobSHA(data) == sha
}

// newerClip tells, for a clip of the library, whether the repository's
// version, data, was edited after the local one; ok is false for other
// files.
func newerClip(full, p string, data []byte) (newer, ok bool) {
	// The maps' analyses and what was drawn of their topics, of the same
	// form, are taken as clips.
	if !strings.HasPrefix(p, ".library/clips/") && !strings.HasPrefix(p, ".library/maps/") &&
		!strings.HasPrefix(p, ".library/diagrams/") || path.Ext(p) != ".json" {
		return false, false
	}
	// A clip and a map's analysis say when they were updated, a set of
	// diagrams when it was drawn.
	type stamp struct {
		Updated time.Time `json:"updated"`
		Drawn   time.Time `json:"drawn"`
	}
	when := func(s stamp) time.Time {
		if s.Updated.IsZero() {
			return s.Drawn
		}
		return s.Updated
	}
	var theirs, ours stamp
	mine, err := os.ReadFile(full)
	if err != nil || json.Unmarshal(mine, &ours) != nil || json.Unmarshal(data, &theirs) != nil {
		return false, false
	}
	// With no time on either, neither is known to be the newer: a copy
	// is kept, as of any other file, and not this side's taken unsaid.
	if when(ours).IsZero() && when(theirs).IsZero() {
		return false, false
	}
	return when(theirs).After(when(ours)), true
}

// merge merges a file changed on both sides into the folder, by
// Config.Merge, and tells how it came out: mergeLater when the file
// changed again while syncing, which the next sync takes up. base reads
// the version both had.
func (cfg Config) merge(ctx context.Context, dir, p, local string, remote []byte, head string, baseAt time.Time, base func() ([]byte, error)) (int, error) {
	if cfg.Merge == nil {
		return mergeApart, nil
	}
	full := cfg.local(dir, p)
	mine, err := os.ReadFile(full)
	if err != nil || blobSHA(mine) != local {
		return mergeLater, nil
	}
	old, err := base()
	if err != nil {
		return mergeApart, err
	}
	when := MergeInfo{BaseAt: baseAt}
	if info, err := os.Stat(full); err == nil {
		when.LocalAt = info.ModTime()
	}
	when.RemoteAt, when.RemoteFrom = cfg.lastCommit(ctx, head, p)
	merged, ok := cfg.Merge(p, old, mine, remote, when)
	if !ok {
		return mergeApart, nil
	}
	if !unchanged(full, local) {
		return mergeLater, nil
	}
	if writeFile(full, merged, false) != nil {
		return mergeUnwritten, nil
	}
	return mergeDone, nil
}

// lastCommit is when the repository's file was last committed, and from
// which computer, as the sync's message names it ("…（host）"); zero
// when not found, which is no failure of the sync.
func (cfg Config) lastCommit(ctx context.Context, head, p string) (time.Time, string) {
	if cfg.Store != nil {
		return cfg.Store.lastCommit(ctx, head, p)
	}
	var commits []struct {
		Commit struct {
			Message   string `json:"message"`
			Committer struct {
				Date time.Time `json:"date"`
			} `json:"committer"`
		} `json:"commit"`
	}
	q := "/commits?per_page=1&sha=" + url.QueryEscape(head) + "&path=" + url.QueryEscape(p)
	if cfg.call(ctx, "GET", q, nil, &commits) != nil || len(commits) == 0 {
		return time.Time{}, ""
	}
	c := commits[0].Commit
	return c.Committer.Date, hostOf(c.Message)
}

// hostOf is the computer a sync's commit message names: "MyMind 同步：3 个
// 文件（MacBook-Pro）" is "MacBook-Pro".
func hostOf(msg string) string {
	msg = strings.TrimSpace(strings.SplitN(msg, "\n", 2)[0])
	if !strings.HasPrefix(msg, "MyMind 同步") || !strings.HasSuffix(msg, "）") {
		return ""
	}
	i := strings.LastIndex(msg, "（")
	if i < 0 {
		return ""
	}
	host := strings.TrimSuffix(msg[i+len("（"):], "）")
	return strings.TrimSuffix(host, ".local")
}

// conflictCopy names the copy of the repository's version of a file
// changed on both sides: "计划 (GitHub 冲突 2026-10-11 1504).mindmap.json".
func conflictCopy(p string, now time.Time) string {
	dir, base := path.Split(p)
	ext := path.Ext(base)
	if strings.HasSuffix(base, ".mindmap.json") {
		ext = ".mindmap.json"
	}
	return dir + strings.TrimSuffix(base, ext) + " (GitHub 冲突 " + now.Format("2006-01-02 1504") + ")" + ext
}

// CopyOf is the file a conflict copy was kept beside, by its name.
func CopyOf(p string) (original string, ok bool) {
	dir, base := filepath.Split(p)
	i := strings.LastIndex(base, " (GitHub 冲突 ")
	if i < 0 {
		return "", false
	}
	rest := base[i+len(" (GitHub 冲突 "):]
	j := strings.Index(rest, ")")
	if j != len("2006-01-02 1504") {
		return "", false
	}
	return dir + base[:i] + rest[j+1:], true
}

func writeAtomic(p string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return atomicfile.Write(p, data, 0o644)
}

// writeFile writes a file of the folder as writeAtomic does, with the
// mode of the file it takes the place of, and so that it may be run when
// the repository says so (exec): a skill's script, 0755 on one computer,
// was 0644 on the other, and 0644 here again once it came back changed.
func writeFile(p string, data []byte, exec bool) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	perm := os.FileMode(0o644)
	if info, err := os.Stat(p); err == nil && info.Mode().IsRegular() {
		perm = info.Mode().Perm()
	}
	if exec {
		perm = runnable(perm)
	}
	return atomicfile.Write(p, data, perm) // its mode as it is, whatever the umask
}

// runnable is a mode with leave to run for whoever may read.
func runnable(perm os.FileMode) os.FileMode { return perm | perm&0o444>>2 }

// each runs fn for the paths, a few at a time.
func (cfg Config) each(ctx context.Context, paths []string, fn func(string) error) error {
	sem := make(chan struct{}, 6)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var first error
	for _, p := range paths {
		if ctx.Err() != nil {
			break
		}
		mu.Lock()
		failed := first != nil
		mu.Unlock()
		if failed { // the rest would fail as it did, each a call
			break
		}
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer func() { <-sem; wg.Done() }()
			if err := fn(p); err != nil {
				mu.Lock()
				if first == nil {
					first = fmt.Errorf("%s: %w", p, err)
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if first == nil {
		first = ctx.Err()
	}
	return first
}

// The REST API.

type apiError struct {
	Status  int
	Message string
	// Object is set when what was asked for is a thing of the repository
	// (a blob, a tree, a commit), not the repository or its branch.
	Object bool
}

func (e *apiError) Error() string {
	switch e.Status {
	case 401:
		return "GitHub 授权无效或已过期，请在设置里重新填写令牌"
	case 403:
		if strings.Contains(strings.ToLower(e.Message), "rate limit") {
			return "GitHub 请求太频繁，稍后会自动再试"
		}
		return "令牌没有这个仓库的权限（需要 Contents 读写）：" + e.Message
	case 404:
		if e.Object { // the repository answered: it is there, and reached
			return "GitHub 仓库里少了同步要用的内容（仓库可能被重建过，或历史被改写过）"
		}
		return "找不到仓库，或令牌没有访问它的权限"
	}
	return fmt.Sprintf("GitHub 返回 %d：%s", e.Status, e.Message)
}

// call sends a request to the repository's API, path relative to it, and
// reads the JSON answer into out.
func (cfg Config) call(ctx context.Context, method, p string, in, out any) error {
	if cfg.Repo == "" || !strings.Contains(cfg.Repo, "/") {
		return errors.New("仓库应写成 owner/name")
	}
	return cfg.request(ctx, method, "/repos/"+cfg.Repo+p, in, out)
}

// request sends a request to the API, path from its root.
func (cfg Config) request(ctx context.Context, method, p string, in, out any) error {
	if cfg.Token == "" {
		return errors.New("还没有填写 GitHub 令牌")
	}
	// A large file takes its time on a slow line. No time is set for the
	// whole of a call: a file of 50 MB never came down in the two minutes
	// there were, and failed the sync each time with "context deadline
	// exceeded". A call is given up when nothing moves for a while, up or
	// down.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var stalled atomic.Bool
	timer := time.AfterFunc(idle, func() { stalled.Store(true); cancel() })
	defer timer.Stop()
	moved := func() { timer.Reset(idle) }
	silent := func(err error) error {
		if stalled.Load() {
			return fmt.Errorf("GitHub %s没有动静，网络太慢或断了：下一轮接着同步", idleSaid())
		}
		return err
	}
	var body io.Reader
	var sent []byte
	if in != nil {
		var err error
		if sent, err = json.Marshal(in); err != nil {
			return err
		}
		body = &pulse{bytes.NewReader(sent), moved}
	}
	req, err := http.NewRequestWithContext(ctx, method, cfg.api()+p, body)
	if err != nil {
		return err
	}
	if in != nil { // its length said, as of a reader the client knows
		req.ContentLength = int64(len(sent))
		req.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(&pulse{bytes.NewReader(sent), moved}), nil
		}
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := cfg.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return silent(fmt.Errorf("连不上 GitHub：%w", err))
	}
	defer resp.Body.Close()
	moved()
	data, err := io.ReadAll(io.LimitReader(&pulse{resp.Body, moved}, 200<<20))
	if err != nil {
		return silent(err)
	}
	cfg.meter.note(resp.Header)
	if resp.StatusCode >= 300 {
		var e struct{ Message string }
		_ = json.Unmarshal(data, &e)
		if (resp.StatusCode == 403 || resp.StatusCode == 429) &&
			(resp.Header.Get("X-RateLimit-Remaining") == "0" || resp.Header.Get("Retry-After") != "" || strings.Contains(strings.ToLower(e.Message), "rate limit")) {
			var reset time.Time
			if at, err := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64); err == nil && resp.Header.Get("X-RateLimit-Remaining") == "0" {
				reset = time.Unix(at, 0)
			} else if after, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil {
				reset = time.Now().Add(time.Duration(after) * time.Second)
			}
			return &LimitError{Reset: reset}
		}
		return &apiError{resp.StatusCode, e.Message, strings.Contains(p, "/git/") && !strings.Contains(p, "/git/ref")}
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

// idle is how long a call may go with nothing sent nor received.
var idle = 2 * time.Minute

func idleSaid() string {
	if idle >= time.Minute {
		return fmt.Sprintf("%d 分钟", int(idle/time.Minute))
	}
	return idle.String() + " "
}

// pulse reads, and says each time something was read.
type pulse struct {
	r    io.Reader
	beat func()
}

func (p *pulse) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	if n > 0 {
		p.beat()
	}
	return n, err
}

func status(err error) int {
	var e *apiError
	if errors.As(err, &e) {
		return e.Status
	}
	return 0
}

// head is the branch's commit, "" when the repository is empty or has no
// such branch.
func (cfg Config) head(ctx context.Context) (string, error) {
	if cfg.Store != nil {
		return cfg.Store.head(ctx)
	}
	var ref struct {
		Object struct{ SHA string } `json:"object"`
	}
	err := cfg.call(ctx, "GET", "/git/ref/heads/"+cfg.branch(), nil, &ref)
	if s := status(err); s == 404 || s == 409 {
		return "", nil
	}
	return ref.Object.SHA, err
}

// start makes the branch, with a first commit holding the marker file:
// the Git database API does not work in an empty repository.
func (cfg Config) start(ctx context.Context) (string, error) {
	if cfg.Store != nil {
		return cfg.Store.start(ctx)
	}
	var out struct {
		Commit struct{ SHA string } `json:"commit"`
	}
	err := cfg.call(ctx, "PUT", "/contents/"+marker, map[string]string{
		"message": "MyMind 同步",
		"content": base64.StdEncoding.EncodeToString([]byte("MyMind 的导图和收集的资料，由 MyMind 自动同步。\n")),
		"branch":  cfg.branch(),
	}, &out)
	return out.Commit.SHA, err
}

func (cfg Config) treeOf(ctx context.Context, commit string) (string, error) {
	if cfg.Store != nil {
		return cfg.Store.treeOf(ctx, commit)
	}
	var c struct {
		Tree struct{ SHA string } `json:"tree"`
	}
	err := cfg.call(ctx, "GET", "/git/commits/"+commit, nil, &c)
	return c.Tree.SHA, err
}

// tree lists the files of a commit that are synced, and which of them
// may be run.
func (cfg Config) tree(ctx context.Context, commit string) (files map[string]string, exec map[string]bool, sha string, err error) {
	if cfg.Store != nil {
		return cfg.Store.tree(ctx, commit)
	}
	if sha, err = cfg.treeOf(ctx, commit); err != nil {
		return nil, nil, "", err
	}
	var t struct {
		Tree []struct {
			Path, Type, SHA, Mode string
		} `json:"tree"`
		Truncated bool `json:"truncated"`
	}
	if err := cfg.call(ctx, "GET", "/git/trees/"+sha+"?recursive=1", nil, &t); err != nil {
		return nil, nil, "", err
	}
	if t.Truncated {
		return nil, nil, "", errors.New("仓库里的文件太多，GitHub 列不全")
	}
	files, exec = map[string]string{}, map[string]bool{}
	for _, e := range t.Tree {
		if e.Type == "blob" && (Included(e.Path) || e.Path == movedFile) {
			files[e.Path] = e.SHA
			if e.Mode == "100755" {
				exec[e.Path] = true
			}
		}
	}
	return files, exec, sha, nil
}

func (cfg Config) blob(ctx context.Context, sha string) ([]byte, error) {
	if cfg.Store != nil {
		return cfg.Store.blob(ctx, sha)
	}
	var b struct {
		Content, Encoding string
	}
	if err := cfg.call(ctx, "GET", "/git/blobs/"+sha, nil, &b); err != nil {
		return nil, err
	}
	if b.Encoding != "base64" {
		return []byte(b.Content), nil
	}
	return base64.StdEncoding.DecodeString(strings.ReplaceAll(b.Content, "\n", ""))
}

func (cfg Config) putBlob(ctx context.Context, data []byte) (string, error) {
	if cfg.Store != nil {
		return cfg.Store.putBlob(ctx, data)
	}
	var out struct{ SHA string }
	err := cfg.call(ctx, "POST", "/git/blobs", map[string]string{
		"content":  base64.StdEncoding.EncodeToString(data),
		"encoding": "base64",
	}, &out)
	return out.SHA, err
}

// A treeEntry is a file of a commit: the blob uploaded for it, or its
// text itself, which GitHub makes the blob of, or neither for a file
// deleted.
type treeEntry struct {
	Path    string
	SHA     *string
	Content *string
	Exec    bool // a file that may be run
}

func (e treeEntry) MarshalJSON() ([]byte, error) {
	m := map[string]any{"path": e.Path, "mode": "100644", "type": "blob"}
	if e.Exec {
		m["mode"] = "100755"
	}
	if e.Content != nil {
		m["content"] = *e.Content
	} else {
		m["sha"] = e.SHA // nil deletes
	}
	return json.Marshal(m)
}

// A file's text goes up in the call that makes the commit's tree, with
// the others': a call a file, as a blob is, was what used up the hour's
// calls of the account (the user asked for one call for the lot). Not a
// file that is no text, nor a long one; and a tree's call holds so much
// of them, the rest in a tree made of it.
const (
	inlineMax   = 512 << 10
	inlineBatch = 4 << 20
)

// inline tells whether a file's content goes up as text in the tree.
func inline(data []byte) bool {
	return len(data) <= inlineMax && utf8.Valid(data) && bytes.IndexByte(data, 0) < 0
}

// commit makes a commit of the tree base with the entries changed, on
// parent.
func (cfg Config) commit(ctx context.Context, parent, base string, entries []treeEntry, msg string) (commit, tree string, err error) {
	if cfg.Store != nil {
		return cfg.Store.commit(ctx, parent, base, entries, msg)
	}
	var t struct{ SHA string }
	t.SHA = base
	// One tree for all, or one upon another when the texts are many.
	for len(entries) > 0 {
		n, size := 0, 0
		for n < len(entries) && (n == 0 || size < inlineBatch) {
			if c := entries[n].Content; c != nil {
				size += len(*c)
			}
			n++
		}
		if err := cfg.call(ctx, "POST", "/git/trees", map[string]any{"base_tree": t.SHA, "tree": entries[:n]}, &t); err != nil {
			return "", "", err
		}
		entries = entries[n:]
	}
	var c struct{ SHA string }
	err = cfg.call(ctx, "POST", "/git/commits", map[string]any{
		"message": msg, "tree": t.SHA, "parents": []string{parent},
	}, &c)
	return c.SHA, t.SHA, err
}

// move points the branch at commit, unless another device moved it since
// parent.
func (cfg Config) move(ctx context.Context, parent, commit string) error {
	if cfg.Store != nil {
		return cfg.Store.move(ctx, parent, commit)
	}
	err := cfg.call(ctx, "PATCH", "/git/refs/heads/"+cfg.branch(), map[string]any{"sha": commit, "force": false}, nil)
	if status(err) == 422 {
		return errMoved
	}
	return err
}
