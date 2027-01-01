package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/home"
	"github.com/felipeg48/simple-ideas/internal/publish"
	"github.com/felipeg48/simple-ideas/internal/render"
	"github.com/felipeg48/simple-ideas/internal/ui"
)

// si publish: a deck to LinkedIn as a document post (its PDF), an article as
// a LinkedIn link post or to dev.to / Hashnode. Always a dry run (the exact
// requests are printed, secrets masked) unless --yes.

func runPublish(rest []string, o *options, stdout, stderr io.Writer) int {
	if len(rest) == 0 {
		return usageErr(stderr, "publish needs <file.md> --to email|linkedin|devto|hashnode|ghost|wordpress, <video folder> --to youtube|instagram, or login|logout <service>")
	}
	switch rest[0] {
	case "login":
		if len(rest) != 2 {
			return usageErr(stderr, "publish login needs email, linkedin, devto, hashnode, ghost, wordpress, skilljar, youtube or instagram")
		}
		return publishLogin(rest[1], o, stdout, stderr)
	case "logout":
		return publishLogout(rest[1:], stdout, stderr)
	}
	if len(rest) != 1 {
		return usageErr(stderr, "publish needs one <file.md>")
	}
	path := rest[0]
	if post := findPost(path); post != "" {
		return publishPost(post, o, stdout, stderr)
	}
	switch o.to {
	case "youtube":
		return publishYouTube(path, o, stdout, stderr)
	case "instagram":
		return publishInstagram(path, o, stdout, stderr)
	}
	if _, err := os.Stat(filepath.Join(path, deck.CourseFile)); err == nil { // a course: si publish course/ --to skilljar
		return publishCourse(path, o, stdout, stderr)
	}
	d, err := deck.Parse(path)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	if len(d.Problems) > 0 {
		fmt.Fprintf(stderr, "si: %s has problems; run si check %s first\n", path, path)
		return exitProblems
	}
	if o.assist || o.to == "medium" { // no API for these editors: a window si fills and the person publishes (assist.go)
		return publishAssist(d, o.to, o, stdout, stderr)
	}
	creds, err := publish.Load()
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	var dry io.Writer = stdout
	if o.yes {
		dry = nil
	} else {
		fmt.Fprintln(stdout, "Dry run: nothing is sent. These are the requests si would make (add --yes to send them):")
		fmt.Fprintln(stdout)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	canonical := firstNonBlank(o.canonical, o.url, d.Meta.Canonical)
	switch o.to {
	case "email":
		return publishEmail(path, d, o, creds, dry, ctx, stdout, stderr)
	case "linkedin":
		if o.copy {
			return copyRich(d, stdout, stderr)
		}
		if o.yes && creds.LinkedIn.Token == "" {
			return needLogin(stderr, "linkedin")
		}
		if o.yes && creds.LinkedIn.Expires > 0 && time.Now().Unix() > creds.LinkedIn.Expires {
			fmt.Fprintln(stderr, "si: the LinkedIn login expired (they last 60 days): run si publish login linkedin")
			return exitProblems
		}
		l := publish.NewLinkedIn(firstNonBlank(creds.LinkedIn.Token, "<not logged in>"), firstNonBlank(creds.LinkedIn.Person, "urn:li:person:<you>"))
		p := publish.Post{Text: postText(d)}
		if d.IsDoc() {
			if canonical == "" {
				return usageErr(stderr, "an article goes to LinkedIn as a link post: give its public address with --url (or canonical: in the front matter)")
			}
			p.URL, p.LinkTitle, p.LinkDesc = canonical, d.Title(), d.Meta.Description
			if f := coverFile(d); f != "" {
				if raw, err := os.ReadFile(f); err == nil {
					p.Thumb, p.ThumbName, p.ThumbType = raw, filepath.Base(f), mime.TypeByExtension(strings.ToLower(filepath.Ext(f)))
					fmt.Fprintf(stdout, "(picture: %s)\n\n", f)
				} else {
					fmt.Fprintf(stderr, "si: cover %s: %v\n", f, err)
				}
			}
		} else {
			p.DocTitle = d.Title() + ".pdf"
			if o.yes {
				pdf, err := deckPDF(path, d.Name, stderr)
				if err != nil {
					fmt.Fprintf(stderr, "si: %v\n", err)
					return exitProblems
				}
				p.PDF = pdf
			} else {
				fmt.Fprintf(stdout, "(with --yes, si first renders %s.pdf with headless Chrome)\n\n", d.Name)
			}
		}
		id, err := l.Publish(ctx, p, dry)
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		if o.yes {
			fmt.Fprintf(stdout, "posted to LinkedIn: https://www.linkedin.com/feed/update/%s/\n", id)
		}
	case "devto", "hashnode", "ghost", "wordpress":
		if !d.IsDoc() {
			return usageErr(stderr, o.to+" takes articles (type: article, guide, pageâ¦); a deck goes to LinkedIn")
		}
		a, warns := articleFor(d, o.baseURL, canonical)
		a.Public = o.public
		for _, w := range warns {
			fmt.Fprintln(stderr, "si: warning:", w)
		}
		var h bytes.Buffer
		if err := render.NewParser(markdownOf(d, o)).Convert([]byte(a.Body), &h); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		a.HTML = h.String()
		var u string
		switch o.to {
		case "ghost":
			if o.yes && (creds.Ghost.Key == "" || creds.Ghost.Site == "") {
				return needLogin(stderr, "ghost")
			}
			u, err = (&publish.Ghost{Site: firstNonBlank(creds.Ghost.Site, "https://your-site.example"), Key: firstNonBlank(creds.Ghost.Key, "<not logged in>")}).Publish(ctx, a, dry)
		case "wordpress":
			if o.yes && (creds.WordPress.Password == "" || creds.WordPress.Site == "") {
				return needLogin(stderr, "wordpress")
			}
			if len(a.Tags) > 0 {
				fmt.Fprintln(stderr, "si: note: WordPress tags are not sent (it wants tag ids); add them in WordPress")
			}
			u, err = (&publish.WordPress{Site: firstNonBlank(creds.WordPress.Site, "https://your-site.example"), User: firstNonBlank(creds.WordPress.User, "<user>"), Password: firstNonBlank(creds.WordPress.Password, "<not logged in>")}).Publish(ctx, a, dry)
		case "devto":
			if o.yes && creds.DevTo.Key == "" {
				return needLogin(stderr, "devto")
			}
			u, err = publish.NewDevTo(firstNonBlank(creds.DevTo.Key, "<not logged in>")).Publish(ctx, a, dry)
		default:
			if o.yes && (creds.Hashnode.Token == "" || creds.Hashnode.Host == "") {
				return needLogin(stderr, "hashnode")
			}
			h := publish.NewHashnode(firstNonBlank(creds.Hashnode.Token, "<not logged in>"))
			pub := creds.Hashnode.Publication
			if pub == "" {
				pub, err = h.Publication(ctx, firstNonBlank(creds.Hashnode.Host, "<your blog host>"), dry)
			}
			if err == nil {
				u, err = h.Publish(ctx, pub, a, dry)
			}
		}
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		if o.yes {
			fmt.Fprintf(stdout, "published: %s\n", u)
		}
	case "":
		return usageErr(stderr, "publish needs --to email, linkedin, devto, hashnode, ghost, wordpress or skilljar")
	default:
		return usageErr(stderr, fmt.Sprintf("unknown --to %q (use email, linkedin, devto, hashnode, ghost, wordpress or skilljar)", o.to))
	}
	return exitOK
}

func needLogin(stderr io.Writer, svc string) int {
	fmt.Fprintf(stderr, "si: not logged in to %s: run si publish login %s\n", svc, svc)
	return exitProblems
}

func firstNonBlank(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

// postText is the LinkedIn text: linkedin:, then description:, then the title.
func postText(d *deck.Deck) string {
	return firstNonBlank(d.Meta.LinkedIn, d.Meta.Description, d.Title())
}

// deckPDF renders the deck to PDF through si build --pdf (headless Chrome).
func deckPDF(path, name string, stderr io.Writer) ([]byte, error) {
	tmp, err := os.MkdirTemp("", "si-publish-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	if code := run([]string{"build", path, "--pdf", "--output", tmp}, io.Discard, stderr); code != exitOK {
		return nil, fmt.Errorf("could not build %s", path)
	}
	pdf, err := os.ReadFile(filepath.Join(tmp, "pdfs", name+".pdf"))
	if err != nil {
		return nil, fmt.Errorf("no PDF (si build --pdf needs Google Chrome or Chromium): %v", err)
	}
	return pdf, nil
}

var (
	mdURLRE  = regexp.MustCompile(`(!?\[[^\]]*\]\()([^)\s]+)`)
	schemeRE = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
)

// articleFor is the Markdown sent to dev.to / Hashnode: the body with its
// includes expanded, the title heading dropped, relative links and images
// made absolute against base (warnings when there is no base).
// coverFile is the picture of a LinkedIn link post: cover: in the front
// matter, else the article's first local picture (PNG, JPEG or GIF; LinkedIn
// takes no others). "" for none.
func coverFile(d *deck.Deck) string {
	ok := func(f string) bool {
		switch strings.ToLower(filepath.Ext(f)) {
		case ".png", ".jpg", ".jpeg", ".gif":
			return true
		}
		return false
	}
	if c := strings.TrimSpace(d.Meta.Cover); c != "" {
		if !filepath.IsAbs(c) {
			c = filepath.Join(filepath.Dir(d.Path), c)
		}
		return c
	}
	for _, s := range d.Slides {
		for _, g := range mdURLRE.FindAllStringSubmatch(s.Body, -1) {
			if strings.HasPrefix(g[1], "!") && !schemeRE.MatchString(g[2]) && ok(g[2]) {
				return filepath.Join(s.Dir, filepath.FromSlash(g[2]))
			}
		}
	}
	return ""
}

func articleFor(d *deck.Deck, base, canonical string) (publish.Article, []string) {
	var parts []string
	for _, s := range d.Slides {
		parts = append(parts, s.Body)
	}
	body := strings.TrimSpace(strings.Join(parts, "\n\n"))
	if first, rest, ok := strings.Cut(body, "\n"); ok && strings.TrimSpace(strings.TrimPrefix(first, "# ")) == strings.TrimSpace(d.Title()) && strings.HasPrefix(first, "# ") {
		body = strings.TrimSpace(rest)
	}
	var warns []string
	body = mdURLRE.ReplaceAllStringFunc(body, func(m string) string {
		g := mdURLRE.FindStringSubmatch(m)
		target := g[2]
		if schemeRE.MatchString(target) || strings.HasPrefix(target, "#") || strings.HasPrefix(target, "/") {
			return m
		}
		if base == "" {
			if strings.HasPrefix(g[1], "!") {
				warns = append(warns, fmt.Sprintf("image %s is relative: give --base-url (where the article's files are online) or it will not show", target))
			}
			return m
		}
		if strings.HasSuffix(strings.ToLower(target), ".md") {
			target = strings.TrimSuffix(target, filepath.Ext(target)) + ".html"
		}
		return g[1] + strings.TrimRight(base, "/") + "/" + strings.TrimPrefix(target, "./")
	})
	var tags []string
	for _, t := range strings.Split(d.Meta.Tags, ",") {
		if t = strings.TrimSpace(t); t != "" {
			tags = append(tags, t)
		}
	}
	return publish.Article{Title: d.Title(), Body: body, Description: d.Meta.Description, Canonical: canonical, Tags: tags}, warns
}

// copyRich puts the article (or a deck's post text) on the clipboard as rich
// text, for LinkedIn's article editor, which has no API (macOS: textutil + pbcopy).
func copyRich(d *deck.Deck, stdout, stderr io.Writer) int {
	pb, err1 := exec.LookPath("pbcopy")
	tu, err2 := exec.LookPath("textutil")
	if err1 != nil || err2 != nil {
		fmt.Fprintln(stderr, "si: --copy needs macOS (pbcopy and textutil)")
		return exitProblems
	}
	src := postText(d)
	if d.IsDoc() {
		a, _ := articleFor(d, "", "")
		src = "# " + a.Title + "\n\n" + a.Body
	}
	var h bytes.Buffer
	if err := render.NewParser(markdownOf(d, nil)).Convert([]byte(src), &h); err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	conv := exec.Command(tu, "-stdin", "-stdout", "-format", "html", "-convert", "rtf", "-inputencoding", "UTF-8")
	conv.Stdin = strings.NewReader("<meta charset=\"utf-8\">" + h.String())
	rtf, err := conv.Output()
	if err != nil {
		fmt.Fprintf(stderr, "si: textutil: %v\n", err)
		return exitProblems
	}
	cp := exec.Command(pb, "-Prefer", "rtf")
	cp.Stdin = bytes.NewReader(rtf)
	if err := cp.Run(); err != nil {
		fmt.Fprintf(stderr, "si: pbcopy: %v\n", err)
		return exitProblems
	}
	fmt.Fprintf(stdout, "copied %q as rich text: paste it into LinkedIn's article editor (linkedin.com/article/new)\n", d.Title())
	return exitOK
}

func publishLogin(svc string, o *options, stdout, stderr io.Writer) int {
	c, err := publish.Load()
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	switch svc {
	case "email":
		if code := emailLogin(ctx, &c, o, stdout, stderr); code >= 0 { // -1: logged in, save it
			return code
		}
	case "linkedin":
		l := publish.NewLinkedIn(o.token, "")
		var expires int64
		if o.token == "" {
			id, secret := firstNonBlank(o.clientID, os.Getenv("SI_LINKEDIN_CLIENT_ID")), firstNonBlank(o.clientSecret, os.Getenv("SI_LINKEDIN_CLIENT_SECRET"))
			if id == "" || secret == "" {
				fmt.Fprintln(stderr, "si: LinkedIn login needs your app's --client-id and --client-secret (or SI_LINKEDIN_CLIENT_ID / SI_LINKEDIN_CLIENT_SECRET),\n    or a ready token: --token <token> from linkedin.com/developers/tools/oauth/token-generator. See docs/publish.md.")
				return exitUsage
			}
			tok, exp, err := linkedinOAuth(ctx, l, id, secret, o.port, !o.noOpen, stdout)
			if err != nil {
				fmt.Fprintf(stderr, "si: %v\n", err)
				return exitProblems
			}
			l.Token, expires = tok, exp
		}
		person, err := l.Me(ctx)
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		c.LinkedIn.Token, c.LinkedIn.Person = l.Token, person
		c.LinkedIn.Expires = 0
		if expires > 0 {
			c.LinkedIn.Expires = time.Now().Unix() + expires
		}
	case "devto":
		key := firstNonBlank(o.token, os.Getenv("SI_DEVTO_KEY"))
		if key == "" {
			fmt.Fprintln(stderr, "si: dev.to login needs --token <API key> (dev.to/settings/extensions)")
			return exitUsage
		}
		c.DevTo.Key = key
	case "hashnode":
		if o.token == "" || o.url == "" {
			fmt.Fprintln(stderr, "si: Hashnode login needs --token <personal access token> (hashnode.com/settings/developer) and --url <your blog address>")
			return exitUsage
		}
		host := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(o.url, "https://"), "http://"), "/")
		pub, err := publish.NewHashnode(o.token).Publication(ctx, host, nil)
		if err != nil {
			fmt.Fprintf(stderr, "si: %v (the Hashnode API needs a Pro plan on the blog)\n", err)
			return exitProblems
		}
		c.Hashnode.Token, c.Hashnode.Host, c.Hashnode.Publication = o.token, host, pub
	case "ghost":
		if o.token == "" || o.url == "" {
			fmt.Fprintln(stderr, "si: Ghost login needs --url <your site> and --token <Admin API key> (Settings âº Integrations âº Add custom integration)")
			return exitUsage
		}
		if err := publish.CheckGhostKey(o.token); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitUsage
		}
		c.Ghost.Site, c.Ghost.Key = strings.TrimRight(o.url, "/"), o.token
	case "wordpress":
		if o.token == "" || o.url == "" || o.user == "" {
			fmt.Fprintln(stderr, "si: WordPress login needs --url <your site>, --user <your user name> and --token <application password> (Users âº Profile âº Application Passwords)")
			return exitUsage
		}
		c.WordPress.Site, c.WordPress.User, c.WordPress.Password = strings.TrimRight(o.url, "/"), o.user, o.token
	case "youtube":
		file := firstNonBlank(o.clientFile, home.Path("youtube-client.json", home.Config))
		id, secret, err := publish.GoogleClient(file)
		if err != nil {
			fmt.Fprintf(stderr, "si: YouTube login needs a Google Cloud Desktop app client: %v\n    (download its JSON to ~/.si/youtube-client.json, or pass --client-file; see docs/publish.md)\n", err)
			return exitUsage
		}
		y := publish.NewYouTube("")
		verifier := publish.Verifier()
		code, redirect, err := loopbackLogin(ctx, "YouTube", "127.0.0.1", o.port, !o.noOpen, stdout, func(redirect, state string) string {
			return y.AuthURL(id, redirect, state, verifier)
		})
		if err == nil {
			c.YouTube.Refresh, err = y.Exchange(ctx, id, secret, code, redirect, verifier)
		}
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		c.YouTube.ClientID, c.YouTube.Secret = id, secret
	case "instagram":
		if o.token == "" || o.userID == "" {
			fmt.Fprintln(stderr, "si: Instagram login needs --user-id <Instagram account id> and --token <access token> (Facebook Login for Business; see docs/publish.md)")
			return exitUsage
		}
		g := publish.NewInstagram(o.token, o.userID)
		used, total, err := g.Quota(ctx)
		if err != nil {
			fmt.Fprintf(stderr, "si: the token or account id did not work: %v\n", err)
			return exitProblems
		}
		fmt.Fprintf(stdout, "Instagram answered: %d of %d posts used in the last 24 hours\n", used, total)
		c.Instagram.Token, c.Instagram.UserID = o.token, o.userID
	case "skilljar":
		if o.token == "" {
			fmt.Fprintln(stderr, "si: Skilljar login needs --token <API key> (Skilljar dashboard: Organization settings, API Credentials)")
			return exitUsage
		}
		c.SkillJar.Key = o.token
	default:
		return usageErr(stderr, fmt.Sprintf("unknown service %q (use email, linkedin, devto, hashnode, ghost, wordpress, skilljar, youtube or instagram)", svc))
	}
	if err := publish.Save(c); err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	p, _ := publish.Path()
	fmt.Fprintf(stdout, "logged in to %s; the login is in %s (only you can read it)\n", svc, p)
	return exitOK
}

