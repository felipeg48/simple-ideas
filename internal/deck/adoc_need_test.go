package deck

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// adocCorpus is the AsciiDoc test corpus (the renderer's) and text with
// every inline mark.
func adocCorpus(t *testing.T) map[string]string {
	files, _ := filepath.Glob("../render/testdata/adoc/*.adoc")
	if len(files) < 50 {
		t.Fatalf("the AsciiDoc corpus is not there: %d files", len(files))
	}
	out := map[string]string{"marks": "= T\n:experimental:\n\n" + strings.Join([]string{
		"+++raw+++ pass:q[*x*] ++a++ +b+ stem:[x] ``c`` `d` \"`e`\" '`f`' [.r]`g`",
		"link:a.html[A] mailto:a@b.org[M] https://x.org[X] https://y.org <https://z.org> a@b.org irc://c",
		"<<ref>> <<ref,Text>> xref:a.adoc#b[B] [[anc]] anchor:anc2[T] [[[bib]]] image:p.png[P] footnote:[N] footnoteref:[a,N]",
		"kbd:[Ctrl+C] btn:[OK] menu:File[Save] \"File > Save\" icon:heart[] indexterm:[a] indexterm2:[b] ((c)) (((d)))",
		"**su** *sc* __eu__ _ec_ ##mu## #mc# [.role]#span# [.role]*rs* [.role]_re_ ^sup^ ~sub~ a**b**c a__b__c",
		"(C) (R) (TM) a -- b a--b ... -> => <- <= it's \\(C) \\-> \\... \\*no* \\**no** unknown:macro[x]",
		"--\n-- x", "line one +\nline two",
	}, "\n\n") + "\n"}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		out[f] = string(b)
	}
	return out
}

// Every match of a pattern holds the text adocNeed names for it: on the
// corpus, its lines and its special characters escaped as the inline pass
// escapes them.
func TestAdocNeedHolds(t *testing.T) {
	if len(adocReplacerRE) != 13 {
		t.Fatalf("adocReplacer has %d entries: adocNeed lists the text of 13, in order", len(adocReplacerRE))
	}
	var texts []string
	for _, src := range adocCorpus(t) {
		for _, s := range []string{src, adocEscAngle.Replace(src), adocEscAll.Replace(src)} {
			texts = append(texts, s)
			texts = append(texts, strings.Split(s, "\n")...)
			texts = append(texts, strings.Fields(s)...)
		}
	}
	for re, need := range adocNeed() {
		hit := false
		for _, s := range texts {
			if !re.MatchString(s) {
				continue
			}
			hit = true
			if !strings.Contains(s, need) {
				t.Errorf("pattern %s matches %q, which holds no %q", re, s, need)
				break
			}
		}
		if !hit {
			t.Errorf("pattern %s matches nothing in the corpus: add text with its mark to adocCorpus", re)
		}
	}
}

// The converter answers the same with and without the skips.
func TestAdocSkipsChangeNothing(t *testing.T) {
	for name, src := range adocCorpus(t) {
		for _, doc := range []bool{true, false} {
			fast := adocConvert(src, name, nil, doc)
			adocSkipOff = true
			slow := adocConvert(src, name, nil, doc)
			adocSkipOff = false
			if fast.md != slow.md || !reflect.DeepEqual(fast.warns, slow.warns) {
				t.Errorf("%s (doc %v): the Markdown differs with the skips", name, doc)
			}
		}
	}
}
