package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/meeting"
)

type meetingTranscription struct {
	Source   string `json:"source"`
	Engine   string `json:"engine"`
	Model    string `json:"model"`
	Language string `json:"language,omitempty"`
}

func meetingTranscribeCLI(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("meeting transcribe", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var folder, engine, model, language string
	fs.StringVar(&folder, "o", "", "meeting folder")
	fs.StringVar(&engine, "engine", "auto", "local transcription engine")
	fs.StringVar(&model, "model", "", "cached MLX model or local whisper.cpp model file")
	fs.StringVar(&language, "language", "", "language code (default: detect)")
	file, flags, err := meetingTranscribePositional(args)
	if err != nil {
		return err
	}
	if err = fs.Parse(flags); err != nil {
		return err
	}
	if len(fs.Args()) != 0 {
		return errors.New("unexpected argument")
	}
	if folder == "" {
		folder = strings.TrimSuffix(file, filepath.Ext(file)) + "-meeting"
		if st, err := os.Stat(file); err == nil && st.IsDir() {
			folder = filepath.Join(file, "transcript")
		}
	}
	if err = meetingTranscribe(file, folder, engine, model, language); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Transcribed %s into %s\nSpeakers are unknown unless the transcript labels them. Review transcript.md, then run: si meeting draft %s --ai 'your-agent-command'\n", file, folder, folder)
	return nil
}

func meetingTranscribePositional(args []string) (string, []string, error) {
	valueFlags := map[string]bool{"-o": true, "--engine": true, "--model": true, "--language": true}
	var file string
	var flags []string
	for i := 0; i < len(args); i++ {
		v := args[i]
		if valueFlags[v] {
			if i+1 >= len(args) {
				return "", nil, fmt.Errorf("%s needs a value", v)
			}
			flags = append(flags, v, args[i+1])
			i++
			continue
		}
		if strings.HasPrefix(v, "-") {
			flags = append(flags, v)
			continue
		}
		if file != "" {
			return "", nil, errors.New("expected one audio or video file")
		}
		file = v
	}
	if file == "" {
		return "", nil, errors.New("expected an audio or video file")
	}
	return file, flags, nil
}

func meetingTranscribe(file, folder, engine, model, language string) error {
	info, err := os.Stat(file)
	if err != nil {
		return err
	}
	var parts []string
	if info.IsDir() {
		for _, p := range meeting.Parts(file) {
			parts = append(parts, filepath.Join(file, p))
		}
		if len(parts) == 0 {
			return fmt.Errorf("%s has no recording parts", file)
		}
	} else if !info.Mode().IsRegular() {
		return errors.New("source must be a regular audio or video file or a recording folder")
	}
	if _, err = os.Stat(folder); err == nil {
		return fmt.Errorf("%s already exists", folder)
	} else if !os.IsNotExist(err) {
		return err
	}
	engine, model, err = meetingEngine(engine, model)
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "si-meeting-transcribe-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()
	source, keep := file, file
	if parts != nil {
		// A recording folder: the parts stay where they are (no copy), joined
		// in order into one file when there are several.
		source, keep = parts[0], ""
		if len(parts) > 1 {
			if source, err = meetingJoin(ctx, parts, tmp); err != nil {
				return err
			}
		}
	}
	vtt, err := meetingRunTranscriber(ctx, source, tmp, engine, model, language)
	if err != nil {
		return err
	}
	return meetingSaveTranscription(keep, filepath.Base(file), folder, engine, model, language, vtt)
}

// meetingSaveTranscription writes the meeting folder; keep is the source file
// to put in it ("" for a recording folder, whose parts stay put).
func meetingSaveTranscription(keep, name, folder, engine, model, language string, vtt []byte) error {
	t, err := meeting.Parse("transcript.vtt", vtt)
	if err != nil {
		return fmt.Errorf("transcriber output: %w", err)
	}
	if err = os.Mkdir(folder, 0700); err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			os.RemoveAll(folder)
		}
	}()
	if keep != "" {
		if err = meetingCopyNew(keep, filepath.Join(folder, filepath.Base(keep))); err != nil {
			return err
		}
	}
	if err = meetingWriteNew(filepath.Join(folder, "transcript.vtt"), vtt); err != nil {
		return err
	}
	normalized, _ := json.MarshalIndent(t, "", "  ")
	if err = meetingWriteNew(filepath.Join(folder, "transcript.json"), append(normalized, '\n')); err != nil {
		return err
	}
	if err = meetingWriteNew(filepath.Join(folder, "transcript.md"), []byte(t.Markdown())); err != nil {
		return err
	}
	meta, _ := json.MarshalIndent(meetingTranscription{Source: name, Engine: engine, Model: model, Language: language}, "", "  ")
	if err = meetingWriteNew(filepath.Join(folder, "transcription.json"), append(meta, '\n')); err != nil {
		return err
	}
	ok = true
	return nil
}