// linkedinOAuth runs the 3-legged flow with a loopback redirect
// (http://localhost:<port>/callback, which the LinkedIn app must list).
func linkedinOAuth(ctx context.Context, l *publish.LinkedIn, clientID, secret string, port int, open bool, stdout io.Writer) (string, int64, error) {
	code, redirect, err := loopbackLogin(ctx, "LinkedIn", "localhost", port, open, stdout, func(redirect, state string) string {
		return l.AuthURL(clientID, redirect, state)
	})
	if err != nil {
		return "", 0, err
	}
	return l.Exchange(ctx, clientID, secret, code, redirect)
}

// loopbackLogin opens a service's consent page and waits for its answer on
// http://<host>:<port>/callback; it returns the code and that redirect.
func loopbackLogin(ctx context.Context, svc, host string, port int, open bool, stdout io.Writer, authURL func(redirect, state string) string) (string, string, error) {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return "", "", fmt.Errorf("listen on port %d: %v (use --port)", port, err)
	}
	defer ln.Close()
	redirect := fmt.Sprintf("http://%s:%d/callback", host, port)
	state := publish.NewState()
	type answer struct {
		code string
		err  error
	}
	got := make(chan answer, 1)
	mux := http.NewServeMux()
	mux.Handle("/callback", publish.Callback(svc, state, func(code string, err error) {
		select {
		case got <- answer{code, err}:
		default:
		}
	}))
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(ln)
	defer srv.Close()
	u := authURL(redirect, state)
	fmt.Fprintf(stdout, "Open this page to let si post for you (it waits for the answer):\n  %s\n", u)
	if open {
		if p, err := exec.LookPath("open"); err == nil {
			exec.Command(p, u).Start()
		}
	}
	select {
	case a := <-got:
		return a.code, redirect, a.err
	case <-ctx.Done():
		return "", "", fmt.Errorf("no answer from %s in time", svc)
	}
}

