package ghsync

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

// OSSName is the store of 阿里云 OSS as the user knows it.
const OSSName = "阿里云 OSS"

// OSSPlace is where in 阿里云 OSS the store is: a bucket, its region, and
// a folder in it (Prefix, "" or ending in /).
type OSSPlace struct {
	Bucket, Region, Host, Prefix string
}

// ParseOSS reads the address of a bucket as the OSS console gives it
// (Bucket 概览 → 外网访问 Endpoint, the bucket's own domain), with a
// folder after it if the store is to be in one:
// https://mybucket.oss-cn-hangzhou.aliyuncs.com/MyMind. The https:// may
// be left out.
func ParseOSS(address string) (OSSPlace, error) {
	address = strings.TrimSpace(address)
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	u, err := url.Parse(address)
	if err != nil || u.Host == "" {
		return OSSPlace{}, fmt.Errorf("地址的样子是 https://Bucket名.oss-cn-hangzhou.aliyuncs.com")
	}
	host := strings.ToLower(u.Hostname())
	if strings.HasPrefix(host, "oss-") && strings.Count(host, ".") == 2 {
		return OSSPlace{}, fmt.Errorf("地址前面少了 Bucket 名：Bucket名.oss-cn-hangzhou.aliyuncs.com")
	}
	bucket, endpoint, _ := strings.Cut(host, ".")
	region, ok := strings.CutSuffix(endpoint, ".aliyuncs.com")
	if !ok || !strings.HasPrefix(region, "oss-") {
		return OSSPlace{}, fmt.Errorf("地址要用 Bucket 概览页「外网访问」的 Bucket 域名，像 Bucket名.oss-cn-hangzhou.aliyuncs.com")
	}
	region = strings.TrimPrefix(region, "oss-")
	switch {
	case strings.HasSuffix(region, "-internal"):
		return OSSPlace{}, fmt.Errorf("这是内网的地址，只有阿里云的服务器连得上：换成「外网访问」的那个")
	case region == "accelerate" || region == "accelerate-overseas" || strings.Contains(region, "."):
		return OSSPlace{}, fmt.Errorf("要用 Bucket 所在地域的外网地址，像 Bucket名.oss-cn-hangzhou.aliyuncs.com")
	case bucket == "" || region == "":
		return OSSPlace{}, fmt.Errorf("地址的样子是 https://Bucket名.oss-cn-hangzhou.aliyuncs.com")
	}
	prefix := strings.Trim(u.Path, "/")
	if prefix != "" {
		prefix += "/"
	}
	return OSSPlace{Bucket: bucket, Region: region, Host: host, Prefix: prefix}, nil
}

// OSSAddressWrong says what is wrong with an address of OSS as it is
// written, "" when nothing (or nothing yet).
func OSSAddressWrong(address string) string {
	if strings.TrimSpace(address) == "" {
		return ""
	}
	if _, err := ParseOSS(address); err != nil {
		return err.Error()
	}
	return ""
}

// OSS is a store in a bucket of 阿里云 OSS, the files as in a WebDAV folder
// (WebDAV): objects/, trees/, commits/ and HEAD, under the address's
// folder. It is reached with an AccessKey, best a RAM user's allowed this
// bucket alone, each request signed by OSS's V4 (ossSign). client nil is
// http.DefaultClient. An address that is not a bucket's makes a store
// that says so at each request, never one taken for another place.
func OSS(address, keyID, secret string, client *http.Client) Store {
	at, err := ParseOSS(address)
	if err != nil {
		d := ossStore(at, "https://invalid/", keyID, secret, client)
		d.bad = err
		return d
	}
	return ossStore(at, "https://"+at.Host+"/"+ossEscape(at.Prefix), keyID, secret, client)
}

// ossStore is OSS's store at root, which a test points at its own server.
func ossStore(at OSSPlace, root, keyID, secret string, client *http.Client) *davStore {
	if client == nil {
		client = http.DefaultClient
	}
	d := &davStore{root: root, client: client, name: OSSName, objects: true,
		limitWait: time.Minute, trees: map[string]davTree{}, commits: map[string]davCommit{}}
	d.auth = func(req *http.Request, p string) {
		ossSign(req, at.Bucket, at.Prefix+p, at.Region, keyID, secret, time.Now())
	}
	return d
}

