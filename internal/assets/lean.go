package assets

// Lean themes (v6.9.0): thin lines, greys and black, professional open-licensed
// type, for manuals, references, articles, books and decks alike. Each one's
// fonts and signature looks are in web/themes/<name>.css (fonts in
// web/themes/fonts/, latin subsets under the SIL Open Font License), inlined
// only into pages that use the theme; "plain" downloads nothing.

// leanPal is one mode of a lean theme. Greys carry the design; the accent is
// the ink itself, so links and buttons stay black (or white at night).
type leanPal struct{ bg, fg, muted, surface, surface2, line, accent2 string }

func (p leanPal) tokens(dark bool) map[string]string {
	t := map[string]string{
		"--si-bg": p.bg, "--si-fg": p.fg, "--si-muted": p.muted, "--si-surface": p.surface,
		"--si-surface-2": p.surface2, "--si-line": p.line, "--si-accent": p.fg, "--si-accent-2": p.accent2,
		"--si-on-accent": p.bg, "--si-shadow": "none",
		"--si-ok": "#2f6b3a", "--si-warn": "#8a5a00", "--si-crit": "#a52a2a",
	}
	if dark {
		t["--si-ok"], t["--si-warn"], t["--si-crit"] = "#7cc58f", "#e0b25a", "#f08a8a"
	}
	return t
}

const (
	plexSans    = `"IBM Plex Sans", ` + sansStack
	plexMono    = `"IBM Plex Mono", ` + monoStack
	plexSerif   = `"IBM Plex Serif", Georgia, serif`
	plexCond    = `"IBM Plex Sans Condensed", "Arial Narrow", ` + sansStack
	newsreader  = `"Newsreader", Georgia, serif`
	sourceSerif = `"Source Serif 4", Georgia, serif`
	interTight  = `"Inter Tight", ` + sansStack
	geist       = `"Geist", ` + sansStack
	geistMono   = `"Geist Mono", ` + monoStack
	garamond    = `"EB Garamond", Garamond, "Times New Roman", serif`
	courier     = `"Courier Prime", "Courier New", ` + monoStack
	bodoni      = `"Bodoni Moda", Didot, "Bodoni 72", serif`
	jost        = `"Jost", ` + sansStack
	barlow      = `"Barlow", ` + sansStack
	barlowSemi  = `"Barlow Semi Condensed", "Barlow", ` + sansStack
	literata    = `"Literata", Georgia, serif`
)

func leanBase(body, heading, mono string, more ...string) map[string]string {
	m := map[string]string{"--si-font-body": body, "--si-font-heading": heading, "--si-font-mono": mono, "--si-radius": "0"}
	for i := 0; i+1 < len(more); i += 2 {
		m[more[i]] = more[i+1]
	}
	return m
}

func leanTheme(label, about string, extras []string, base map[string]string, light, dark leanPal) Theme {
	return Theme{Label: label, About: about, Extras: extras, Base: base, Light: light.tokens(false), Dark: dark.tokens(true)}
}

// LeanThemes are the lean themes' names, in gallery order.
var LeanThemes = []string{"blueprint", "cyanotype", "monograph", "swiss", "ledger", "folio", "specification",
	"memo", "atelier", "plain", "index", "wayfinding", "notebook",
	"gallery", "dossier", "editorial", "stack", "console", "margin"}

// leanPages are the page layouts the 6.9.1 lean themes are made for (a
// page's own page-layout:, or si.conf's, still wins).
var leanPages = map[string]string{"gallery": "focus", "dossier": "split", "editorial": "magazine", "stack": "cards", "console": "dock", "margin": "focus"}

