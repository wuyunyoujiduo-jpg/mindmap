package ghsync

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/net/webdav"
)

// davServer is a WebDAV server in memory, as 坚果云's, behind a password;
// before, when set, sees each request first and may answer it itself.
type davServer struct {
	h      http.Handler
	n      atomic.Int32 // requests
	before func(w http.ResponseWriter, r *http.Request) bool
}

func (s *davServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.n.Add(1)
	if u, p, ok := r.BasicAuth(); !ok || u != "me@example.com" || p != "app-password" {
		w.WriteHeader(401)
		return
	}
	if s.before != nil && s.before(w, r) {
		return
	}
	s.h.ServeHTTP(w, r)
}

func setupDAV(t *testing.T) (*davServer, Config) {
	s := &davServer{h: &webdav.Handler{Prefix: "/dav", FileSystem: webdav.NewMemFS(), LockSystem: webdav.NewMemLS()}}
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	root := srv.URL + "/dav/MyMind"
	return s, Config{Repo: "webdav:" + root, Store: WebDAV(root, "me@example.com", "app-password", nil),
		Now: func() time.Time { return time.Date(2026, 12, 7, 15, 4, 0, 0, time.UTC) }}
}

// fresh is cfg with a store of its own, as each sync makes one.
func fresh(cfg Config, s *davServer) Config {
	d := cfg.Store.(*davStore)
	cfg.Store = WebDAV(strings.TrimSuffix(d.root, "/"), d.user, d.password, nil)
	return cfg
}

func TestWebDAVTwoDevices(t *testing.T) {
	s, cfg := setupDAV(t)
	a, b := t.TempDir(), t.TempDir()
	put(t, a, "项目.mindmap.json", `{"v":1}`)
	put(t, a, ".library/clips/c1.json", `{"id":"c1","updated":"2026-10-01T00:00:00Z"}`)
	put(t, a, ".library/files/pic.png", "PNG\x00\x01")
	put(t, a, ".DS_Store", "x")

	res := sync1(t, a, fresh(cfg, s))
	if res.Pushed != 3 {
		t.Fatalf("pushed %d", res.Pushed)
	}
	res = sync1(t, b, fresh(cfg, s))
	if res.Pulled != 3 || read(b, "项目.mindmap.json") != `{"v":1}` || read(b, ".library/files/pic.png") != "PNG\x00\x01" {
		t.Fatalf("pulled %+v", res)
	}
	if read(b, ".DS_Store") != "" {
		t.Fatal("what is not synced came down")
	}

	// Nothing changed: nothing moves, and few requests are made.
	before := s.n.Load()
	if res := sync1(t, a, fresh(cfg, s)); res.Synced() {
		t.Fatalf("idle sync moved %+v", res)
	}
	if n := s.n.Load() - before; n > 4 {
		t.Fatalf("an idle sync made %d requests", n)
	}

	// An edit on b, a new file and a deletion on a.
	put(t, b, "项目.mindmap.json", `{"v":2,"from":"b"}`)
	sync1(t, b, fresh(cfg, s))
	put(t, a, "新导图.mindmap.json", `{"new":true}`)
	os.Remove(filepath.Join(a, ".library/files/pic.png"))
	res = sync1(t, a, fresh(cfg, s))
	if read(a, "项目.mindmap.json") != `{"v":2,"from":"b"}` || res.Pulled != 1 || res.Pushed != 1 || res.Deleted != 1 {
		t.Fatalf("a: %+v %q", res, read(a, "项目.mindmap.json"))
	}
	sync1(t, b, fresh(cfg, s))
	if read(b, "新导图.mindmap.json") != `{"new":true}` || read(b, ".library/files/pic.png") != "" {
		t.Fatal("b did not follow")
	}
}

// A map changed on both is merged by Config.Merge, told where the other
// side's change came from.
func TestWebDAVMerge(t *testing.T) {
	s, cfg := setupDAV(t)
	a, b := t.TempDir(), t.TempDir()
	put(t, a, "m.mindmap.json", "base")
	sync1(t, a, fresh(cfg, s))
	sync1(t, b, fresh(cfg, s))
	put(t, a, "m.mindmap.json", "base+a")
	sync1(t, a, fresh(cfg, s))
	put(t, b, "m.mindmap.json", "base+b")
	var told MergeInfo
	cfg.Merge = func(p string, base, local, remote []byte, when MergeInfo) ([]byte, bool) {
		told = when
		if string(base) != "base" {
			t.Errorf("base %q", base)
		}
		return []byte(string(local) + "|" + string(remote)), true
	}
	res := sync1(t, b, fresh(cfg, s))
	if read(b, "m.mindmap.json") != "base+b|base+a" || len(res.Merged) != 1 {
		t.Fatalf("merged %q %+v", read(b, "m.mindmap.json"), res)
	}
	if told.RemoteAt.IsZero() {
		t.Fatal("not told when the other side changed it")
	}
	sync1(t, a, fresh(cfg, s))
	if read(a, "m.mindmap.json") != "base+b|base+a" {
		t.Fatalf("a has %q", read(a, "m.mindmap.json"))
	}
}

