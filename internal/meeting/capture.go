package meeting

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The recorder behind si record: ffmpeg captures the microphone into Opus
// parts (recording.ogg, recording-2.ogg, ...), one per stretch between a
// start or resume and a pause or stop, so a crash keeps every finished part
// and `si meeting list|transcribe` read the folder as they read a Studio
// recording. Marks and typed notes go to marks.json at once.

// Device is one microphone ffmpeg can open.
type Device struct {
	Index int
	Name  string
}

var (
	avfDevice   = regexp.MustCompile(`\]\s+\[(\d+)\]\s+(.+?)(?:\s+\[uid:[^\]]*\])?\s*$`)
	dshowDevice = regexp.MustCompile(`"([^"]+)"\s+\(audio\)`)
	levelLine   = regexp.MustCompile(`RMS_level=(-?[\d.]+|-inf)`)
)

// ParseDevices reads ffmpeg's -list_devices output (avfoundation or dshow)
// and returns the audio inputs; pactl's "list short sources" on Linux.
func ParseDevices(goos, out string) []Device {
	var ds []Device
	switch goos {
	case "darwin":
		audio := false
		for _, l := range strings.Split(out, "\n") {
			if strings.Contains(l, "audio devices:") {
				audio = true
				continue
			}
			if strings.Contains(l, "video devices:") {
				audio = false
			}
			if m := avfDevice.FindStringSubmatch(l); audio && m != nil {
				n, _ := strconv.Atoi(m[1])
				ds = append(ds, Device{n, m[2]})
			}
		}
	case "windows":
		for _, l := range strings.Split(out, "\n") {
			if m := dshowDevice.FindStringSubmatch(l); m != nil {
				ds = append(ds, Device{len(ds), m[1]})
			}
		}
	default:
		for _, l := range strings.Split(out, "\n") {
			if f := strings.Fields(l); len(f) >= 2 && !strings.HasSuffix(f[1], ".monitor") {
				ds = append(ds, Device{len(ds), f[1]})
			}
		}
	}
	return ds
}

// ListDevices asks the system for its microphones.
func ListDevices(goos, ffmpeg string) ([]Device, error) {
	var c *exec.Cmd
	switch goos {
	case "darwin":
		c = exec.Command(ffmpeg, "-hide_banner", "-f", "avfoundation", "-list_devices", "true", "-i", "")
	case "windows":
		c = exec.Command(ffmpeg, "-hide_banner", "-list_devices", "true", "-f", "dshow", "-i", "dummy")
	default:
		pactl, err := exec.LookPath("pactl")
		if err != nil {
			return []Device{{0, "default"}}, nil // ALSA's default input
		}
		c = exec.Command(pactl, "list", "short", "sources")
	}
	out, _ := c.CombinedOutput() // ffmpeg exits 1 after listing
	ds := ParseDevices(goos, string(out))
	if len(ds) == 0 {
		return nil, errors.New("no microphone found")
	}
	return ds, nil
}

// PickDevice resolves --device: "" is the system default, a number an index
// from --devices, anything else a part of a name.
func PickDevice(want string, ds []Device) (Device, error) {
	if want == "" {
		return Device{-1, "default"}, nil
	}
	if n, err := strconv.Atoi(want); err == nil {
		for _, d := range ds {
			if d.Index == n {
				return d, nil
			}
		}
		return Device{}, fmt.Errorf("no microphone %d (si record --devices)", n)
	}
	for _, d := range ds {
		if strings.Contains(strings.ToLower(d.Name), strings.ToLower(want)) {
			return d, nil
		}
	}
	return Device{}, fmt.Errorf("no microphone named %q (si record --devices)", want)
}

// CaptureArgs is ffmpeg's command line for one part: the device, a level
// reading about ten times a second on stderr, Opus at 48 kbit/s (speech),
// stopped cleanly by "q" on stdin.
// chunks, when set, is a pattern for a second output: 20-second 16 kHz WAV
// pieces for the live transcript.
func CaptureArgs(goos string, d Device, out, chunks string) []string {
	in := []string{"-f", "pulse", "-i", d.Name}
	switch goos {
	case "darwin":
		dev := ":default"
		if d.Index >= 0 {
			dev = ":" + strconv.Itoa(d.Index)
		}
		in = []string{"-f", "avfoundation", "-i", dev}
	case "windows":
		in = []string{"-f", "dshow", "-i", "audio=" + d.Name}
	case "lavfi": // tests: a tone instead of a microphone
		in = []string{"-re", "-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000"}
	default:
		if d.Name == "default" {
			if _, err := exec.LookPath("pactl"); err != nil {
				in = []string{"-f", "alsa", "-i", "default"}
			}
		}
	}
	args := append([]string{"-hide_banner", "-nostats", "-loglevel", "info", "-y"}, in...)
	args = append(args, "-vn", "-ac", "1",
		"-af", "asetnsamples=n=4800:p=0,astats=metadata=1:reset=1,ametadata=mode=print:key=lavfi.astats.Overall.RMS_level",
		"-c:a", "libopus", "-b:a", "48k", out)
	if chunks != "" {
		args = append(args, "-vn", "-ac", "1", "-ar", "16000", "-c:a", "pcm_s16le",
			"-f", "segment", "-segment_time", strconv.Itoa(ChunkSeconds), "-reset_timestamps", "1", chunks)
	}
	return args
}

