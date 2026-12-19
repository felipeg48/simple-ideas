package publish

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// YouTubeScopes: upload and schedule (youtube.upload), and captions
// (youtube.force-ssl: captions.insert takes nothing narrower).
const YouTubeScopes = "https://www.googleapis.com/auth/youtube.upload https://www.googleapis.com/auth/youtube.force-ssl"

// YouTube uploads a video with its title, description, tags, publish date
// and subtitles through the YouTube Data API v3, as the channel owner's own
// OAuth client (a Google Cloud "Desktop app" client).
type YouTube struct {
	Token  string // access token
	API    string // https://www.googleapis.com
	Auth   string // https://accounts.google.com
	OAuth  string // https://oauth2.googleapis.com
	Upload *http.Client
}

func NewYouTube(token string) *YouTube {
	return &YouTube{Token: token, API: "https://www.googleapis.com", Auth: "https://accounts.google.com", OAuth: "https://oauth2.googleapis.com",
		Upload: &http.Client{}} // no timeout: a video takes as long as it takes; the caller's context ends it
}

// GoogleClient reads a Desktop-app client file downloaded from the Google
// Cloud console ({"installed":{"client_id":…,"client_secret":…}}).
func GoogleClient(path string) (id, secret string, err error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}
	var f struct {
		Installed, Web struct {
			ClientID     string `json:"client_id"`
			ClientSecret string `json:"client_secret"`
		}
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		return "", "", fmt.Errorf("%s: %v", path, err)
	}
	c := f.Installed
	if c.ClientID == "" {
		c = f.Web
	}
	if c.ClientID == "" || c.ClientSecret == "" {
		return "", "", fmt.Errorf("%s: no client_id and client_secret (download the JSON of a Desktop app client)", path)
	}
	return c.ClientID, c.ClientSecret, nil
}

// Verifier is a PKCE code verifier; Challenge its S256 challenge.
func Verifier() string { return NewState() + NewState() }

func challenge(v string) string {
	h := sha256.Sum256([]byte(v))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

// AuthURL is Google's consent page; offline access and a forced consent so
// the answer carries a refresh token every time.
func (y *YouTube) AuthURL(clientID, redirect, state, verifier string) string {
	q := url.Values{"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {redirect}, "state": {state},
		"scope": {YouTubeScopes}, "access_type": {"offline"}, "prompt": {"consent"},
		"code_challenge": {challenge(verifier)}, "code_challenge_method": {"S256"}}
	return y.Auth + "/o/oauth2/v2/auth?" + q.Encode()
}

// Exchange trades the code for a refresh token (and sets the access token).
func (y *YouTube) Exchange(ctx context.Context, clientID, secret, code, redirect, verifier string) (refresh string, err error) {
	t, err := y.token(ctx, url.Values{"grant_type": {"authorization_code"}, "code": {code}, "client_id": {clientID},
		"client_secret": {secret}, "redirect_uri": {redirect}, "code_verifier": {verifier}})
	if err != nil {
		return "", err
	}
	if t.RefreshToken == "" {
		return "", fmt.Errorf("youtube: Google sent no refresh token; run the login again")
	}
	return t.RefreshToken, nil
}

// Refresh gets a fresh access token from the stored refresh token.
func (y *YouTube) Refresh(ctx context.Context, clientID, secret, refresh string) error {
	_, err := y.token(ctx, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}, "client_id": {clientID}, "client_secret": {secret}})
	return err
}

