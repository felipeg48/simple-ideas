package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/meeting"
)

func runMeeting(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" {
		fmt.Fprintln(stdout, "Usage: si meeting record [folder] [options]   (si record --help)\n       si meeting list [folder]\n       si meeting import <file.txt|srt|vtt> [-o folder]\n       si meeting transcribe <audio|video|recording folder> [-o folder] [--engine auto|mlx-whisper|whisper-cpp] [--model MODEL] [--language CODE]\n       si meeting speaker <folder> <segment-id> <name|unknown>\n       si meeting draft <folder> [--ai 'command' | --ai openai:MODEL]\n       si meeting review <folder>\n       si meeting approve <folder>\n\nlist shows Studio recordings (default ./meetings, or the si --web --recordings folder); a recording folder is transcribed with its parts joined in order. Import and transcription stay local. MLX uses a cached model; whisper.cpp needs a local --model file. Speaker attribution is manual. --ai sends the transcript prompt to a named command, or to OpenAI when set to openai:MODEL (key from si voice login openai or OPENAI_API_KEY). Review and edit draft.json before approve.")
		return exitOK
	}
	var err error
	switch args[0] {
	case "list":
		if len(args) > 2 {
			err = errors.New("expected at most one folder")
			break
		}
		root := "meetings"
		if len(args) == 2 {
			root = args[1]
		}
		err = meetingList(root, stdout)
	case "transcribe":
		err = meetingTranscribeCLI(args[1:], stdout, stderr)
	case "speaker":
		if len(args) < 4 {
			err = errors.New("expected meeting folder, segment ID and speaker name")
			break
		}
		name := strings.Join(args[3:], " ")
		if name == "unknown" {
			name = ""
		}
		err = meetingSetSpeaker(args[1], args[2], name)
		if err == nil {
			fmt.Fprintf(stdout, "Updated %s in %s\n", args[2], args[1])
		}
	case "import":
		var folder string
		fs := flag.NewFlagSet("meeting import", flag.ContinueOnError)
		fs.SetOutput(stderr)
		fs.StringVar(&folder, "o", "", "meeting folder")
		file, rest, e := meetingPositional(args[1:], "-o")
		if e != nil {
			err = e
			break
		}
		if e = fs.Parse(rest); e != nil {
			err = e
			break
		}
		if len(fs.Args()) != 0 {
			err = errors.New("unexpected argument")
			break
		}
		if folder == "" {
			folder = strings.TrimSuffix(file, filepath.Ext(file)) + "-meeting"
		}
		err = meetingImport(file, folder)
		if err == nil {
			fmt.Fprintf(stdout, "Imported %s\nNext: si meeting draft %s --ai 'your-agent-command'\n", folder, folder)
		}
	case "draft":
		var agent string
		fs := flag.NewFlagSet("meeting draft", flag.ContinueOnError)
		fs.SetOutput(stderr)
		fs.StringVar(&agent, "ai", "", "agent command (prompt on stdin, JSON on stdout)")
		folder, rest, e := meetingPositional(args[1:], "--ai")
		if e != nil {
			err = e
			break
		}
		if e = fs.Parse(rest); e != nil {
			err = e
			break
		}
		if len(fs.Args()) != 0 {
			err = errors.New("unexpected argument")
			break
		}
		t, e := meetingLoadTranscript(folder)
		if e != nil {
			err = e
			break
		}
		if agent == "" {
			fmt.Fprint(stdout, meeting.Prompt(t))
			break
		}
		if _, err = meetingDraft(folder, agent, t); err != nil {
			break
		}
		fmt.Fprintf(stdout, "Draft saved in %s. Edit draft.json, then run: si meeting review %s\n", folder, folder)
	case "review", "approve":
		if len(args) != 2 {
			err = errors.New("expected meeting folder")
			break
		}
		folder := args[1]
		t, e := meetingLoadTranscript(folder)
		if e != nil {
			err = e
			break
		}
		data, e := os.ReadFile(filepath.Join(folder, "draft.json"))
		if e != nil {
			err = e
			break
		}
		var d meeting.Draft
		if e = json.Unmarshal(data, &d); e != nil {
			err = e
			break
		}
		if e = d.Validate(t); e != nil {
			err = e
			break
		}
		if args[0] == "review" {
			fmt.Fprint(stdout, meeting.Review(t, d))
			break
		}
		err = meetingApprove(folder, t, d)
		if err == nil {
			fmt.Fprintf(stdout, "Approved into %s. Review the generated files before using the tasks.\n", filepath.Join(folder, "approved"))
		}
	default:
		err = fmt.Errorf("unknown meeting command %q", args[0])
	}
	if err != nil {
		fmt.Fprintf(stderr, "si meeting: %v\n", err)
		return exitProblems
	}
	return exitOK
}

func meetingAgent(agent, prompt string) ([]byte, error) {
	parts := strings.Fields(agent)
	if len(parts) == 0 {
		return nil, errors.New("--ai needs a command")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, parts[0], parts[1:]...)
	cmd.Stdin = strings.NewReader(prompt)
	var output, errorsOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &errorsOut
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("AI command: %w: %s", err, strings.TrimSpace(errorsOut.String()))
	}
	return output.Bytes(), nil
}

