package tools

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/home"
)

// si voice install chatterbox: a Python venv with Chatterbox (Resemble AI,
// MIT), the local engine behind voice: clone:<name>, which speaks in a voice
// cloned from a short recording. Its model weights come from Hugging Face on
// first use into ChatterboxDir()/hf, so everything stays in one folder.

// ChatterboxPackages are what si installs: chatterbox-tts pinned, and the
// setuptools that still has pkg_resources (its watermarker imports it).
var ChatterboxPackages = []string{"chatterbox-tts==0.1.7", "setuptools<81"}

// ChatterboxDir is where Chatterbox lives: $SI_CHATTERBOX_DIR, else
// ~/.si/chatterbox.
func ChatterboxDir() string {
	if d := os.Getenv("SI_CHATTERBOX_DIR"); d != "" {
		return d
	}
	return home.Path("chatterbox", home.Cache)
}

// ChatterboxPython is the venv's Python in ChatterboxDir.
func ChatterboxPython() string { return KokoroVenvPython(ChatterboxDir()) }

// VoicesDir holds the cloned voices, one <name>.wav each: ~/.si/voices.
func VoicesDir() string { return filepath.Join(home.Dir(), "voices") }

// InstallChatterbox sets Chatterbox up in dir; a venv that already imports
// chatterbox is kept. run is nil for the real programs (tests swap it).
func InstallChatterbox(dir string, log io.Writer, run func(argv []string, out io.Writer) error) error {
	if run == nil {
		run = func(argv []string, out io.Writer) error {
			c := exec.Command(argv[0], argv[1:]...)
			c.Stdout, c.Stderr = out, out
			return c.Run()
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	py := KokoroVenvPython(dir)
	if fileExists(py) && run([]string{py, "-c", "import chatterbox.mtl_tts, pkg_resources"}, io.Discard) == nil {
		fmt.Fprintf(log, "  ✓ Python venv with Chatterbox  %s\n", filepath.Join(dir, "venv"))
		return nil
	}
	if !fileExists(py) {
		base := FindPython()
		if base == nil {
			return fmt.Errorf("%s", strings.ReplaceAll(strings.ReplaceAll(pythonNeeded(), "kokoro", "chatterbox"), KokoroPackage, "Chatterbox"))
		}
		fmt.Fprintf(log, "  making a Python venv (%s)…\n", strings.Join(base, " "))
		if err := run(append(append([]string{}, base...), "-m", "venv", filepath.Join(dir, "venv")), log); err != nil {
			return fmt.Errorf("python -m venv: %v", err)
		}
	}
	fmt.Fprintf(log, "  pip install %s… (PyTorch included: a few GB, some minutes)\n", strings.Join(ChatterboxPackages, " "))
	if err := run(append([]string{py, "-m", "pip", "install", "--disable-pip-version-check", "-q"}, ChatterboxPackages...), log); err != nil {
		return fmt.Errorf("pip install chatterbox-tts: %v", err)
	}
	return nil
}

// UninstallChatterbox removes the venv and the downloaded weights in dir
// (and dir when nothing else is left); cloned voices stay.
func UninstallChatterbox(dir string) error {
	for _, f := range []string{"venv", "hf"} {
		if err := os.RemoveAll(filepath.Join(dir, f)); err != nil {
			return err
		}
	}
	if left, err := os.ReadDir(dir); err == nil && len(left) == 0 {
		return os.Remove(dir)
	}
	return nil
}

func chatterboxInstall() map[string]string {
	m := map[string]string{}
	for _, p := range []string{"mac", "windows", "debian", "fedora", "arch", "other"} {
		m[p] = "si voice install chatterbox   (a Python venv with Chatterbox, all in " + ChatterboxDir() + ")"
	}
	return m
}

// findChatterbox is ChatterboxDir when its venv imports chatterbox ("" otherwise).
func findChatterbox() string {
	py := ChatterboxPython()
	if !fileExists(py) {
		return ""
	}
	if exec.Command(py, "-c", "import importlib.util,sys;sys.exit(0 if importlib.util.find_spec('chatterbox') else 1)").Run() != nil {
		return ""
	}
	return ChatterboxDir()
}