// ossSign signs req, for the object key of bucket, as OSS's V4 asks
// (OSS4-HMAC-SHA256): the request's canonical form hashed, and that signed
// by a key made from the secret, the day, the region and the service. Its
// signatures are those of 阿里云's own SDK (TestOSSSignature).
func ossSign(req *http.Request, bucket, key, region, keyID, secret string, now time.Time) {
	now = now.UTC()
	stamp, day := now.Format("20060102T150405Z"), now.Format("20060102")
	req.Header.Set("x-oss-date", stamp)
	req.Header.Set("x-oss-content-sha256", "UNSIGNED-PAYLOAD")

	// The headers signed: x-oss-*, Content-Type and Content-MD5.
	var names []string
	for k := range req.Header {
		if low := strings.ToLower(k); strings.HasPrefix(low, "x-oss-") || low == "content-type" || low == "content-md5" {
			names = append(names, low)
		}
	}
	slices.Sort(names)
	var canon bytes.Buffer
	canon.WriteString(req.Method + "\n")
	canon.WriteString(ossEscape("/"+bucket+"/"+key) + "\n")
	canon.WriteString("\n") // no query
	for _, k := range names {
		vals := req.Header.Values(k)
		for i := range vals {
			vals[i] = strings.TrimSpace(vals[i])
		}
		canon.WriteString(k + ":" + strings.Join(vals, ",") + "\n")
	}
	canon.WriteString("\n") // the headers' block ended
	canon.WriteString("\n") // no additional headers
	canon.WriteString("UNSIGNED-PAYLOAD")

	scope := day + "/" + region + "/oss/aliyun_v4_request"
	hash := sha256.Sum256(canon.Bytes())
	toSign := "OSS4-HMAC-SHA256\n" + stamp + "\n" + scope + "\n" + hex.EncodeToString(hash[:])

	mac := func(key []byte, s string) []byte {
		h := hmac.New(sha256.New, key)
		h.Write([]byte(s))
		return h.Sum(nil)
	}
	k := mac([]byte("aliyun_v4"+secret), day)
	k = mac(k, region)
	k = mac(k, "oss")
	k = mac(k, "aliyun_v4_request")
	sig := hex.EncodeToString(mac(k, toSign))
	req.Header.Set("Authorization", "OSS4-HMAC-SHA256 Credential="+keyID+"/"+scope+",Signature="+sig)
}

// ossEscape escapes a path as OSS's signature has it: all but letters,
// figures, -._~ and /.
func ossEscape(p string) string {
	var b strings.Builder
	for i := 0; i < len(p); i++ {
		c := p[i]
		if 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || strings.IndexByte("-._~/", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

var ossCodeRe = regexp.MustCompile(`<Code>([^<]+)</Code>`)

// ossCode is the code of what OSS refused, in the XML of its answer.
func ossCode(body []byte) string {
	if m := ossCodeRe.FindSubmatch(body); m != nil {
		return string(m[1])
	}
	return ""
}

// ossSays is what a code of OSS's means to the user, "" for one said by
// its status alone.
func ossSays(code string) string {
	switch code {
	case "InvalidAccessKeyId":
		return OSSName + " 不认这个 AccessKey ID：检查有没有复制全，或者它是不是被禁用了"
	case "SignatureDoesNotMatch":
		return OSSName + " 说 AccessKey Secret 不对：检查有没有复制全"
	case "AccessDenied":
		return "这个 AccessKey 没有读写这个 Bucket 的权限：在 RAM 访问控制里给它的用户授权这个 Bucket（读写）"
	case "NoSuchBucket":
		return OSSName + " 上没有这个 Bucket：检查地址里的 Bucket 名和地域"
	case "RequestTimeTooSkewed":
		return "这台设备的时间和标准时间差得太多，" + OSSName + " 拒绝了：把系统时间设成自动"
	case "UserDisable", "AccountDisabled":
		return OSSName + " 停用了这个账号的访问，可能是欠费了：到阿里云控制台看看"
	}
	return ""
}
