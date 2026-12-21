package deck

import (
	"fmt"
	"strings"
	"testing"
)

func TestState(t *testing.T) {
	d, probs := ParseDiagram("state", nil, "Placed → Paid on authorised\nPaid → Shipped on picked\nPlaced → Cancelled on timeout\nevent authorised\nevent picked\nevent nope")
	if len(probs) != 1 || !strings.Contains(probs[0], `no transition from Shipped on "nope"`) {
		t.Errorf("problems %q", probs)
	}
	nodes := elsOf(d, "si-dg-node")
	if len(nodes) != 4 || !strings.Contains(d.Els[nodes[0]].C, "si-dg-mid") || d.States[0][nodes[0]].C != "is-on" {
		t.Fatalf("nodes %v", nodes)
	}
	if d.States[2][nodes[2]].C != "is-on" || d.States[2][nodes[0]].C != "" || d.Steps[1] != "picked → Shipped" {
		t.Errorf("after picked: %+v, steps %q", d.States[2][nodes[2]], d.Steps)
	}
}

func TestStateUML(t *testing.T) {
	d, probs := ParseDiagram("state", nil, `[*] → Placed
Placed → Paid on authorised
Paid → Shipping on picked
state Shipping: Packed → Labelled → Handed over
Shipping → Delivered? on scanned
Delivered? → [*]: yes
Delivered? → Returned: no
fork Returned → Refund, Restock
join Refund, Restock → Closed
Placed: entry / reserve stock
event authorised
event picked
event Labelled
event scanned
event yes`)
	if len(probs) != 0 {
		t.Fatalf("problems %q", probs)
	}
	for c, n := range map[string]int{"is-start": 1, "is-end": 1, "si-dg-dec": 1, "si-dg-comp": 1, "si-dg-fork": 2} {
		if got := len(elsOf(d, c)); got != n {
			t.Errorf("%s: %d, want %d", c, got, n)
		}
	}
	want := []string{"authorised → Paid", "picked → Packed", "Labelled", "scanned → Delivered?", "yes → the end"}
	if strings.Join(d.Steps, "|") != strings.Join(want, "|") {
		t.Errorf("steps %q", d.Steps)
	}
	for i, e := range d.Els {
		if strings.Contains(e.C, "si-dg-node") && d.States[0][i].T == "Placed" && (d.States[0][i].U != "entry / reserve stock" || d.States[0][i].C != "is-on") {
			t.Errorf("Placed: %+v", d.States[0][i])
		}
	}
}

func TestFlowchart(t *testing.T) {
	d, probs := ParseDiagram("flowchart", nil, "Start → In stock?\nIn stock? → Pay: yes\nIn stock? → Wait: no\nWait → Pay\nPay → End\ntoken Start → In stock? → Pay → End → Nowhere")
	if len(probs) != 1 || !strings.Contains(probs[0], `"Nowhere" is not a box`) {
		t.Errorf("problems %q", probs)
	}
	if len(elsOf(d, "si-dg-dec")) != 1 || len(elsOf(d, "is-end")) != 0 && !strings.Contains(d.Els[elsOf(d, "si-dg-node")[0]].C, "is-end") {
		t.Error("a decision diamond, start and end pills")
	}
	tok := elsOf(d, "si-dg-token")
	if len(tok) != 1 || len(d.States) != 5 || d.States[0][tok[0]].O != 0 || d.States[3][tok[0]].O != 1 {
		t.Fatalf("the token moves one box per step: %d states", len(d.States))
	}
	if d.States[3][tok[0]].X == d.States[2][tok[0]].X {
		t.Error("the token moved")
	}
}

func TestFlowchartLanesShapesGroups(t *testing.T) {
	d, probs := ParseDiagram("flowchart", map[string]string{"direction": "down"}, "## Shop\nStart → Cart\nCart → Orders · db\n## Warehouse\nOrders --> Label · doc\nLabel ==> Ship\nShip ↔ Track · io\ngroup Out: Label, Ship\nfork Ship → A, B\njoin A, B → Done")
	if len(probs) != 0 {
		t.Fatalf("problems %q", probs)
	}
	swim := elsOf(d, "si-dg-swim")
	if len(swim) != 2 || d.States[0][swim[0]].T != "SHOP" || d.States[0][swim[1]].Y != d.States[0][swim[0]].Y {
		t.Errorf("two lanes side by side (direction=down): %v", swim)
	}
	for _, c := range []string{"is-db", "is-doc", "is-io", "si-dg-dash", "si-dg-thick", "si-dg-group"} {
		if len(elsOf(d, c)) != 1 {
			t.Errorf("one %s, got %d", c, len(elsOf(d, c)))
		}
	}
	if n := len(elsOf(d, "si-dg-fork")); n != 2 {
		t.Errorf("a fork and a join bar, got %d", n)
	}
	if d.Els[elsOf(d, "is-db")[0]].D == "" {
		t.Error("a shape has its outline")
	}
	if _, probs := ParseDiagram("flowchart", map[string]string{"direction": "up"}, "A → B"); len(probs) != 1 {
		t.Errorf("direction=up is a problem: %q", probs)
	}
	a, _ := ParseDiagram("activity", nil, "Start → Pick\nPick → End")
	if len(elsOf(a, "is-start")) != 1 || len(elsOf(a, "is-end")) != 1 || a.Kind != "activity" {
		t.Error("an activity starts with a dot and ends with a bullseye")
	}
}