func meetingEngine(engine, model string) (string, string, error) {
	if engine == "auto" {
		if runtime.GOOS == "darwin" {
			if _, err := exec.LookPath("mlx_whisper"); err == nil {
				engine = "mlx-whisper"
			}
		}
		if engine == "auto" {
			if _, err := exec.LookPath("whisper-cli"); err == nil {
				engine = "whisper-cpp"
			}
		}
		if engine == "auto" {
			return "", "", errors.New("no local transcriber found: install mlx_whisper (Mac) or whisper-cli, or select --engine")
		}
	}
	switch engine {
	case "mlx-whisper":
		if runtime.GOOS != "darwin" {
			return "", "", errors.New("mlx-whisper requires macOS; use whisper-cpp on this platform")
		}
		if _, err := exec.LookPath("mlx_whisper"); err != nil {
			return "", "", errors.New("mlx_whisper not found on PATH")
		}
		if model == "" {
			model = meetingDefaultMLXModel()
		}
	case "whisper-cpp":
		if _, err := exec.LookPath("whisper-cli"); err != nil {
			return "", "", errors.New("whisper-cli not found on PATH")
		}
		if model == "" {
			model = os.Getenv("SI_WHISPER_MODEL")
		}
		if model == "" {
			return "", "", errors.New("whisper-cpp needs --model /path/to/local/ggml-model.bin (or SI_WHISPER_MODEL)")
		}
		st, err := os.Stat(model)
		if err != nil || !st.Mode().IsRegular() {
			return "", "", fmt.Errorf("whisper.cpp model is not a local file: %s", model)
		}
	default:
		return "", "", fmt.Errorf("unknown transcription engine %q", engine)
	}
	return engine, model, nil
}

func meetingRunTranscriber(ctx context.Context, file, tmp, engine, model, language string) ([]byte, error) {
	var argv []string
	var output string
	var env []string
	switch engine {
	case "mlx-whisper":
		argv = []string{"mlx_whisper", file, "--model", model, "--output-format", "vtt", "--output-dir", tmp, "--output-name", "transcript", "--verbose", "False",
			// Without these, long meetings fall into Whisper's repetition loop
			// ("uh uh uh ..." for the rest of the file): a 51 min real meeting
			// went from 11% to 86% of a reference transcript's words.
			"--condition-on-previous-text", "False", "--word-timestamps", "True", "--hallucination-silence-threshold", "2"}
		if language != "" {
			argv = append(argv, "--language", language)
		}
		output = filepath.Join(tmp, "transcript.vtt")
		env = append(os.Environ(), "HF_HUB_OFFLINE=1")
	case "whisper-cpp":
		ff, err := exec.LookPath("ffmpeg")
		if err != nil {
			return nil, errors.New("whisper-cpp needs ffmpeg to convert audio to 16 kHz WAV")
		}
		wav := filepath.Join(tmp, "source.wav")
		if err = meetingExec(ctx, nil, ff, "-nostdin", "-hide_banner", "-loglevel", "error", "-i", file, "-vn", "-ac", "1", "-ar", "16000", "-c:a", "pcm_s16le", wav); err != nil {
			return nil, fmt.Errorf("audio conversion: %w", err)
		}
		prefix := filepath.Join(tmp, "transcript")
		argv = []string{"whisper-cli", "-m", model, "-f", wav, "-ovtt", "-of", prefix, "-np", "-mc", "0"}
		if language != "" {
			argv = append(argv, "-l", language)
		}
		output = prefix + ".vtt"
	default:
		return nil, fmt.Errorf("unknown transcription engine %q", engine)
	}
	if err := meetingExec(ctx, env, argv[0], argv[1:]...); err != nil {
		return nil, err
	}
	return os.ReadFile(output)
}

func meetingExec(ctx context.Context, env []string, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	if env != nil {
		cmd.Env = env
	}
	var out strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		msg := out.String()
		if len(msg) > 2000 {
			msg = msg[len(msg)-2000:]
		}
		return fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(msg))
	}
	return nil
}

// meetingJoin joins a recording's parts, in order, into one 16 kHz mono WAV
// (parts are separate WebM/MP4 files, which cannot simply be concatenated).
func meetingJoin(ctx context.Context, parts []string, tmp string) (string, error) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		return "", errors.New("joining recording parts needs ffmpeg")
	}
	args := []string{"-nostdin", "-hide_banner", "-loglevel", "error"}
	for _, p := range parts {
		args = append(args, "-i", p)
	}
	var in strings.Builder
	for i := range parts {
		fmt.Fprintf(&in, "[%d:a]", i)
	}
	out := filepath.Join(tmp, "joined.wav")
	args = append(args, "-filter_complex", in.String()+"concat=n="+strconv.Itoa(len(parts))+":v=0:a=1", "-ac", "1", "-ar", "16000", "-c:a", "pcm_s16le", out)
	if err := meetingExec(ctx, nil, ff, args...); err != nil {
		return "", fmt.Errorf("joining parts: %w", err)
	}
	return out, nil
}

// meetingDefaultMLXModel is large-v3-turbo when it is in the Hugging Face
// cache (transcription runs offline and never downloads), else tiny.
func meetingDefaultMLXModel() string {
	const large, tiny = "mlx-community/whisper-large-v3-turbo", "mlx-community/whisper-tiny"
	hub := os.Getenv("HF_HUB_CACHE")
	if hub == "" {
		if home := os.Getenv("HF_HOME"); home != "" {
			hub = filepath.Join(home, "hub")
		} else if h, err := os.UserHomeDir(); err == nil {
			hub = filepath.Join(h, ".cache", "huggingface", "hub")
		}
	}
	if _, err := os.Stat(filepath.Join(hub, "models--"+strings.ReplaceAll(large, "/", "--"))); err == nil {
		return large
	}
	fmt.Fprintf(os.Stderr, "si meeting: %s is not cached; using %s, which is much less accurate\n", large, tiny)
	return tiny
}

// meetingCopyNew hard-links a private (0600) source to target when it can (a
// Studio recording can be hundreds of MB) and copies it otherwise, so the
// meeting folder never holds a file others can read.
func meetingCopyNew(source, target string) error {
	if st, err := os.Stat(source); err == nil && st.Mode().Perm()&0o077 == 0 && os.Link(source, target) == nil {
		return nil
	}
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if _, err = io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(target)
		return err
	}
	if err = out.Close(); err != nil {
		os.Remove(target)
		return err
	}
	return nil
}
