package publish

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Email sends a page (its HTML, its PDF) as attachments over SMTP, with a
// plain password (an app password) or XOAUTH2 (Gmail, Microsoft 365 /
// Outlook). The settings are publish.email.* lines in the user's si.conf;
// SI_EMAIL_* environment variables win over them.

// MaxMail is the size past which a message is refused: most servers take
// 25 MB, and base64 makes attachments a third bigger.
const MaxMail = 25 << 20

// MailProvider is an XOAUTH2 login: its SMTP server and OAuth endpoints.
type MailProvider struct {
	Name              string
	Host              string
	Port              int
	AuthURL, TokenURL string
	Scope             string
	Google            bool // offline access is asked with access_type, not a scope
}

// MailProviders are the XOAUTH2 logins si knows.
var MailProviders = map[string]MailProvider{
	"gmail": {Name: "Gmail", Host: "smtp.gmail.com", Port: 587, Google: true,
		AuthURL: "https://accounts.google.com/o/oauth2/v2/auth", TokenURL: "https://oauth2.googleapis.com/token",
		Scope: "https://mail.google.com/"},
	"outlook": {Name: "Microsoft 365 / Outlook", Host: "smtp.office365.com", Port: 587,
		AuthURL: "https://login.microsoftonline.com/common/oauth2/v2.0/authorize", TokenURL: "https://login.microsoftonline.com/common/oauth2/v2.0/token",
		Scope: "https://outlook.office.com/SMTP.Send offline_access"},
}

// LoginURL is the provider's consent page, with PKCE; Google is asked for
// offline access and a forced consent so it always sends a refresh token.
func (p MailProvider) LoginURL(clientID, redirect, state, verifier string) string {
	q := url.Values{"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {redirect}, "state": {state},
		"scope": {p.Scope}, "prompt": {"consent"}, "code_challenge": {challenge(verifier)}, "code_challenge_method": {"S256"}}
	if p.Google {
		q.Set("access_type", "offline")
	}
	return p.AuthURL + "?" + q.Encode()
}

// Token posts form to the provider's token endpoint: the access token and,
// when one comes back, a (new) refresh token. secret may be empty (a public
// Microsoft client).
func (p MailProvider) Token(ctx context.Context, form url.Values) (access, refresh string, err error) {
	req, err := httpForm(p.TokenURL)
	if err != nil {
		return "", "", err
	}
	out, _, err := do(ctx, req, []byte(form.Encode()), nil, "")
	if err != nil {
		if strings.Contains(string(out), "invalid_grant") {
			return "", "", fmt.Errorf("email: the %s login was revoked or expired: run si publish login email --provider again", p.Name)
		}
		return "", "", err
	}
	var t struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if json.Unmarshal(out, &t) != nil || t.AccessToken == "" {
		return "", "", fmt.Errorf("email: no access token in the answer of %s", p.Name)
	}
	return t.AccessToken, t.RefreshToken, nil
}

// EmailConf is the settings in use: si.conf's publish.email.* with the
// SI_EMAIL_* variables over them. Token is a ready access token
// (SI_EMAIL_TOKEN, for CI), never stored.
type EmailConf struct {
	Host, User, Password, From          string
	Port                                int
	Provider, ClientID, Secret, Refresh string
	Token                               string
	FromEnv                             []string // the variables that were set
}

// EmailEnv names each setting's environment variable.
var EmailEnv = [][2]string{{"host", "SI_EMAIL_HOST"}, {"port", "SI_EMAIL_PORT"}, {"user", "SI_EMAIL_USER"},
	{"password", "SI_EMAIL_PASSWORD"}, {"from", "SI_EMAIL_FROM"}, {"provider", "SI_EMAIL_PROVIDER"},
	{"client_id", "SI_EMAIL_CLIENT_ID"}, {"client_secret", "SI_EMAIL_CLIENT_SECRET"},
	{"refresh_token", "SI_EMAIL_REFRESH_TOKEN"}, {"token", "SI_EMAIL_TOKEN"}}