func TestClass(t *testing.T) {
	d, probs := ParseDiagram("class", nil, "Order: id, total()\nLineItem: sku\nOrder has many LineItem\nCard is a Payment\nOrder uses Payment\nwhat is this:: nonsense here")
	if len(probs) != 1 {
		t.Errorf("problems %q", probs)
	}
	cards := elsOf(d, "si-dg-cls")
	if len(cards) != 4 || len(d.Els[cards[0]].Lines) != 3 || d.Els[cards[0]].Lines[1] != "" {
		t.Fatalf("cards %v", cards)
	}
	if len(elsOf(d, "si-dg-rel is-inherit")) != 1 || len(elsOf(d, "si-dg-rel is-uses")) != 1 {
		t.Error("an inheritance and a uses relation")
	}
	if len(d.States) != 4 || d.States[0][cards[1]].O != 0 || d.States[1][cards[1]].O != 1 {
		t.Error("one class per step")
	}
}

func TestClassUML(t *testing.T) {
	d, probs := ParseDiagram("class", nil, "interface Payment: +charge(amount: Money, by: Card): Receipt\nabstract Shape\nenum Status: PLACED, PAID\n«entity» Order: +id: UUID, -lines: List<Line, X>, static +count(): int · step 1\nOrder owns 1..* LineItem\nOrder has 0..1 Coupon\nOrder holds many Note\nCardPayment implements Payment\nShape <|-- Circle\nOrder ..> Status\npackage Shop: Order, LineItem")
	if len(probs) != 0 {
		t.Fatalf("problems %q", probs)
	}
	card := func(name string) DEl {
		for i, e := range d.Els {
			if e.K == "card" && d.States[len(d.States)-1][i].T == name {
				return e
			}
		}
		t.Fatalf("no card %s", name)
		return DEl{}
	}
	if p := card("Payment"); p.Stereo != "interface" || len(p.Lines) != 1 {
		t.Errorf("interface: %+v (a comma inside the brackets keeps one member)", p)
	}
	if card("Status").Stereo != "enumeration" || !strings.Contains(card("Shape").C, "is-abstract") || card("Order").Stereo != "entity" {
		t.Error("enum, abstract and a «stereotype»")
	}
	if o := card("Order").Lines; len(o) != 4 || o[2] != "" || o[1] != "-lines: List<Line, X>" {
		t.Errorf("Order's compartments %q", o)
	}
	for _, c := range []string{"is-owns", "is-holds", "is-implements", "is-inherit", "is-uses", "si-dg-pkg"} {
		if len(elsOf(d, c)) == 0 {
			t.Errorf("no %s", c)
		}
	}
	for i, e := range d.Els {
		if strings.Contains(e.C, "si-dg-rel is-owns") && d.States[len(d.States)-1][i].T != "1..*" {
			t.Errorf("owns: multiplicity %q", d.States[len(d.States)-1][i].T)
		}
		if strings.Contains(e.C, "si-dg-rel is-holds") && d.States[len(d.States)-1][i].T != "*" {
			t.Errorf("holds many: %q", d.States[len(d.States)-1][i].T)
		}
	}
	if d.States[0][elsOf(d, "si-dg-cls")[3]].O != 1 {
		t.Error("· step 1 shows Order in the first step")
	}
}

func TestUseCase(t *testing.T) {
	d, probs := ParseDiagram("usecase", nil, "actor Customer\nactor Courier\nsystem Parcel lockers: Send a parcel, Pay, Track, Pick up\nCustomer → Send a parcel, Track, Pick up\nCourier → Track\nSend a parcel includes Pay\nTrack extends Send a parcel\nCustomer → Complain")
	if len(probs) != 1 || !strings.Contains(probs[0], "Complain") {
		t.Errorf("problems %q", probs)
	}
	if len(elsOf(d, "is-case")) != 5 || len(elsOf(d, "si-dg-sys")) != 1 || len(elsOf(d, "si-dg-ucrel")) != 2 || len(elsOf(d, "si-dg-uclink")) != 5 {
		t.Error("five cases, a system, two dashed relations, five links")
	}
	if len(d.States) != 2 || d.Steps[0] != "Courier" {
		t.Errorf("one actor per step: %q", d.Steps)
	}
	pay := elsOf(d, "is-case")[1]
	if d.States[0][pay].O != 1 {
		t.Error("Pay comes with Send a parcel, which it is included by")
	}
}