func publishLogout(rest []string, stdout, stderr io.Writer) int {
	c, err := publish.Load()
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	svcs := rest
	if len(svcs) == 0 {
		svcs = []string{"email", "s3", "gcs", "azure", "linkedin", "devto", "hashnode", "ghost", "wordpress", "skilljar", "youtube", "instagram"}
	}
	for _, s := range svcs {
		switch s {
		case "email":
			c.EmailLogin = publish.Creds{}.EmailLogin
		case "s3":
			c.S3 = publish.Creds{}.S3
		case "gcs":
			c.GCS = publish.Creds{}.GCS
		case "azure":
			c.Azure = publish.Creds{}.Azure
		case "linkedin":
			c.LinkedIn = publish.Creds{}.LinkedIn
		case "devto":
			c.DevTo = publish.Creds{}.DevTo
		case "hashnode":
			c.Hashnode = publish.Creds{}.Hashnode
		case "ghost":
			c.Ghost = publish.Creds{}.Ghost
		case "wordpress":
			c.WordPress = publish.Creds{}.WordPress
		case "youtube":
			c.YouTube = publish.Creds{}.YouTube
		case "skilljar":
			c.SkillJar = publish.Creds{}.SkillJar
		case "instagram":
			c.Instagram = publish.Creds{}.Instagram
		default:
			return usageErr(stderr, fmt.Sprintf("unknown service %q", s))
		}
	}
	if err := publish.Save(c); err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	fmt.Fprintf(stdout, "logged out of %s\n", strings.Join(svcs, ", "))
	return exitOK
}

