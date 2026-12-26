package publish

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// fakeSMTP is a mail server on 127.0.0.1 that takes one login and records
// what it is sent. It offers no STARTTLS (localhost may log in plain).
type fakeSMTP struct {
	addr  string
	auth  chan string // the AUTH line's mechanism and decoded answer
	data  chan string
	allow bool
}

func startSMTP(t *testing.T, allow bool) *fakeSMTP {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	f := &fakeSMTP{addr: ln.Addr().String(), auth: make(chan string, 4), data: make(chan string, 4), allow: allow}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go f.serve(c)
		}
	}()
	return f
}

func (f *fakeSMTP) serve(c net.Conn) {
	defer c.Close()
	r := bufio.NewReader(c)
	say := func(s string) { io.WriteString(c, s+"\r\n") }
	say("220 fake ESMTP")
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		cmd := strings.TrimSpace(line)
		switch up := strings.ToUpper(cmd); {
		case strings.HasPrefix(up, "EHLO"):
			say("250-fake")
			say("250 AUTH PLAIN XOAUTH2")
		case strings.HasPrefix(up, "AUTH"):
			parts := strings.Fields(cmd)
			raw, _ := base64.StdEncoding.DecodeString(parts[len(parts)-1])
			f.auth <- parts[1] + " " + string(raw)
			if f.allow {
				say("235 ok")
			} else {
				say("334 " + base64.StdEncoding.EncodeToString([]byte(`{"status":"401"}`)))
				r.ReadString('\n')
				say("535 no")
			}
		case strings.HasPrefix(up, "MAIL"), strings.HasPrefix(up, "RCPT"):
			say("250 ok")
		case up == "DATA":
			say("354 go")
			var b strings.Builder
			for {
				l, err := r.ReadString('\n')
				if err != nil || l == ".\r\n" {
					break
				}
				b.WriteString(l)
			}
			f.data <- b.String()
			say("250 queued")
		case up == "QUIT":
			say("221 bye")
			return
		default:
			say("250 ok")
		}
	}
}

func (f *fakeSMTP) server(t *testing.T) *SMTP {
	h, p, _ := net.SplitHostPort(f.addr)
	port, _ := strconv.Atoi(p)
	return &SMTP{Host: h, Port: port, User: "ana@acme.test"}
}

func testMail() Mail {
	return Mail{From: "Ana Ruiz <ana@acme.test>", To: "Ben <ben@acme.test>", Subject: "The Thursday Promise\r\nBcc: evil@x",
		Text: "Here it is.", HTML: "<p>Here it is.</p>",
		Files: []File{{Name: "talk.html", Type: "text/html", Data: []byte("<!doctype html><title>t</title>")}, {Name: "talk.pdf", Type: "application/pdf", Data: bytes.Repeat([]byte{7}, 300)}}}
}

func TestSendPlainOverSMTP(t *testing.T) {
	f := startSMTP(t, true)
	s := f.server(t)
	s.Password = "app-password"
	if err := s.Send(context.Background(), testMail(), nil); err != nil {
		t.Fatal(err)
	}
	if a := <-f.auth; a != "PLAIN \x00ana@acme.test\x00app-password" {
		t.Fatalf("auth %q", a)
	}
	msg, err := mail.ReadMessage(strings.NewReader(<-f.data))
	if err != nil {
		t.Fatal(err)
	}
	if got := msg.Header.Get("Subject"); got != "The Thursday Promise Bcc: evil@x" {
		t.Fatalf("subject %q (one line, no injected header)", got)
	}
	if msg.Header.Get("Bcc") != "" {
		t.Fatal("a header was injected")
	}
	_, params, _ := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	mr := multipart.NewReader(msg.Body, params["boundary"])
	var names []string
	for {
		p, err := mr.NextPart()
		if err != nil {
			break
		}
		if n := p.FileName(); n != "" {
			body, _ := io.ReadAll(base64.NewDecoder(base64.StdEncoding, p))
			if n == "talk.pdf" && len(body) != 300 {
				t.Fatalf("pdf came back as %d bytes", len(body))
			}
			names = append(names, n)
		}
	}
	if strings.Join(names, ",") != "talk.html,talk.pdf" {
		t.Fatalf("attachments %v", names)
	}
}

func TestSendXOAUTH2(t *testing.T) {
	f := startSMTP(t, true)
	s := f.server(t)
	s.Token = "ya29.token"
	if err := s.Send(context.Background(), testMail(), nil); err != nil {
		t.Fatal(err)
	}
	if a := <-f.auth; a != "XOAUTH2 user=ana@acme.test\x01auth=Bearer ya29.token\x01\x01" {
		t.Fatalf("auth %q", a)
	}
	<-f.data

	bad := startSMTP(t, false)
	s = bad.server(t)
	s.Token = "expired"
	err := s.Verify(context.Background())
	if err == nil || !strings.Contains(err.Error(), "refused the token") {
		t.Fatalf("a refused token: %v", err)
	}
}

func TestSendDryRunMasks(t *testing.T) {
	var out bytes.Buffer
	s := &SMTP{Host: "smtp.gmail.com", Port: 587, User: "ana@acme.test", Password: "abcd efgh ijkl mnop"}
	if err := s.Send(context.Background(), testMail(), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "abcd") || strings.Contains(out.String(), "ijkl") || !strings.Contains(out.String(), "Attachment: talk.pdf") {
		t.Fatalf("dry run:\n%s", out.String())
	}
}

