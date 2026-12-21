package diagram

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// SQL import: CREATE TABLE statements (and ALTER TABLE … ADD FOREIGN KEY)
// into an er fence: a table's columns with their types and keys (PK, FK,
// UK), a relation per foreign key, parent 1 ── * child (0..1 when the key
// may be null; 1 ── 0..1 when it is unique).

var (
	sqlLineComment  = regexp.MustCompile(`--[^\n]*`)
	sqlBlockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	sqlCreateRE     = regexp.MustCompile(`(?is)^create\s+(?:(?:global\s+|local\s+)?(?:temporary|temp)\s+|unlogged\s+)?table\s+(?:if\s+not\s+exists\s+)?(\S+?)\s*\((.*)\)[^)]*$`)
	sqlAlterFKRE    = regexp.MustCompile(`(?is)^alter\s+table\s+(?:only\s+)?(?:if\s+exists\s+)?(\S+)\s+add\s+(?:constraint\s+\S+\s+)?foreign\s+key\s*\(([^)]*)\)\s*references\s+([^\s(]+)\s*(?:\(([^)]*)\))?(?:\s.*)?$`)
	sqlAlterPKRE    = regexp.MustCompile(`(?is)^alter\s+table\s+(?:only\s+)?(?:if\s+exists\s+)?(\S+)\s+add\s+(?:constraint\s+\S+\s+)?(primary\s+key|unique)\s*\(([^)]*)\)`)
	sqlConstraintRE = regexp.MustCompile(`(?is)^(?:constraint\s+\S+\s+)?(primary\s+key|unique(?:\s+key|\s+index)?|foreign\s+key|check|exclude|key|index|fulltext|spatial)\b\s*(?:\w+\s*)?(?:\(([^)]*)\))?(?:\s*references\s+([^\s(]+)\s*(?:\(([^)]*)\))?)?`)
	sqlRefRE        = regexp.MustCompile(`(?is)\breferences\s+([^\s(]+)\s*(?:\(([^)]*)\))?`)
	sqlStop         = map[string]bool{"NOT": true, "NULL": true, "PRIMARY": true, "UNIQUE": true, "REFERENCES": true, "DEFAULT": true, "CHECK": true, "CONSTRAINT": true,
		"GENERATED": true, "AUTO_INCREMENT": true, "AUTOINCREMENT": true, "COLLATE": true, "IDENTITY": true, "ON": true, "COMMENT": true, "CHARACTER": true}
)

type sqlCol struct {
	name, typ           string
	pk, fk, uk, notNull bool
}

type sqlTable struct {
	name string
	cols []*sqlCol
}

type sqlFK struct {
	child, parent string
	cols          []string
}

// sqlIdent strips quotes and a schema: "public"."orders" → orders.
func sqlIdent(s string) string {
	s = strings.TrimSpace(s)
	parts := strings.Split(s, ".")
	return strings.Trim(parts[len(parts)-1], "\"`[]")
}

// splitTop splits at the commas outside brackets and quotes.
func splitTop(s string) []string {
	var out []string
	depth, from := 0, 0
	var quote rune
	for i, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '\'' || r == '"' || r == '`':
			quote = r
		case r == '(':
			depth++
		case r == ')':
			depth--
		case r == ',' && depth == 0:
			out = append(out, s[from:i])
			from = i + 1
		}
	}
	return append(out, s[from:])
}

func identList(s string) []string {
	var out []string
	for _, c := range strings.Split(s, ",") {
		if c = sqlIdent(c); c != "" {
			out = append(out, c)
		}
	}
	return out
}