// publishYouTube is si publish <folder|youtube.txt> --to youtube: the folder's
// youtube.txt names the video, the subtitles, the title, description, tags
// and the publish date (private until then; none: public now, or private
// with --private). A dry run unless --yes.
func publishYouTube(path string, o *options, stdout, stderr io.Writer) int {
	txt := path
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		txt = filepath.Join(path, "youtube.txt")
	}
	f, err := os.Open(txt)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v (si publish --to youtube takes a video folder with a youtube.txt)\n", err)
		return exitProblems
	}
	v, err := publish.ReadYouTubeTxt(f)
	f.Close()
	if err != nil {
		fmt.Fprintf(stderr, "si: %s: %v\n", txt, err)
		return exitProblems
	}
	dir := filepath.Dir(txt)
	if v.File == "" {
		fmt.Fprintf(stderr, "si: %s: FILES has no \"Video: name.mp4\" line\n", txt)
		return exitProblems
	}
	v.File = filepath.Join(dir, v.File)
	if v.Subtitles != "" {
		v.Subtitles = filepath.Join(dir, v.Subtitles)
	}
	code, _ := sendYouTube(v, o, stdout, stderr)
	return code
}

// sendYouTube uploads v (a dry run unless --yes).
// sendYouTube returns the video's link once it is up (even when a later
// step, the subtitles or the thumbnail, failed), so the post records it.
func sendYouTube(v publish.Video, o *options, stdout, stderr io.Writer) (int, string) {
	switch {
	case o.private:
		v.Privacy, v.PublishAt = "private", time.Time{}
	case !v.PublishAt.IsZero() && v.PublishAt.Before(time.Now()):
		fmt.Fprintf(stderr, "si: the publish date %s is in the past; change it, or add --private\n", v.PublishAt.Format("2006-01-02 15:04"))
		return exitProblems, ""
	}
	when := "public now"
	switch {
	case v.Privacy == "private":
		when = "private"
	case !v.PublishAt.IsZero():
		when = "private, public on " + v.PublishAt.Format("Mon 2006-01-02 15:04 MST")
	}
	fmt.Fprintf(stdout, "%q: %s, %s\n\n", v.Title, filepath.Base(v.File), when)

	creds, err := publish.Load()
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems, ""
	}
	y := publish.NewYouTube("<not logged in>")
	var dry io.Writer = stdout
	if o.yes {
		dry = nil
	} else {
		fmt.Fprintln(stdout, "Dry run: nothing is sent. These are the requests si would make (add --yes to send them):")
		fmt.Fprintln(stdout)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()
	var bar io.Writer
	if o.yes {
		if creds.YouTube.Refresh == "" {
			return needLogin(stderr, "youtube"), ""
		}
		if err := y.Refresh(ctx, creds.YouTube.ClientID, creds.YouTube.Secret, creds.YouTube.Refresh); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems, ""
		}
		if ui.Terminal(stderr) {
			st, _ := os.Stat(v.File)
			if st != nil {
				fmt.Fprintf(stderr, "Uploading %s\n", filepath.Base(v.File))
				p := &progress{w: stderr, total: st.Size()}
				defer p.draw(true)
				bar = p
			}
		}
	}
	id, err := y.Publish(ctx, v, dry, bar)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		if o.yes && id != "" {
			return exitProblems, "https://youtu.be/" + id
		}
		return exitProblems, ""
	}
	if o.yes {
		fmt.Fprintf(stdout, "uploaded to YouTube: https://youtu.be/%s (%s)\nStudio: https://studio.youtube.com/video/%s/edit\n", id, when, id)
		fmt.Fprintln(stdout, "A Google Cloud project that has not passed YouTube's API audit can only upload private videos: if this one is locked private, see docs/publish.md.")
	}
	if !o.yes {
		return exitOK, ""
	}
	return exitOK, "https://youtu.be/" + id
}