func TestER(t *testing.T) {
	d, probs := ParseDiagram("er", nil, "Customer: id PK, email UK, name\nOrder: id PK, customer_id FK, placed_at\nLineItem: order_id FK, sku, qty\nCustomer 1 ── * Order: places\nOrder 1 -- 1..* LineItem: contains\nOrder 0..1 - many Ghost")
	if len(probs) != 1 || !strings.Contains(probs[0], `"Ghost" is not an entity`) {
		t.Errorf("problems %q", probs)
	}
	if len(elsOf(d, "si-dg-ent")) != 3 || len(elsOf(d, "si-dg-erel")) != 2 || len(elsOf(d, "si-dg-crow")) != 4 {
		t.Error("three entities, two relations, four ends")
	}
	if c := crowFoot("1..*", 0, 0, 0); !strings.Contains(c, "M0.0 -8.0") {
		t.Errorf("a crow's foot spreads at the edge: %s", c)
	}
}

func TestWBS(t *testing.T) {
	d, probs := ParseDiagram("wbs", nil, "- Lockers\n  - Design\n    - Research · 2d\n    - Screens · 3d\n  - Build · 8d\n- Second root")
	if len(probs) != 1 {
		t.Errorf("problems %q", probs)
	}
	boxes := elsOf(d, "si-dg-wb")
	if len(boxes) != 5 || d.States[len(d.States)-1][boxes[0]].U != "13 days" || d.States[len(d.States)-1][boxes[1]].U != "1 · 5 days" {
		t.Fatalf("boxes %v, root %+v", boxes, d.States[len(d.States)-1][boxes[0]])
	}
	if len(d.States) != 3 || d.States[0][boxes[1]].O != 0 || d.States[1][boxes[1]].O != 1 || d.States[1][boxes[2]].O != 0 {
		t.Error("one level per step")
	}
}

func TestStorymap(t *testing.T) {
	d, probs := ParseDiagram("storymap", nil, "## Find | Pay\nSearch · Filters | Card · Wallet\nrelease MVP: Search, Card, Ghost")
	if len(probs) != 1 || !strings.Contains(probs[0], `"ghost" is not a story`) {
		t.Errorf("problems %q", probs)
	}
	stories := elsOf(d, "si-dg-story")
	if len(stories) != 4 || len(d.Steps) != 2 || d.Steps[0] != "release MVP" || d.Steps[1] != "the rest" {
		t.Fatalf("stories %v steps %q", stories, d.Steps)
	}
	if d.States[1][stories[0]].O != 1 || d.States[1][stories[1]].O != 0 || d.States[2][stories[1]].O != 1 {
		t.Error("the MVP slice first, the rest after")
	}
}

// TestClassRelationAroundCards (DG-5): a relation whose straight line would
// cross another card goes around it; no relation line passes through a card
// that is not one of its two ends.
func TestClassRelationAroundCards(t *testing.T) {
	for _, src := range []string{
		"Hub: id\nA: x\nB: y\nC: z\nHub has A\nHub has B\nHub has C\nA uses C", // the same column, two rows apart
		"A: x\nB: y\nC: z\nD: w\nA has B\nB has C\nA uses C\nA has D\nD has C", // over a column
	} {
		d, probs := ParseDiagram("class", nil, src)
		if len(probs) != 0 {
			t.Fatalf("problems %q", probs)
		}
		type rect struct{ x, y, w, h float64 }
		var cards []rect
		for _, i := range elsOf(d, "si-dg-cls") {
			s := d.States[len(d.States)-1][i]
			cards = append(cards, rect{s.X, s.Y, s.W, s.H})
		}
		var rels []int
		for i, e := range d.Els {
			if strings.HasPrefix(e.C, "si-dg-rel ") {
				rels = append(rels, i)
			}
		}
		for _, i := range rels {
			var pts [][2]float64
			nums := strings.Fields(strings.NewReplacer("M", " ", "L", " ").Replace(d.Els[i].D))
			for k := 0; k+1 < len(nums); k += 2 {
				var x, y float64
				fmt.Sscan(nums[k], &x)
				fmt.Sscan(nums[k+1], &y)
				pts = append(pts, [2]float64{x, y})
			}
			for k := 0; k+1 < len(pts); k++ {
				p, q := pts[k], pts[k+1]
				for _, c := range cards {
					inside := 0
					for s := 1; s < 40; s++ { // interior points only: the ends touch their own cards
						t := float64(s) / 40
						x, y := p[0]+(q[0]-p[0])*t, p[1]+(q[1]-p[1])*t
						if x > c.x+2 && x < c.x+c.w-2 && y > c.y+2 && y < c.y+c.h-2 {
							inside++
						}
					}
					if inside > 3 && !(touches(p, c.x, c.y, c.w, c.h) || touches(q, c.x, c.y, c.w, c.h)) {
						t.Errorf("%q: relation %s crosses the card at %v", src, d.Els[i].D, c)
					}
				}
			}
		}
	}
}

func touches(p [2]float64, x, y, w, h float64) bool {
	return p[0] >= x-20 && p[0] <= x+w+20 && p[1] >= y-20 && p[1] <= y+h+20
}
