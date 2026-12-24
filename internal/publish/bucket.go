package publish

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Buckets: a file too big to attach (a deck with its videos) goes to an S3,
// Cloud Storage or Azure Blob bucket and the mail carries a signed link that
// works for a few days. Signing is done here (SigV4 for S3 and for Cloud
// Storage's HMAC interoperability, Shared Key and a read-only SAS for
// Azure): stdlib only.

// MaxLinkDays is the longest a signed link lasts (SigV4's limit: 7 days).
const MaxLinkDays = 7

// Bucket is where a file goes and how its link is made.
type Bucket struct {
	Kind     string // s3, gcs or azure
	Name     string // the bucket, or the Azure container
	Region   string // s3: us-east-1…; gcs: auto
	Key      string // access key id, HMAC key id, or the Azure account name
	Secret   string // its secret, or the Azure account key (base64)
	Endpoint string // https://… for S3-compatible services and tests; else the cloud's own
	Client   *http.Client
	Now      func() time.Time // tests pin the clock
}

// BucketEnv names each bucket setting's environment variable, the clouds' own
// where they have one.
var BucketEnv = map[string][][2]string{
	"s3":    {{"bucket", "SI_S3_BUCKET"}, {"region", "AWS_REGION"}, {"key", "AWS_ACCESS_KEY_ID"}, {"secret", "AWS_SECRET_ACCESS_KEY"}, {"endpoint", "SI_S3_ENDPOINT"}},
	"gcs":   {{"bucket", "SI_GCS_BUCKET"}, {"key", "SI_GCS_KEY"}, {"secret", "SI_GCS_SECRET"}},
	"azure": {{"account", "AZURE_STORAGE_ACCOUNT"}, {"key", "AZURE_STORAGE_KEY"}, {"container", "SI_AZURE_CONTAINER"}},
}

// Bucket is the bucket of kind from c with the environment over it.
func (c Creds) Bucket(kind string) (*Bucket, error) {
	m := map[string]string{}
	switch kind {
	case "s3":
		m = map[string]string{"bucket": c.S3.Bucket, "region": c.S3.Region, "key": c.S3.Key, "secret": c.S3.Secret, "endpoint": c.S3.Endpoint}
	case "gcs":
		m = map[string]string{"bucket": c.GCS.Bucket, "key": c.GCS.Key, "secret": c.GCS.Secret}
	case "azure":
		m = map[string]string{"account": c.Azure.Account, "key": c.Azure.Key, "container": c.Azure.Container}
	default:
		return nil, fmt.Errorf("--upload %q: use s3, gcs or azure", kind)
	}
	for _, kv := range BucketEnv[kind] {
		if v := os.Getenv(kv[1]); v != "" {
			m[kv[0]] = v
		}
	}
	if kind == "s3" && m["region"] == "" {
		m["region"] = os.Getenv("AWS_DEFAULT_REGION")
	}
	b := &Bucket{Kind: kind, Name: m["bucket"], Region: m["region"], Key: m["key"], Secret: m["secret"], Endpoint: strings.TrimRight(m["endpoint"], "/")}
	switch kind {
	case "s3":
		if b.Region == "" {
			b.Region = "us-east-1"
		}
	case "gcs":
		b.Region = "auto"
	case "azure":
		b.Name, b.Key, b.Secret = m["container"], m["account"], m["key"]
	}
	return b, nil
}

// Missing names the settings the bucket still needs ("" when none).
func (b *Bucket) Missing() string {
	names := [3]string{"bucket", "key", "secret"}
	if b.Kind == "azure" {
		names = [3]string{"container", "account", "key"}
	}
	var miss []string
	for i, v := range []string{b.Name, b.Key, b.Secret} {
		if v == "" {
			miss = append(miss, names[i])
		}
	}
	return strings.Join(miss, ", ")
}

func (b *Bucket) now() time.Time {
	if b.Now != nil {
		return b.Now().UTC()
	}
	return time.Now().UTC()
}

