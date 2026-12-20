package assets

// Topic themes (v6.9.1): colour, type and one signature look per subject
// (a restaurant menu, a memoir, a shop, a pipeline, a container yard, a
// database, code, a report, a theatre programme, a classroom), for slides,
// articles, guides, books, scripts, notes and flash cards alike. Like the
// lean themes, each one's looks and fonts are in web/themes/<name>.css (the
// same open-licensed fonts, inlined only into pages that use it). Every
// palette passes TestNewThemesContrast (text 4.5:1 on the ground, light and
// dark).

// topicPal is one mode of a topic theme.
type topicPal struct{ bg, fg, muted, surface, surface2, line, accent, accent2, onAccent, shadow string }

func (p topicPal) tokens(dark bool) map[string]string {
	t := map[string]string{
		"--si-bg": p.bg, "--si-fg": p.fg, "--si-muted": p.muted, "--si-surface": p.surface,
		"--si-surface-2": p.surface2, "--si-line": p.line, "--si-accent": p.accent, "--si-accent-2": p.accent2,
		"--si-on-accent": p.onAccent, "--si-shadow": p.shadow,
		"--si-ok": "#1d7a43", "--si-warn": "#9a5800", "--si-crit": "#b42318",
	}
	if dark {
		t["--si-ok"], t["--si-warn"], t["--si-crit"] = "#6ee7a0", "#fbbf24", "#ff8a80"
	}
	return t
}

func topicTheme(label, about string, base map[string]string, light, dark topicPal) Theme {
	return Theme{Label: label, About: about, Base: base, Light: light.tokens(false), Dark: dark.tokens(true)}
}

// TopicThemes are the topic themes' names, in gallery order.
var TopicThemes = []string{"bistro", "memoir", "storefront", "pipeline", "shipyard", "schema", "syntax", "quarterly", "playbill", "campus"}

const darkShadow = "0 .6em 1.8em rgb(0 0 0 / .45)"