// publishInstagram is si publish <folder|instagram.txt|youtube.txt> --to
// instagram: the Reel named under FILES, with the CAPTION (or the
// youtube.txt DESCRIPTION). Instagram's API posts at once: PUBLISH is not
// used. A dry run unless --yes.
func publishInstagram(path string, o *options, stdout, stderr io.Writer) int {
	txt := path
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		txt = filepath.Join(path, "instagram.txt")
		if _, err := os.Stat(txt); err != nil {
			txt = filepath.Join(path, "youtube.txt")
		}
	}
	f, err := os.Open(txt)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v (si publish --to instagram takes a video folder with an instagram.txt or youtube.txt)\n", err)
		return exitProblems
	}
	v, err := publish.ReadInstagramTxt(f)
	f.Close()
	if err != nil {
		fmt.Fprintf(stderr, "si: %s: %v\n", txt, err)
		return exitProblems
	}
	if v.File == "" {
		fmt.Fprintf(stderr, "si: %s: FILES has no \"Video: name.mp4\" line\n", txt)
		return exitProblems
	}
	v.File = filepath.Join(filepath.Dir(txt), v.File)
	v.PublishAt = time.Time{} // --to instagram with a .txt: Instagram posts now
	code, _ := sendInstagram(v, o, stdout, stderr)
	return code
}