// Email is the settings from c with the environment over them. A provider
// fills the host and port it needs when they are not set.
func (c Creds) Email() (EmailConf, error) {
	e := c.EmailLogin
	m := map[string]string{"host": e.Host, "port": e.Port, "user": e.User, "password": e.Password, "from": e.From,
		"provider": e.Provider, "client_id": e.ClientID, "client_secret": e.Secret, "refresh_token": e.Refresh}
	var from []string
	for _, kv := range EmailEnv {
		if v := os.Getenv(kv[1]); v != "" {
			m[kv[0]], from = v, append(from, kv[1])
		}
	}
	out := EmailConf{Host: m["host"], User: m["user"], Password: m["password"], From: m["from"], Provider: strings.ToLower(m["provider"]),
		ClientID: m["client_id"], Secret: m["client_secret"], Refresh: m["refresh_token"], Token: m["token"], FromEnv: from}
	if out.Provider != "" {
		p, ok := MailProviders[out.Provider]
		if !ok {
			return out, fmt.Errorf("email: provider %q: use gmail or outlook", out.Provider)
		}
		if out.Host == "" {
			out.Host, out.Port = p.Host, p.Port
		}
	}
	if m["port"] != "" {
		n, err := strconv.Atoi(m["port"])
		if err != nil || n <= 0 || n > 65535 {
			return out, fmt.Errorf("email: port %q is not a port number", m["port"])
		}
		out.Port = n
	}
	if out.Port == 0 {
		out.Port = 587
	}
	if out.From == "" {
		out.From = out.User
	}
	return out, nil
}

// ParseServer reads smtp.example.com, smtp.example.com:465, smtp://host:587
// or smtps://host (465) as a host and port (587 when none is given).
func ParseServer(s string) (string, int, error) {
	port := 587
	switch {
	case strings.HasPrefix(s, "smtps://"):
		s, port = strings.TrimPrefix(s, "smtps://"), 465
	case strings.HasPrefix(s, "smtp://"):
		s = strings.TrimPrefix(s, "smtp://")
	}
	s = strings.TrimRight(s, "/")
	if h, p, err := net.SplitHostPort(s); err == nil {
		n, err := strconv.Atoi(p)
		if err != nil || n <= 0 || n > 65535 {
			return "", 0, fmt.Errorf("email: %q has no valid port", s)
		}
		return h, n, nil
	}
	if s == "" || strings.ContainsAny(s, "/ ") {
		return "", 0, fmt.Errorf("email: %q is not a server name", s)
	}
	return s, port, nil
}

// File is one attachment.
type File struct {
	Name, Type string
	Data       []byte
	ID         string // set: shown in the HTML body (<img src="cid:ID">), not attached
}

// Mail is one message to one person.
type Mail struct {
	From, To, Subject string
	Text, HTML        string // the body: plain text, and the same as HTML ("" for none)
	Files             []File
}

// Size is about what the message weighs on the wire.
func (m Mail) Size() int {
	n := len(m.Text) + len(m.HTML) + 2048
	for _, f := range m.Files {
		n += len(f.Data) * 4 / 3
	}
	return n
}

// oneLine keeps a header value to one line (no header injection).
func oneLine(s string) string {
	return strings.Join(strings.Fields(strings.NewReplacer("\r", " ", "\n", " ").Replace(s)), " ")
}

// Address checks one address ("Ana <ana@acme.test>" or "ana@acme.test")
// and gives it back in the form a header takes, and the bare address.
func Address(s string) (header, bare string, err error) {
	a, err := mail.ParseAddress(oneLine(s))
	if err != nil {
		return "", "", fmt.Errorf("email: %q is not an address", s)
	}
	return a.String(), a.Address, nil
}

