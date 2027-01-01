package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"html"
	"io"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/brand"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/home"
	"github.com/felipeg48/simple-ideas/internal/publish"
	"github.com/felipeg48/simple-ideas/internal/render"
)

// si publish <page> --to email: the page's text in the mail itself (plain
// mail HTML: mail apps run no scripts), its Markdown and, with --pdf, its PDF
// as attachments, to the --mail-to addresses or one mail per line of --for
// people.csv (its email column; a greeting card is made for each line).
// With --upload s3|gcs|azure the built page and PDF go to a bucket and the
// mail carries signed links to them instead. Always a dry run unless --yes.

// maxRecipients keeps si from becoming a bulk mailer; --force goes past it.
const maxRecipients = 100

// recipient is one mail: the address and the CSV line's columns.
type recipient struct {
	to   string
	vals map[string]string
	page string     // the built page's name (a greeting card's own copy)
	card *deck.Deck // that card (nil: the page itself)
}

func publishEmail(path string, d *deck.Deck, o *options, creds publish.Creds, dry io.Writer, ctx context.Context, stdout, stderr io.Writer) int {
	rs, err := mailRecipients(d, o)
	if err != nil {
		return usageErr(stderr, err.Error())
	}
	if len(rs) > maxRecipients && !o.force {
		return usageErr(stderr, fmt.Sprintf("%d people: si sends at most %d mails a run (--force to go past it; your mail provider has its own daily limit)", len(rs), maxRecipients))
	}
	conf, err := creds.Email()
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	srv := &publish.SMTP{Host: firstNonBlank(conf.Host, "<smtp server>"), Port: conf.Port, User: conf.User, Password: conf.Password, Token: conf.Token}
	// provider + password and no refresh token: a plain login on that provider's server (a Gmail app password)
	if conf.Provider != "" && srv.Token == "" && (conf.Refresh != "" || conf.Password == "") {
		p := publish.MailProviders[conf.Provider]
		srv.Password = ""
		if !o.yes {
			srv.Token = "<access token from " + p.Name + ">"
			fmt.Fprintf(stdout, "(with --yes, si first gets a fresh access token from %s)\n\n", p.Name)
		} else if conf.Refresh != "" {
			form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {conf.Refresh}, "client_id": {conf.ClientID}}
			if conf.Secret != "" {
				form.Set("client_secret", conf.Secret)
			}
			access, refresh, err := p.Token(ctx, form)
			if err != nil {
				fmt.Fprintf(stderr, "si: %v\n", err)
				return exitProblems
			}
			srv.Token = access
			if refresh != "" && refresh != conf.Refresh && os.Getenv("SI_EMAIL_REFRESH_TOKEN") == "" { // Microsoft hands out a new one each time
				creds.EmailLogin.Refresh = refresh
				if err := publish.Save(creds); err != nil {
					fmt.Fprintf(stderr, "si: warning: could not keep the new refresh token: %v\n", err)
				}
			}
		}
	}
	if o.yes && (conf.Host == "" || conf.User == "" || srv.Method() == "none") {
		fmt.Fprintln(stderr, "si: no mail login: run si publish login email (or set SI_EMAIL_HOST, SI_EMAIL_USER and SI_EMAIL_PASSWORD; see docs/publish.md)")
		return exitProblems
	}
	from := firstNonBlank(o.from, conf.From)
	if from == "" {
		if o.yes {
			return usageErr(stderr, "no sender: give --from, or publish.email.from / SI_EMAIL_FROM")
		}
		from = "you@example.com"
	}
	if _, _, err := publish.Address(from); err != nil {
		return usageErr(stderr, err.Error())
	}
	var bucket *publish.Bucket
	if o.upload != "" {
		if bucket, err = creds.Bucket(o.upload); err != nil {
			return usageErr(stderr, err.Error())
		}
		if miss := bucket.Missing(); miss != "" && o.yes {
			fmt.Fprintf(stderr, "si: the %s bucket needs %s: set them in si.conf (publish.%s.*) or the environment (see docs/publish.md)\n", o.upload, miss, o.upload)
			return exitProblems
		}
		if o.linkDays < 1 || o.linkDays > publish.MaxLinkDays {
			return usageErr(stderr, fmt.Sprintf("--link-days %d: a signed link lasts 1 to %d days", o.linkDays, publish.MaxLinkDays))
		}
	}

	tmp, err := os.MkdirTemp("", "si-email-")
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	defer os.RemoveAll(tmp)
	args := []string{"build", path, "--output", tmp}
	if o.pdf {
		args = append(args, "--pdf")
	}
	if o.gif {
		if !d.IsGreeting() {
			return usageErr(stderr, "--gif in a mail is for greeting cards: the card opening, moving in the mail itself")
		}
		args = append(args, "--gif")
	}
	if d.IsGreeting() && o.forCSV != "" {
		args = append(args, "--for", o.forCSV)
	}
	if code := run(args, io.Discard, stderr); code != exitOK {
		fmt.Fprintf(stderr, "si: could not build %s\n", path)
		return exitProblems
	}

	links := map[string]string{} // a file uploaded once, whoever it goes to
	until := time.Now().AddDate(0, 0, o.linkDays).Format("2 January 2006")
	for i, r := range rs {
		page := d
		if r.card != nil {
			page = r.card
		}
		var files []publish.File
		var paths []string
		for _, f := range []string{r.page + ".html", filepath.Join("pdfs", r.page+".pdf")} {
			if (strings.HasSuffix(f, ".pdf") && !o.pdf) || (strings.HasSuffix(f, ".html") && bucket == nil) {
				continue // the page itself only as a link: its text is in the mail
			}
			p := filepath.Join(tmp, f)
			raw, err := os.ReadFile(p)
			if err != nil {
				fmt.Fprintf(stderr, "si: no %s after the build (--pdf needs Google Chrome or Chromium)\n", f)
				return exitProblems
			}
			paths = append(paths, p)
			files = append(files, publish.File{Name: safeName(d.Title() + filepath.Ext(f)), Type: mime.TypeByExtension(filepath.Ext(f)), Data: raw})
		}
		var linkLines []string
		if bucket != nil {
			for j, f := range files {
				link, ok := links[paths[j]]
				if !ok {
					if link, err = bucket.Upload(ctx, paths[j], f.Name, f.Type, o.linkDays, dry); err != nil {
						fmt.Fprintf(stderr, "si: %v\n", err)
						return exitProblems
					}
					links[paths[j]] = link
				}
				linkLines = append(linkLines, fmt.Sprintf("[%s](%s)", f.Name, link))
			}
			files = nil
		}
		src, err := pageMarkdown(path, page)
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		files = append([]publish.File{{Name: safeName(d.Title() + ".md"), Type: "text/markdown; charset=utf-8", Data: []byte(src)}}, files...)
		gif := ""
		if o.gif { // the card opening as a looping GIF in the mail: what mail apps animate (no scripts, no CSS motion)
			raw, err := os.ReadFile(filepath.Join(tmp, r.page+".gif"))
			if err != nil {
				fmt.Fprintf(stderr, "si: no %s.gif after the build (--gif needs Google Chrome or Chromium and ffmpeg)\n", r.page)
				return exitProblems
			}
			files = append(files, publish.File{Name: safeName(d.Title() + ".gif"), Type: "image/gif", Data: raw, ID: "si-card"})
			gif = `<p style="text-align:center;margin:0 0 1em"><img src="cid:si-card" alt="` + html.EscapeString(d.Title()) + `" width="600" style="width:100%;max-width:600px;height:auto;border-radius:12px"></p>`
		}
		m := publish.Mail{From: from, To: r.to, Subject: fill(firstNonBlank(o.subject, d.Title()), r.vals), Files: files}
		body := fill(firstNonBlank(o.message, d.Meta.Description), r.vals)
		if bucket != nil {
			body = strings.TrimSpace(body + "\n\nOpen it in any web browser (the links work until " + until + "):\n\n- " + strings.Join(linkLines, "\n- "))
		}
		content := mailContent(page)
		m.Text = strings.TrimSpace(body + "\n\n" + content)
		var h, c bytes.Buffer
		mdp := render.NewParser(markdownOf(page, o))
		if err := mdp.Convert([]byte(body), &h); err == nil {
			if err := mdp.Convert([]byte(content), &c); err == nil {
				m.HTML = h.String() + gif + `<div style="max-width:36em;margin:1.5em auto;padding:1.5em 2em;border:1px solid #d9d4cc;border-radius:12px;font-family:Georgia,serif;line-height:1.5;text-align:` + map[bool]string{true: "center", false: "left"}[page.IsGreeting()] + `">` + c.String() + `</div>`
			}
		}
		if m.Size() > publish.MaxMail && !o.force {
			fmt.Fprintf(stderr, "si: the mail to %s weighs %s, more than most servers take (25 MB): send links instead with --upload s3|gcs|azure, or --force\n", r.to, publish.Bytes(m.Size()))
			return exitProblems
		}
		if i > 0 && dry == nil {
			time.Sleep(time.Second) // ponytail: a fixed pause between mails; a rate per provider if someone sends hundreds
		}
		if err := srv.Send(ctx, m, dry); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			if i > 0 {
				fmt.Fprintf(stderr, "si: %d of %d mails went out before this one\n", i, len(rs))
			}
			return exitProblems
		}
		if dry == nil {
			fmt.Fprintf(stdout, "sent to %s\n", r.to)
		}
	}
	return exitOK
}

