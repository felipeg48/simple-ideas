// Package examples embeds the showcase decks so `si new` and
// `si --export example` can write them out.
package examples

import "embed"

// FS holds the example decks, their assets and the example theme, plus the
// example article (article/), guide (guide/, embedded with its _ files) and
// mind maps (mindmap/), and the video edit (video/: a short recording and
// the edit that finishes it).
//
//go:embed *.md *.json si.conf assets css night-shift demos article code all:guide all:book all:site all:course mindmap timeline infographic video architecture status sandbox diagram task flashcard design greeting screenplay playscript reel lab-image meeting
var FS embed.FS

// Main is the showcase deck that includes the others.
const Main = "showcase.md"