// objectURL is the address of object (already a path of encoded segments).
func (b *Bucket) objectURL(object string) string {
	switch {
	case b.Endpoint != "":
		return b.Endpoint + "/" + b.Name + "/" + object
	case b.Kind == "gcs":
		return "https://storage.googleapis.com/" + b.Name + "/" + object
	case b.Kind == "azure":
		return "https://" + b.Key + ".blob.core.windows.net/" + b.Name + "/" + object
	}
	return "https://" + b.Name + ".s3." + b.Region + ".amazonaws.com/" + object
}

// Upload puts the file at path into the bucket as si/<random>/<name> and
// returns a link to read it for days (1–7). With dry != nil it prints the
// request and returns the link it would make.
func (b *Bucket) Upload(ctx context.Context, path, name, ctype string, days int, dry io.Writer) (string, error) {
	if days < 1 || days > MaxLinkDays {
		return "", fmt.Errorf("a link lasts 1 to %d days, not %d", MaxLinkDays, days)
	}
	st, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	object := "si/" + NewState()[:12] + "/" + escapePath(name)
	u := b.objectURL(object)
	link, err := b.Link(u, object, time.Duration(days)*24*time.Hour)
	if err != nil {
		return "", err
	}
	if dry != nil {
		fmt.Fprintf(dry, "PUT %s\n  <%s of %s from %s>\n  link for the mail (%d days): %s\n\n", u, Bytes(int(st.Size())), ctype, path, days, maskQuery(link))
		return link, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	req, err := http.NewRequestWithContext(ctx, "PUT", u, f)
	if err != nil {
		return "", err
	}
	req.ContentLength = st.Size()
	req.Header.Set("Content-Type", ctype)
	if err := b.sign(req, f); err != nil {
		return "", err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	cl := b.Client
	if cl == nil {
		cl = &http.Client{} // no timeout: a big file takes as long as it takes; ctx ends it
	}
	resp, err := cl.Do(req)
	if err != nil {
		return "", fmt.Errorf("%s upload: %v", b.Kind, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		out, _ := io.ReadAll(io.LimitReader(resp.Body, 600))
		return "", fmt.Errorf("%s upload: PUT %s: %s %s", b.Kind, u, resp.Status, strings.TrimSpace(string(out)))
	}
	return link, nil
}

// sign adds the request's login: SigV4 headers (the payload hashed from
// body) for s3 and gcs, Shared Key for azure.
func (b *Bucket) sign(req *http.Request, body io.Reader) error {
	now := b.now()
	if b.Kind == "azure" {
		req.Header.Set("x-ms-date", now.Format(http.TimeFormat))
		req.Header.Set("x-ms-version", azureVersion)
		req.Header.Set("x-ms-blob-type", "BlockBlob")
		sig, err := b.azureSig(azureSharedKey(req, b.Key))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "SharedKey "+b.Key+":"+sig)
		return nil
	}
	h := sha256.New()
	if _, err := io.Copy(h, body); err != nil {
		return err
	}
	payload := hex.EncodeToString(h.Sum(nil))
	amz := now.Format("20060102T150405Z")
	req.Header.Set("x-amz-date", amz)
	req.Header.Set("x-amz-content-sha256", payload)
	signed := []string{"content-type", "host", "x-amz-content-sha256", "x-amz-date"}
	var canon strings.Builder
	for _, k := range signed {
		v := req.Header.Get(k)
		if k == "host" {
			v = req.URL.Host
		}
		canon.WriteString(k + ":" + strings.TrimSpace(v) + "\n")
	}
	scope := amz[:8] + "/" + b.Region + "/s3/aws4_request"
	creq := strings.Join([]string{req.Method, req.URL.EscapedPath(), "", canon.String(), strings.Join(signed, ";"), payload}, "\n")
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+b.Key+"/"+scope+", SignedHeaders="+strings.Join(signed, ";")+", Signature="+b.sigV4(amz, scope, creq))
	return nil
}

// Link is a signed address that reads object for d: a SigV4 presigned GET
// (s3, gcs) or a read-only service SAS (azure).
func (b *Bucket) Link(u, object string, d time.Duration) (string, error) {
	now := b.now()
	if b.Kind == "azure" {
		exp := now.Add(d).Format("2006-01-02T15:04:05Z")
		blob, _ := url.PathUnescape(object)
		sts := strings.Join([]string{"r", "", exp, "/blob/" + b.Key + "/" + b.Name + "/" + blob, "", "", "https", azureVersion, "b", "", "", "", "", "", "", ""}, "\n")
		sig, err := b.azureSig(sts)
		if err != nil {
			return "", err
		}
		q := url.Values{"sv": {azureVersion}, "sp": {"r"}, "se": {exp}, "sr": {"b"}, "spr": {"https"}, "sig": {sig}}
		return u + "?" + q.Encode(), nil
	}
	pu, err := url.Parse(u)
	if err != nil {
		return "", err
	}
	amz := now.Format("20060102T150405Z")
	scope := amz[:8] + "/" + b.Region + "/s3/aws4_request"
	q := map[string]string{"X-Amz-Algorithm": "AWS4-HMAC-SHA256", "X-Amz-Credential": b.Key + "/" + scope, "X-Amz-Date": amz,
		"X-Amz-Expires": strconv.Itoa(int(d / time.Second)), "X-Amz-SignedHeaders": "host"}
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = awsEscape(k, false) + "=" + awsEscape(q[k], false)
	}
	cq := strings.Join(parts, "&")
	creq := strings.Join([]string{"GET", pu.EscapedPath(), cq, "host:" + pu.Host + "\n", "host", "UNSIGNED-PAYLOAD"}, "\n")
	return u + "?" + cq + "&X-Amz-Signature=" + b.sigV4(amz, scope, creq), nil
}

