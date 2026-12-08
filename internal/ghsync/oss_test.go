package ghsync

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// The signatures are those 阿里云's own SDK (alibabacloud-oss-go-sdk-v2
// v1.6.2, signer.SignerV4) makes of the same requests: a key, a time and
// the headers as the sync sends them, an If-Match not signed.
func TestOSSSignature(t *testing.T) {
	at := time.Date(2026, 12, 8, 9, 44, 5, 0, time.UTC)
	for _, c := range []struct{ method, key, ctype, sig string }{
		{"PUT", "MyMind/objects/0a1b2c", "application/octet-stream", "139160957e6e23bc441b68b28437282eabbf548b131dc41039cad6f9cd9ebb4c"},
		{"GET", "我的 笔记/HEAD", "", "6d82e0230cf0ca94ab4c4c38d22f65867c2c61d60348ac07668a754a45872b3a"},
		{"DELETE", "trees/ff00", "", "6b813b5a704e11a777d4ab393ed3c27911e656af4371f098cec0464c8053e3ee"},
	} {
		req, _ := http.NewRequest(c.method, "https://mybucket.oss-cn-hangzhou.aliyuncs.com/x", nil)
		if c.ctype != "" {
			req.Header.Set("Content-Type", c.ctype)
		}
		req.Header.Set("If-Match", `"abc"`)
		ossSign(req, "mybucket", c.key, "cn-hangzhou", "LTAI5tExampleId", "ExampleSecret0123456789", at)
		want := "OSS4-HMAC-SHA256 Credential=LTAI5tExampleId/20261208/cn-hangzhou/oss/aliyun_v4_request,Signature=" + c.sig
		if got := req.Header.Get("Authorization"); got != want {
			t.Errorf("%s %s:\n got %s\nwant %s", c.method, c.key, got, want)
		}
	}
}

func TestParseOSS(t *testing.T) {
	for _, c := range []struct {
		in   string
		want OSSPlace
	}{
		{"https://mybucket.oss-cn-hangzhou.aliyuncs.com", OSSPlace{"mybucket", "cn-hangzhou", "mybucket.oss-cn-hangzhou.aliyuncs.com", ""}},
		{" mybucket.oss-cn-hongkong.aliyuncs.com/MyMind/ ", OSSPlace{"mybucket", "cn-hongkong", "mybucket.oss-cn-hongkong.aliyuncs.com", "MyMind/"}},
		{"https://My-Bucket.OSS-CN-SHANGHAI.aliyuncs.com/a/b", OSSPlace{"my-bucket", "cn-shanghai", "my-bucket.oss-cn-shanghai.aliyuncs.com", "a/b/"}},
	} {
		got, err := ParseOSS(c.in)
		if err != nil || got != c.want {
			t.Errorf("%q: %+v %v", c.in, got, err)
		}
	}
	for in, says := range map[string]string{
		"https://oss-cn-hangzhou.aliyuncs.com":                   "少了 Bucket 名",
		"mybucket.oss-cn-hangzhou-internal.aliyuncs.com":         "内网",
		"mybucket.oss-accelerate.aliyuncs.com":                   "地域",
		"https://dav.jianguoyun.com/dav/MyMind":                  "Bucket 域名",
		"https://mybucket.s3.amazonaws.com":                      "Bucket 域名",
		"mybucket.oss-cn-hangzhou.aliyuncs.com.evil.example/x/y": "Bucket 域名",
	} {
		if got := OSSAddressWrong(in); !strings.Contains(got, says) {
			t.Errorf("%q: %q", in, got)
		}
	}
	if OSSAddressWrong("") != "" {
		t.Error("nothing written is said wrong")
	}
	// A store of an address that is not a bucket's says so, and is not
	// taken for GitHub or an empty place.
	st := OSS("https://oss-cn-hangzhou.aliyuncs.com", "id", "secret", nil)
	if st.Name() != OSSName {
		t.Fatal(st.Name())
	}
	if err := CheckStore(context.Background(), st); err == nil || !strings.Contains(err.Error(), "少了 Bucket 名") {
		t.Fatal(err)
	}
	if _, err := Sync(context.Background(), t.TempDir(), Config{Repo: "oss:x", Store: st}, nil); err == nil || !strings.Contains(err.Error(), "少了 Bucket 名") {
		t.Fatal(err)
	}
}