func init() {
	cyanotypeNight := leanPal{"#0f2b47", "#eaf1f8", "#a6bbd0", "#13324f", "#183a5a", "#3b5876", "#c5d6e7"}
	for name, th := range map[string]Theme{
		"blueprint": leanTheme("Blueprint", "a drafting sheet: hairlines, a drawing frame, graphite by day and cyanotype at night", nil,
			leanBase(plexSans, plexSans, plexMono, "--si-heading-weight", "400", "--si-heading-tracking", "-0.01em"),
			leanPal{"#f6f7f7", "#16191c", "#5d636a", "#ffffff", "#eceeef", "#c9cdd1", "#3e4650"}, cyanotypeNight),
		"cyanotype": leanTheme("Cyanotype", "Blueprint on blueprint-blue paper, day and night", []string{"blueprint"},
			leanBase(plexSans, plexSans, plexMono, "--si-heading-weight", "400", "--si-heading-tracking", "-0.01em"),
			leanPal{"#1c4b82", "#f2f6fb", "#c4d5e8", "#20538e", "#255b99", "#5a7fae", "#dbe6f2"}, cyanotypeNight),
		"monograph": leanTheme("Monograph", "a quiet serif essay: light titles, hairlines, booktabs tables", nil,
			leanBase(sourceSerif, newsreader, plexMono, "--si-heading-weight", "400", "--si-heading-tracking", "-0.015em",
				"--si-prose-size", "1.08rem", "--si-prose-leading", "1.65"),
			leanPal{"#fdfdfc", "#141414", "#68686a", "#ffffff", "#f2f2f0", "#dcdcda", "#4a4a48"},
			leanPal{"#141414", "#ebebe8", "#9c9c98", "#1b1b1a", "#222220", "#34342f", "#c2c2be"}),
		"swiss": leanTheme("Swiss", "one sans on a strict grid, big light numerals, one strong rule per section", nil,
			leanBase(interTight, interTight, plexMono, "--si-heading-weight", "500", "--si-heading-tracking", "-0.035em"),
			leanPal{"#ffffff", "#0b0b0b", "#6e6e6e", "#ffffff", "#f3f3f3", "#e2e2e2", "#4a4a4a"},
			leanPal{"#0b0b0b", "#f2f2f2", "#959595", "#141414", "#1b1b1b", "#2a2a2a", "#c8c8c8"}),
		"ledger": leanTheme("Ledger", "a compact technical reference in zinc greys, 1px borders", nil,
			leanBase(geist, geist, geistMono, "--si-heading-weight", "600", "--si-heading-tracking", "-0.025em",
				"--si-radius", ".4em", "--si-prose-size", ".97rem"),
			leanPal{"#ffffff", "#09090b", "#6b6b74", "#ffffff", "#f6f6f7", "#e4e4e7", "#3f3f46"},
			leanPal{"#0a0a0b", "#f4f4f5", "#a1a1aa", "#111113", "#18181b", "#27272a", "#d4d4d8"}),
		"folio": leanTheme("Folio", "a printed book page: Garamond, small caps, drop cap, justified text", nil,
			leanBase(garamond, garamond, plexMono, "--si-heading-weight", "400", "--si-heading-tracking", "0",
				"--si-prose-size", "1.18rem", "--si-prose-leading", "1.5"),
			leanPal{"#fcfcfb", "#1a1a1a", "#6d6d6b", "#ffffff", "#f1f1ef", "#d9d9d6", "#4a4a48"},
			leanPal{"#161615", "#e7e5e0", "#9b9993", "#1d1d1c", "#242422", "#363532", "#c4c2bc"}),
		"specification": leanTheme("Specification", "a numbered standard: mono headings, serif text, every section numbered", nil,
			leanBase(plexSerif, plexMono, plexMono, "--si-heading-weight", "500", "--si-heading-case", "uppercase", "--si-heading-tracking", "0.02em"),
			leanPal{"#ffffff", "#121212", "#626262", "#ffffff", "#f4f4f4", "#dedede", "#424242"},
			leanPal{"#101010", "#e9e9e9", "#9a9a9a", "#171717", "#1e1e1e", "#2e2e2e", "#c6c6c6"}),
		"memo": leanTheme("Memo", "a typewritten memorandum: Courier, uppercase headings, dashed rules", nil,
			leanBase(courier, courier, courier, "--si-heading-weight", "700", "--si-heading-case", "uppercase", "--si-heading-tracking", "0.04em",
				"--si-prose-leading", "1.55"),
			leanPal{"#fefefe", "#1c1c1c", "#636363", "#ffffff", "#f3f3f3", "#d4d4d4", "#444444"},
			leanPal{"#151515", "#e6e6e6", "#9a9a9a", "#1c1c1c", "#232323", "#363636", "#c4c4c4"}),
		"atelier": leanTheme("Atelier", "hairline Didone titles over a clean geometric sans", nil,
			leanBase(jost, bodoni, plexMono, "--si-heading-weight", "400", "--si-heading-tracking", "-0.02em", "--si-prose-leading", "1.72"),
			leanPal{"#fbfbfa", "#111111", "#6f6f6f", "#ffffff", "#f2f2f0", "#e0e0de", "#474747"},
			leanPal{"#121212", "#efefec", "#9b9b97", "#191918", "#1b1b1a", "#2f2f2d", "#c7c7c3"}),
		"plain": leanTheme("Plain", "the system's own fonts, light greys, nothing to download", []string{},
			leanBase(sansStack, sansStack, monoStack, "--si-heading-weight", "650", "--si-heading-tracking", "-0.01em", "--si-radius", ".25em",
				"--si-prose-leading", "1.6"),
			leanPal{"#ffffff", "#1a1a1a", "#666666", "#ffffff", "#f5f5f5", "#e5e5e5", "#454545"},
			leanPal{"#161616", "#ececec", "#9c9c9c", "#1d1d1d", "#202020", "#2c2c2c", "#c8c8c8"}),
		"index": leanTheme("Index", "a condensed catalogue: numbered entries, one black rule each", nil,
			leanBase(plexCond, plexCond, plexMono, "--si-heading-weight", "500", "--si-heading-case", "uppercase", "--si-heading-tracking", "0.02em"),
			leanPal{"#fafaf9", "#151515", "#696967", "#ffffff", "#f0f0ee", "#d8d8d5", "#454543"},
			leanPal{"#121211", "#e8e8e5", "#9a9a96", "#191918", "#20201f", "#30302d", "#c6c6c2"}),
		"wayfinding": leanTheme("Wayfinding", "signage type: numbered stops in black squares, arrows", nil,
			leanBase(barlow, barlowSemi, plexMono, "--si-heading-weight", "600", "--si-heading-case", "uppercase", "--si-heading-tracking", "0.02em",
				"--si-radius", ".15em"),
			leanPal{"#ffffff", "#111111", "#6a6a6a", "#ffffff", "#f4f4f4", "#e1e1e1", "#444444"},
			leanPal{"#0e0e0e", "#f0f0f0", "#9d9d9d", "#161616", "#191919", "#2a2a2a", "#c8c8c8"}),
		"notebook": leanTheme("Notebook", "ruled paper and a margin line, in a warm book serif", nil,
			leanBase(literata, literata, plexMono, "--si-heading-weight", "500", "--si-heading-tracking", "-0.01em", "--si-prose-leading", "1.75"),
			leanPal{"#fdfdfd", "#1b1b1b", "#6a6a6a", "#ffffff", "#f3f3f3", "#dcdcdc", "#454545"},
			leanPal{"#151515", "#e8e8e6", "#9b9b98", "#1c1c1c", "#222222", "#333333", "#c6c6c3"}),
		"gallery": leanTheme("Gallery", "white walls and one large light sans; the contents wait as ticks at the edge (page-layout: focus)", nil,
			leanBase(interTight, interTight, geistMono, "--si-heading-weight", "300", "--si-heading-tracking", "-0.045em", "--si-prose-leading", "1.7", "--si-prose-size", "1.06rem"),
			leanPal{"#ffffff", "#0a0a0a", "#6b6b6b", "#ffffff", "#f4f4f4", "#e6e6e6", "#474747"},
			leanPal{"#0a0a0a", "#f5f5f5", "#9a9a9a", "#121212", "#181818", "#262626", "#cfcfcf"}),
		"dossier": leanTheme("Dossier", "a case file: a grey folder panel with a tab, condensed headings, mono labels (page-layout: split)", nil,
			leanBase(plexSans, plexCond, plexMono, "--si-heading-weight", "500", "--si-heading-tracking", "0", "--si-radius", ".2em"),
			leanPal{"#fbfbfa", "#161616", "#656563", "#ffffff", "#efefed", "#d9d9d6", "#474745"},
			leanPal{"#121212", "#ececea", "#9b9b98", "#191919", "#1f1f1e", "#313130", "#c8c8c5"}),
		"editorial": leanTheme("Editorial", "a feature story: a huge light italic serif title, big pull quotes, wide pictures (page-layout: magazine)", nil,
			leanBase(interTight, newsreader, plexMono, "--si-heading-weight", "300", "--si-heading-tracking", "-0.03em", "--si-prose-size", "1.08rem", "--si-prose-leading", "1.7"),
			leanPal{"#fdfdfc", "#111111", "#666664", "#ffffff", "#f3f3f1", "#e2e2df", "#464644"},
			leanPal{"#0f0f0f", "#efefec", "#9c9c98", "#161616", "#1c1c1b", "#2d2d2b", "#cacac6"}),
		"stack": leanTheme("Stack", "every section a card with its big number in the corner, a pill bar of sections on top (page-layout: cards)", nil,
			leanBase(geist, geist, geistMono, "--si-heading-weight", "600", "--si-heading-tracking", "-0.03em", "--si-radius", ".9em"),
			leanPal{"#f4f4f5", "#09090b", "#63636b", "#ffffff", "#f4f4f5", "#e4e4e7", "#3f3f46"},
			leanPal{"#09090b", "#f4f4f5", "#a1a1aa", "#131316", "#18181b", "#27272a", "#d4d4d8"}),
		"console": leanTheme("Console", "a terminal session: mono headings with prompts, a floating tab bar at the bottom (page-layout: dock)", nil,
			leanBase(geist, geistMono, geistMono, "--si-heading-weight", "500", "--si-heading-tracking", "-0.02em", "--si-radius", ".35em"),
			leanPal{"#fafafa", "#0d0d0d", "#626262", "#ffffff", "#f1f1f1", "#dedede", "#444444"},
			leanPal{"#0b0b0b", "#e9e9e9", "#9a9a9a", "#111111", "#171717", "#2a2a2a", "#c6c6c6"}),
		"margin": leanTheme("Margin", "a scholar's page: a serif column, small caps, hanging section numbers, the contents tucked away (page-layout: focus)", nil,
			leanBase(sourceSerif, sourceSerif, plexMono, "--si-heading-weight", "600", "--si-heading-tracking", "-0.01em", "--si-prose-size", "1.1rem", "--si-prose-leading", "1.65"),
			leanPal{"#fcfcfb", "#191919", "#686866", "#ffffff", "#f2f2f0", "#dededb", "#474745"},
			leanPal{"#141414", "#eaeae7", "#9d9d99", "#1b1b1b", "#212120", "#333331", "#c6c6c2"}),
	} {
		Themes[name] = th
	}
	for k, v := range map[string]string{"--si-ok": "#a7f3c0", "--si-warn": "#ffd58a", "--si-crit": "#ffc2c2"} {
		Themes["cyanotype"].Light[k] = v // status colours that read on blue paper
	}
	for name, page := range leanPages {
		th := Themes[name]
		th.Page = page
		Themes[name] = th
	}
	themeAliases["spec"] = "specification"
	themeAliases["blue-print"] = "blueprint"
}
