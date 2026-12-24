// Package publish sends decks and articles to LinkedIn, dev.to and Hashnode
// (si publish). Every request is built the same way for a dry run and a real
// send: a dry run prints it (secrets masked) and answers with a stand-in, so
// the steps that depend on an earlier answer still print. Nothing leaves the
// machine unless the caller passes a nil dry-run writer. Stdlib only.
package publish

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/felipeg48/simple-ideas/internal/config"
	"github.com/felipeg48/simple-ideas/internal/home"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Creds are the stored logins, in the user's config dir (never the repo).
type Creds struct {
	LinkedIn struct {
		Token   string `json:"token,omitempty"`
		Expires int64  `json:"expires,omitempty"` // unix seconds; LinkedIn tokens last 60 days
		Person  string `json:"person,omitempty"`  // urn:li:person:<id>
	} `json:"linkedin"`
	DevTo struct {
		Key string `json:"key,omitempty"`
	} `json:"devto"`
	Hashnode struct {
		Token       string `json:"token,omitempty"`
		Host        string `json:"host,omitempty"`        // blog.hashnode.dev
		Publication string `json:"publication,omitempty"` // its id, looked up once
	} `json:"hashnode"`
	Ghost struct {
		Site string `json:"site,omitempty"`
		Key  string `json:"key,omitempty"` // Admin API key, id:secret
	} `json:"ghost"`
	WordPress struct {
		Site     string `json:"site,omitempty"`
		User     string `json:"user,omitempty"`
		Password string `json:"password,omitempty"` // an application password
	} `json:"wordpress"`
	YouTube struct {
		ClientID string `json:"client_id,omitempty"` // the Desktop app client from the Google Cloud console
		Secret   string `json:"client_secret,omitempty"`
		Refresh  string `json:"refresh_token,omitempty"`
	} `json:"youtube"`
	Instagram struct {
		Token  string `json:"token,omitempty"`   // Facebook Login for Business (graph.facebook.com)
		UserID string `json:"user_id,omitempty"` // the Instagram professional account id
	} `json:"instagram"`
	SkillJar struct {
		Key string `json:"key,omitempty"` // an API key (Skilljar dashboard: Organization › API Credentials)
	} `json:"skilljar"`
	EmailLogin struct {
		Host     string `json:"host,omitempty"`
		Port     string `json:"port,omitempty"`
		User     string `json:"user,omitempty"`
		Password string `json:"password,omitempty"` // a plain login: an app password
		From     string `json:"from,omitempty"`     // "Ana <ana@acme.test>"; else the user
		Provider string `json:"provider,omitempty"` // gmail or outlook: XOAUTH2
		ClientID string `json:"client_id,omitempty"`
		Secret   string `json:"client_secret,omitempty"`
		Refresh  string `json:"refresh_token,omitempty"`
	} `json:"email"`
	S3 struct {
		Bucket   string `json:"bucket,omitempty"`
		Region   string `json:"region,omitempty"`
		Key      string `json:"key,omitempty"`
		Secret   string `json:"secret,omitempty"`
		Endpoint string `json:"endpoint,omitempty"` // another S3-compatible service (R2, MinIO); else AWS
	} `json:"s3"`
	GCS struct {
		Bucket string `json:"bucket,omitempty"`
		Key    string `json:"key,omitempty"`    // an HMAC key (Cloud Storage › Settings › Interoperability)
		Secret string `json:"secret,omitempty"` // its secret
	} `json:"gcs"`
	Azure struct {
		Account   string `json:"account,omitempty"`
		Key       string `json:"key,omitempty"` // a storage account access key
		Container string `json:"container,omitempty"`
	} `json:"azure"`
}

// Path is where the logins live: the user's own si.conf (~/.si/si.conf), as
// publish.<service>.<field> lines; $SI_PUBLISH_CONFIG names another file.
func Path() (string, error) {
	if p := os.Getenv("SI_PUBLISH_CONFIG"); p != "" {
		return p, nil
	}
	if p := config.UserPath(); p != "" {
		return p, nil
	}
	return "", fmt.Errorf("no user config folder on this computer")
}

// legacy is the publish.json logins lived in before si 6.4.1; Save moves
// them into si.conf and removes it.
func legacy() string {
	if os.Getenv("SI_PUBLISH_CONFIG") != "" {
		return ""
	}
	return home.Path("publish.json", home.Config)
}

// Load reads the stored logins: an old publish.json first, then the
// publish.* lines of si.conf over it. No file is no logins.
func Load() (Creds, error) {
	var c Creds
	if l := legacy(); l != "" {
		if raw, err := os.ReadFile(l); err == nil {
			if err := json.Unmarshal(raw, &c); err != nil {
				return c, fmt.Errorf("%s: %v", l, err)
			}
		}
	}
	p, err := Path()
	if err != nil {
		return c, err
	}
	f, err := os.Open(p)
	if os.IsNotExist(err) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	defer f.Close()
	nested := map[string]map[string]any{}
	for k, v := range config.Parse(f).Publish {
		svc, field, _ := strings.Cut(k, ".")
		if nested[svc] == nil {
			nested[svc] = map[string]any{}
		}
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && field == "expires" {
			nested[svc][field] = n
		} else {
			nested[svc][field] = v
		}
	}
	raw, _ := json.Marshal(nested)
	return c, json.Unmarshal(raw, &c)
}

