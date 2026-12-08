package ghsync

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// A Store is where the sync keeps its commits, when it is not GitHub
// (Config.Store): a WebDAV folder, as 坚果云's, or a bucket of 阿里云 OSS
// (oss.go). The sync is the same, the
// three-way merge topic by topic and all: the store is what GitHub's
// database of commits was to it.
type Store interface {
	// Name is the store as the user knows it, in what the sync says.
	Name() string
	head(ctx context.Context) (string, error)
	start(ctx context.Context) (string, error)
	treeOf(ctx context.Context, commit string) (string, error)
	tree(ctx context.Context, commit string) (files map[string]string, exec map[string]bool, sha string, err error)
	blob(ctx context.Context, sha string) ([]byte, error)
	putBlob(ctx context.Context, data []byte) (string, error)
	commit(ctx context.Context, parent, base string, entries []treeEntry, msg string) (commit, tree string, err error)
	move(ctx context.Context, parent, commit string) error
	lastCommit(ctx context.Context, head, p string) (time.Time, string)
	// descends tells whether commit head comes from commit from.
	descends(ctx context.Context, head, from string) (bool, error)
}

// WebDAV is a store in a folder of a WebDAV server, at root (a folder's
// address: https://dav.jianguoyun.com/dav/MyMind), reached as user with
// password (坚果云's 应用密码, not the account's). client nil is
// http.DefaultClient.
//
// The folder holds what a Git repository holds, as files: objects/<sha>,
// each file's content by its SHA, as Git's blob; trees/<sha>, the files
// of a commit and their SHAs, compressed; commits/<id>, a commit's tree,
// parent, message and the paths it changed; and HEAD, the last commit.
// No file is changed once written but HEAD, which is moved only from the
// commit it held: of two computers moving it at once, the second sees the
// first's and merges with it, as with a branch on GitHub.
func WebDAV(root, user, password string, client *http.Client) Store {
	if client == nil {
		client = http.DefaultClient
	}
	d := &davStore{root: strings.TrimRight(root, "/") + "/", user: user, password: password, client: client,
		limitWait: 30 * time.Minute, trees: map[string]davTree{}, commits: map[string]davCommit{}}
	d.auth = func(req *http.Request, _ string) { req.SetBasicAuth(d.user, d.password) }
	return d
}

type davStore struct {
	root, user, password string
	client               *http.Client
	name                 string                            // as the user knows it; "" is told by the address
	auth                 func(req *http.Request, p string) // puts the credentials on a request for p
	// objects is a store of objects (OSS): no folders to make, no
	// If-Match on a PUT, and what it refuses said in XML with a code.
	objects bool
	// limitWait is how long a refusal for too many requests is waited
	// out when the server does not say: 坚果云 counts half an hour's.
	limitWait time.Duration
	bad       error // what is wrong with the address, said at each request

	mu      sync.Mutex
	trees   map[string]davTree   // read or written in this sync
	commits map[string]davCommit // the same
	headTag string               // HEAD's ETag as read, for moving it only from there
	made    bool                 // the folders are there
}

// davTree is a commit's files: path → blob SHA, and those that may be run.
type davTree struct {
	Files map[string]string `json:"files"`
	Exec  map[string]bool   `json:"exec,omitempty"`
}

type davCommit struct {
	Tree    string    `json:"tree"`
	Parent  string    `json:"parent,omitempty"`
	Message string    `json:"message"`
	At      time.Time `json:"at"`
	Changed []string  `json:"changed,omitempty"`
	// Before are the commits it comes from, the nearest first, as many as
	// keepBefore: whether a computer's last commit is among them is one
	// read (descends).
	Before []string `json:"before,omitempty"`
}

// keepBefore is how many commits a commit names it comes from: some
// weeks of another computer's syncs.
const keepBefore = 400

func (d *davStore) Name() string {
	if d.name != "" {
		return d.name
	}
	return DAVName(d.root)
}

// DAVName is a WebDAV folder's server as the user knows it.
func DAVName(root string) string {
	if strings.Contains(root, "jianguoyun.com") {
		return "坚果云"
	}
	return "WebDAV"
}

// DavError is what the server answered other than yes.
type DavError struct {
	Status int
	Path   string
	Store  string
	Code   string // OSS's, as <Code>NoSuchBucket</Code>
}

func (e *DavError) Error() string {
	if e.Code != "" {
		if m := ossSays(e.Code); m != "" {
			return m
		}
	}
	switch e.Status {
	case 401:
		if e.Store != "坚果云" {
			return e.Store + " 拒绝了账号或密码"
		}
		return e.Store + " 拒绝了账号或密码：用户名是登录的邮箱，密码要用「第三方应用管理」里生成的应用密码，不是登录密码"
	case 403:
		return e.Store + " 不许在这个文件夹里读写（" + e.Path + "）"
	case 404, 409:
		return e.Store + " 上找不到这个文件夹，检查地址（" + e.Path + "）"
	case 507:
		return e.Store + " 的空间满了"
	}
	return fmt.Sprintf("%s 回答 %d（%s）", e.Store, e.Status, e.Path)
}

