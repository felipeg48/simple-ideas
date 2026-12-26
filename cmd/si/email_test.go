package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/publish"
)

// mailSink is a mail server on 127.0.0.1 that keeps every message it takes.
func mailSink(t *testing.T) (port string, got chan string) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	got = make(chan string, 10)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				r := bufio.NewReader(c)
				io.WriteString(c, "220 sink\r\n")
				for {
					l, err := r.ReadString('\n')
					if err != nil {
						return
					}
					switch up := strings.ToUpper(strings.TrimSpace(l)); {
					case strings.HasPrefix(up, "EHLO"):
						io.WriteString(c, "250-sink\r\n250 AUTH PLAIN\r\n")
					case strings.HasPrefix(up, "AUTH"):
						io.WriteString(c, "235 ok\r\n")
					case up == "DATA":
						io.WriteString(c, "354 go\r\n")
						var b strings.Builder
						for {
							l, err := r.ReadString('\n')
							if err != nil || l == ".\r\n" {
								break
							}
							b.WriteString(l)
						}
						got <- b.String()
						io.WriteString(c, "250 ok\r\n")
					case up == "QUIT":
						io.WriteString(c, "221 bye\r\n")
						return
					default:
						io.WriteString(c, "250 ok\r\n")
					}
				}
			}(c)
		}
	}()
	_, port, _ = net.SplitHostPort(ln.Addr().String())
	return port, got
}

func TestPublishEmailCards(t *testing.T) {
	port, got := mailSink(t)
	dir := t.TempDir()
	t.Setenv("SI_PUBLISH_CONFIG", filepath.Join(dir, "si.conf"))
	for k, v := range map[string]string{"SI_EMAIL_HOST": "127.0.0.1", "SI_EMAIL_PORT": port, "SI_EMAIL_USER": "ana@acme.test", "SI_EMAIL_PASSWORD": "pw", "SI_EMAIL_FROM": "Ana <ana@acme.test>"} {
		t.Setenv(k, v)
	}
	card := filepath.Join(dir, "card.md")
	os.WriteFile(card, []byte("---\ntype: greeting\noccasion: birthday\nto: You\nfrom: Ana\n---\n\n# Happy birthday\n\nAnother lap around the sun.\n"), 0o644)
	people := filepath.Join(dir, "people.csv")
	os.WriteFile(people, []byte("name,to,email\nBen,Benjamin,ben@acme.test\nCy,Cyrus,cy@acme.test\n"), 0o644)
	var out, errb bytes.Buffer
	if code := run([]string{"publish", card, "--to", "email", "--for", people, "--subject", "For {name}", "--yes"}, &out, &errb); code != exitOK {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	for _, who := range [][2]string{{"Ben", "Benjamin"}, {"Cy", "Cyrus"}} {
		m := <-got
		if !strings.Contains(m, "Subject: For "+who[0]+"\r\n") {
			t.Fatalf("subject: %s", m[:300])
		}
		if md := attachment(t, m); !strings.Contains(md, "to: "+who[1]) {
			t.Fatalf("the card's Markdown for %s does not name them:\n%s", who[1], md)
		}
		if !strings.Contains(m, "To "+who[1]) || !strings.Contains(m, "Another lap around the sun.") || strings.Contains(m, "<script") || strings.Contains(m, "filename=card.html") {
			t.Fatalf("the card is not in the mail itself:\n%s", m)
		}
	}
	if !strings.Contains(out.String(), "sent to Ben <ben@acme.test>") {
		t.Fatal(out.String())
	}
}

// attachment is the first base64 part of a message, decoded.
func attachment(t *testing.T, m string) string {
	i := strings.Index(m, "Content-Disposition: attachment")
	if i < 0 {
		t.Fatal("no attachment")
	}
	rest := m[i:]
	rest = rest[strings.Index(rest, "\r\n\r\n")+4:]
	rest = rest[:strings.Index(rest, "\r\n--")]
	raw, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(rest, "\r\n", ""))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestPublishEmailUpload(t *testing.T) {
	port, got := mailSink(t)
	var put string
	s3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { put = r.Method + " " + r.URL.Path }))
	defer s3.Close()
	dir := t.TempDir()
	t.Setenv("SI_PUBLISH_CONFIG", filepath.Join(dir, "si.conf"))
	for k, v := range map[string]string{"SI_EMAIL_HOST": "127.0.0.1", "SI_EMAIL_PORT": port, "SI_EMAIL_USER": "ana@acme.test", "SI_EMAIL_PASSWORD": "pw",
		"SI_S3_BUCKET": "decks", "SI_S3_ENDPOINT": s3.URL, "AWS_ACCESS_KEY_ID": "AK", "AWS_SECRET_ACCESS_KEY": "SK", "AWS_REGION": "eu-west-1"} {
		t.Setenv(k, v)
	}
	talk := filepath.Join(dir, "talk.md")
	os.WriteFile(talk, []byte("---\ntitle: Harbor\n---\n\n# Harbor\n\n---\n\n## Two\n"), 0o644)
	var out, errb bytes.Buffer
	if code := run([]string{"publish", talk, "--to", "email", "--mail-to", "ben@acme.test", "--upload", "s3", "--link-days", "3", "--yes"}, &out, &errb); code != exitOK {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	m := <-got
	if !strings.HasPrefix(put, "PUT /decks/si/") || strings.Contains(m, "filename=Harbor.html") || !strings.Contains(m, "filename=Harbor.md") || !strings.Contains(m, "X-Amz-Expires=3D259200") {
		t.Fatalf("put %q, mail:\n%s", put, m)
	}
}

