package diagram

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/codeshow"
	"github.com/felipeg48/simple-ideas/internal/deck"
)

// checkFence parses an imported fence as si check does: no problems.
func checkFence(t *testing.T, im *Imported) {
	t.Helper()
	f := Fences(im.Fence())
	if len(f) != 1 {
		t.Fatalf("not one fence:\n%s", im.Fence())
	}
	_, attrs := codeshow.Info(strings.TrimLeft(f[0].Info, "`"))
	if _, probs := deck.ParseDiagram(im.Kind, attrs, f[0].Body); len(probs) > 0 {
		t.Fatalf("si check problems %v in\n%s", probs, im.Fence())
	}
}

// TestRoundTrip: a Mermaid or PlantUML file → an si fence si accepts →
// the same format → the same si fence.
func TestRoundTrip(t *testing.T) {
	for _, c := range []struct {
		file, kind string
		want       []string // lines of the si fence
		warn       []string // words of a warning
	}{
		{"flow.mmd", "flowchart", []string{"Damaged · decision", "Inspect · manual", "Restock · db", "Receipt · doc", "Start → Label printed", "Damaged → Inspect: yes", "Damaged → Restock: no", "Inspect --> Restock", "Restock ==> Refund", "Restock ==> Receipt", "group Money: Refund, Receipt"}, []string{"style A"}},
		{"seq.mmd", "sequence", []string{"actor Customer", "participant Shop", "Customer → Shop: Pay €84", "Shop → Orders: insert order · 12 ms", "Orders --> Shop: #4711", "alt card accepted", "Shop ->> W: pick #4711", "else declined", "note Shop: declined", "end", "Shop --> Customer: receipt"}, []string{"activation"}},
		{"class.mmd", "class", []string{"«entity» Order: +id: UUID, -placedAt: Instant, +total(): Money, #recalc()", "interface Payment: +charge(amount: Money): Receipt", "enum Status: PLACED, PAID", "Order owns 1..* LineItem", "Order has 0..1 Coupon", "Order uses Payment", "CardPayment implements Payment", "Circle is a Shape", "package Shop: LineItem, Coupon"}, []string{`"1" at Order`, `label "extends"`}},
		{"state.mmd", "state", []string{"state Shipping: Packed → Labelled → HandedOver", "[*] → Placed", "Placed → Paid on authorised", "Shipping → Delivered? on scanned", "Delivered? → [*]: yes", "Delivered? → Returned: no", "Placed: entry / reserve stock"}, nil},
		{"er.mmd", "er", []string{"CUSTOMER: id: uuid PK, email: string UK, name: string", "ORDER: id: uuid PK, customer_id: uuid FK", "LINE_ITEM:", "CUSTOMER 1 -- * ORDER: places", "ORDER 1 -- 1..* LINE_ITEM: contains"}, nil},
		{"seq.puml", "sequence", []string{"actor Customer", "participant Online Shop", "database Orders", "Customer → Online Shop: Pay €84", "Orders --> Online Shop: #4711", "Online Shop ->> Warehouse: pick", "note Online Shop: done"}, []string{"activate"}},
		{"class.puml", "class", []string{"«entity» Order: +id: UUID, static +count(): int, +total(): Money", "abstract Shape", "Order owns 1..* LineItem", "CardPayment implements Payment", "Circle is a Shape", "Order has 0..1 Coupon", "package Shop: LineItem"}, nil},
		{"activity.puml", "activity", []string{"fork Order picked → Print label, Wrap items", "join Print label, Wrap items → Seal parcel", "Seal parcel → Fragile?", "Fragile? → Add padding: yes", "Fragile? → Hand to courier: no", "Hand to courier → End"}, nil},
		{"lanes.puml", "activity", []string{"## Warehouse", "Order picked", "More items?", "Scan item", "## Courier", "Hand to courier", "Order picked → More items?", "More items? → Scan item: yes", "Scan item → More items?", "More items? → Hand to courier: no", "Hand to courier → End"}, []string{"notes are not drawn"}},
		{"usecase.puml", "usecase", []string{"actor Customer", "system Parcel lockers: Send a parcel, Pay, Track, Pick up", "Customer → Send a parcel", "Courier → Track", "Send a parcel includes Pay", "Track extends Send a parcel"}, nil},
		{"state.puml", "state", []string{"state Shipping: Packed → Labelled", "Placed → Paid on authorised", "fork Shipping → Notify, Deliver", "Paid: entry / charge card"}, nil},
	} {
		t.Run(c.file, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("testdata", "interchange", c.file))
			if err != nil {
				t.Fatal(err)
			}
			im, err := Import(c.file, data)
			if err != nil {
				t.Fatal(err)
			}
			if im.Kind != c.kind {
				t.Fatalf("kind %s, want %s", im.Kind, c.kind)
			}
			checkFence(t, im)
			got := strings.Join(im.Lines, "\n")
			for _, w := range c.want {
				if !strings.Contains("\n"+got+"\n", "\n"+w+"\n") {
					t.Errorf("no line %q in\n%s", w, got)
				}
			}
			warns := strings.Join(im.Warnings, "\n")
			for _, w := range c.warn {
				if !strings.Contains(warns, w) {
					t.Errorf("no warning with %q in\n%s", w, warns)
				}
			}
			if c.file == "lanes.puml" {
				return // PlantUML's activity graph syntax has no lanes (TestExport checks the warning)
			}
			format := map[string]string{".mmd": "mermaid", ".puml": "plantuml"}[filepath.Ext(c.file)]
			out, _, err := Export(im.Page("x"), format)
			if err != nil || len(out) != 1 {
				t.Fatalf("export: %v %d", err, len(out))
			}
			back, err := Import("back"+filepath.Ext(c.file), []byte(out[0].Text))
			if err != nil {
				t.Fatal(err)
			}
			if b := strings.Join(back.Lines, "\n"); b != got || back.Kind != im.Kind || back.Title != im.Title {
				t.Errorf("round trip changed the fence:\n--- first\n%s\n--- %s\n%s\n--- back\n%s", got, format, out[0].Text, b)
			}
		})
	}
}