// Another computer moving HEAD between the read and the write: the sync
// merges with it and goes up after, nothing of either lost.
func TestWebDAVMovedWhileSyncing(t *testing.T) {
	s, cfg := setupDAV(t)
	a, b := t.TempDir(), t.TempDir()
	put(t, a, "a.mindmap.json", "1")
	sync1(t, a, fresh(cfg, s))
	sync1(t, b, fresh(cfg, s))
	put(t, b, "b.mindmap.json", "from b")
	put(t, a, "a2.mindmap.json", "from a")
	var once atomic.Bool
	s.before = func(w http.ResponseWriter, r *http.Request) bool {
		// As a writes its HEAD, b's sync runs first.
		if r.Method == "PUT" && strings.HasSuffix(r.URL.Path, "/HEAD") && once.CompareAndSwap(false, true) {
			s.before = nil
			sync1(t, b, fresh(cfg, s))
		}
		return false
	}
	sync1(t, a, fresh(cfg, s))
	sync1(t, b, fresh(cfg, s)) // the server kept a's HEAD over b's: b finds its commit gone, and puts its files back
	sync1(t, a, fresh(cfg, s))
	for _, d := range []string{a, b} {
		if read(d, "a2.mindmap.json") != "from a" || read(d, "b.mindmap.json") != "from b" {
			t.Fatalf("%s: %q %q", d, read(d, "a2.mindmap.json"), read(d, "b.mindmap.json"))
		}
	}
}

func TestWebDAVErrors(t *testing.T) {
	s, cfg := setupDAV(t)
	dir := t.TempDir()
	put(t, dir, "m.mindmap.json", "x")

	wrong := cfg
	wrong.Store = WebDAV(strings.TrimSuffix(cfg.Store.(*davStore).root, "/"), "me@example.com", "login-password", nil)
	_, err := Sync(context.Background(), dir, wrong, nil)
	if err == nil || !strings.Contains(err.Error(), "拒绝了账号或密码") {
		t.Fatalf("wrong password: %v", err)
	}
	// 坚果云's says which password: the 应用密码, not the login's.
	if e := (&DavError{Status: 401, Store: "坚果云"}).Error(); !strings.Contains(e, "应用密码") {
		t.Fatalf("坚果云's: %s", e)
	}
	if err := CheckStore(context.Background(), wrong.Store); err == nil {
		t.Fatal("the check passed a wrong password")
	}
	if err := CheckStore(context.Background(), fresh(cfg, s).Store); err != nil {
		t.Fatal(err)
	}

	// The server's limit: the sync stops, says when it goes on, and does.
	s.before = func(w http.ResponseWriter, r *http.Request) bool {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(503)
		return true
	}
	_, err = Sync(context.Background(), dir, fresh(cfg, s), nil)
	var lim *LimitError
	if !errors.As(err, &lim) || RetryAfter(err).Before(time.Now().Add(50*time.Second)) || !strings.Contains(err.Error(), "WebDAV") {
		t.Fatalf("limit: %v", err)
	}
	s.before = nil
	if res := sync1(t, dir, fresh(cfg, s)); res.Pushed != 1 {
		t.Fatalf("after the limit %+v", res)
	}
}

// A blob cut short on the way is not written as the file.
func TestWebDAVBlobChecked(t *testing.T) {
	s, cfg := setupDAV(t)
	a, b := t.TempDir(), t.TempDir()
	put(t, a, ".library/files/big.bin", strings.Repeat("\x00picture", 1000))
	sync1(t, a, fresh(cfg, s))
	s.before = func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method == "GET" && strings.Contains(r.URL.Path, "/objects/") {
			w.Write([]byte("short"))
			return true
		}
		return false
	}
	if _, err := Sync(context.Background(), b, fresh(cfg, s), nil); err == nil {
		t.Fatal("a cut file was taken")
	}
	if read(b, ".library/files/big.bin") != "" {
		t.Fatal("the cut file was written")
	}
	s.before = nil
	sync1(t, b, fresh(cfg, s))
	if len(read(b, ".library/files/big.bin")) != 8000 {
		t.Fatal("not pulled after")
	}
}