// sendInstagram posts v as a Reel (a dry run unless --yes). A publish date
// still ahead waits: si says so and posts nothing.
// sendInstagram returns the Reel's link once it is posted.
func sendInstagram(v publish.Video, o *options, stdout, stderr io.Writer) (int, string) {
	if !v.PublishAt.IsZero() && v.PublishAt.After(time.Now()) {
		fmt.Fprintf(stdout, "Instagram: not yet. Its API cannot schedule; on %s run: si publish <folder> --to instagram --yes\n", v.PublishAt.Format("Mon 2006-01-02 15:04"))
		return exitOK, ""
	}
	if v.Thumbnail != "" {
		fmt.Fprintln(stdout, "Instagram takes a cover only from a public address: pick it in the app (Edit › Cover) after posting.")
	}
	fmt.Fprintf(stdout, "Reel: %s, posted now (%d-character caption)\n\n", filepath.Base(v.File), len([]rune(v.Caption)))
	creds, err := publish.Load()
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems, ""
	}
	g := publish.NewInstagram(firstNonBlank(creds.Instagram.Token, "<not logged in>"), firstNonBlank(creds.Instagram.UserID, "ACCOUNT_ID"))
	var dry io.Writer = stdout
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()
	var bar io.Writer
	if o.yes {
		if creds.Instagram.Token == "" {
			return needLogin(stderr, "instagram"), ""
		}
		dry = nil
		if st, _ := os.Stat(v.File); st != nil && ui.Terminal(stderr) {
			fmt.Fprintf(stderr, "Uploading %s\n", filepath.Base(v.File))
			p := &progress{w: stderr, total: st.Size()}
			defer p.draw(true)
			bar = p
		}
	} else {
		fmt.Fprintln(stdout, "Dry run: nothing is sent. These are the requests si would make (add --yes to send them):")
		fmt.Fprintln(stdout)
	}
	id, link, err := g.PublishReel(ctx, v.File, v.Caption, dry, bar)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems, ""
	}
	if o.yes {
		fmt.Fprintf(stdout, "posted to Instagram: %s\n", firstNonBlank(link, "media id "+id))
	}
	if !o.yes {
		return exitOK, ""
	}
	return exitOK, firstNonBlank(link, id)
}

