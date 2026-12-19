package publish

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Instagram posts a Reel through the Instagram Graph API with a token from
// Facebook Login for Business (graph.facebook.com): a REELS container with
// upload_type=resumable, the MP4's bytes to the rupload address it answers
// with, a wait until Meta has processed it, then media_publish.
type Instagram struct {
	Token   string
	UserID  string        // the Instagram professional account id (1784…)
	API     string        // https://graph.facebook.com/v27.0
	Rupload string        // the only host the token is sent to for the bytes
	Poll    time.Duration // between status checks
	Retry   time.Duration // before sending the bytes again
	Upload  *http.Client
}

func NewInstagram(token, userID string) *Instagram {
	return &Instagram{Token: token, UserID: userID, API: "https://graph.facebook.com/v27.0", Rupload: "rupload.facebook.com",
		Poll: 5 * time.Second, Retry: 3 * time.Second, Upload: &http.Client{}} // no timeout: the caller's context ends it
}

func (g *Instagram) sign(req *http.Request) { req.Header.Set("Authorization", "OAuth "+g.Token) }

func (g *Instagram) get(ctx context.Context, path string, q url.Values, v any) error {
	req, err := http.NewRequest("GET", g.API+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	g.sign(req)
	out, _, err := do(ctx, req, nil, nil, "")
	if err != nil {
		return err
	}
	return json.Unmarshal(out, v)
}

// Quota checks the login: posts used in the last 24 hours and the limit.
func (g *Instagram) Quota(ctx context.Context) (used, total int, err error) {
	var v struct {
		Data []struct {
			QuotaUsage int `json:"quota_usage"`
			Config     struct {
				QuotaTotal int `json:"quota_total"`
			} `json:"config"`
		} `json:"data"`
	}
	if err := g.get(ctx, "/"+g.UserID+"/content_publishing_limit", url.Values{"fields": {"config,quota_usage"}}, &v); err != nil {
		return 0, 0, err
	}
	if len(v.Data) == 0 {
		return 0, 0, fmt.Errorf("instagram: no publishing limit in the answer")
	}
	return v.Data[0].QuotaUsage, v.Data[0].Config.QuotaTotal, nil
}

// PublishReel posts file as a Reel with caption and returns the media id and
// its permalink. A dry run prints the requests and sends nothing.
func (g *Instagram) PublishReel(ctx context.Context, file, caption string, dry, progress io.Writer) (id, link string, err error) {
	st, err := os.Stat(file)
	if err != nil {
		return "", "", err
	}
	req, body, err := jsonReq("POST", g.API+"/"+g.UserID+"/media", map[string]any{
		"media_type": "REELS", "upload_type": "resumable", "caption": caption, "share_to_feed": true})
	if err != nil {
		return "", "", err
	}
	g.sign(req)
	out, _, err := do(ctx, req, body, dry, `{"id":"<container id>","uri":"https://`+g.Rupload+`/ig-api-upload/v27.0/<container id>"}`)
	if err != nil {
		return "", "", err
	}
	var c struct{ ID, URI string }
	if err := json.Unmarshal(out, &c); err != nil || c.ID == "" || c.URI == "" {
		return "", "", fmt.Errorf("instagram: no container id or upload address in the answer")
	}
	if u, err := url.Parse(c.URI); err != nil || u.Scheme != "https" || u.Host != g.Rupload {
		return "", "", fmt.Errorf("instagram: refusing to send the token to upload address %q", c.URI)
	}
	if dry != nil {
		fmt.Fprintf(dry, "POST %s\n  Authorization: %s\n  file_size: %d\n  offset: 0\n  <%d bytes: %s>\n\n", c.URI, mask("OAuth "+g.Token), st.Size(), st.Size(), file)
		fmt.Fprintf(dry, "GET %s/%s?fields=status_code,status  (every %s until FINISHED)\n\n", g.API, c.ID, g.Poll)
	} else {
		// Meta's upload server often refuses the first upload into a new
		// container (400 ProcessingFailedError, though it says "retriable":
		// false) and takes the same bytes on a second try: up to 3, 3 s apart.
		for try := 1; ; try++ {
			err := g.send(ctx, c.URI, file, st.Size(), progress)
			if err == nil {
				break
			}
			if try == 3 || !strings.Contains(err.Error(), "ProcessingFailedError") {
				return "", "", err
			}
			select {
			case <-ctx.Done():
				return "", "", err
			case <-time.After(g.Retry):
			}
		}
		if err := g.wait(ctx, c.ID); err != nil {
			return "", "", err
		}
	}
	req, body, err = jsonReq("POST", g.API+"/"+g.UserID+"/media_publish", map[string]any{"creation_id": c.ID})
	if err != nil {
		return "", "", err
	}
	g.sign(req)
	if out, _, err = do(ctx, req, body, dry, `{"id":"<media id>"}`); err != nil {
		return "", "", err
	}
	var m struct{ ID string }
	if err := json.Unmarshal(out, &m); err != nil || m.ID == "" {
		return "", "", fmt.Errorf("instagram: no media id in the publish answer")
	}
	if dry != nil {
		return m.ID, "", nil
	}
	var p struct{ Permalink string }
	if g.get(ctx, "/"+m.ID, url.Values{"fields": {"permalink"}}, &p) != nil {
		return m.ID, "", nil // posted; the link is only a nicety
	}
	return m.ID, p.Permalink, nil
}

// send posts the whole file to the rupload address in one request.
func (g *Instagram) send(ctx context.Context, uri, file string, size int64, progress io.Writer) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	var r io.Reader = f
	if progress != nil {
		r = io.TeeReader(f, progress)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", uri, r)
	if err != nil {
		return err
	}
	req.ContentLength = size
	g.sign(req)
	req.Header.Set("offset", "0")
	req.Header.Set("file_size", fmt.Sprint(size))
	resp, err := g.Upload.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("instagram upload: %s %s", resp.Status, strings.TrimSpace(string(out)))
	}
	return nil
}

// wait polls the container until Meta has processed the video.
func (g *Instagram) wait(ctx context.Context, id string) error {
	for {
		var v struct {
			StatusCode string `json:"status_code"`
			Status     string `json:"status"`
		}
		if err := g.get(ctx, "/"+id, url.Values{"fields": {"status_code,status"}}, &v); err != nil {
			return err
		}
		switch v.StatusCode {
		case "FINISHED", "PUBLISHED":
			return nil
		case "ERROR", "EXPIRED":
			return fmt.Errorf("instagram could not process the video: %s %s", v.StatusCode, v.Status)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("instagram still processing the video (%s) when time ran out", v.StatusCode)
		case <-time.After(g.Poll):
		}
	}
}

// ReadInstagramTxt reads an instagram.txt (CAPTION, FILES "Video: …") or,
// without one, a youtube.txt, whose DESCRIPTION becomes the caption.
func ReadInstagramTxt(r io.Reader) (Video, error) {
	v, err := readVideoTxt(r)
	if err != nil {
		return v, err
	}
	if v.Caption == "" {
		v.Caption = v.Description
	}
	switch {
	case v.Caption == "":
		return v, fmt.Errorf("no CAPTION (or DESCRIPTION)")
	case len([]rune(v.Caption)) > 2200:
		return v, fmt.Errorf("the caption is %d characters; Instagram takes 2200", len([]rune(v.Caption)))
	case strings.Count(v.Caption, "#") > 30:
		return v, fmt.Errorf("the caption has %d hashtags; Instagram takes 30", strings.Count(v.Caption, "#"))
	}
	return v, nil
}
