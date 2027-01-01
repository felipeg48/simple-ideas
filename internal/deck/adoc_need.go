package deck

import (
	"regexp"
	"strings"
	"sync"
)

// Most inline text holds no mark of most inline patterns. adocNeed names,
// per pattern, text that every match of it holds; a string without that text
// is not run through the pattern (issue #87: the patterns were most of an
// AsciiDoc chapter's time). TestAdocNeedHolds checks every entry on the
// AsciiDoc test corpus: change a pattern, and its entry may need changing.
var adocNeed = sync.OnceValue(func() map[*regexp.Regexp]string {
	m := map[*regexp.Regexp]string{
		adocTriplePassRE: "+++", adocPassMacroRE: "pass:", adocDoublePassRE: "++", adocSinglePassRE: "+",
		adocStemRE: ":[", adocBacktickURE: "``", adocBacktickRE: "`", adocCurlyRE: "`",
		adocLinkMacroRE: "[", adocLinkPrefixRE: "[", adocBareURLRE: "://", adocAngleURLRE: "://", adocEmailRE: "@",
		adocXrefRE: "&lt;&lt;", adocXrefMacroRE: "xref:", adocAnchorRE(): "[", adocBiblioRE(): "[[[",
		adocImgMacroRE: "image:", adocFootnoteRE: "footnote", adocKbdRE: "kbd:[", adocBtnRE: "btn:[", adocMenuRE: "menu:",
		adocMenuInlRE: "&gt;", adocIconRE: "icon:", adocIndexTermRE: "indexterm",
		adocStrongU(): "**", adocStrongC(): "*", adocEmU(): "__", adocEmC(): "_", adocMarkU(): "##", adocMarkC(): "#",
		adocSupRE: "^", adocSubRE: "~", adocCurlyDq: "\"`", adocCurlySq: "'`", adocReplEscRE: `\`,
	}
	for _, re := range adocRoleSpanRE() {
		m[re] = "[."
	}
	for i, need := range []string{"(C)", "(R)", "(TM)", " --", "--", "--", "...", "-&gt;", "=&gt;", "&lt;-", "&lt;=", "`'", "'"} {
		m[adocReplacerRE[i]] = need
	}
	return m
})

var (
	adocEscAll   = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	adocEscAngle = strings.NewReplacer("<", "&lt;", ">", "&gt;")
)

// adocLazy compiles a pattern when it is first used: a pattern with Unicode
// classes is 60 to 170 µs to compile, which every si command paid at start,
// AsciiDoc or not (issue #87).
func adocLazy(pattern string) func() *regexp.Regexp {
	return sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(pattern) })
}

// adocSkipOff runs every pattern on every string (a test compares both ways).
var adocSkipOff bool

// adocSkip reports that s cannot match re.
func adocSkip(re *regexp.Regexp, s string) bool {
	need, ok := adocNeed()[re]
	return ok && !adocSkipOff && !strings.Contains(s, need)
}

// adocRepl is re.ReplaceAllStringFunc(s, f), skipped when s cannot match.
func adocRepl(re *regexp.Regexp, s string, f func(string) string) string {
	if adocSkip(re, s) {
		return s
	}
	return re.ReplaceAllStringFunc(s, f)
}