// mailRecipients is who gets a mail: --mail-to a@x,b@y, or a line per
// person of --for people.csv (an email column; its other columns fill
// {name}-style places in --subject and --message, and make each person's
// own greeting card).
func mailRecipients(d *deck.Deck, o *options) ([]recipient, error) {
	var out []recipient
	for _, a := range strings.Split(o.mailTo, ",") {
		if a = strings.TrimSpace(a); a != "" {
			out = append(out, recipient{to: a, page: d.Name})
		}
	}
	if o.forCSV != "" {
		f, err := os.Open(o.forCSV)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		r := csv.NewReader(f)
		r.TrimLeadingSpace = true
		rows, err := r.ReadAll()
		if err != nil {
			return nil, fmt.Errorf("--for %s: %v", o.forCSV, err)
		}
		col := -1
		var head []string
		if len(rows) > 0 {
			for i, h := range rows[0] {
				h = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")))
				head = append(head, h)
				if h == "email" {
					col = i
				}
			}
		}
		if col < 0 || len(rows) < 2 {
			return nil, fmt.Errorf("--for %s: wants a header line with an email column, and a line per person", o.forCSV)
		}
		var cards []*deck.Deck
		if d.IsGreeting() {
			if cards, err = greetingVariants(d, o.forCSV); err != nil {
				return nil, err
			}
		}
		for n, row := range rows[1:] {
			vals := map[string]string{}
			for i, cell := range row {
				if i < len(head) {
					vals[head[i]] = strings.TrimSpace(cell)
				}
			}
			r := recipient{to: vals["email"], vals: vals, page: d.Name}
			if r.to == "" {
				return nil, fmt.Errorf("--for %s line %d: no email", o.forCSV, n+2)
			}
			if vals["name"] != "" && !strings.ContainsAny(r.to, "<>") {
				r.to = vals["name"] + " <" + r.to + ">"
			}
			if cards != nil {
				r.page, r.card = cards[n].Name, cards[n]
			}
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("--to email needs --mail-to ana@example.com[,…] or --for people.csv (with an email column)")
	}
	for _, r := range out {
		if _, _, err := publish.Address(r.to); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// fill puts a CSV line's columns into {column} places.
func fill(s string, vals map[string]string) string {
	for k, v := range vals {
		s = strings.ReplaceAll(s, "{"+k+"}", v)
	}
	return s
}

// safeName keeps an attachment's name to letters a mail client shows: no
// slashes or quotes.
func safeName(s string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) || r < ' ' {
			return '-'
		}
		return r
	}, s)
}