func TestEmailConfEnvWins(t *testing.T) {
	var c Creds
	c.EmailLogin.Provider, c.EmailLogin.User, c.EmailLogin.Refresh = "gmail", "ana@acme.test", "stored"
	t.Setenv("SI_EMAIL_REFRESH_TOKEN", "from-env")
	e, err := c.Email()
	if err != nil {
		t.Fatal(err)
	}
	if e.Host != "smtp.gmail.com" || e.Port != 587 || e.Refresh != "from-env" || e.From != "ana@acme.test" {
		t.Fatalf("%+v", e)
	}
	t.Setenv("SI_EMAIL_PORT", "x")
	if _, err := c.Email(); err == nil {
		t.Fatal("a bad port passed")
	}
}

func TestParseServer(t *testing.T) {
	for in, want := range map[string]string{"smtp.acme.test": "smtp.acme.test 587", "smtps://smtp.acme.test": "smtp.acme.test 465",
		"smtp://mail.acme.test:2525": "mail.acme.test 2525", "smtp.acme.test:465": "smtp.acme.test 465"} {
		h, p, err := ParseServer(in)
		if err != nil || h+" "+strconv.Itoa(p) != want {
			t.Errorf("%s: %s %d %v", in, h, p, err)
		}
	}
	if _, _, err := ParseServer("a b"); err == nil {
		t.Error("a bad server passed")
	}
}

func TestMailProviderToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("grant_type") != "refresh_token" || r.Form.Get("refresh_token") != "R1" {
			http.Error(w, `{"error":"invalid_grant"}`, 400)
			return
		}
		io.WriteString(w, `{"access_token":"A","refresh_token":"R2"}`)
	}))
	defer srv.Close()
	p := MailProviders["outlook"]
	p.TokenURL = srv.URL
	a, r, err := p.Token(context.Background(), map[string][]string{"grant_type": {"refresh_token"}, "refresh_token": {"R1"}})
	if err != nil || a != "A" || r != "R2" {
		t.Fatalf("%s %s %v", a, r, err)
	}
	if _, _, err := p.Token(context.Background(), map[string][]string{"grant_type": {"refresh_token"}, "refresh_token": {"old"}}); err == nil || !strings.Contains(err.Error(), "login email") {
		t.Fatalf("a revoked login: %v", err)
	}
	if u := MailProviders["gmail"].LoginURL("id", "http://127.0.0.1:8723/callback", "st", "v"); !strings.Contains(u, "access_type=offline") || !strings.Contains(u, "mail.google.com") {
		t.Fatal(u)
	}
}

// AWS's own presigned URL example (Signature Version 4, query parameters).
func TestS3PresignVector(t *testing.T) {
	b := &Bucket{Kind: "s3", Name: "examplebucket", Region: "us-east-1", Key: "AKIAIOSFODNN7EXAMPLE", Secret: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
		Now: func() time.Time { return time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC) }}
	link, err := b.Link("https://examplebucket.s3.amazonaws.com/test.txt", "test.txt", 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(link, "X-Amz-Signature=aeeed9bbccd4d02ee5c0109b86d86835f995330da4c265957d157751f604d404") {
		t.Fatal(link)
	}
}

func TestBucketUpload(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "talk.html")
	os.WriteFile(file, []byte("<!doctype html>big"), 0o644)
	for _, kind := range []string{"s3", "gcs", "azure"} {
		var got *http.Request
		var body string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			got, body = r, string(b)
		}))
		b := &Bucket{Kind: kind, Name: "decks", Region: "us-east-1", Key: "K", Secret: base64.StdEncoding.EncodeToString([]byte("secret")), Endpoint: srv.URL}
		link, err := b.Upload(context.Background(), file, "talk deck.html", "text/html", 3, nil)
		srv.Close()
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		if got.Method != "PUT" || body != "<!doctype html>big" || !strings.HasPrefix(got.URL.Path, "/decks/si/") || !strings.HasSuffix(got.URL.EscapedPath(), "/talk%20deck.html") {
			t.Fatalf("%s: %s %s %q", kind, got.Method, got.URL.EscapedPath(), body)
		}
		switch kind {
		case "azure":
			if !strings.HasPrefix(got.Header.Get("Authorization"), "SharedKey K:") || got.Header.Get("x-ms-blob-type") != "BlockBlob" || !strings.Contains(link, "sp=r") {
				t.Fatalf("azure: %v %s", got.Header, link)
			}
		default:
			if !strings.Contains(got.Header.Get("Authorization"), "Credential=K/") || !strings.Contains(link, "X-Amz-Expires=259200") {
				t.Fatalf("%s: %v %s", kind, got.Header, link)
			}
		}
	}
	if _, err := (&Bucket{Kind: "s3"}).Upload(context.Background(), file, "x", "text/html", 8, nil); err == nil {
		t.Fatal("an 8-day link passed")
	}
}

func TestBucketFromEnv(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "AK")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "SK")
	t.Setenv("AWS_REGION", "")
	t.Setenv("AWS_DEFAULT_REGION", "")
	var c Creds
	c.S3.Bucket = "decks"
	b, err := c.Bucket("s3")
	if err != nil || b.Key != "AK" || b.Region != "us-east-1" || b.Missing() != "" {
		t.Fatalf("%+v %v", b, err)
	}
	a, _ := Creds{}.Bucket("azure")
	if a.Missing() != "container, account, key" {
		t.Fatal(a.Missing())
	}
}

func TestMessageInlinePicture(t *testing.T) {
	m := testMail()
	m.HTML = `<img src="cid:si-card">`
	m.Files = append(m.Files, File{Name: "card.gif", Type: "image/gif", Data: []byte("GIF89a"), ID: "si-card"})
	raw, err := Message(m, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	rel, att := strings.Index(s, "multipart/related"), strings.Index(s, "filename=talk.pdf")
	if rel < 0 || att < rel || !strings.Contains(s, "Content-Id: <si-card>") || !strings.Contains(s, "Content-Disposition: inline; filename=card.gif") {
		t.Fatalf("message:\n%s", s)
	}
}