// do sends one request, and reads the answer's body when out is not nil.
func (d *davStore) do(ctx context.Context, method, p string, body []byte, hdr map[string]string) (*http.Response, []byte, error) {
	var r io.Reader
	n := int64(-1)
	if body != nil {
		r, n = bytes.NewReader(body), int64(len(body))
	}
	resp, err := d.send(ctx, method, p, r, n, hdr)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp, nil, err
	}
	return resp, data, d.refused(p, resp, data)
}

// send makes a request of the store with body, of length n (-1 for
// none), its answer's body left to the caller: a file of a gigabyte goes
// and comes a piece at a time (putFile, getFile).
func (d *davStore) send(ctx context.Context, method, p string, body io.Reader, n int64, hdr map[string]string) (*http.Response, error) {
	if d.bad != nil {
		return nil, d.bad
	}
	req, err := http.NewRequestWithContext(ctx, method, d.root+p, body)
	if err != nil {
		return nil, err
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	if n >= 0 {
		req.ContentLength = n
	}
	d.auth(req, p)
	resp, err := d.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("连不上%s：%w", d.Name(), err)
	}
	return resp, nil
}

// refused is what the store's answer says it refused, or nil.
func (d *davStore) refused(p string, resp *http.Response, data []byte) error {
	switch {
	case resp.StatusCode == 429 || resp.StatusCode == 503:
		// 坚果云 counts a user's requests in half an hour (600, 1500 paid).
		reset := time.Now().Add(d.limitWait)
		if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && s > 0 {
			reset = time.Now().Add(time.Duration(s) * time.Second)
		}
		return &LimitError{Reset: reset, By: d.Name()}
	case resp.StatusCode >= 300:
		e := &DavError{Status: resp.StatusCode, Path: p, Store: d.Name()}
		if d.objects {
			e.Code = ossCode(data)
		}
		return e
	}
	return nil
}

func (d *davStore) get(ctx context.Context, p string) ([]byte, error) {
	_, data, err := d.do(ctx, "GET", p, nil, nil)
	return data, err
}

func (d *davStore) put(ctx context.Context, p string, data []byte) error {
	_, _, err := d.do(ctx, "PUT", p, data, map[string]string{"Content-Type": "application/octet-stream"})
	return err
}

// folders makes the store's folders, once: a PUT into a folder not
// there is refused.
func (d *davStore) folders(ctx context.Context) error {
	d.mu.Lock()
	made := d.made || d.objects
	d.mu.Unlock()
	if made {
		return nil
	}
	for _, f := range []string{"", "objects/", "trees/", "commits/"} {
		_, _, err := d.do(ctx, "MKCOL", f, nil, nil)
		var e *DavError
		// 405: there already.
		if err != nil && !(errors.As(err, &e) && (e.Status == 405 || e.Status == 301)) {
			return err
		}
	}
	d.mu.Lock()
	d.made = true
	d.mu.Unlock()
	return nil
}

// notFound tells a file that is not there; a bucket that is not there is
// the address's fault, said as it is.
func notFound(err error) bool {
	var e *DavError
	return errors.As(err, &e) && (e.Status == 404 || e.Status == 409) && e.Code != "NoSuchBucket"
}

func (d *davStore) head(ctx context.Context) (string, error) {
	resp, data, err := d.do(ctx, "GET", "HEAD", nil, nil)
	if notFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	d.mu.Lock()
	d.headTag = resp.Header.Get("ETag")
	d.mu.Unlock()
	return strings.TrimSpace(string(data)), nil
}

// start makes the folders and a first commit of no files.
func (d *davStore) start(ctx context.Context) (string, error) {
	if err := d.folders(ctx); err != nil {
		return "", err
	}
	tree, err := d.putTree(ctx, davTree{Files: map[string]string{}})
	if err != nil {
		return "", err
	}
	c, err := d.putCommit(ctx, davCommit{Tree: tree, Message: "MyMind 同步", At: time.Now().UTC()})
	if err != nil {
		return "", err
	}
	return c, d.put(ctx, "HEAD", []byte(c))
}

func (d *davStore) readCommit(ctx context.Context, id string) (davCommit, error) {
	d.mu.Lock()
	c, ok := d.commits[id]
	d.mu.Unlock()
	if ok {
		return c, nil
	}
	data, err := d.get(ctx, "commits/"+id)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("%s 上的同步记录 %s 坏了：%w", d.Name(), id, err)
	}
	d.keepCommit(id, c)
	return c, nil
}