// emailLogin is si publish login email: a plain login (--url server
// --user name --token password, checked by logging in) or, with --provider
// gmail|outlook, an XOAUTH2 login through the provider's consent page.
func emailLogin(ctx context.Context, c *publish.Creds, o *options, stdout, stderr io.Writer) int {
	e := &c.EmailLogin
	if o.provider == "" {
		if o.url == "" || o.user == "" || o.token == "" {
			fmt.Fprintln(stderr, "si: email login needs --url <smtp server[:port]> --user <name> --token <password or app password>,\n    or --provider gmail|outlook --user <address> for an OAuth login. Each provider, step by step: "+brand.Site+"features/email.html")
			return exitUsage
		}
		host, port, err := publish.ParseServer(o.url)
		if err != nil {
			return usageErr(stderr, err.Error())
		}
		s := &publish.SMTP{Host: host, Port: port, User: o.user, Password: o.token}
		if err := s.Verify(ctx); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		*e = publish.Creds{}.EmailLogin
		e.Host, e.Port, e.User, e.Password, e.From = host, fmt.Sprint(port), o.user, o.token, o.from
		fmt.Fprintf(stdout, "%s took the login\n", host)
		return -1
	}
	p, ok := publish.MailProviders[strings.ToLower(o.provider)]
	if !ok {
		return usageErr(stderr, fmt.Sprintf("--provider %q: use gmail or outlook", o.provider))
	}
	if o.user == "" {
		return usageErr(stderr, "an OAuth mail login needs --user <your address>")
	}
	id, secret := firstNonBlank(o.clientID, os.Getenv("SI_EMAIL_CLIENT_ID")), firstNonBlank(o.clientSecret, os.Getenv("SI_EMAIL_CLIENT_SECRET"))
	if p.Google && id == "" {
		file := o.clientFile
		if file == "" {
			for _, f := range []string{"google-client.json", "youtube-client.json"} {
				if f = home.Path(f, home.Config); fileExists(f) {
					file = f
					break
				}
			}
		}
		var err error
		if id, secret, err = publish.GoogleClient(file); err != nil {
			fmt.Fprintf(stderr, "si: a Gmail login needs a Google Cloud Desktop app client: %v\n    (download its JSON to ~/.si/google-client.json, or pass --client-file; see docs/publish.md)\n", err)
			return exitUsage
		}
	}
	if id == "" {
		fmt.Fprintln(stderr, "si: an Outlook login needs your Microsoft Entra app's --client-id (a public client; --client-secret only for a confidential one). Step by step: "+brand.Site+"features/email.html")
		return exitUsage
	}
	host := "localhost"
	if p.Google {
		host = "127.0.0.1"
	}
	verifier := publish.Verifier()
	code, redirect, err := loopbackLogin(ctx, p.Name, host, o.port, !o.noOpen, stdout, func(redirect, state string) string {
		return p.LoginURL(id, redirect, state, verifier)
	})
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "client_id": {id}, "redirect_uri": {redirect}, "code_verifier": {verifier}}
	if secret != "" {
		form.Set("client_secret", secret)
	}
	if !p.Google {
		form.Set("scope", p.Scope)
	}
	access, refresh, err := p.Token(ctx, form)
	if err == nil && refresh == "" {
		err = fmt.Errorf("%s sent no refresh token; run the login again", p.Name)
	}
	if err == nil {
		err = (&publish.SMTP{Host: p.Host, Port: p.Port, User: o.user, Token: access}).Verify(ctx)
	}
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	*e = publish.Creds{}.EmailLogin
	e.Provider, e.User, e.From, e.ClientID, e.Secret, e.Refresh = strings.ToLower(o.provider), o.user, o.from, id, secret, refresh
	fmt.Fprintf(stdout, "%s took the login\n", p.Host)
	return -1
}