func init() {
	for name, th := range map[string]Theme{
		"bistro": topicTheme("Bistro", "a restaurant menu: cream card, tomato and olive, Didone titles, dotted price leaders",
			leanBase(jost, bodoni, plexMono, "--si-heading-weight", "500", "--si-heading-tracking", "-0.01em", "--si-radius", ".3em", "--si-prose-leading", "1.7"),
			topicPal{"#fbf6ec", "#2b1d14", "#6b5745", "#fffdf8", "#f3e9d6", "#e4d5bb", "#a8261d", "#566318", "#ffffff", "0 .3em 1em rgb(90 50 20 / .10)"},
			topicPal{"#1c1410", "#f6ecdd", "#c2ad94", "#251a14", "#2e2119", "#4a3627", "#ff7d62", "#c5d36b", "#1c1410", darkShadow}),
		"memoir": topicTheme("Memoir", "a life story: sepia paper, Garamond, drop caps, photographs as prints",
			leanBase(garamond, garamond, plexMono, "--si-heading-weight", "500", "--si-heading-tracking", "0", "--si-prose-size", "1.16rem", "--si-prose-leading", "1.6"),
			topicPal{"#f6efe3", "#2a2420", "#685b50", "#fbf7f0", "#ede3d3", "#dccdb7", "#7a2a2a", "#7d5220", "#ffffff", "0 .4em 1.2em rgb(60 40 20 / .14)"},
			topicPal{"#181412", "#efe6da", "#b9aa98", "#201b18", "#28221e", "#3d342d", "#e8a092", "#dbb37e", "#181412", darkShadow}),
		"storefront": topicTheme("Storefront", "an online shop: white shelves, coral and indigo, rounded cards, price-tag labels",
			leanBase(interTight, jost, geistMono, "--si-heading-weight", "500", "--si-heading-tracking", "-0.02em", "--si-radius", ".9em"),
			topicPal{"#fafaf7", "#18181b", "#5c5f6b", "#ffffff", "#f1f0ec", "#e4e2dc", "#c2255c", "#4338ca", "#ffffff", "0 .2em .5em rgb(24 24 27 / .06), 0 .8em 2em rgb(67 56 202 / .10)"},
			topicPal{"#121218", "#f2f2f5", "#a3a3b2", "#1a1a22", "#22222c", "#33333f", "#ff6f9a", "#a5b4fc", "#121218", darkShadow}),
		"pipeline": topicTheme("Pipeline", "a delivery pipeline: navy and signal green, sections as stages on one line",
			leanBase(geist, geist, geistMono, "--si-heading-weight", "600", "--si-heading-tracking", "-0.02em", "--si-radius", ".5em"),
			topicPal{"#f4f7fb", "#0f1b2d", "#4e5d76", "#ffffff", "#e9eef6", "#d5deea", "#0a7a66", "#2f5bc9", "#ffffff", "0 .3em 1em rgb(15 27 45 / .08)"},
			topicPal{"#0b1220", "#e6edf7", "#8d9cb5", "#111a2c", "#16223a", "#24324f", "#34d399", "#7cb0ff", "#0b1220", darkShadow}),
		"shipyard": topicTheme("Shipyard", "a container yard: steel blue, container orange, ribbed panels, numbered boxes",
			leanBase(barlow, barlowSemi, plexMono, "--si-heading-weight", "600", "--si-heading-case", "uppercase", "--si-heading-tracking", "0.03em", "--si-radius", ".2em"),
			topicPal{"#eef2f6", "#12202f", "#4a5a6d", "#ffffff", "#e1e8ef", "#c8d3de", "#b33d0a", "#1d5687", "#ffffff", "0 .3em 1em rgb(18 32 47 / .10)"},
			topicPal{"#0e1621", "#e8eef5", "#94a5b8", "#142030", "#1a283a", "#2b3d53", "#fb923c", "#7cb6e8", "#0e1621", darkShadow}),
		"schema": topicTheme("Schema", "a database: grid paper, teal and amber, sections as tables with a key",
			leanBase(plexSans, plexCond, plexMono, "--si-heading-weight", "500", "--si-heading-tracking", "0", "--si-radius", ".3em"),
			topicPal{"#f5f8f8", "#10232a", "#4c656d", "#ffffff", "#e8efef", "#d2dddd", "#0f6f68", "#a14a06", "#ffffff", "0 .3em 1em rgb(16 35 42 / .08)"},
			topicPal{"#0c1719", "#e3f0ef", "#8fb1ae", "#122023", "#17292c", "#26403f", "#2dd4bf", "#fbbf24", "#0c1719", darkShadow}),
		"syntax": topicTheme("Syntax", "a code editor: ink and violet, comment-style headings, a blinking cursor on the title",
			leanBase(geist, geistMono, geistMono, "--si-heading-weight", "500", "--si-heading-tracking", "-0.02em", "--si-radius", ".45em"),
			topicPal{"#fbfaff", "#1b1530", "#5a5476", "#ffffff", "#f0edfa", "#e0dbf0", "#6d32d6", "#c0265e", "#ffffff", "0 .3em 1em rgb(27 21 48 / .08)"},
			topicPal{"#13111c", "#ebe7fb", "#a29bc0", "#1a1726", "#221e31", "#322c48", "#c4a7ff", "#ff7eb6", "#13111c", darkShadow}),
		"quarterly": topicTheme("Quarterly", "a business report: navy, teal and gold, bold section bars, numbers that line up",
			leanBase(interTight, interTight, plexMono, "--si-heading-weight", "600", "--si-heading-tracking", "-0.025em", "--si-radius", ".35em"),
			topicPal{"#f7f8fa", "#111827", "#4b5563", "#ffffff", "#eceff4", "#dde2ea", "#1e40af", "#0f766e", "#ffffff", "0 .3em 1em rgb(17 24 39 / .07)"},
			topicPal{"#0d1117", "#e6edf3", "#9aa4b2", "#141a22", "#1a212b", "#2a3340", "#79a8ff", "#5eead4", "#0d1117", darkShadow}),
		"playbill": topicTheme("Playbill", "a theatre programme: burgundy and gold, Didone capitals, a spotlight on the title",
			leanBase(garamond, bodoni, courier, "--si-heading-weight", "500", "--si-heading-case", "uppercase", "--si-heading-tracking", "0.06em", "--si-prose-size", "1.12rem"),
			topicPal{"#f8f3ea", "#1a1414", "#5e5050", "#fffcf6", "#efe6d6", "#dfd1b9", "#8b1d2c", "#7d5f12", "#ffffff", "0 .4em 1.2em rgb(60 20 20 / .12)"},
			topicPal{"#120c0d", "#f2e9dc", "#bba892", "#1a1213", "#221819", "#3a2a2b", "#e6b94c", "#ef8b96", "#120c0d", darkShadow}),
		"campus": topicTheme("Campus", "a classroom: warm paper and highlighter by day, a chalkboard at night",
			leanBase(jost, jost, plexMono, "--si-heading-weight", "500", "--si-heading-tracking", "-0.01em", "--si-radius", ".7em", "--si-prose-leading", "1.7"),
			topicPal{"#fffdf5", "#1f2430", "#575e6c", "#ffffff", "#f6f1de", "#e8e1c6", "#1f56d6", "#b83f0b", "#ffffff", "0 .3em 1em rgb(31 36 48 / .08)"},
			topicPal{"#16251f", "#eef3ea", "#a9bba9", "#1c2e27", "#213830", "#34503f", "#ffd166", "#8ecae6", "#16251f", darkShadow}),
	} {
		Themes[name] = th
	}
	themeAliases["restaurant"] = "bistro"
	themeAliases["biography"] = "memoir"
	themeAliases["shop"] = "storefront"
	themeAliases["devops"] = "pipeline"
	themeAliases["containers"] = "shipyard"
	themeAliases["database"] = "schema"
	themeAliases["code"] = "syntax"
	themeAliases["report"] = "quarterly"
	themeAliases["theatre"] = "playbill"
	themeAliases["classroom"] = "campus"
}