// findPost is the post a publish is about: path itself when it is a
// type: post file, or a folder's post.md / post.adoc; "" otherwise.
func findPost(path string) string {
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		for _, n := range []string{"post.md", "post.adoc"} {
			if p := filepath.Join(path, n); fileExists(p) {
				return p
			}
		}
		return ""
	}
	if ext := strings.ToLower(filepath.Ext(path)); ext != ".md" && ext != ".adoc" {
		return ""
	}
	if d, err := deck.Parse(path); err == nil && d.IsPost() {
		return path
	}
	return ""
}

// publishPost is si publish <post>: the video to every platform in its to:,
// or only those --to names. A dry run unless --yes; a platform that fails
// does not stop the others.
func publishPost(path string, o *options, stdout, stderr io.Writer) int {
	d, err := deck.Parse(path)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	if len(d.Problems) > 0 {
		for _, p := range d.Problems {
			fmt.Fprintf(stderr, "si: %s: %s\n", p.File, p.Msg)
		}
		return exitProblems
	}
	p := d.Post
	targets := p.To
	if o.to != "" {
		targets = nil
		for _, t := range strings.Split(o.to, ",") {
			if t = strings.ToLower(strings.TrimSpace(t)); !slices.Contains(deck.Platforms, t) {
				return usageErr(stderr, fmt.Sprintf("a post goes --to %s, not %q", strings.Join(deck.Platforms, ","), t))
			}
			targets = append(targets, t)
		}
	}
	failed, partial := []string{}, false
	for i, t := range targets {
		if i > 0 {
			fmt.Fprintln(stdout)
		}
		fmt.Fprintf(stdout, "── %s ──\n", map[string]string{"youtube": "YouTube", "instagram": "Instagram"}[t])
		text := p.Description(t)
		if c, err := os.ReadFile(strings.TrimSuffix(p.Video, filepath.Ext(p.Video)) + ".credits.txt"); err == nil {
			if c := strings.TrimSpace(string(c)); c != "" && !strings.Contains(text, c) { // the music's credit (si build, music: a library track)
				text += "\n\n" + c
			}
		}
		v := publish.Video{File: p.Video, Title: p.Title, Description: text, Caption: text,
			Tags: p.Tags, PublishAt: p.PublishAt, Subtitles: p.Subtitles, Thumbnail: p.Thumbnail}
		code, link := exitOK, ""
		if posted := map[string]string{"youtube": d.Meta.YouTube, "instagram": d.Meta.Instagram}[t]; posted != "" && !o.again {
			switch t { // already up: send only what is new
			case "youtube":
				code = youtubeFollowUp(path, d, posted, o, stdout, stderr)
			case "instagram":
				fmt.Fprintf(stdout, "Already posted: %s\nInstagram's API cannot change a posted Reel; --again posts it once more.\n", posted)
			}
		} else {
			switch t {
			case "youtube":
				code, link = sendYouTube(v, o, stdout, stderr)
			case "instagram":
				if o.to != "" {
					v.PublishAt = time.Time{} // named on the command line: now
				}
				code, link = sendInstagram(v, o, stdout, stderr)
			}
			if link != "" { // the post remembers it: the next run sends only what is new
				if err := deck.SetPostKey(path, t, link); err != nil {
					fmt.Fprintf(stderr, "si: %v\n", err)
				} else if t == "youtube" && code == exitOK && p.Thumbnail != "" {
					if sum, err := fileSum12(p.Thumbnail); err == nil {
						deck.SetPostKey(path, "youtube-thumbnail", sum)
					}
				}
			}
		}
		switch {
		case code != exitOK && link != "": // the video is up; a later step (subtitles, thumbnail) failed
			fmt.Fprintf(stderr, "si: the video is on %s (%s); only a later step failed: run the same command again to retry just that\n", t, link)
			partial = true
		case code != exitOK:
			failed = append(failed, t)
		}
	}
	if partial && len(failed) == 0 {
		return exitProblems
	}
	if len(failed) > 0 {
		fmt.Fprintf(stderr, "si: not published to %s\n", strings.Join(failed, ", "))
		return exitProblems
	}
	return exitOK
}

