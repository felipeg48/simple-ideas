package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/config"
	"github.com/felipeg48/simple-ideas/internal/meeting"
	"github.com/felipeg48/simple-ideas/internal/tui"
)

const recordUsage = `Usage: si record [folder] [--title TEXT] [--notes] [--ai 'command' | --ai openai:MODEL]
                 [--device N|NAME] [--lang CODE] [--no-live]
       si record --devices

Records the microphone in the terminal into recordings/ (or folder):
one folder per recording, YYYY-MM-DD-HHMMSS-<title>, with the audio in
parts (a pause ends one, resume starts the next), session.json (marks and
notes) and live.txt (the live transcript). Keys: r record (start, resume,
more after a stop), space pause/resume, s stop, m mark, n note, p play,
tab switch pane, enter open, q quit.

--notes     after you quit, transcribe locally and write transcript.md
            (type: transcript) beside the audio
--ai        with --notes, fill its summary, points, decisions and actions
            (as si meeting draft)
--no-live   no live transcript (it needs mlx-whisper or whisper.cpp)
--devices   list the microphones; --device picks one by number or name

si meeting record is the same command. Audio never leaves this computer
unless --ai sends the transcript to the command or service you name.`

// runRecord is si record (and si meeting record).
func runRecord(args []string, stdout, stderr io.Writer) int {
	var out, title, device, lang, agent string
	var notes, devices, noLive bool
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, val, hasVal := strings.Cut(a, "=")
		takes := map[string]*string{"--output": &out, "-o": &out, "--title": &title, "--device": &device, "--lang": &lang, "--language": &lang, "--ai": &agent}
		if p, ok := takes[name]; ok {
			if !hasVal {
				if i+1 >= len(args) {
					return usageErr(stderr, name+" needs a value")
				}
				i++
				val = args[i]
			}
			*p = val
			continue
		}
		switch a {
		case "--notes":
			notes = true
		case "--devices":
			devices = true
		case "--no-live":
			noLive = true
		case "-h", "--help", "help":
			fmt.Fprintln(stdout, recordUsage)
			return exitOK
		default:
			if strings.HasPrefix(a, "-") || out != "" {
				return usageErr(stderr, "si record: unexpected "+a+" (si record --help)")
			}
			out = a
		}
	}
	if agent != "" && !notes {
		notes = true // --ai fills the transcript page, so it needs one
	}
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		fmt.Fprintln(stderr, "si record:", ffmpegHint)
		return exitProblems
	}
	if devices {
		ds, err := meeting.ListDevices(runtime.GOOS, ff)
		if err != nil {
			fmt.Fprintf(stderr, "si record: %v\n", err)
			return exitProblems
		}
		for _, d := range ds {
			fmt.Fprintf(stdout, "  %2d  %s\n", d.Index, d.Name)
		}
		fmt.Fprintln(stdout, "\nsi record --device N (or part of a name); without it, the system's default input.")
		return exitOK
	}
	dev := meeting.Device{Index: -1, Name: "default"}
	if device != "" {
		ds, err := meeting.ListDevices(runtime.GOOS, ff)
		if err == nil {
			dev, err = meeting.PickDevice(device, ds)
		}
		if err != nil {
			fmt.Fprintf(stderr, "si record: %v\n", err)
			return exitProblems
		}
	} else if runtime.GOOS != "darwin" {
		if ds, err := meeting.ListDevices(runtime.GOOS, ff); err == nil && runtime.GOOS == "windows" {
			dev = ds[0] // dshow has no "default"
		}
	}
	if out == "" {
		out = "recordings"
	}
	dir := filepath.Join(out, recordFolderName(time.Now(), title))
	rec := meeting.NewRecorder(dir, ff, runtime.GOOS, dev, title, lang)
	if t := liveTranscriber(); t != nil && !noLive {
		rec.Transcribe = func(wav string) ([]byte, error) { return t(wav, lang) }
	}
	cwd, _ := os.Getwd()
	cfg := config.Load("", filepath.Join(cwd, "si.conf"))
	sess, err := tui.Record(rec, cwd, tui.RecordOptions{Theme: cfg.Theme, Play: recordPlay(ff)})
	if err != nil {
		fmt.Fprintf(stderr, "si record: %v\n", err)
		return exitProblems
	}
	if sess.Parts == 0 {
		os.Remove(dir)
		fmt.Fprintln(stdout, "Nothing recorded.")
		return exitOK
	}
	fmt.Fprintf(stdout, "Recorded %s in %d part(s): %s\n", meeting.Clock(sess.Seconds), sess.Parts, dir)
	if hasTypedNotes(sess) {
		if err := os.WriteFile(filepath.Join(dir, "notes.md"), []byte(meeting.NotesPage(sess)), 0600); err == nil {
			fmt.Fprintf(stdout, "Notes: %s\n", filepath.Join(dir, "notes.md"))
		}
	}
	if !notes {
		fmt.Fprintf(stdout, "Next: si meeting transcribe %s   (or si record --notes next time)\n", dir)
		return exitOK
	}
	if err := recordNotes(dir, sess, agent, lang, stdout); err != nil {
		fmt.Fprintf(stderr, "si record: %v\nThe audio is safe in %s; try si meeting transcribe %s\n", err, dir, dir)
		return exitProblems
	}
	return exitOK
}

