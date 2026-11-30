package webdemo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGuessLang(t *testing.T) {
	for text, want := range map[string]string{
		"Esto es lo que te da statement timeout.":                             "es",
		"Cuando una consulta tarda más que el límite, el servidor la cancela": "es",
		"La consulta se cancela y los recursos vuelven":                       "es",
		"This is what statement timeout buys you.":                            "en",
		"When a single query runs longer than the limit you have set":         "en",
		"Kubernetes": "en",
	} {
		if got := guessLang(text); got != want {
			t.Errorf("guessLang(%q) = %s, want %s", text, got, want)
		}
	}
}

func TestCloneVoiceAndRef(t *testing.T) {
	t.Setenv("SI_HOME", t.TempDir())
	wav, lang := cloneVoice("myvoice@ES")
	if filepath.Base(wav) != "myvoice.wav" || lang != "es" {
		t.Errorf("cloneVoice: %s %s", wav, lang)
	}
	os.MkdirAll(filepath.Dir(wav), 0o755)
	os.WriteFile(wav, []byte("x"), 0o644)
	if cloneRef(wav, "en") != wav {
		t.Error("no English recording: the main one")
	}
	en := strings.TrimSuffix(wav, ".wav") + ".en.wav"
	os.WriteFile(en, []byte("x"), 0o644)
	if cloneRef(wav, "en") != en || cloneRef(wav, "es") != wav {
		t.Error("an English recording is for English lines only")
	}
	// a new recording under the same name is a new cache entry
	v := Voice{Engine: "clone", Name: "myvoice"}
	k1 := cacheKey(v, "hello there")
	os.WriteFile(en, []byte("longer"), 0o644)
	if cacheKey(v, "hello there") == k1 {
		t.Error("cache key ignores the recording")
	}
}

func TestCloneVoiceParse(t *testing.T) {
	v, err := ParseVoice("clone:myvoice")
	if err != nil || v.Engine != "clone" || v.Name != "myvoice" {
		t.Errorf("ParseVoice: %+v %v", v, err)
	}
	if err := clone(Voice{Engine: "clone"}, []string{"hola"}, []string{"x"}, t.TempDir()); err == nil || !strings.Contains(err.Error(), "needs a name") {
		t.Errorf("clone without a name: %v", err)
	}
}

func TestCloneStyle(t *testing.T) {
	s, err := cloneStyle("calm, friendly seed=3 temperature=0.6")
	if err != nil || s["seed"] != 3 || s["temperature"] != 0.6 || s["cfg"] != 0.5 || s["exaggeration"] != 0.5 {
		t.Errorf("cloneStyle: %v %v", s, err)
	}
	if _, err := cloneStyle("speed=2"); err == nil {
		t.Error("an unknown setting passes")
	}
	if s, _ := cloneStyle(""); s["seed"] != 1 || s["temperature"] != 0.8 {
		t.Errorf("defaults: %v", s)
	}
}