// Save writes every login as publish.<service>.<field> lines in si.conf,
// keeping its other lines; the file is readable by the user only (0600, the
// folder 0700). An emptied login's lines are removed. An old publish.json
// is removed once its logins are in si.conf.
func Save(c Creds) error {
	p, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	if f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600); err == nil {
		f.Close() // a new file starts private, before any key is in it
	}
	if err := os.Chmod(p, 0o600); err != nil {
		return err
	}
	raw, _ := json.Marshal(c)
	var all map[string]map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber() // expires stays 1798000000, not 1.798e+09
	dec.Decode(&all)
	svcs := make([]string, 0, len(all))
	for svc := range all {
		svcs = append(svcs, svc)
	}
	sort.Strings(svcs)
	for _, svc := range svcs {
		for _, field := range credFields(svc) {
			key := "publish." + svc + "." + field
			v, ok := all[svc][field]
			if !ok {
				if err := config.UnsetKey(p, key); err != nil {
					return err
				}
				continue
			}
			if err := config.SetKey(p, key, fmt.Sprint(v)); err != nil {
				return err
			}
		}
	}
	if l := legacy(); l != "" {
		if err := os.Remove(l); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// credFields lists a service's json field names in Creds, so Save can drop
// the lines of a field that is now empty.
func credFields(svc string) []string {
	t := reflect.TypeOf(Creds{})
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if name, _, _ := strings.Cut(f.Tag.Get("json"), ","); name == svc {
			var out []string
			for j := 0; j < f.Type.NumField(); j++ {
				n, _, _ := strings.Cut(f.Type.Field(j).Tag.Get("json"), ",")
				out = append(out, n)
			}
			return out
		}
	}
	return nil
}

var client = &http.Client{Timeout: 60 * time.Second}

// secretHeaders are masked in a dry run.
var secretHeaders = map[string]bool{"Authorization": true, "Api-Key": true}

func mask(v string) string {
	if strings.Contains(v, "<not logged in>") {
		return v
	}
	tok := v
	if i := strings.LastIndexByte(v, ' '); i >= 0 {
		tok = v[i+1:]
	}
	if len(tok) <= 4 {
		return strings.TrimSuffix(v, tok) + "****"
	}
	return strings.TrimSuffix(v, tok) + "****" + tok[len(tok)-4:]
}

// do sends req (with body), or, in a dry run (dry != nil), prints it and
// returns fake as the answer. A status outside 2xx is an error with the body.
func do(ctx context.Context, req *http.Request, body []byte, dry io.Writer, fake string) ([]byte, http.Header, error) {
	if dry != nil {
		fmt.Fprintf(dry, "%s %s\n", req.Method, req.URL)
		keys := make([]string, 0, len(req.Header))
		for k := range req.Header {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			v := req.Header.Get(k)
			if secretHeaders[k] {
				v = mask(v)
			}
			fmt.Fprintf(dry, "  %s: %s\n", k, v)
		}
		switch ct := req.Header.Get("Content-Type"); {
		case strings.Contains(ct, "json"):
			var pretty bytes.Buffer
			if json.Indent(&pretty, body, "  ", "  ") == nil {
				fmt.Fprintf(dry, "  %s\n", pretty.String())
			}
		case len(body) > 0:
			fmt.Fprintf(dry, "  <%d bytes of %s>\n", len(body), ct)
		case strings.Contains(ct, "pdf"):
			fmt.Fprintf(dry, "  <the deck as PDF>\n")
		}
		fmt.Fprintln(dry)
		h := http.Header{}
		h.Set("X-Restli-Id", "<post id>")
		return []byte(fake), h, nil
	}
	req = req.WithContext(ctx)
	if body != nil {
		req.Body = io.NopCloser(bytes.NewReader(body))
		req.ContentLength = int64(len(body))
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		msg := strings.TrimSpace(string(out))
		if len(msg) > 400 {
			msg = msg[:400] + "…"
		}
		return out, resp.Header, &HTTPError{Code: resp.StatusCode, Text: fmt.Sprintf("%s %s: %s %s", req.Method, req.URL.Host+req.URL.Path, resp.Status, msg)}
	}
	return out, resp.Header, nil
}

// HTTPError is an answer outside 2xx: its status code, and the request, the
// status and the start of the body as text.
type HTTPError struct {
	Code int
	Text string
}

func (e *HTTPError) Error() string { return e.Text }

// statusOf is the HTTP status of err, 0 when it is not an HTTPError.
func statusOf(err error) int {
	var he *HTTPError
	if errors.As(err, &he) {
		return he.Code
	}
	return 0
}

func jsonReq(method, url string, v any) (*http.Request, []byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false) // text with < > & reads as written
	if err := enc.Encode(v); err != nil {
		return nil, nil, err
	}
	body := bytes.TrimSpace(buf.Bytes())
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return req, body, nil
}
