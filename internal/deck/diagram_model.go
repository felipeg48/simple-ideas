package deck

// DiagramModel is what a UML fence says, before any layout: the parsers of
// flowchart, activity, class, sequence, state, usecase and er fill it in as
// they read the lines, so converters (internal/diagram: Mermaid, PlantUML)
// read the same parse si draws from instead of reading the lines again.
// Names are as written; "[*]" is a state machine's start or end.
type DiagramModel struct {
	Nodes  []ModelNode
	Edges  []ModelEdge
	Lanes  []string     // flowchart swimlanes, in order
	Groups []ModelGroup // flowchart groups, class packages, usecase systems, state composites (members in chain order)
	Steps  []string     // build steps that no other format can say: token lines, event names, class step numbers
	Msgs   []ModelMsg   // a sequence diagram's lines, in order
}

// ModelNode is a box, class, entity, actor, use case, state or party.
//
// Shape: a flowchart's resolved shape (box, decision, terminal, io, db, doc,
// sub, prep, note, manual, delay) or bar (a fork/join bar, named "\x00barN");
// usecase: actor or case; sequence: the party's icon (actor, database, …)
// or "". Kind: a class's interface, abstract, enum or stereotype. Members: a
// class's members, an entity's attributes, a state's actions. Lane: a
// flowchart lane index (-1 none). Created: a sequence party drawn where it
// first takes part.
type ModelNode struct {
	Name, Shape, Kind string
	Members           []string
	Lane              int
	Created           bool
}

// ModelEdge is an arrow or relation from From to To.
//
// Flowchart: Style "" (solid), dash, thick, both. Class: Kind has, owns,
// holds, is, implements, uses, link and Mult at To. ER: MultFrom and Mult.
// Usecase: Kind link, includes, extends. State: Label the event, Guard.
type ModelEdge struct {
	From, To, Label, Style, Kind, Mult, MultFrom, Guard string
}

// ModelGroup is a named set of nodes.
type ModelGroup struct {
	Name  string
	Nodes []string
}

// ModelMsg is one sequence line: msg, note, destroy, open (a fragment, Op
// alt, loop, …, Text its condition), else (Text), end.
type ModelMsg struct {
	Kind, From, To, Text, Badge, Op string
	Reply, Async                    bool
}

// IsBar reports whether a model node name is a fork/join bar.
func IsBar(name string) bool { return len(name) > 4 && name[:4] == "\x00bar" }
