package webdemo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/tools"
)

// voice: clone:<name> speaks with Chatterbox in the voice of
// ~/.si/voices/<name>.wav (made by si voice clone). Each line's language is
// guessed from its words (Spanish or English); clone:<name>@<lang> fixes it
// (any of CloneLangs). A recording for one language, <name>.<lang>.wav (si
// voice clone --lang), is used for that language's lines; else <name>.wav.

// CloneLangs are the languages Chatterbox Multilingual speaks.
var CloneLangs = strings.Fields("ar da de el en es fi fr he hi it ja ko ms nl no pl pt ru sv sw tr zh")

// cloneVoice splits clone:<name>[@lang] into the voice file and the fixed
// language ("" = guess per line).
func cloneVoice(name string) (wav, lang string) {
	n, l, _ := strings.Cut(name, "@")
	return filepath.Join(tools.VoicesDir(), n+".wav"), strings.ToLower(l)
}

var (
	esMarks = regexp.MustCompile(`[ñáéíóú¿¡]`)
	wordRE  = regexp.MustCompile(`\pL+`)
	esWords = map[string]bool{"el": true, "la": true, "los": true, "las": true, "de": true, "del": true, "que": true, "y": true, "en": true,
		"un": true, "una": true, "es": true, "por": true, "para": true, "con": true, "no": true, "se": true, "lo": true, "su": true,
		"al": true, "como": true, "pero": true, "más": true, "este": true, "esta": true, "cuando": true, "muy": true, "si": true}
	enWords = map[string]bool{"the": true, "and": true, "of": true, "to": true, "is": true, "it": true, "that": true, "with": true,
		"for": true, "you": true, "this": true, "are": true, "on": true, "be": true, "we": true, "an": true, "in": true,
		"what": true, "when": true, "your": true, "can": true, "have": true, "from": true, "by": true, "or": true}
)

// guessLang is "es" or "en" for a line: Spanish letters, else the side
// with more of its common words (ties are English).
func guessLang(text string) string {
	if esMarks.MatchString(strings.ToLower(text)) {
		return "es"
	}
	es, en := 0, 0
	for _, w := range wordRE.FindAllString(strings.ToLower(text), -1) {
		if esWords[w] {
			es++
		}
		if enWords[w] {
			en++
		}
	}
	if es > en {
		return "es"
	}
	return "en"
}

// cloneReady says why clone:<name> cannot speak here ("" when it can).
func cloneReady(name string) string {
	if tools.Find("chatterbox") == "" {
		return tools.Need("chatterbox", "voice: clone")
	}
	if strings.TrimSpace(name) == "" { // the engine itself (si voice list): ready
		return ""
	}
	wav, lang := cloneVoice(name)
	if _, err := os.Stat(wav); err != nil {
		return fmt.Sprintf("voice: clone:%s needs %s: si voice clone %s <recording>", name, wav, strings.SplitN(name, "@", 2)[0])
	}
	if lang != "" && !contains(CloneLangs, lang) {
		return fmt.Sprintf("voice: clone:%s: no language %q (one of %s)", name, lang, strings.Join(CloneLangs, " "))
	}
	return ""
}

// cloneStyle reads voice-style: for clone: "temperature=0.6 seed=7
// exaggeration=0.5 cfg=0.5" (any of them, spaces or commas between). Each
// take is random: the seed (default 1) makes a line come out the same every
// time, another seed is another take; a lower temperature is a steadier voice.
func cloneStyle(style string) (map[string]float64, error) {
	set := map[string]float64{"seed": 1, "temperature": 0.8, "exaggeration": 0.5, "cfg": 0.5}
	for _, kv := range strings.FieldsFunc(style, func(r rune) bool { return r == ' ' || r == ',' || r == ';' }) {
		k, v, ok := strings.Cut(kv, "=")
		if !ok { // words are another engine's tone (openai: calm, friendly)
			continue
		}
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if _, known := set[strings.TrimSpace(k)]; !known || err != nil {
			return nil, fmt.Errorf("voice-style for clone: %q is not key=number with key seed, temperature, exaggeration or cfg", kv)
		}
		set[strings.TrimSpace(k)] = f
	}
	return set, nil
}