// Pull the one positional path out so flags work before or after it.
func meetingPositional(args []string, valueFlag string) (string, []string, error) {
	var path string
	var flags []string
	for i := 0; i < len(args); i++ {
		if args[i] == valueFlag {
			if i+1 >= len(args) {
				return "", nil, fmt.Errorf("%s needs a value", valueFlag)
			}
			flags = append(flags, args[i], args[i+1])
			i++
			continue
		}
		if strings.HasPrefix(args[i], valueFlag+"=") {
			flags = append(flags, args[i])
			continue
		}
		if strings.HasPrefix(args[i], "-") {
			return "", nil, fmt.Errorf("unknown flag %s", args[i])
		}
		if path != "" {
			return "", nil, errors.New("expected one path")
		}
		path = args[i]
	}
	if path == "" {
		return "", nil, errors.New("expected a path")
	}
	return path, flags, nil
}

func meetingImport(file, folder string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	t, err := meeting.Parse(file, data)
	if err != nil {
		return err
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
	name := filepath.Base(file)
	if err = meetingWriteNew(filepath.Join(folder, name), data); err != nil {
		return err
	}
	normalized, _ := json.MarshalIndent(t, "", "  ")
	if err = meetingWriteNew(filepath.Join(folder, "transcript.json"), append(normalized, '\n')); err != nil {
		return err
	}
	if err = meetingWriteNew(filepath.Join(folder, "transcript.md"), []byte(t.Markdown())); err != nil {
		return err
	}
	ok = true
	return nil
}

func meetingLoadTranscript(folder string) (meeting.Transcript, error) {
	data, err := os.ReadFile(filepath.Join(folder, "transcript.json"))
	if err != nil {
		return meeting.Transcript{}, err
	}
	var t meeting.Transcript
	if err = json.Unmarshal(data, &t); err != nil {
		return t, err
	}
	if len(t.Segments) == 0 {
		return t, errors.New("empty transcript")
	}
	return t, nil
}

func meetingWriteNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err != nil {
		f.Close()
		os.Remove(path)
		return err
	}
	if err = f.Close(); err != nil {
		os.Remove(path)
		return err
	}
	return nil
}

func meetingApprove(folder string, t meeting.Transcript, d meeting.Draft) error {
	dir := filepath.Join(folder, "approved")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	outputs := meeting.Outputs(t, d)
	data, _ := json.MarshalIndent(d, "", "  ")
	outputs["approved.json"] = string(append(data, '\n'))
	// Check all destinations before writing any, preserving user edits.
	for name, content := range outputs {
		old, err := os.ReadFile(filepath.Join(dir, name))
		if err == nil && string(old) != content {
			return fmt.Errorf("%s already exists with different content", filepath.Join(dir, name))
		}
		if err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	for name, content := range outputs {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err == nil {
			continue
		}
		if err := meetingWriteNew(path, []byte(content)); err != nil {
			return err
		}
	}
	return nil
}

// meetingUnfence drops one Markdown code fence around the whole AI answer
// (```json ... ```), which agent CLIs often add; anything else stays strict.
func meetingUnfence(b []byte) []byte {
	s := strings.TrimSpace(string(b))
	if !strings.HasPrefix(s, "```") || !strings.HasSuffix(s, "```") {
		return b
	}
	_, body, ok := strings.Cut(s, "\n")
	if !ok {
		return b
	}
	return []byte(strings.TrimSuffix(body, "```"))
}

// meetingList prints the Studio recordings in root, newest first: folder,
// parts, size and the transcript folders made inside each.
func meetingList(root string, stdout io.Writer) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	n := 0
	for i := len(entries) - 1; i >= 0; i-- {
		name := entries[i].Name()
		if !entries[i].IsDir() || !meeting.IsRecordingFolder(name) {
			continue
		}
		dir := filepath.Join(root, name)
		parts := meeting.Parts(dir)
		var size int64
		for _, p := range parts {
			if st, err := os.Stat(filepath.Join(dir, p)); err == nil {
				size += st.Size()
			}
		}
		var transcripts []string
		subs, _ := os.ReadDir(dir)
		for _, s := range subs {
			if _, err := os.Stat(filepath.Join(dir, s.Name(), "transcript.json")); s.IsDir() && err == nil {
				transcripts = append(transcripts, s.Name())
			}
		}
		t := "not transcribed"
		if len(transcripts) > 0 {
			t = "transcripts: " + strings.Join(transcripts, ", ")
		}
		fmt.Fprintf(stdout, "%s  %d part(s), %.1f MB, %s\n", dir, len(parts), float64(size)/(1<<20), t)
		n++
	}
	if n == 0 {
		fmt.Fprintf(stdout, "No recordings in %s\n", root)
	}
	return nil
}

// meetingDraft asks the agent (a command, or openai:MODEL) for the draft of
// a transcript and saves it as draft.json in folder.
func meetingDraft(folder, agent string, t meeting.Transcript) (meeting.Draft, error) {
	var output []byte
	var err error
	if model, ok := strings.CutPrefix(agent, "openai:"); ok {
		output, err = meetingOpenAI(context.Background(), model, meeting.Prompt(t))
	} else {
		output, err = meetingAgent(agent, meeting.Prompt(t))
	}
	if err != nil {
		return meeting.Draft{}, err
	}
	var d meeting.Draft
	dec := json.NewDecoder(bytes.NewReader(meetingUnfence(output)))
	dec.DisallowUnknownFields()
	if err = dec.Decode(&d); err != nil {
		return d, fmt.Errorf("AI output is not draft JSON: %w", err)
	}
	if err = dec.Decode(new(any)); err != io.EOF {
		return d, errors.New("AI output has content after JSON")
	}
	d.Normalize(t)
	if err = d.Validate(t); err != nil {
		return d, err
	}
	data, _ := json.MarshalIndent(d, "", "  ")
	return d, meetingWriteNew(filepath.Join(folder, "draft.json"), append(data, '\n'))
}