func TestPublishEmailNeedsRecipients(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SI_PUBLISH_CONFIG", filepath.Join(dir, "si.conf"))
	talk := filepath.Join(dir, "talk.md")
	os.WriteFile(talk, []byte("# Harbor\n"), 0o644)
	var out, errb bytes.Buffer
	if code := run([]string{"publish", talk, "--to", "email"}, &out, &errb); code != exitUsage || !strings.Contains(errb.String(), "--mail-to") {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if code := run([]string{"publish", talk, "--to", "email", "--mail-to", "not an address"}, &out, &errb); code != exitUsage {
		t.Fatalf("a bad address: exit %d", code)
	}
}

func TestPublishEmailOAuthRefresh(t *testing.T) {
	port, got := mailSink(t)
	tok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("refresh_token") != "R1" || r.Form.Get("client_id") != "app" {
			http.Error(w, `{"error":"invalid_grant"}`, 400)
			return
		}
		io.WriteString(w, `{"access_token":"A1","refresh_token":"R2"}`)
	}))
	defer tok.Close()
	p := publish.MailProviders["outlook"]
	saved := p
	p.TokenURL = tok.URL
	publish.MailProviders["outlook"] = p
	defer func() { publish.MailProviders["outlook"] = saved }()
	dir := t.TempDir()
	conf := filepath.Join(dir, "si.conf")
	t.Setenv("SI_PUBLISH_CONFIG", conf)
	os.WriteFile(conf, []byte("publish.email.provider: outlook\npublish.email.user: ana@acme.test\npublish.email.client_id: app\npublish.email.refresh_token: R1\n"), 0o600)
	t.Setenv("SI_EMAIL_HOST", "127.0.0.1")
	t.Setenv("SI_EMAIL_PORT", port)
	talk := filepath.Join(dir, "talk.md")
	os.WriteFile(talk, []byte("# Harbor\n"), 0o644)
	var out, errb bytes.Buffer
	if code := run([]string{"publish", talk, "--to", "email", "--mail-to", "ben@acme.test", "--yes"}, &out, &errb); code != exitOK {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	<-got
	raw, _ := os.ReadFile(conf)
	if !strings.Contains(string(raw), "publish.email.refresh_token: R2") {
		t.Fatalf("the new refresh token was not kept:\n%s", raw)
	}
}

func TestPublishEmailProviderAppPassword(t *testing.T) {
	port, got := mailSink(t)
	dir := t.TempDir()
	conf := filepath.Join(dir, "si.conf")
	t.Setenv("SI_PUBLISH_CONFIG", conf)
	os.WriteFile(conf, []byte("publish.email.provider: gmail\npublish.email.host: 127.0.0.1\npublish.email.port: "+port+"\npublish.email.user: ana@acme.test\npublish.email.password: app-pass\n"), 0o600)
	talk := filepath.Join(dir, "talk.md")
	os.WriteFile(talk, []byte("# Harbor\n"), 0o644)
	var out, errb bytes.Buffer
	if code := run([]string{"publish", talk, "--to", "email", "--mail-to", "ben@acme.test", "--yes"}, &out, &errb); code != exitOK {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if m := <-got; !strings.Contains(m, "Harbor") {
		t.Fatalf("mail: %s", m)
	}
}
