package meeting

import (
	"os"
	"regexp"
	"sort"
	"strconv"
)

var (
	recordingFolder = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-\d{6}-[0-9a-z][0-9a-z-]*$`)
	recordingPart   = regexp.MustCompile(`^recording(?:-(\d+))?\.(?:webm|m4a|ogg)$`)
)

// IsRecordingFolder reports whether name is a Studio recording folder name
// (2026-12-14-184402-11fe3635).
func IsRecordingFolder(name string) bool { return recordingFolder.MatchString(name) }

// IsRecordingPart reports whether name is one part of a recording
// (recording.webm, recording-2.webm, ...).
func IsRecordingPart(name string) bool { return recordingPart.MatchString(name) }

// Parts lists a recording folder's parts in order: recording, recording-2, ...
func Parts(dir string) []string {
	entries, _ := os.ReadDir(dir)
	type part struct {
		n    int
		name string
	}
	var parts []part
	for _, e := range entries {
		if m := recordingPart.FindStringSubmatch(e.Name()); m != nil && e.Type().IsRegular() {
			n := 1
			if m[1] != "" {
				n, _ = strconv.Atoi(m[1])
			}
			parts = append(parts, part{n, e.Name()})
		}
	}
	sort.Slice(parts, func(i, j int) bool { return parts[i].n < parts[j].n })
	names := make([]string, len(parts))
	for i, p := range parts {
		names[i] = p.name
	}
	return names
}
