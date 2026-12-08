package ghsync

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Moving the sync from one place to another (0.118.4, the user's: "切换存储
// 要保证当前是最新的，然后切换后以当前本地为最新进行同步", and "其他节点最好有
// 个锁，禁止同步"). The device that moves first syncs with the old place,
// and in the same commit leaves a lock there (movedFile), which says
// where the files went: the other devices, at their next round, stop
// syncing there and are told to move too. Then it syncs with the new
// place as the latest (Config.Replace): what differs here is sent, what
// is there alone is taken out of the sync (its blobs stay where they
// were). A device that moves after, to the place the lock names, merges
// into it: the place is the latest then, not this device.

// movedFile is the lock: a file in the old place's tree, never in a
// folder (hidden, so not Included), that says where the sync went.
const movedFile = ".mindmap-moved"

// Moved is what the lock says: the place the sync went to, as the user
// knows it (To) and as the app finds it (Kind, Where: the address, no
// key), which device moved it and when.
type Moved struct {
	To    string    `json:"to"`
	Kind  string    `json:"kind"`
	Where string    `json:"where"`
	By    string    `json:"by"`
	At    time.Time `json:"at"`
}

// MovedError is a sync stopped by a lock: the place it syncs with was
// left for another.
type MovedError struct{ Moved Moved }

func (e *MovedError) Error() string {
	m := e.Moved
	s := "同步已经换到" + cmpOr(m.To, "别处")
	if m.By != "" || !m.At.IsZero() {
		s += "（" + strings.TrimSpace(m.By+" "+when(m.At)) + " 换的）"
	}
	return s + "，这里已上锁，这台暂停同步"
}

func when(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Local().Format("01-02 15:04")
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Moving makes the lock a device leaves where it syncs as it moves to
// kind's place where, named to.
func Moving(to, kind, where string, now time.Time) *Moved {
	host, _ := os.Hostname()
	return &Moved{To: to, Kind: kind, Where: where, By: strings.TrimSuffix(host, ".local"), At: now.UTC()}
}

// movedError reads the lock of blob sha.
func (cfg Config) movedError(ctx context.Context, sha string) error {
	var m Moved
	if data, err := cfg.blob(ctx, sha); err == nil {
		_ = json.Unmarshal(data, &m)
	}
	return &MovedError{Moved: m}
}

// lockEntries are what a sync adds to its commit for the lock: the lock
// it leaves (Config.Lock), or the one it lifts (Config.Switching, on a
// place it moves to that was left before).
func (cfg Config) lockEntries(lockSHA string) []treeEntry {
	if cfg.Lock != nil {
		data, _ := json.Marshal(cfg.Lock)
		text := string(data)
		return []treeEntry{{Path: movedFile, Content: &text}}
	}
	if lockSHA != "" && cfg.Switching {
		return []treeEntry{{Path: movedFile}}
	}
	return nil
}

// Synced tells whether the folder dir has synced with cfg's place: its
// state is that place's and names a commit. A device that never has is
// one joining, which merges, never one moving, which sends its files as
// the latest.
func Synced(dir string, cfg Config) bool {
	s := loadState(filepath.Clean(dir), cfg)
	return s.Commit != "" || !s.At.IsZero()
}

// Look is what a place holds, read before the sync moves to it.
type Look struct {
	Empty      bool
	Maps, Rest int       // the maps, and the other files
	At         time.Time // the last commit's, and the device that made it
	By         string
	Moved      *Moved // the lock, when the place was left
	// There are the files the place has that the folder Peek was given
	// has not: those a move to it as the latest takes out of the sync.
	There int
}

// Peek reads what cfg's place holds, without changing it, and, given
// the folder dir ("" for none), how many of its files dir has not.
func Peek(ctx context.Context, dir string, cfg Config) (Look, error) {
	var l Look
	head, err := cfg.head(ctx)
	if err != nil {
		return l, cfg.explain(ctx, err)
	}
	if head == "" {
		l.Empty = true
		return l, nil
	}
	files, _, _, err := cfg.tree(ctx, head)
	if err != nil {
		return l, err
	}
	for p, sha := range files {
		switch {
		case p == movedFile:
			if e, ok := cfg.movedError(ctx, sha).(*MovedError); ok {
				l.Moved = &e.Moved
			}
		case strings.HasSuffix(p, ".mindmap.json"):
			l.Maps++
		default:
			l.Rest++
		}
		if dir != "" && p != movedFile {
			if _, err := os.Lstat(cfg.local(dir, p)); errors.Is(err, fs.ErrNotExist) {
				l.There++
			}
		}
	}
	l.Empty = l.Maps+l.Rest == 0
	l.At, l.By = cfg.headCommit(ctx, head)
	return l, nil
}

// headCommit is when the commit head was made, and on which device.
func (cfg Config) headCommit(ctx context.Context, head string) (time.Time, string) {
	if d, ok := cfg.Store.(*davStore); ok {
		c, err := d.readCommit(ctx, head)
		if err != nil {
			return time.Time{}, ""
		}
		return c.At, hostOf(c.Message)
	}
	if cfg.Store != nil {
		return time.Time{}, ""
	}
	var c struct {
		Message   string `json:"message"`
		Committer struct {
			Date time.Time `json:"date"`
		} `json:"committer"`
	}
	if cfg.call(ctx, "GET", "/git/commits/"+head, nil, &c) != nil {
		return time.Time{}, ""
	}
	return c.Committer.Date, hostOf(c.Message)
}

// The largest file each place takes. GitHub refuses one over 100 MB and
// warns over 50 MB (MaxFile); a bucket of OSS takes 5 GB in one PUT, a
// WebDAV server what it is set to (坚果云 refuses past its own size):
// 1 GB, sent and fetched a piece at a time, never whole in memory.
const StoreMax = 1 << 30

// Largest is the largest file synced with cfg's place.
func (cfg Config) Largest() int64 {
	if cfg.Store != nil {
		return StoreMax
	}
	return MaxFile
}

// SizeWord is a size as the settings say it: 50MB, 1GB.
func SizeWord(n int64) string {
	if n >= 1<<30 && n%(1<<30) == 0 {
		return fmt.Sprintf("%dGB", n>>30)
	}
	return fmt.Sprintf("%dMB", n>>20)
}

// streamFrom is the size from which a file goes to and from a store a
// piece at a time: a map or a clip, read and merged whole, is far under.
const streamFrom = 8 << 20

// blobHash is git's hash of a blob of size n, to write its content to.
func blobHash(n int64) hash.Hash {
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", n)
	return h
}

// fileSHA is git's SHA of the file p, of size n, read a piece at a time:
// a video of a gigabyte is not read whole to be named.
func fileSHA(p string, n int64) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := blobHash(n)
	got, err := io.Copy(h, f)
	if err != nil {
		return "", err
	}
	if got != n { // written to as it was read: read whole, as it is now
		data, err := os.ReadFile(p)
		if err != nil {
			return "", err
		}
		return blobSHA(data), nil
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// errChanged is a file that changed while it was sent: left for the next
// round, as one changed while it is pulled.
var errChanged = errors.New("文件在上传时改了")

// putFile sends the file p, of size n and SHA sha, a piece at a time.
// What went is hashed on the way: a file changed meanwhile is taken
// back, not left under a name its content is not.
func (d *davStore) putFile(ctx context.Context, sha, p string, n int64) error {
	if err := d.folders(ctx); err != nil {
		return err
	}
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	h := blobHash(n)
	resp, err := d.send(ctx, "PUT", "objects/"+sha, io.TeeReader(io.LimitReader(f, n), h), n, map[string]string{"Content-Type": "application/octet-stream"})
	if err != nil {
		return err
	}
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	resp.Body.Close()
	if err := d.refused("objects/"+sha, resp, data); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != sha {
		_, _, _ = d.do(ctx, "DELETE", "objects/"+sha, nil, nil)
		return errChanged
	}
	return nil
}

// getFile writes the blob sha to the file full, a piece at a time, as
// writeFile writes: beside it, then over it, its mode kept, run when exec.
// What came is checked against its name before it takes the file's place.
func (d *davStore) getFile(ctx context.Context, sha, full string, exec bool) error {
	resp, err := d.send(ctx, "GET", "objects/"+sha, nil, -1, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		return d.refused("objects/"+sha, resp, data)
	}
	n := resp.ContentLength
	if n < 0 { // its length not said: read whole, as a small file is
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		if blobSHA(data) != sha {
			return fmt.Errorf("%s 上的文件 %s 不完整", d.Name(), sha)
		}
		if err := writeFile(full, data, exec); err != nil {
			return &localError{err}
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return &localError{err}
	}
	perm := os.FileMode(0o644)
	if info, err := os.Stat(full); err == nil && info.Mode().IsRegular() {
		perm = info.Mode().Perm()
	}
	if exec {
		perm = runnable(perm)
	}
	tmp, err := os.CreateTemp(filepath.Dir(full), ".mymind-*.tmp")
	if err != nil {
		return &localError{err}
	}
	done := false
	defer func() {
		if !done {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	h := blobHash(n)
	disk := &diskWriter{w: tmp}
	got, err := io.Copy(io.MultiWriter(disk, h), resp.Body)
	if disk.err != nil {
		return &localError{disk.err}
	}
	if err != nil {
		return err
	}
	if got != n || hex.EncodeToString(h.Sum(nil)) != sha {
		return fmt.Errorf("%s 上的文件 %s 不完整", d.Name(), sha)
	}
	if err := tmp.Sync(); err != nil {
		return &localError{err}
	}
	if err := tmp.Close(); err != nil {
		return &localError{err}
	}
	if err := os.Chmod(tmp.Name(), perm); err != nil {
		return &localError{err}
	}
	if err := os.Rename(tmp.Name(), full); err != nil {
		return &localError{err}
	}
	done = true
	return nil
}

// streams is the store's when it sends and fetches files a piece at a
// time: WebDAV's and OSS's. GitHub takes none so large.
func (cfg Config) streams() (*davStore, bool) {
	d, ok := cfg.Store.(*davStore)
	return d, ok
}

// sizeOf is the size of the file p, -1 when it cannot be told.
func sizeOf(p string) int64 {
	info, err := os.Stat(p)
	if err != nil {
		return -1
	}
	return info.Size()
}

// localError is a file of this folder that could not be written: the
// file is told unwritten, the sync goes on. What the place sent wrong
// stops it, as a blob does.
type localError struct{ error }

func (e *localError) Unwrap() error { return e.error }

// diskWriter keeps the error of the disk apart from the network's.
type diskWriter struct {
	w   io.Writer
	err error
}

func (d *diskWriter) Write(p []byte) (int, error) {
	n, err := d.w.Write(p)
	if err != nil {
		d.err = err
	}
	return n, err
}