// ossServer is a bucket of OSS in memory: it checks each request's
// signature against the path it came to, answers as OSS does, and counts.
type ossServer struct {
	mu      sync.Mutex
	objects map[string][]byte
	n       atomic.Int32
	byKind  map[string]int // requests by method and first part of the path
	before  func(w http.ResponseWriter, r *http.Request) bool
}

const ossKeyID, ossSecret = "LTAI5tTest", "secret-of-test"

func ossFail(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(status)
	io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?><Error><Code>`+code+`</Code><Message>x</Message></Error>`)
}

func (s *ossServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.n.Add(1)
	key := strings.TrimPrefix(r.URL.Path, "/")
	at, err := time.Parse("20060102T150405Z", r.Header.Get("x-oss-date"))
	if err != nil {
		ossFail(w, 403, "AccessDenied")
		return
	}
	check := r.Clone(context.Background())
	check.Header.Del("Authorization")
	ossSign(check, "mybucket", key, "cn-hangzhou", ossKeyID, ossSecret, at)
	if got := r.Header.Get("Authorization"); !strings.Contains(got, "Credential="+ossKeyID+"/") {
		ossFail(w, 403, "InvalidAccessKeyId")
		return
	} else if got != check.Header.Get("Authorization") {
		ossFail(w, 403, "SignatureDoesNotMatch")
		return
	}
	if r.Header.Get("If-Match") != "" && r.Method == "PUT" {
		ossFail(w, 400, "InvalidArgument") // OSS takes none on a PUT
		return
	}
	if s.before != nil && s.before(w, r) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	kind, _, _ := strings.Cut(strings.TrimPrefix(key, "MyMind/"), "/")
	if len(kind) > 12 {
		kind = "?"
	}
	s.byKind[r.Method+" "+kind]++
	switch r.Method {
	case "GET":
		data, ok := s.objects[key]
		if !ok {
			ossFail(w, 404, "NoSuchKey")
			return
		}
		w.Header().Set("ETag", `"x"`)
		w.Write(data)
	case "PUT":
		data, _ := io.ReadAll(r.Body)
		s.objects[key] = data
	case "DELETE":
		delete(s.objects, key)
		w.WriteHeader(204)
	default:
		ossFail(w, 405, "MethodNotAllowed")
	}
}

func setupOSS(t *testing.T) (*ossServer, Config) {
	s := &ossServer{objects: map[string][]byte{}, byKind: map[string]int{}}
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	at := OSSPlace{Bucket: "mybucket", Region: "cn-hangzhou", Prefix: "MyMind/"}
	return s, Config{Repo: "oss:test", Store: ossStore(at, srv.URL+"/MyMind/", ossKeyID, ossSecret, nil),
		Now: func() time.Time { return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC) }}
}

// Two computers through a bucket, as through a WebDAV folder; each keeps
// its store from round to round, as the app does, and a round of an edit
// makes a few requests, not the twenty that ran 坚果云's half hour out.
func TestOSSTwoDevices(t *testing.T) {
	s, cfg := setupOSS(t)
	cfgB := cfg
	cfgB.Store = ossStore(OSSPlace{Bucket: "mybucket", Region: "cn-hangzhou", Prefix: "MyMind/"}, cfg.Store.(*davStore).root, ossKeyID, ossSecret, nil)
	a, b := t.TempDir(), t.TempDir()
	put(t, a, "项目.mindmap.json", `{"v":1}`)
	put(t, a, ".library/files/pic.png", "PNG\x00\x01")
	if err := CheckStore(context.Background(), cfg.Store); err != nil {
		t.Fatal(err)
	}
	if res := sync1(t, a, cfg); res.Pushed != 2 {
		t.Fatalf("pushed %+v", res)
	}
	if res := sync1(t, b, cfgB); res.Pulled != 2 || read(b, "项目.mindmap.json") != `{"v":1}` {
		t.Fatalf("pulled %+v", res)
	}
	if _, ok := s.objects["MyMind/HEAD"]; !ok {
		t.Fatalf("not under the folder: %v", s.byKind)
	}

	before := s.n.Load()
	if res := sync1(t, a, cfg); res.Synced() {
		t.Fatalf("idle sync moved %+v", res)
	}
	if n := s.n.Load() - before; n != 1 {
		t.Fatalf("an idle round made %d requests", n)
	}

	// Rounds of one edit each, more than keepTrees: the old trees go, and
	// each round is a few requests.
	for i := range 12 {
		put(t, a, "项目.mindmap.json", `{"v":`+string(rune('a'+i))+`}`)
		before := s.n.Load()
		if res := sync1(t, a, cfg); res.Pushed != 1 {
			t.Fatalf("round %d: %+v", i, res)
		}
		// HEAD read, the blob, the tree and the commit put, HEAD read,
		// put and read back, the old tree deleted, and one commit read
		// that this store had not seen.
		if n := s.n.Load() - before; n > 10 {
			t.Fatalf("round %d made %d requests: %v", i, n, s.byKind)
		}
	}
	trees := 0
	for k := range s.objects {
		if strings.HasPrefix(k, "MyMind/trees/") {
			trees++
		}
	}
	if trees > keepTrees+1 {
		t.Fatalf("%d trees kept", trees)
	}
	if res := sync1(t, b, cfgB); res.Pulled != 1 || read(b, "项目.mindmap.json") != `{"v":l}` {
		t.Fatalf("b: %+v %q", res, read(b, "项目.mindmap.json"))
	}
}

// What OSS refuses is said by its code; a bucket that is not there is not
// taken for an empty store, and too many requests wait a minute.
func TestOSSErrors(t *testing.T) {
	s, cfg := setupOSS(t)
	dir := t.TempDir()
	put(t, dir, "m.mindmap.json", "1")
	for code, says := range map[string]string{
		"NoSuchBucket":          "没有这个 Bucket",
		"SignatureDoesNotMatch": "AccessKey Secret 不对",
		"AccessDenied":          "没有读写这个 Bucket 的权限",
		"RequestTimeTooSkewed":  "时间",
	} {
		status := 403
		if code == "NoSuchBucket" {
			status = 404
		}
		s.before = func(w http.ResponseWriter, r *http.Request) bool {
			ossFail(w, status, code)
			return true
		}
		_, err := Sync(context.Background(), dir, cfg, nil)
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%s: %v", code, err)
		}
		if len(s.objects) != 0 {
			t.Fatalf("%s: written %v", code, s.objects)
		}
	}
	s.before = func(w http.ResponseWriter, r *http.Request) bool {
		ossFail(w, 503, "SlowDown")
		return true
	}
	_, err := Sync(context.Background(), dir, cfg, nil)
	var le *LimitError
	if !errors.As(err, &le) || le.By != OSSName || time.Until(le.Reset) > 2*time.Minute {
		t.Fatalf("limit: %v", err)
	}
	bad := cfg
	bad.Store = ossStore(OSSPlace{Bucket: "mybucket", Region: "cn-hangzhou", Prefix: "MyMind/"}, cfg.Store.(*davStore).root, ossKeyID, "wrong", nil)
	s.before = nil
	if err := CheckStore(context.Background(), bad.Store); err == nil || !strings.Contains(err.Error(), "AccessKey Secret 不对") {
		t.Fatalf("check with a wrong secret: %v", err)
	}
}