// Message is the message as sent: headers, a text and HTML body, the files.
func Message(m Mail, now time.Time) ([]byte, error) {
	from, fromAddr, err := Address(m.From)
	if err != nil {
		return nil, err
	}
	to, _, err := Address(m.To)
	if err != nil {
		return nil, err
	}
	domain := fromAddr[strings.LastIndexByte(fromAddr, '@')+1:]
	var b bytes.Buffer
	hdr := func(k, v string) { fmt.Fprintf(&b, "%s: %s\r\n", k, v) }
	hdr("From", from)
	hdr("To", to)
	hdr("Subject", mime.QEncoding.Encode("utf-8", oneLine(m.Subject)))
	hdr("Date", now.Format(time.RFC1123Z))
	hdr("Message-ID", "<"+NewState()+"@"+domain+">")
	hdr("MIME-Version", "1.0")
	hdr("X-Mailer", "si (simple-ideas)")
	mixed := multipart.NewWriter(&b)
	hdr("Content-Type", `multipart/mixed; boundary="`+mixed.Boundary()+`"`)
	b.WriteString("\r\n")

	var alt bytes.Buffer
	aw := multipart.NewWriter(&alt)
	part := func(w *multipart.Writer, ctype, body string) error {
		p, err := w.CreatePart(textproto.MIMEHeader{"Content-Type": {ctype + "; charset=utf-8"}, "Content-Transfer-Encoding": {"quoted-printable"}})
		if err != nil {
			return err
		}
		q := quotedprintable.NewWriter(p)
		if _, err := q.Write([]byte(body)); err != nil {
			return err
		}
		return q.Close()
	}
	if err := part(aw, "text/plain", m.Text); err != nil {
		return nil, err
	}
	if m.HTML != "" {
		if err := part(aw, "text/html", m.HTML); err != nil {
			return nil, err
		}
	}
	aw.Close()
	body := alt.Bytes()
	btype := `multipart/alternative; boundary="` + aw.Boundary() + `"`
	var inline []File
	for _, f := range m.Files {
		if f.ID != "" {
			inline = append(inline, f)
		}
	}
	if len(inline) > 0 { // pictures the HTML shows: multipart/related around the text and HTML
		var rel bytes.Buffer
		rw := multipart.NewWriter(&rel)
		p, err := rw.CreatePart(textproto.MIMEHeader{"Content-Type": {btype}})
		if err != nil {
			return nil, err
		}
		p.Write(body)
		for _, f := range inline {
			if err := filePart(rw, f); err != nil {
				return nil, err
			}
		}
		rw.Close()
		body, btype = rel.Bytes(), `multipart/related; boundary="`+rw.Boundary()+`"`
	}
	p, err := mixed.CreatePart(textproto.MIMEHeader{"Content-Type": {btype}})
	if err != nil {
		return nil, err
	}
	p.Write(body)
	for _, f := range m.Files {
		if f.ID == "" {
			if err := filePart(mixed, f); err != nil {
				return nil, err
			}
		}
	}
	mixed.Close()
	return b.Bytes(), nil
}

// filePart writes f as a base64 part: an attachment, or inline with its
// Content-ID when f.ID is set.
func filePart(w *multipart.Writer, f File) error {
	ctype := f.Type
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	name := oneLine(f.Name)
	mt, params, err := mime.ParseMediaType(ctype) // text/markdown; charset=utf-8 keeps its charset
	if err != nil {
		mt, params = "application/octet-stream", map[string]string{}
	}
	params["name"] = name
	h := textproto.MIMEHeader{
		"Content-Type":              {mime.FormatMediaType(mt, params)},
		"Content-Disposition":       {mime.FormatMediaType("attachment", map[string]string{"filename": name})},
		"Content-Transfer-Encoding": {"base64"},
	}
	if f.ID != "" {
		h.Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": name}))
		h.Set("Content-ID", "<"+oneLine(f.ID)+">")
	}
	p, err := w.CreatePart(h)
	if err != nil {
		return err
	}
	enc := base64.StdEncoding.EncodeToString(f.Data)
	for len(enc) > 76 {
		io.WriteString(p, enc[:76]+"\r\n")
		enc = enc[76:]
	}
	io.WriteString(p, enc+"\r\n")
	return nil
}

// SMTP is one mail server and its login: Password (PLAIN) or Token
// (XOAUTH2). Port 465 is TLS from the first byte; other ports start plain
// and must offer STARTTLS before a login is sent (only localhost may skip it).
type SMTP struct {
	Host     string
	Port     int
	User     string
	Password string
	Token    string
	TLS      *tls.Config // nil: the system roots for Host (tests set their own)
}

// Method names the login: XOAUTH2, PLAIN or none.
func (s *SMTP) Method() string {
	switch {
	case s.Token != "":
		return "XOAUTH2"
	case s.Password != "":
		return "PLAIN"
	}
	return "none"
}

// xoauth2 is the XOAUTH2 SASL mechanism (Gmail, Microsoft 365).
type xoauth2 struct{ user, token string }

func (a xoauth2) Start(server *smtp.ServerInfo) (string, []byte, error) {
	if !server.TLS && !local(server.Name) {
		return "", nil, errors.New("email: the server offers no TLS; si will not send a login in the clear")
	}
	return "XOAUTH2", []byte("user=" + a.user + "\x01auth=Bearer " + a.token + "\x01\x01"), nil
}

