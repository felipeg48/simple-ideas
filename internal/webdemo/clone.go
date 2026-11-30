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

// A line in one language often carries terms in another: "Esto es lo que te
// da statement timeout". Said with the line's language they come out wrong, so
// they are said in their own language and spliced in: [en: a term] anywhere
// (best through pronounce:, so the teleprompter never shows it), and in a line
// that is not English, the English terms si knows (EnglishTerms) and any
// snake_case or camelCase word.

// EnglishTerms are English words and phrases a Spanish (or other) talk about
// software keeps in English. Words Spanish shares (error, local, total, plan,
// control) are not here: they are said as Spanish.
var EnglishTerms = strings.Split("statement timeout|idle in transaction|pull request|load balancer|health check|rate limit|round trip|primary key|foreign key|query plan|"+
	"timeout|timeouts|statement|query|queries|cluster|clusters|deploy|deployment|pipeline|backend|frontend|cache|script|scripts|commit|push|pull|merge|"+
	"branch|feature|features|bug|bugs|release|rollback|dashboard|log|logs|container|containers|workload|workloads|throughput|retry|retries|failover|"+
	"sharding|shard|shards|lock|locks|deadlock|idle|transaction|transactions|session|sessions|timestamp|replica|replicas|leader|follower|range|ranges|"+
	"node|nodes|server|servers|client|clients|database|schema|table|tables|row|rows|column|columns|key|keys|value|store|storage|scheduler|worker|workers|"+
	"job|jobs|benchmark|stack|framework|endpoint|endpoints|software|hardware|data|test|tests|run|lease|leases|raft|gateway|proxy|driver|drivers", "|")

var (
	markRE  = regexp.MustCompile(`\[([a-z]{2}):\s*([^\]]+)\]`)
	termsRE = func() *regexp.Regexp {
		var alt []string
		for _, t := range EnglishTerms {
			alt = append(alt, strings.ReplaceAll(regexp.QuoteMeta(t), " ", `\s+`))
		}
		// a code-like word (snake_case, camelCase) or a known term, whole words
		terms := `(?i:` + strings.Join(alt, "|") + `)`
		return regexp.MustCompile(`(^|[^\pL\pN_])((?:[A-Za-z]+_[A-Za-z0-9_]+|[a-z]+[A-Z][A-Za-z]+|` + terms + `)(?:\s+` + terms + `)*)($|[^\pL\pN_])`)
	}()
	camelRE = regexp.MustCompile(`([a-z])([A-Z])`)
)

// seg is a run of a line said in one language.
type seg struct {
	Lang string `json:"lang"`
	Text string `json:"text"`
}

// cloneSegs splits a line said in lang into runs by language: [xx: …]
// marks, and English terms in a line that is not English. Neighbours in one
// language join.
func cloneSegs(text, lang string) []seg {
	var out []seg
	add := func(l, t string) {
		if strings.TrimSpace(t) == "" {
			return
		}
		if n := len(out); n > 0 && out[n-1].Lang == l {
			out[n-1].Text += " " + strings.TrimSpace(t)
			return
		}
		out = append(out, seg{l, strings.TrimSpace(t)})
	}
	plain := func(t string) {
		if lang == "en" {
			add(lang, t)
			return
		}
		for {
			m := termsRE.FindStringSubmatchIndex(t)
			if m == nil {
				add(lang, t)
				return
			}
			add(lang, t[:m[4]])
			term := camelRE.ReplaceAllString(strings.ReplaceAll(t[m[4]:m[5]], "_", " "), "$1 $2")
			add("en", term)
			t = t[m[5]:]
		}
	}
	for {
		m := markRE.FindStringSubmatchIndex(text)
		if m == nil {
			plain(text)
			return out
		}
		plain(text[:m[0]])
		if l := text[m[2]:m[3]]; contains(CloneLangs, l) {
			add(l, text[m[4]:m[5]])
		} else {
			plain(text[m[4]:m[5]])
		}
		text = text[m[1]:]
	}
}

// clonePy voices a JSON list of {segs: [{lang, text}], ref per language, out}
// in one process (the model loads once). Chatterbox takes about 40 s of speech
// at a time, so a long run is said in sentence groups joined by a short pause;
// runs in other languages are spliced in with their edges' silence trimmed.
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
def trim(w):
    loud = (w.abs() > 0.01).nonzero()
    if not len(loud):
        return w
    pad = int(m.sr * 0.04)
    return w[:, max(0, loud[0, 1].item() - pad):loud[-1, 1].item() + pad]
for i, j in enumerate(jobs):
    s = j["set"]
    gap, join = torch.zeros(1, int(m.sr * 0.18)), torch.zeros(1, int(m.sr * 0.05))
    wavs = []
    for g in j["segs"]:
        for p in parts(g["text"]):
            torch.manual_seed(int(s["seed"]))
            w = m.generate(p, language_id=g["lang"], audio_prompt_path=j["refs"][g["lang"]], temperature=s["temperature"], exaggeration=s["exaggeration"], cfg_weight=s["cfg"]).cpu()
            wavs += [trim(w) if len(j["segs"]) > 1 else w, gap if len(j["segs"]) == 1 else join]
    torchaudio.save(j["out"], torch.cat(wavs[:-1], dim=1), m.sr)
    print("  voice %d/%d (clone, %s)" % (i + 1, len(jobs), "+".join(g["lang"] for g in j["segs"])), flush=True)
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
		Segs []seg              `json:"segs"`
		Refs map[string]string  `json:"refs"`
		Set  map[string]float64 `json:"set"`
		Out  string             `json:"out"`
	}
	var jobs []job
	for i, t := range texts {
		raw[i] += ".wav"
		l := lang
		if l == "" {
			l = guessLang(markRE.ReplaceAllString(t, ""))
		}
		j := job{Segs: cloneSegs(t, l), Refs: map[string]string{}, Set: set, Out: raw[i]}
		for _, g := range j.Segs {
			j.Refs[g.Lang] = cloneRef(wav, g.Lang)
		}
		jobs = append(jobs, j)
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