// clonePy voices a JSON list of {text, lang, out} in one process (the model
// loads once). Chatterbox takes about 40 s of speech at a time, so a long
// line is said in sentence groups joined by a short pause.
const clonePy = `import json, os, re, sys
import torch, torchaudio
from chatterbox.mtl_tts import ChatterboxMultilingualTTS
jobs = json.load(sys.stdin)
dev = "mps" if torch.backends.mps.is_available() else ("cuda" if torch.cuda.is_available() else "cpu")
try:
    m = ChatterboxMultilingualTTS.from_pretrained(device=dev)
except Exception:
    m = ChatterboxMultilingualTTS.from_pretrained(device="cpu")
def parts(t):
    out, cur = [], ""
    for s in re.split(r"(?<=[.!?;:])\s+", t.strip()):
        if cur and len(cur) + len(s) > 220:
            out.append(cur); cur = s
        else:
            cur = (cur + " " + s).strip()
    return out + ([cur] if cur else [])
for i, j in enumerate(jobs):
    s = j["set"]
    torch.manual_seed(int(s["seed"]))
    gap = torch.zeros(1, int(m.sr * 0.18))
    wavs = []
    for p in parts(j["text"]):
        wavs += [m.generate(p, language_id=j["lang"], audio_prompt_path=j["ref"], temperature=s["temperature"], exaggeration=s["exaggeration"], cfg_weight=s["cfg"]).cpu(), gap]
    torchaudio.save(j["out"], torch.cat(wavs[:-1], dim=1), m.sr)
    print("  voice %d/%d (clone, %s)" % (i + 1, len(jobs), j["lang"]), flush=True)
`

// cloneRef is the recording for lang: <name>.<lang>.wav when there is one.
func cloneRef(wav, lang string) string {
	if p := strings.TrimSuffix(wav, ".wav") + "." + lang + ".wav"; fileThere(p) {
		return p
	}
	return wav
}

func fileThere(p string) bool { st, err := os.Stat(p); return err == nil && !st.IsDir() }

func clone(v Voice, texts, raw []string, tmp string) error {
	if strings.TrimSpace(v.Name) == "" {
		return fmt.Errorf("voice: clone needs a name: voice: clone:<name>, after si voice clone <name> <recording>")
	}
	if why := cloneReady(v.Name); why != "" {
		return fmt.Errorf("%s", why)
	}
	wav, lang := cloneVoice(v.Name)
	set, err := cloneStyle(v.Style)
	if err != nil {
		return err
	}
	py := filepath.Join(tmp, "si-clone.py")
	if err := os.WriteFile(py, []byte(clonePy), 0o644); err != nil {
		return err
	}
	type job struct {
		Text string             `json:"text"`
		Lang string             `json:"lang"`
		Ref  string             `json:"ref"`
		Set  map[string]float64 `json:"set"`
		Out  string             `json:"out"`
	}
	var jobs []job
	for i, t := range texts {
		raw[i] += ".wav"
		l := lang
		if l == "" {
			l = guessLang(t)
		}
		jobs = append(jobs, job{t, l, cloneRef(wav, l), set, raw[i]})
	}
	in, _ := json.Marshal(jobs)
	c := exec.Command(tools.ChatterboxPython(), py)
	c.Env = append(os.Environ(), "HF_HOME="+filepath.Join(tools.ChatterboxDir(), "hf"), "PYTORCH_ENABLE_MPS_FALLBACK=1", "TOKENIZERS_PARALLELISM=false")
	c.Stdin = bytes.NewReader(in)
	if out, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("voice: clone: %v %s", err, tail(string(out), 600))
	}
	return nil
}

// tail is the last n bytes of a program's output (a Python traceback ends
// with the line that matters).
func tail(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return "…" + s[len(s)-n:]
	}
	return s
}