// The commits and trees read or written are kept while the app runs (the
// store is kept from round to round, sync.go's syncStore): each is named
// by its content and never changes. A round with an edit read its base's
// tree, its parent and nine commits back anew, some twenty requests, and
// 坚果云's half hour ran out (0.117). Kept within a few, as a tree is
// every path of the folder.
const (
	keptCommits = 64
	keptTrees   = 4
)

func (d *davStore) keepCommit(id string, c davCommit) {
	d.mu.Lock()
	if len(d.commits) >= keptCommits {
		clear(d.commits)
	}
	d.commits[id] = c
	d.mu.Unlock()
}

func (d *davStore) keepTree(sha string, t davTree) {
	d.mu.Lock()
	if len(d.trees) >= keptTrees {
		clear(d.trees)
	}
	d.trees[sha] = t
	d.mu.Unlock()
}

func (d *davStore) treeOf(ctx context.Context, commit string) (string, error) {
	c, err := d.readCommit(ctx, commit)
	return c.Tree, err
}

func (d *davStore) readTree(ctx context.Context, sha string) (davTree, error) {
	d.mu.Lock()
	t, ok := d.trees[sha]
	d.mu.Unlock()
	if ok {
		return t, nil
	}
	data, err := d.get(ctx, "trees/"+sha)
	if err != nil {
		return t, err
	}
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return t, fmt.Errorf("%s 上的文件清单 %s 坏了：%w", d.Name(), sha, err)
	}
	if err := json.NewDecoder(zr).Decode(&t); err != nil {
		return t, fmt.Errorf("%s 上的文件清单 %s 坏了：%w", d.Name(), sha, err)
	}
	if t.Files == nil {
		t.Files = map[string]string{}
	}
	d.keepTree(sha, t)
	return t, nil
}

func (d *davStore) tree(ctx context.Context, commit string) (map[string]string, map[string]bool, string, error) {
	sha, err := d.treeOf(ctx, commit)
	if err != nil {
		return nil, nil, "", err
	}
	t, err := d.readTree(ctx, sha)
	if err != nil {
		return nil, nil, "", err
	}
	files, exec := map[string]string{}, map[string]bool{}
	for p, b := range t.Files {
		if Included(p) || p == movedFile {
			files[p] = b
			if t.Exec[p] {
				exec[p] = true
			}
		}
	}
	return files, exec, sha, nil
}

func (d *davStore) blob(ctx context.Context, sha string) ([]byte, error) {
	data, err := d.get(ctx, "objects/"+sha)
	if err != nil {
		return nil, err
	}
	if blobSHA(data) != sha { // cut short on the way, or another file
		return nil, fmt.Errorf("%s 上的文件 %s 不完整", d.Name(), sha)
	}
	return data, nil
}

func (d *davStore) putBlob(ctx context.Context, data []byte) (string, error) {
	if err := d.folders(ctx); err != nil {
		return "", err
	}
	sha := blobSHA(data)
	return sha, d.put(ctx, "objects/"+sha, data)
}

func (d *davStore) putTree(ctx context.Context, t davTree) (string, error) {
	plain, err := json.Marshal(t) // the keys of maps in order: the same files, the same SHA
	if err != nil {
		return "", err
	}
	sha := blobSHA(plain)
	var z bytes.Buffer
	zw := gzip.NewWriter(&z)
	zw.Write(plain)
	zw.Close()
	if err := d.put(ctx, "trees/"+sha, z.Bytes()); err != nil {
		return "", err
	}
	d.keepTree(sha, t)
	return sha, nil
}

func (d *davStore) putCommit(ctx context.Context, c davCommit) (string, error) {
	data, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	id := blobSHA(data)
	if err := d.put(ctx, "commits/"+id, data); err != nil {
		return "", err
	}
	d.keepCommit(id, c)
	return id, nil
}