// ChunkSeconds is the length of one live-transcript piece.
const ChunkSeconds = 20

// LiveLine is one line of the live transcript.
type LiveLine struct {
	At   float64
	Text string
}

// PartName is the file of part n (1-based).
func PartName(n int) string {
	if n <= 1 {
		return "recording.ogg"
	}
	return fmt.Sprintf("recording-%d.ogg", n)
}

// Mark is a moment the person marked (Note empty) or typed a note at.
type Mark struct {
	At   float64 `json:"at"` // seconds into the recording, pauses left out
	Note string  `json:"note,omitempty"`
}

// Session is what marks.json and session.json hold beside the parts.
type Session struct {
	Title    string    `json:"title,omitempty"`
	Started  time.Time `json:"started"`
	Device   string    `json:"device"`
	Language string    `json:"language,omitempty"`
	Seconds  float64   `json:"seconds"`
	Parts    int       `json:"parts"`
	Marks    []Mark    `json:"marks,omitempty"`
}

// LoadSession reads a folder's session.json (zero Session when missing).
func LoadSession(dir string) Session {
	var s Session
	if b, err := os.ReadFile(filepath.Join(dir, "session.json")); err == nil {
		json.Unmarshal(b, &s)
	}
	return s
}

// Recorder runs one recording session.
type Recorder struct {
	Dir, FFmpeg, GOOS string
	Device            Device
	// Transcribe, when set, turns a WAV piece into VTT for the live
	// transcript (the same local engine as si meeting transcribe).
	Transcribe func(wav string) ([]byte, error)

	live    []LiveLine
	liveErr string
	queue   chan chunk
	mu      sync.Mutex
	sess    Session
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	done    chan error
	since   time.Time // the running part's start
	before  float64   // seconds in finished parts
	level   float64   // dB, -90 when silent or paused
	lastErr string
}

// NewRecorder makes the folder's session; Start begins part 1.
func NewRecorder(dir, ffmpeg, goos string, d Device, title, lang string) *Recorder {
	return &Recorder{Dir: dir, FFmpeg: ffmpeg, GOOS: goos, Device: d, level: -90,
		sess: Session{Title: title, Started: time.Now(), Device: d.Name, Language: lang}}
}

// Recording reports whether a part is running.
func (r *Recorder) Recording() bool { r.mu.Lock(); defer r.mu.Unlock(); return r.cmd != nil }

// Elapsed is the recorded time so far, pauses left out.
func (r *Recorder) Elapsed() time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.before
	if r.cmd != nil {
		s += time.Since(r.since).Seconds()
	}
	return time.Duration(s * float64(time.Second))
}

// Level is the last loudness reading in dB (-90 to 0).
func (r *Recorder) Level() float64 { r.mu.Lock(); defer r.mu.Unlock(); return r.level }

// Err is the last ffmpeg error line, if a part ended on its own.
func (r *Recorder) Err() string { r.mu.Lock(); defer r.mu.Unlock(); return r.lastErr }

// Session is a copy of the session so far.
func (r *Recorder) Session() Session {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.sess
	s.Marks = append([]Mark(nil), s.Marks...)
	return s
}

// Start begins the next part (start and resume).
func (r *Recorder) Start() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cmd != nil {
		return nil
	}
	if err := os.MkdirAll(r.Dir, 0700); err != nil {
		return err
	}
	r.sess.Parts++
	out := filepath.Join(r.Dir, PartName(r.sess.Parts))
	chunks := ""
	if r.Transcribe != nil {
		if r.queue == nil {
			r.queue = make(chan chunk, 512)
			go r.transcribeLoop()
		}
		dir := filepath.Join(os.TempDir(), fmt.Sprintf("si-record-%d", os.Getpid()))
		os.MkdirAll(dir, 0700)
		chunks = filepath.Join(dir, fmt.Sprintf("p%d-%%04d.wav", r.sess.Parts))
		go r.watchChunks(chunks, r.sess.Parts, r.before)
	}
	c := exec.Command(r.FFmpeg, CaptureArgs(r.GOOS, r.Device, out, chunks)...)
	in, err := c.StdinPipe()
	if err != nil {
		return err
	}
	errs, err := c.StderrPipe()
	if err != nil {
		return err
	}
	if err = c.Start(); err != nil {
		r.sess.Parts--
		return err
	}
	r.cmd, r.stdin, r.since, r.lastErr = c, in, time.Now(), ""
	r.done = make(chan error, 1)
	go r.read(errs, c, r.done)
	r.saveLocked()
	return nil
}