var (
	mailCommentRE = regexp.MustCompile(`(?s)<!--.*?-->`)
	mailImageRE   = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)
)

// mailContent is the page's text as Markdown for the mail itself: a card's
// front, inside and back with its To and From, or every slide's heading and
// body. Speaker text (Notes:, Points:) stays out, and so do directives.
func mailContent(d *deck.Deck) string {
	var b strings.Builder
	for _, s := range d.Slides {
		if !d.IsGreeting() && s.Title != "" {
			b.WriteString("## " + s.Title + "\n\n")
		}
		b.WriteString(s.Body + "\n\n")
	}
	text := b.String()
	if d.IsGreeting() {
		g := deck.ParseGreeting(text)
		var parts []string
		if d.Meta.To != "" {
			parts = append(parts, "*To "+d.Meta.To+"*")
		}
		parts = append(parts, g.Front, g.Left, g.Inside)
		if d.Meta.From != "" {
			parts = append(parts, "*"+d.Meta.From+"*")
		}
		parts = append(parts, g.Back)
		text = strings.Join(parts, "\n\n")
	}
	text = mailCommentRE.ReplaceAllString(text, "")
	text = mailImageRE.ReplaceAllString(text, "") // ponytail: pictures beside the page do not travel; the PDF has them
	return strings.TrimSpace(regexp.MustCompile(`\n{3,}`).ReplaceAllString(text, "\n\n"))
}

// pageMarkdown is the source file, with a card's own To, From, Occasion and
// Message in its front matter when it is one of a --for set.
func pageMarkdown(path string, card *deck.Deck) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	src := string(raw)
	if !card.IsGreeting() || !strings.HasPrefix(src, "---") {
		return src, nil
	}
	end := strings.Index(src[3:], "\n---")
	if end < 0 {
		return src, nil
	}
	front, rest := src[:end+3], src[end+3:]
	for _, kv := range [][2]string{{"to", card.Meta.To}, {"from", card.Meta.From}, {"occasion", card.Meta.Occasion}, {"message", card.Meta.Message}} {
		if kv[1] == "" {
			continue
		}
		re := regexp.MustCompile(`(?m)^` + kv[0] + `:.*$`)
		if re.MatchString(front) {
			front = re.ReplaceAllLiteralString(front, kv[0]+": "+kv[1])
		} else {
			front += "\n" + kv[0] + ": " + kv[1]
		}
	}
	return front + rest, nil
}
