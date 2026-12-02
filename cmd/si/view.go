package main

import (
	"io"
	"os"
	"strconv"

	"github.com/charmbracelet/x/ansi"
	"github.com/felipeg48/simple-ideas/internal/tui"
	"github.com/felipeg48/simple-ideas/internal/ui"
)

// runView is si view <file>: the viewer on a terminal, the rendered text
// (no colour) when piped.
func runView(path string, o *options, stdout, stderr io.Writer) int {
	opt := tui.ViewOptions{Theme: o.theme, Open: openBrowser}
	if exe, err := os.Executable(); err == nil {
		opt.SI = exe
	}
	if !ui.Terminal(stdout) || !ui.Terminal(os.Stdin) {
		w, _ := strconv.Atoi(os.Getenv("COLUMNS"))
		if w <= 0 {
			w = 80
		}
		out, err := tui.ViewText(path, w, opt)
		if err != nil {
			return fail(stderr, err)
		}
		io.WriteString(stdout, ansi.Strip(out))
		return exitOK
	}
	if err := tui.View(path, opt); err != nil {
		return fail(stderr, err)
	}
	return exitOK
}