func (r *Recorder) read(errs io.Reader, c *exec.Cmd, done chan error) {
	sc := bufio.NewScanner(errs)
	last := ""
	for sc.Scan() {
		l := sc.Text()
		if m := levelLine.FindStringSubmatch(l); m != nil {
			v, err := strconv.ParseFloat(m[1], 64)
			if err != nil || v < -90 {
				v = -90
			}
			r.mu.Lock()
			r.level = v
			r.mu.Unlock()
			continue
		}
		if t := strings.TrimSpace(l); t != "" && !strings.HasPrefix(t, "[Parsed_") && !strings.HasPrefix(t, "frame:") {
			last = t
		}
	}
	err := c.Wait()
	r.mu.Lock()
	if r.cmd == c { // ended on its own (device gone, permission refused)
		r.before += time.Since(r.since).Seconds()
		r.cmd, r.level = nil, -90
		if err != nil {
			r.lastErr = last
		}
		r.saveLocked()
	}
	r.mu.Unlock()
	done <- err
}

// Pause ends the running part cleanly; Start resumes with a new one.
func (r *Recorder) Pause() error {
	r.mu.Lock()
	c, in, done := r.cmd, r.stdin, r.done
	if c == nil {
		r.mu.Unlock()
		return nil
	}
	r.before += time.Since(r.since).Seconds()
	r.cmd, r.level = nil, -90
	r.saveLocked()
	r.mu.Unlock()
	io.WriteString(in, "q")
	in.Close()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		c.Process.Kill()
		<-done
	}
	return nil
}

// Stop ends the session: the part stops and session.json is final.
func (r *Recorder) Stop() error { return r.Pause() }

// MarkAt records a moment (seconds into the recording), with an optional note.
func (r *Recorder) MarkAt(at float64, note string) Mark {
	r.mu.Lock()
	defer r.mu.Unlock()
	m := Mark{At: float64(int(at*10)) / 10, Note: strings.TrimSpace(note)}
	r.sess.Marks = append(r.sess.Marks, m)
	r.saveLocked()
	return m
}

func (r *Recorder) saveLocked() {
	r.sess.Seconds = float64(int(r.before*10)) / 10
	b, _ := json.MarshalIndent(r.sess, "", "  ")
	tmp := filepath.Join(r.Dir, ".session.json.tmp")
	if os.WriteFile(tmp, append(b, '\n'), 0600) == nil {
		os.Rename(tmp, filepath.Join(r.Dir, "session.json"))
	}
}

// Clock formats seconds as M:SS or H:MM:SS.
func Clock(sec float64) string {
	s := int(sec)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

type chunk struct {
	file string
	at   float64 // where it starts in the recording
}

// watchChunks hands each finished live piece of one part to the transcriber:
// a piece is finished when the next one exists or the part has ended.
func (r *Recorder) watchChunks(pattern string, part int, offset float64) {
	ended := false
	for i := 0; ; {
		r.mu.Lock()
		running := r.cmd != nil && r.sess.Parts == part
		r.mu.Unlock()
		if !running && !ended {
			ended = true
			time.Sleep(1500 * time.Millisecond) // ffmpeg writes the last piece on "q"
		}
		cur, next := fmt.Sprintf(pattern, i), fmt.Sprintf(pattern, i+1)
		_, errNext := os.Stat(next)
		if errNext == nil || !running {
			if st, err := os.Stat(cur); err == nil && st.Size() > 44 {
				r.queue <- chunk{cur, offset + float64(i*ChunkSeconds)}
			} else if !running {
				return
			}
			i++
			if !running && errNext != nil {
				return
			}
			continue
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func (r *Recorder) transcribeLoop() {
	for c := range r.queue {
		vtt, err := r.Transcribe(c.file)
		os.Remove(c.file)
		if err != nil {
			r.mu.Lock()
			r.liveErr = err.Error()
			r.mu.Unlock()
			continue
		}
		t, err := Parse("live.vtt", vtt)
		if err != nil {
			continue
		}
		var add []LiveLine
		for _, s := range t.Segments {
			sec, _ := seconds(s.Start)
			if txt := oneLine(s.Text); txt != "" {
				add = append(add, LiveLine{c.at + sec, txt})
			}
		}
		r.mu.Lock()
		r.live = append(r.live, add...)
		r.mu.Unlock()
		if f, err := os.OpenFile(filepath.Join(r.Dir, "live.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600); err == nil {
			for _, l := range add {
				fmt.Fprintf(f, "[%s] %s\n", Clock(l.At), l.Text)
			}
			f.Close()
		}
	}
}

// Live is the live transcript so far and the last transcriber error.
func (r *Recorder) Live() ([]LiveLine, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]LiveLine(nil), r.live...), r.liveErr
}