// recordNotes transcribes the recording and writes its transcript page.
func recordNotes(dir string, sess meeting.Session, agent, lang string, stdout io.Writer) error {
	fmt.Fprintln(stdout, "Transcribing locally…")
	tdir := filepath.Join(dir, "transcript")
	if err := meetingTranscribe(dir, tdir, "auto", "", lang); err != nil {
		return err
	}
	t, err := meetingLoadTranscript(tdir)
	if err != nil {
		return err
	}
	var d *meeting.Draft
	if agent != "" {
		fmt.Fprintln(stdout, "Drafting the summary…")
		dr, err := meetingDraft(tdir, agent, t)
		if err != nil {
			fmt.Fprintf(stdout, "The AI draft failed (%v); the page has empty sections to fill in.\n", err)
		} else {
			d = &dr
		}
	}
	audio, err := recordAudio(dir)
	if err != nil {
		return err
	}
	page := filepath.Join(dir, "transcript.md")
	if err := os.WriteFile(page, []byte(meeting.TranscriptPage(sess, &t, d, audio)), 0600); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Transcript page: %s\nSee it: si play %s\n", page, page)
	return nil
}

// recordAudio is the one file the transcript page plays: the only part, or
// the parts joined (stream copy) into recording-all.ogg.
func recordAudio(dir string) (string, error) {
	parts := meeting.Parts(dir)
	if len(parts) == 0 {
		return "", errors.New("no recording parts")
	}
	if len(parts) == 1 {
		return parts[0], nil
	}
	list := filepath.Join(dir, ".parts.txt")
	var b strings.Builder
	for _, p := range parts {
		fmt.Fprintf(&b, "file '%s'\n", strings.ReplaceAll(p, "'", `'\''`))
	}
	if err := os.WriteFile(list, []byte(b.String()), 0600); err != nil {
		return "", err
	}
	defer os.Remove(list)
	ff, _ := exec.LookPath("ffmpeg")
	if out, err := exec.Command(ff, "-nostdin", "-hide_banner", "-loglevel", "error", "-y", "-f", "concat", "-safe", "0",
		"-i", list, "-c", "copy", filepath.Join(dir, "recording-all.ogg")).CombinedOutput(); err != nil {
		return "", fmt.Errorf("joining parts: %v: %s", err, out)
	}
	return "recording-all.ogg", nil
}

// recordPlay plays a file through the player si voice uses (as WAV, which
// every one of them reads).
func recordPlay(ff string) func(string) (func(), <-chan struct{}, error) {
	return func(file string) (func(), <-chan struct{}, error) {
		tmp, err := os.MkdirTemp("", "si-play-*")
		if err != nil {
			return nil, nil, err
		}
		wav := filepath.Join(tmp, "play.wav")
		if out, err := exec.Command(ff, "-nostdin", "-hide_banner", "-loglevel", "error", "-y", "-i", file, wav).CombinedOutput(); err != nil {
			os.RemoveAll(tmp)
			return nil, nil, fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
		}
		argv := playerFor(runtime.GOOS, wav, lookPlayer)
		if argv == nil {
			os.RemoveAll(tmp)
			return nil, nil, errors.New("no audio player found")
		}
		c := exec.Command(argv[0], argv[1:]...)
		if err := c.Start(); err != nil {
			os.RemoveAll(tmp)
			return nil, nil, err
		}
		done := make(chan struct{})
		go func() { c.Wait(); os.RemoveAll(tmp); close(done) }()
		return func() { c.Process.Kill() }, done, nil
	}
}

var recordSlugRE = regexp.MustCompile(`[^a-z0-9]+`)

// recordFolderName is 2026-12-20-101500-weekly-sync (a random tag without a
// title), the name si meeting list recognises.
func recordFolderName(t time.Time, title string) string {
	slug := strings.Trim(recordSlugRE.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if len(slug) > 40 {
		slug = strings.Trim(slug[:40], "-")
	}
	if slug == "" {
		b := make([]byte, 4)
		rand.Read(b)
		slug = hex.EncodeToString(b)
	}
	return t.Format("2006-01-02-150405") + "-" + slug
}

func hasTypedNotes(s meeting.Session) bool {
	for _, m := range s.Marks {
		if m.Note != "" {
			return true
		}
	}
	return false
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// liveTranscriber is the local engine for live transcripts (si record, the
// Studio's Record dialog), or nil when none is installed.
func liveTranscriber() func(wav, lang string) ([]byte, error) {
	engine, model, err := meetingEngine("auto", "")
	if err != nil {
		return nil
	}
	return func(wav, lang string) ([]byte, error) {
		tmp, err := os.MkdirTemp("", "si-live-*")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(tmp)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		return meetingRunTranscriber(ctx, wav, tmp, engine, model, lang)
	}
}