// commit writes the tree of base with the entries changed, and a commit
// of it on parent. A text given whole is written as a blob first, unless
// the store has it.
func (d *davStore) commit(ctx context.Context, parent, base string, entries []treeEntry, msg string) (string, string, error) {
	if err := d.folders(ctx); err != nil {
		return "", "", err
	}
	old, err := d.readTree(ctx, base)
	if err != nil {
		return "", "", err
	}
	t := davTree{Files: map[string]string{}, Exec: map[string]bool{}}
	have := map[string]bool{}
	for p, sha := range old.Files {
		t.Files[p] = sha
		have[sha] = true
		if old.Exec[p] {
			t.Exec[p] = true
		}
	}
	var changed []string
	for _, e := range entries {
		changed = append(changed, e.Path)
		switch {
		case e.Content != nil:
			data := []byte(*e.Content)
			sha := blobSHA(data)
			if !have[sha] {
				if _, err := d.putBlob(ctx, data); err != nil {
					return "", "", err
				}
				have[sha] = true
			}
			t.Files[e.Path] = sha
		case e.SHA != nil:
			t.Files[e.Path] = *e.SHA
		default:
			delete(t.Files, e.Path)
			delete(t.Exec, e.Path)
			continue
		}
		if e.Exec {
			t.Exec[e.Path] = true
		} else {
			delete(t.Exec, e.Path)
		}
	}
	if len(t.Exec) == 0 {
		t.Exec = nil
	}
	slices.Sort(changed)
	tree, err := d.putTree(ctx, t)
	if err != nil {
		return "", "", err
	}
	p, err := d.readCommit(ctx, parent)
	if err != nil {
		return "", "", err
	}
	before := append([]string{parent}, p.Before...)
	if len(before) > keepBefore {
		before = before[:keepBefore]
	}
	c, err := d.putCommit(ctx, davCommit{Tree: tree, Parent: parent, Message: msg, At: time.Now().UTC(), Changed: changed, Before: before})
	return c, tree, err
}

// move points HEAD at commit, unless another computer moved it from
// parent since: then errMoved, and the sync merges with what it put
// there. A server that does not keep to If-Match is caught after, by
// reading HEAD again.
func (d *davStore) move(ctx context.Context, parent, commit string) error {
	now, err := d.head(ctx)
	if err != nil {
		return err
	}
	if now != parent {
		return errMoved
	}
	hdr := map[string]string{"Content-Type": "text/plain"}
	d.mu.Lock()
	if d.headTag != "" && !d.objects { // OSS takes no If-Match on a PUT
		hdr["If-Match"] = d.headTag
	}
	d.mu.Unlock()
	_, _, err = d.do(ctx, "PUT", "HEAD", []byte(commit), hdr)
	var e *DavError
	if errors.As(err, &e) && e.Status == 412 {
		return errMoved
	}
	if err != nil {
		return err
	}
	if now, err = d.head(ctx); err != nil {
		return err
	}
	if now != commit {
		return errMoved
	}
	d.prune(ctx, commit)
	return nil
}

// keepTrees is how many commits back the trees are kept: a computer
// reads the tree of the last commit alone, and the files themselves stay.
const keepTrees = 8

// prune deletes the tree of the commit keepTrees back from commit, when
// it can find it: what is not deleted now is left, not looked for again.
// That commit is named among those commit comes from (Before), read once:
// walked back parent by parent, it was nine reads at every round.
func (d *davStore) prune(ctx context.Context, commit string) {
	c, err := d.readCommit(ctx, commit)
	if err != nil || len(c.Before) < keepTrees {
		return
	}
	if c, err = d.readCommit(ctx, c.Before[keepTrees-1]); err != nil {
		return
	}
	_, _, _ = d.do(ctx, "DELETE", "trees/"+c.Tree, nil, nil)
}

// descends reads head's commit for from among those it comes from. One
// too far back to be named is taken as not: what is lacking is then put
// back, never deleted.
func (d *davStore) descends(ctx context.Context, head, from string) (bool, error) {
	c, err := d.readCommit(ctx, head)
	if err != nil {
		return false, err
	}
	return slices.Contains(c.Before, from), nil
}

// lastCommit looks back a few commits for the last that changed p.
func (d *davStore) lastCommit(ctx context.Context, head, p string) (time.Time, string) {
	id := head
	for range 12 {
		c, err := d.readCommit(ctx, id)
		if err != nil {
			return time.Time{}, ""
		}
		if slices.Contains(c.Changed, p) {
			return c.At, hostOf(c.Message)
		}
		if c.Parent == "" {
			break
		}
		id = c.Parent
	}
	return time.Time{}, ""
}

// CheckStore tells whether the store can be reached and written: it makes
// its folders, as the first sync would; in a bucket, which has none, it
// writes a small file and deletes it.
func CheckStore(ctx context.Context, st Store) error {
	d, ok := st.(*davStore)
	if !ok {
		return nil
	}
	if d.bad != nil {
		return d.bad
	}
	if _, err := url.Parse(d.root); err != nil || !strings.HasPrefix(d.root, "http") {
		return fmt.Errorf("地址要以 https:// 开头")
	}
	if d.objects {
		const probe = "check-mymind"
		if err := d.put(ctx, probe, []byte("MyMind")); err != nil {
			return err
		}
		_, _, err := d.do(ctx, "DELETE", probe, nil, nil)
		return err
	}
	d.mu.Lock()
	d.made = false
	d.mu.Unlock()
	return d.folders(ctx)
}