func fromSQL(src string) (*Imported, error) {
	im := &Imported{Kind: "er"}
	src = sqlBlockComment.ReplaceAllString(src, " ")
	src = sqlLineComment.ReplaceAllString(src, "")
	var tables []*sqlTable
	byName := map[string]*sqlTable{}
	var fks []sqlFK
	skipped := map[string]int{}
	col := func(t *sqlTable, name string) *sqlCol {
		for _, c := range t.cols {
			if strings.EqualFold(c.name, name) {
				return c
			}
		}
		return nil
	}
	var alters []string
	for _, stmt := range splitStatements(src) {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		m := sqlCreateRE.FindStringSubmatch(stmt)
		if m == nil {
			if sqlAlterFKRE.MatchString(stmt) || sqlAlterPKRE.MatchString(stmt) {
				alters = append(alters, stmt)
				continue
			}
			f := strings.Fields(strings.ToUpper(stmt))
			k := f[0]
			if len(f) > 1 {
				k += " " + f[1]
			}
			skipped[k]++
			continue
		}
		t := &sqlTable{name: sqlIdent(m[1])}
		for _, item := range splitTop(m[2]) {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			if c := sqlConstraintRE.FindStringSubmatch(item); c != nil {
				kind := strings.ToLower(strings.Fields(c[1])[0])
				cols := identList(c[2])
				switch kind {
				case "primary":
					for _, n := range cols {
						if cc := col(t, n); cc != nil {
							cc.pk = true
						}
					}
				case "unique":
					if len(cols) == 1 {
						if cc := col(t, cols[0]); cc != nil {
							cc.uk = true
						}
					} else {
						im.warn("%s: a unique key on %d columns (%s) is not drawn", t.name, len(cols), strings.Join(cols, ", "))
					}
				case "foreign":
					for _, n := range cols {
						if cc := col(t, n); cc != nil {
							cc.fk = true
						}
					}
					fks = append(fks, sqlFK{child: t.name, parent: sqlIdent(c[3]), cols: cols})
				default:
					im.warn("%s: %s dropped (si draws keys, not %s)", t.name, strings.Join(strings.Fields(item), " "), strings.ToUpper(kind))
				}
				continue
			}
			words := strings.Fields(item)
			cc := &sqlCol{name: sqlIdent(words[0])}
			var typ []string
			i := 1
			for ; i < len(words) && !sqlStop[strings.ToUpper(strings.Trim(words[i], ","))]; i++ {
				typ = append(typ, words[i])
			}
			cc.typ = strings.Join(typ, " ")
			rest := " " + strings.ToUpper(strings.Join(words[i:], " ")) + " "
			cc.pk = strings.Contains(rest, " PRIMARY KEY")
			cc.uk = strings.Contains(rest, " UNIQUE")
			cc.notNull = strings.Contains(rest, " NOT NULL") || cc.pk
			if r := sqlRefRE.FindStringSubmatch(strings.Join(words[i:], " ") + " "); r != nil {
				cc.fk = true
				fks = append(fks, sqlFK{child: t.name, parent: sqlIdent(r[1]), cols: []string{cc.name}})
			}
			if strings.Contains(rest, " CHECK") {
				im.warn("%s.%s: CHECK dropped", t.name, cc.name)
			}
			t.cols = append(t.cols, cc)
		}
		tables = append(tables, t)
		byName[strings.ToLower(t.name)] = t
	}
	for _, stmt := range alters {
		if m := sqlAlterFKRE.FindStringSubmatch(stmt); m != nil {
			t := byName[strings.ToLower(sqlIdent(m[1]))]
			if t == nil {
				im.warn("ALTER TABLE %s: no such table in the file", sqlIdent(m[1]))
				continue
			}
			cols := identList(m[2])
			for _, n := range cols {
				if cc := col(t, n); cc != nil {
					cc.fk = true
				}
			}
			fks = append(fks, sqlFK{child: t.name, parent: sqlIdent(m[3]), cols: cols})
			continue
		}
		m := sqlAlterPKRE.FindStringSubmatch(stmt)
		t := byName[strings.ToLower(sqlIdent(m[1]))]
		if t == nil {
			continue
		}
		cols := identList(m[3])
		for _, n := range cols {
			if cc := col(t, n); cc != nil {
				if strings.HasPrefix(strings.ToLower(m[2]), "primary") {
					cc.pk = true
				} else if len(cols) == 1 {
					cc.uk = true
				}
			}
		}
	}
	if len(tables) == 0 {
		return nil, errors.New("no CREATE TABLE statements")
	}
	var kinds []string
	for k, n := range skipped {
		kinds = append(kinds, fmt.Sprintf("%s ×%d", k, n))
	}
	if len(kinds) > 0 {
		sort.Strings(kinds)
		im.warn("statements dropped (only tables and their keys are drawn): %s", strings.Join(kinds, ", "))
	}
	names := map[*sqlTable]string{}
	for _, t := range tables {
		names[t] = erName(t.name, im)
	}
	for _, fk := range fks {
		if byName[strings.ToLower(fk.parent)] == nil {
			im.warn("%s references %s, which is not in the file: drawn with its key only", fk.child, fk.parent)
			t := &sqlTable{name: fk.parent, cols: []*sqlCol{{name: "id", pk: true}}}
			tables = append(tables, t)
			byName[strings.ToLower(t.name)] = t
			names[t] = erName(t.name, im)
		}
	}
	for _, t := range tables {
		var attrs []string
		for _, c := range t.cols {
			a := c.name
			if c.typ != "" {
				a += ": " + strings.ToLower(c.typ)
			}
			for _, k := range []struct {
				on  bool
				key string
			}{{c.pk, "PK"}, {c.fk, "FK"}, {c.uk && !c.pk, "UK"}} {
				if k.on {
					a += " " + k.key
				}
			}
			attrs = append(attrs, a) // numeric(10, 2): si splits outside brackets only
		}
		im.Lines = append(im.Lines, strings.TrimSpace(names[t]+": "+strings.Join(attrs, ", ")))
	}
	for _, fk := range fks {
		child, parent := byName[strings.ToLower(fk.child)], byName[strings.ToLower(fk.parent)]
		pm, cm := "1", "*"
		if len(fk.cols) == 1 {
			if c := col(child, fk.cols[0]); c != nil {
				if !c.notNull {
					pm = "0..1"
				}
				if c.uk || (c.pk && pkCount(child) == 1) {
					cm = "0..1"
				}
			}
		}
		im.Lines = append(im.Lines, fmt.Sprintf("%s %s -- %s %s: %s", names[parent], pm, cm, names[child], strings.Join(fk.cols, ", ")))
	}
	return im, nil
}

func pkCount(t *sqlTable) int {
	n := 0
	for _, c := range t.cols {
		if c.pk {
			n++
		}
	}
	return n
}

// splitStatements splits SQL at the semicolons outside quotes.
func splitStatements(src string) []string {
	var out []string
	from := 0
	var quote rune
	for i, r := range src {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '\'' || r == '"' || r == '`':
			quote = r
		case r == ';':
			out = append(out, src[from:i])
			from = i + 1
		}
	}
	return append(out, src[from:])
}