type googleToken struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (y *YouTube) token(ctx context.Context, form url.Values) (googleToken, error) {
	var t googleToken
	req, err := http.NewRequest("POST", y.OAuth+"/token", nil)
	if err != nil {
		return t, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	out, _, err := do(ctx, req, []byte(form.Encode()), nil, "")
	if err != nil {
		if strings.Contains(string(out), "invalid_grant") {
			return t, fmt.Errorf("youtube: the login was revoked or expired: run si publish login youtube")
		}
		return t, err
	}
	if err := json.Unmarshal(out, &t); err != nil || t.AccessToken == "" {
		return t, fmt.Errorf("youtube: no access token in Google's answer")
	}
	y.Token = t.AccessToken
	return t, nil
}

// Video is one upload: the file, what YouTube shows, and when.
type Video struct {
	File        string
	Title       string
	Description string
	Tags        []string
	PublishAt   time.Time // zero: now (Privacy), else private until then
	Privacy     string    // public, unlisted or private (when PublishAt is zero)
	Subtitles   string    // an .srt file, or ""
	Language    string    // the subtitles' and video's language, "en"
	Caption     string    // instagram.txt CAPTION (Instagram only)
	Thumbnail   string    // a .png or .jpg set as the video's picture (YouTube), or ""
}

// Publish uploads the video (resumable, one PUT), then its subtitles, and
// returns the video id. A dry run prints the requests and sends nothing.
func (y *YouTube) Publish(ctx context.Context, v Video, dry io.Writer, progress io.Writer) (string, error) {
	st, err := os.Stat(v.File)
	if err != nil {
		return "", err
	}
	status := map[string]any{"privacyStatus": firstOr(v.Privacy, "public"), "selfDeclaredMadeForKids": false}
	if !v.PublishAt.IsZero() {
		status["privacyStatus"] = "private"
		status["publishAt"] = v.PublishAt.UTC().Format(time.RFC3339)
	}
	lang := firstOr(v.Language, "en")
	meta := map[string]any{
		"snippet": map[string]any{"title": v.Title, "description": v.Description, "tags": v.Tags, "categoryId": "28",
			"defaultLanguage": lang, "defaultAudioLanguage": lang},
		"status": status,
	}
	req, body, err := jsonReq("POST", y.API+"/upload/youtube/v3/videos?uploadType=resumable&part=snippet,status", meta)
	if err != nil {
		return "", err
	}
	y.sign(req)
	req.Header.Set("X-Upload-Content-Type", "video/mp4")
	req.Header.Set("X-Upload-Content-Length", fmt.Sprint(st.Size()))
	_, h, err := do(ctx, req, body, dry, "")
	if err != nil {
		return "", err
	}
	session := h.Get("Location")
	if dry != nil {
		fmt.Fprintf(dry, "PUT <the upload address YouTube answers with>\n  Content-Type: video/mp4\n  <%d bytes: %s>\n\n", st.Size(), v.File)
		session = ""
	}
	id := "<video id>"
	if dry == nil {
		if session == "" {
			return "", fmt.Errorf("youtube: no upload address in the answer")
		}
		if id, err = y.put(ctx, session, v.File, st.Size(), progress); err != nil {
			return "", err
		}
	}
	if v.Subtitles != "" {
		if err := y.captions(ctx, id, v.Subtitles, lang, dry); err != nil {
			return id, fmt.Errorf("the video is up (https://youtu.be/%s), the subtitles failed: %v", id, err)
		}
	}
	if v.Thumbnail != "" {
		if err := y.SetThumbnail(ctx, id, v.Thumbnail, dry); err != nil {
			return id, fmt.Errorf("the video is up (https://youtu.be/%s), the thumbnail failed: %v (custom thumbnails need a verified channel: youtube.com/verify)", id, err)
		}
	}
	return id, nil
}

// SetThumbnail sets a picture as the video's thumbnail (thumbnails.set).
func (y *YouTube) SetThumbnail(ctx context.Context, id, file string, dry io.Writer) error {
	img, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	req, err := http.NewRequest("POST", y.API+"/upload/youtube/v3/thumbnails/set?videoId="+url.QueryEscape(id), nil)
	if err != nil {
		return err
	}
	y.sign(req)
	ct := "image/png"
	if ext := strings.ToLower(filepath.Ext(file)); ext == ".jpg" || ext == ".jpeg" {
		ct = "image/jpeg"
	}
	req.Header.Set("Content-Type", ct)
	if dry != nil {
		fmt.Fprintf(dry, "POST %s\n  Authorization: %s\n  Content-Type: %s\n  <%d bytes: %s>\n\n", req.URL, mask(req.Header.Get("Authorization")), ct, len(img), file)
		return nil
	}
	_, _, err = do(ctx, req, img, nil, "")
	return err
}

func (y *YouTube) sign(req *http.Request) { req.Header.Set("Authorization", "Bearer "+y.Token) }

// put sends the file to the resumable session in one request.
func (y *YouTube) put(ctx context.Context, session, file string, size int64, progress io.Writer) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	var r io.Reader = f
	if progress != nil {
		r = io.TeeReader(f, progress)
	}
	req, err := http.NewRequestWithContext(ctx, "PUT", session, r)
	if err != nil {
		return "", err
	}
	req.ContentLength = size
	req.Header.Set("Content-Type", "video/mp4")
	y.sign(req)
	resp, err := y.Upload.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("youtube upload: %s %s", resp.Status, strings.TrimSpace(string(out)))
	}
	var v struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(out, &v); err != nil || v.ID == "" {
		return "", fmt.Errorf("youtube upload: no video id in the answer")
	}
	return v.ID, nil
}