func (a xoauth2) Next(from []byte, more bool) ([]byte, error) {
	if more { // the server's error, as JSON; the empty answer ends the exchange
		return nil, fmt.Errorf("email: the server refused the token: %s", strings.TrimSpace(string(from)))
	}
	return nil, nil
}

func local(host string) bool { return host == "localhost" || host == "127.0.0.1" || host == "::1" }

// Send delivers m, or, with dry != nil, prints what would go and to whom.
func (s *SMTP) Send(ctx context.Context, m Mail, dry io.Writer) error {
	msg, err := Message(m, time.Now())
	if err != nil {
		return err
	}
	if dry != nil {
		fmt.Fprintf(dry, "SMTP %s:%d  login %s as %s", s.Host, s.Port, s.Method(), firstOr(s.User, "<no user>"))
		if sec := firstOr(s.Token, s.Password); sec != "" {
			fmt.Fprintf(dry, " (%s)", mask(strings.ReplaceAll(sec, " ", ""))) // an app password has spaces: mask keeps whatever is before the last one
		}
		fmt.Fprintf(dry, "\n  From: %s\n  To: %s\n  Subject: %s\n", m.From, m.To, oneLine(m.Subject))
		for _, f := range m.Files {
			kind := "Attachment"
			if f.ID != "" {
				kind = "In the mail"
			}
			fmt.Fprintf(dry, "  %s: %s (%s, %s)\n", kind, f.Name, f.Type, Bytes(len(f.Data)))
		}
		fmt.Fprintf(dry, "  Body:\n    %s\n  <%s in all>\n\n", strings.ReplaceAll(maskQuery(strings.TrimSpace(m.Text)), "\n", "\n    "), Bytes(len(msg)))
		return nil
	}
	_, fromAddr, _ := Address(m.From)
	_, toAddr, _ := Address(m.To)
	c, err := s.dial(ctx)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Mail(fromAddr); err != nil {
		return fmt.Errorf("email: MAIL FROM %s: %v", fromAddr, err)
	}
	if err := c.Rcpt(toAddr); err != nil {
		return fmt.Errorf("email: RCPT TO %s: %v", toAddr, err)
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("email: DATA: %v", err)
	}
	if _, err := w.Write(msg); err != nil {
		return fmt.Errorf("email: %v", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("email: the server did not take the message: %v", err)
	}
	return c.Quit()
}

// Verify connects and logs in, sending nothing.
func (s *SMTP) Verify(ctx context.Context) error {
	c, err := s.dial(ctx)
	if err != nil {
		return err
	}
	defer c.Close()
	return c.Quit()
}

// dial connects, starts TLS and logs in.
func (s *SMTP) dial(ctx context.Context) (*smtp.Client, error) {
	addr := net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
	cfg := s.TLS
	if cfg == nil {
		cfg = &tls.Config{ServerName: s.Host}
	}
	d := &net.Dialer{Timeout: 30 * time.Second}
	var conn net.Conn
	var err error
	if s.Port == 465 {
		conn, err = tls.DialWithDialer(d, "tcp", addr, cfg)
	} else {
		conn, err = d.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return nil, fmt.Errorf("email: connect to %s: %v", addr, err)
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(5 * time.Minute)
	}
	conn.SetDeadline(deadline)
	c, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("email: %s: %v", addr, err)
	}
	if s.Port != 465 {
		if ok, _ := c.Extension("STARTTLS"); ok {
			if err := c.StartTLS(cfg); err != nil {
				c.Close()
				return nil, fmt.Errorf("email: STARTTLS with %s: %v", addr, err)
			}
		}
	}
	var auth smtp.Auth
	switch s.Method() {
	case "XOAUTH2":
		auth = xoauth2{s.User, s.Token}
	case "PLAIN":
		auth = smtp.PlainAuth("", s.User, s.Password, s.Host)
	}
	if auth != nil {
		if err := c.Auth(auth); err != nil {
			c.Close()
			return nil, fmt.Errorf("email: login to %s as %s: %v", s.Host, s.User, err)
		}
	}
	return c, nil
}

// Bytes is a size as people read it: 840 KB, 12.4 MB.
func Bytes(n int) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%d KB", n>>10)
	}
	return fmt.Sprintf("%d B", n)
}

func httpForm(u string) (*http.Request, error) {
	req, err := http.NewRequest("POST", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req, nil
}
