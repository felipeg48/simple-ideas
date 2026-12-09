package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	pathpkg "path"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/ui"
)

// selfInstall is si selfinstall [dir]: copy the running binary into a bin
// folder (asked, with a default; --yes or no terminal takes the default),
// then say whether that folder is on the PATH and how to add it if not.
// No download: si selfupdate fetches newer releases once it is installed.
func selfInstall(args []string, o *options, stdin io.Reader, stdout, stderr io.Writer) int {
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintf(stderr, "si: selfinstall: %v\n", err)
		return exitProblems
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	home, _ := os.UserHomeDir()
	if r, err := filepath.EvalSymlinks(home); err == nil {
		home = r
	}
	existing, _ := exec.LookPath("si")
	if existing != "" {
		if r, err := filepath.EvalSymlinks(existing); err == nil {
			existing = r
		}
		if how := packaged(existing); how != "" { // a package manager's si: install beside it, not over it
			existing = ""
		}
	}
	def := installDir(os.Getenv("PATH"), home, runtime.GOOS, existing, os.Getenv("LOCALAPPDATA"))

	dir := def
	switch {
	case len(args) > 1:
		return usageErr(stderr, "selfinstall takes at most one folder")
	case len(args) == 1:
		dir = args[0]
	case !o.yes && ui.Terminal(os.Stdin):
		fmt.Fprintf(stdout, "Install si %s to [%s]: ", version, tilde(def, home))
		line, err := bufio.NewReader(stdin).ReadString('\n')
		if err != nil {
			fmt.Fprintln(stdout) // no answer (EOF): the default
		}
		if line = strings.TrimSpace(line); line != "" {
			dir = line
		}
	}
	if strings.HasPrefix(dir, "~/") || dir == "~" {
		dir = filepath.Join(home, strings.TrimPrefix(dir, "~"))
	}
	if dir, err = filepath.Abs(dir); err != nil {
		fmt.Fprintf(stderr, "si: selfinstall: %v\n", err)
		return exitProblems
	}
	name := "si"
	if runtime.GOOS == "windows" {
		name = "si.exe"
	}
	dest := filepath.Join(dir, name)

	if same(exe, dest) {
		fmt.Fprintf(stdout, "si %s is already installed at %s\n", version, dest)
	} else {
		data, err := os.ReadFile(exe)
		if err != nil {
			fmt.Fprintf(stderr, "si: selfinstall: %v\n", err)
			return exitProblems
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintf(stderr, "si: selfinstall: %v (pick a folder you own, or run with sudo)\n", err)
			return exitProblems
		}
		if err := replaceExecutable(dest, data); err != nil {
			fmt.Fprintf(stderr, "si: selfinstall: %v\n", err)
			return exitProblems
		}
		fmt.Fprintf(stdout, "Installed si %s at %s\n", version, dest)
	}

	if !onPath(os.Getenv("PATH"), dir, runtime.GOOS) {
		fmt.Fprintf(stdout, "\n%s is not on your PATH yet. %s\n", tilde(dir, home), pathHelp(dir, home, os.Getenv("SHELL"), runtime.GOOS))
		return exitOK
	}
	if existing != "" && !same(existing, dest) {
		fmt.Fprintf(stdout, "\nNote: %s comes first on your PATH, so `si` still runs that one. Remove it, or put %s earlier on the PATH.\n", existing, tilde(dir, home))
		return exitOK
	}
	fmt.Fprintf(stdout, "\n%s is on your PATH: run `si --version` in a new terminal. Later, `si selfupdate` fetches newer releases.\n", tilde(dir, home))
	return exitOK
}

// installDir is the default folder: where an si already on the PATH lives
// (it is replaced), else a bin folder in the home directory that is already
// on the PATH, else ~/.local/bin (%LOCALAPPDATA%\Programs\si on Windows).
func installDir(path, home, goos, existing, localAppData string) string {
	if existing != "" {
		if goos != "windows" {
			return pathpkg.Dir(existing)
		}
		return filepath.Dir(existing)
	}
	var mine []string
	if goos == "windows" {
		if localAppData == "" {
			localAppData = filepath.Join(home, "AppData", "Local")
		}
		mine = []string{filepath.Join(localAppData, "Programs", "si")}
	} else {
		mine = []string{pathpkg.Join(home, ".local", "bin"), pathpkg.Join(home, "bin")}
	}
	for _, d := range mine {
		if onPath(path, d, goos) {
			return d
		}
	}
	return mine[0]
}

func onPath(path, dir, goos string) bool {
	sep := ":"
	if goos == "windows" {
		sep = ";"
	}
	real := func(d string) string { // /var and /private/var are one folder on a Mac
		if r, err := filepath.EvalSymlinks(d); err == nil {
			return r
		}
		return filepath.Clean(d)
	}
	dir = real(dir)
	for _, p := range strings.Split(path, sep) {
		if p == "" {
			continue
		}
		p = real(p)
		if p == dir || goos == "windows" && strings.EqualFold(p, dir) {
			return true
		}
	}
	return false
}

// pathHelp says how to put dir on the PATH for the user's shell.
func pathHelp(dir, home, shell, goos string) string {
	if goos == "windows" {
		return "Add it for your user in PowerShell, then open a new terminal:\n\n" +
			"  [Environment]::SetEnvironmentVariable(\"Path\", [Environment]::GetEnvironmentVariable(\"Path\", \"User\") + \";" + dir + "\", \"User\")\n"
	}
	d := dir
	if home != "" && strings.HasPrefix(dir, home+"/") {
		d = "$HOME" + strings.TrimPrefix(dir, home)
	}
	line := `export PATH="` + d + `:$PATH"`
	switch filepath.Base(shell) {
	case "fish":
		return "Add it, then open a new terminal:\n\n  fish_add_path " + d + "\n"
	case "zsh":
		return "Add it, then open a new terminal:\n\n  echo '" + line + "' >> ~/.zshrc\n"
	case "bash":
		rc := "~/.bashrc"
		if goos == "darwin" {
			rc = "~/.bash_profile"
		}
		return "Add it, then open a new terminal:\n\n  echo '" + line + "' >> " + rc + "\n"
	}
	return "Add this line to your shell's startup file (~/.profile), then open a new terminal:\n\n  " + line + "\n"
}

func same(a, b string) bool {
	ia, err1 := os.Stat(a)
	ib, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(ia, ib)
}

func tilde(p, home string) string {
	if home != "" && strings.HasPrefix(p, home+string(filepath.Separator)) {
		return "~" + strings.TrimPrefix(p, home)
	}
	return p
}