// youtubeFollowUp is si publish on a post already on YouTube: it sends what
// is new since (today: a thumbnail added or changed) and nothing else.
func youtubeFollowUp(path string, d *deck.Deck, link string, o *options, stdout, stderr io.Writer) int {
	id := link[strings.LastIndexAny(link, "/=")+1:]
	p := d.Post
	sum := ""
	if p.Thumbnail != "" {
		var err error
		if sum, err = fileSum12(p.Thumbnail); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
	}
	if sum == "" || sum == d.Meta.YouTubeThumb {
		fmt.Fprintf(stdout, "Already on YouTube: %s\nNothing new to send (--again uploads the video once more).\n", link)
		return exitOK
	}
	fmt.Fprintf(stdout, "Already on YouTube: %s\nNew since: the thumbnail %s\n\n", link, filepath.Base(p.Thumbnail))
	y := publish.NewYouTube("<not logged in>")
	var dry io.Writer = stdout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if o.yes {
		creds, err := publish.Load()
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		if creds.YouTube.Refresh == "" {
			return needLogin(stderr, "youtube")
		}
		if err := y.Refresh(ctx, creds.YouTube.ClientID, creds.YouTube.Secret, creds.YouTube.Refresh); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		dry = nil
	} else {
		fmt.Fprintln(stdout, "Dry run: nothing is sent. This is the request si would make (add --yes to send it):")
		fmt.Fprintln(stdout)
	}
	if err := y.SetThumbnail(ctx, id, p.Thumbnail, dry); err != nil {
		fmt.Fprintf(stderr, "si: the thumbnail: %v (custom thumbnails need a verified channel: youtube.com/verify)\n", err)
		return exitProblems
	}
	if o.yes {
		if err := deck.SetPostKey(path, "youtube-thumbnail", sum); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
		}
		fmt.Fprintf(stdout, "thumbnail set: https://studio.youtube.com/video/%s/edit\n", id)
	}
	return exitOK
}

// fileSum12 is the first 12 letters of a file's SHA-256.
func fileSum12(file string) (string, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])[:12], nil
}