// captions adds an .srt as the video's subtitles (captions.insert,
// multipart/related: the snippet, then the file).
func (y *YouTube) captions(ctx context.Context, id, file, lang string, dry io.Writer) error {
	srt, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, _ := mw.CreatePart(textproto.MIMEHeader{"Content-Type": {"application/json; charset=UTF-8"}})
	json.NewEncoder(part).Encode(map[string]any{"snippet": map[string]any{"videoId": id, "language": lang, "name": ""}})
	part, _ = mw.CreatePart(textproto.MIMEHeader{"Content-Type": {"application/octet-stream"}})
	part.Write(srt)
	mw.Close()
	req, err := http.NewRequest("POST", y.API+"/upload/youtube/v3/captions?uploadType=multipart&part=snippet", nil)
	if err != nil {
		return err
	}
	y.sign(req)
	req.Header.Set("Content-Type", "multipart/related; boundary="+mw.Boundary())
	if dry != nil {
		fmt.Fprintf(dry, "POST %s\n  Authorization: %s\n  Content-Type: multipart/related\n  {\"snippet\": {\"videoId\": %q, \"language\": %q}} + <%d bytes: %s>\n\n",
			req.URL, mask(req.Header.Get("Authorization")), id, lang, len(srt), file)
		return nil
	}
	_, _, err = do(ctx, req, buf.Bytes(), nil, "")
	return err
}

// ReadYouTubeTxt reads si's youtube.txt: sections TITLE, DESCRIPTION, TAGS
// (comma-separated), FILES ("Video: name.mp4 …", "Subtitles: name.srt …")
// and PUBLISH (a "2026-12-06 10:00" date in local time, or none: now).
// Video and Subtitles come back as written; the caller resolves them.
func ReadYouTubeTxt(r io.Reader) (v Video, err error) {
	if v, err = readVideoTxt(r); err != nil {
		return v, err
	}
	switch {
	case v.Title == "":
		return v, fmt.Errorf("no TITLE")
	case len([]rune(v.Title)) > 100:
		return v, fmt.Errorf("TITLE is %d characters; YouTube takes 100", len([]rune(v.Title)))
	case len(v.Description) > 5000:
		return v, fmt.Errorf("DESCRIPTION is %d bytes; YouTube takes 5000", len(v.Description))
	case strings.ContainsAny(v.Title+v.Description, "<>"):
		return v, fmt.Errorf("YouTube refuses < and > in a title or description")
	}
	return v, nil
}

// readVideoTxt reads the sections of a youtube.txt or instagram.txt.
func readVideoTxt(r io.Reader) (v Video, err error) {
	sections := map[string]*strings.Builder{}
	var cur *strings.Builder
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if t := strings.TrimSpace(line); t != "" && t == strings.ToUpper(t) && youtubeSections[t] {
			cur = &strings.Builder{}
			sections[t] = cur
			continue
		}
		if cur != nil {
			cur.WriteString(line + "\n")
		}
	}
	get := func(k string) string {
		if b := sections[k]; b != nil {
			return strings.TrimSpace(b.String())
		}
		return ""
	}
	v.Title, v.Description, v.Caption = get("TITLE"), get("DESCRIPTION"), get("CAPTION")
	for _, t := range strings.Split(get("TAGS"), ",") {
		if t = strings.TrimSpace(t); t != "" {
			v.Tags = append(v.Tags, t)
		}
	}
	for _, l := range strings.Split(get("FILES"), "\n") {
		k, rest, ok := strings.Cut(l, ":")
		if f := strings.Fields(rest); ok && len(f) > 0 {
			switch strings.ToLower(strings.TrimSpace(k)) {
			case "video":
				v.File = f[0]
			case "subtitles":
				v.Subtitles = f[0]
			}
		}
	}
	if m := publishDate.FindString(get("PUBLISH")); m != "" {
		layout := "2006-01-02 15:04"
		if len(m) == 10 {
			layout = "2006-01-02"
		}
		if v.PublishAt, err = time.ParseInLocation(layout, m, time.Local); err != nil {
			return v, fmt.Errorf("PUBLISH: %v", err)
		}
	}
	return v, nil
}

var youtubeSections = map[string]bool{"TITLE": true, "DESCRIPTION": true, "TAGS": true, "FILES": true, "PUBLISH": true, "CAPTION": true}

var publishDate = regexp.MustCompile(`\d{4}-\d\d-\d\d(?: \d\d:\d\d)?`)