// TestSQL: three tables, two foreign keys → an er fence si accepts.
func TestSQL(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "interchange", "schema.sql"))
	if err != nil {
		t.Fatal(err)
	}
	im, err := Import("schema.sql", data)
	if err != nil {
		t.Fatal(err)
	}
	checkFence(t, im)
	want := []string{
		"customers: id: serial PK, email: varchar(200) UK, name: text",
		"orders: id: bigint PK, customer_id: integer FK, placed_at: timestamp with time zone, total: numeric(10, 2)",
		"line_items: order_id: bigint PK FK, sku: text PK, qty: int",
		"customers 1 -- * orders: customer_id",
		"orders 1 -- * line_items: order_id",
	}
	if got := strings.Join(im.Lines, "\n"); got != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", got, strings.Join(want, "\n"))
	}
	warns := strings.Join(im.Warnings, "\n")
	for _, w := range []string{"CHECK", "CREATE INDEX ×1"} {
		if !strings.Contains(warns, w) {
			t.Errorf("no warning with %q in\n%s", w, warns)
		}
	}
}

// TestExport: every format writes what it can and warns about the rest.
func TestExport(t *testing.T) {
	page := "---\ntype: diagram\n---\n\n```activity title=\"Packing\"\n## Floor\nStart → Order picked\nOrder picked → Scan · db\nfork Scan → Print label, Wrap items\njoin Print label, Wrap items → End\ntoken Start → Order picked\n```\n\n" +
		"```kanban\nTodo: a\n```\n\n```usecase\nactor Customer\nsystem Shop: Pay, Track\nCustomer → Pay, Track\nTrack extends Pay\n```\n\n" +
		"```er\nCustomer: id PK, email UK\nOrder: id PK, customer_id FK\nCustomer 1 ── * Order: places\n```\n"
	for _, c := range []struct {
		format string
		want   []string
		warn   []string
	}{
		{"mermaid", []string{"title: Packing", "flowchart LR", "bar1@{ shape: fork }", `Scan[("Scan")]`, `subgraph lane1["Floor"]`, "flowchart LR", "Customer((", "Track -.->|extend| Pay", "erDiagram", "string id PK", "Customer ||--o{ Order : \"places\""},
			[]string{"diagram 1 (activity): Mermaid has no activity diagram", "build steps", "diagram 2 (kanban): not written", "diagram 3 (usecase): Mermaid has no use case"}},
		{"plantuml", []string{"@startuml", "title Packing", `(*) --> "Order picked"`, `"Scan" --> ===B1===`, `===B2=== --> (*)`, "actor Customer", `rectangle "Shop" {`, "Track ..> Pay : <<extend>>", "entity Customer {", "* id <<PK>>", "Customer ||--o{ Order : places"},
			[]string{"lanes are not written: Floor", "Scan (db)"}},
	} {
		out, warns, err := Export(page, c.format)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 3 || out[0].N != 1 || out[1].N != 3 || out[2].N != 4 {
			t.Fatalf("%s: %d diagrams", c.format, len(out))
		}
		var all string
		for _, o := range out {
			all += o.Text
		}
		for _, w := range c.want {
			if !strings.Contains(all, w) {
				t.Errorf("%s: no %q in\n%s", c.format, w, all)
			}
		}
		ws := strings.Join(warns, "\n")
		for _, w := range c.warn {
			if !strings.Contains(ws, w) {
				t.Errorf("%s: no warning %q in\n%s", c.format, w, ws)
			}
		}
	}
}

// TestImportRefuses: unknown formats and diagrams are errors, not guesses.
func TestImportRefuses(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"a.txt", "x", "unknown format"},
		{"a.mmd", "pie\n\"a\": 1", "not read"},
		{"a.mmd", "mindmap\n  root", "si mindmap import"},
		{"a.sql", "SELECT 1;", "no CREATE TABLE"},
	} {
		if _, err := Import(c.name, []byte(c.src)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s %q: %v, want %q", c.name, c.src, err, c.want)
		}
	}
}
