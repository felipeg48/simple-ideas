package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/diagram"
)

// runDiagram is `si diagram import <file.mmd|.puml|.sql> [-o page.md]` and
// `si diagram export <page.md> --mermaid|--plantuml [-o dir]` (RULES §43).
func runDiagram(args []string, o *options, stdout, stderr io.Writer) int {
	if len(args) != 2 || (args[0] != "import" && args[0] != "export") {
		return usageErr(stderr, "diagram takes import <file.mmd|.puml|.sql> [-o page.md] or export <page.md> --mermaid|--plantuml [-o dir]")
	}
	raw, err := os.ReadFile(args[1])
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	if args[0] == "import" {
		im, err := diagram.Import(filepath.Base(args[1]), raw)
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		for _, w := range im.Warnings {
			fmt.Fprintf(stderr, "si: %s: %s\n", args[1], w)
		}
		if o.output == "" || o.output == "-" {
			io.WriteString(stdout, im.Fence())
			return exitOK
		}
		if _, err := os.Stat(o.output); err == nil {
			fmt.Fprintf(stderr, "si: %s exists; pick another name with -o\n", o.output)
			return exitProblems
		}
		base := strings.TrimSuffix(filepath.Base(args[1]), filepath.Ext(args[1]))
		if err := os.WriteFile(o.output, []byte(im.Page(base)), 0o644); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		fmt.Fprintf(stdout, "si: %s → %s (a %s diagram, %d lines)\n", args[1], o.output, im.Kind, len(im.Lines))
		return exitOK
	}
	format := o.to
	switch {
	case o.mermaid && o.plantuml:
		return usageErr(stderr, "diagram export takes --mermaid or --plantuml, not both")
	case o.mermaid:
		format = "mermaid"
	case o.plantuml:
		format = "plantuml"
	}
	ext := diagram.ExportFormats[format]
	if ext == "" {
		return usageErr(stderr, "diagram export needs --mermaid or --plantuml")
	}
	out, warns, err := diagram.Export(string(raw), format)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	for _, w := range warns {
		fmt.Fprintf(stderr, "si: %s: %s\n", args[1], w)
	}
	if len(out) == 0 {
		fmt.Fprintf(stderr, "si: %s: no flowchart, activity, class, sequence, state, usecase or er fence to write\n", args[1])
		return exitProblems
	}
	dir := filepath.Dir(args[1])
	if o.output != "" {
		dir = o.output
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
	}
	base := strings.TrimSuffix(filepath.Base(args[1]), filepath.Ext(args[1]))
	for _, e := range out {
		dest := filepath.Join(dir, fmt.Sprintf("%s-%d%s", base, e.N, ext))
		if err := os.WriteFile(dest, []byte(e.Text), 0o644); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		fmt.Fprintf(stdout, "si: %s (%s) → %s\n", args[1], e.Kind, dest)
	}
	return exitOK
}