func hmacSHA(key []byte, s string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(s))
	return m.Sum(nil)
}

// sigV4 signs a canonical request with the key derived for scope's day and region.
func (b *Bucket) sigV4(amz, scope, creq string) string {
	sum := sha256.Sum256([]byte(creq))
	sts := "AWS4-HMAC-SHA256\n" + amz + "\n" + scope + "\n" + hex.EncodeToString(sum[:])
	k := hmacSHA([]byte("AWS4"+b.Secret), amz[:8])
	k = hmacSHA(k, b.Region)
	k = hmacSHA(k, "s3")
	k = hmacSHA(k, "aws4_request")
	return hex.EncodeToString(hmacSHA(k, sts))
}

// awsEscape is SigV4's URI encoding: everything but A-Z a-z 0-9 - _ . ~
// (and / when slash) as %XX.
func awsEscape(s string, slash bool) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' || c == '~' || slash && c == '/' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// escapePath encodes a file name as one path segment.
func escapePath(name string) string { return awsEscape(name, false) }

const azureVersion = "2021-08-06"

// azureSharedKey is the Shared Key string to sign of a Blob request.
func azureSharedKey(req *http.Request, account string) string {
	length := ""
	if req.ContentLength > 0 {
		length = strconv.FormatInt(req.ContentLength, 10)
	}
	var ms []string
	for k := range req.Header {
		if lk := strings.ToLower(k); strings.HasPrefix(lk, "x-ms-") {
			ms = append(ms, lk)
		}
	}
	sort.Strings(ms)
	var canon strings.Builder
	for _, k := range ms {
		canon.WriteString(k + ":" + strings.TrimSpace(req.Header.Get(k)) + "\n")
	}
	return strings.Join([]string{req.Method, "", "", length, "", req.Header.Get("Content-Type"), "", "", "", "", "", ""}, "\n") + "\n" +
		canon.String() + "/" + account + req.URL.EscapedPath()
}

func (b *Bucket) azureSig(sts string) (string, error) {
	key, err := base64.StdEncoding.DecodeString(b.Secret)
	if err != nil {
		return "", fmt.Errorf("azure: the account key is not base64 (copy it from Storage account › Access keys)")
	}
	return base64.StdEncoding.EncodeToString(hmacSHA(key, sts)), nil
}

// maskQuery hides every signed link's signature in a dry run.
func maskQuery(text string) string {
	for _, k := range []string{"X-Amz-Signature=", "sig="} {
		for from := 0; ; {
			i := strings.Index(text[from:], k)
			if i < 0 {
				break
			}
			i += from + len(k)
			end := strings.IndexAny(text[i:], "&)\n ")
			if end < 0 {
				end = len(text) - i
			}
			text = text[:i] + "****" + text[i+end:]
			from = i + 4
		}
	}
	return text
}
