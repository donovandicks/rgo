package rules

type EdgeKind string

const (
	EdgeAnd EdgeKind = "and"
	EdgeOr  EdgeKind = "or"
)

type Edges struct {
	Kind  EdgeKind `json:"kind" yaml:"kind" enum:"and,or" dependentRequired:"nodes"`
	Nodes []*Node  `json:"nodes" yaml:"nodes"`
}

// Count returns the number of nodes mapped by the current `Edges` object
func (e *Edges) Count() int { return len(e.Nodes) }

type Node struct {
	Condition Condition `json:"condition" yaml:"condition"`
	Edges     *Edges    `json:"edges,omitempty" yaml:"edges,omitempty"`
}

func (n *Node) HasEdges() bool {
	return n.Edges != nil && n.Edges.Count() > 0
}

func (n *Node) Eval(data map[string]any) bool {
	currResult := n.Condition.Eval(data)

	// TODO: Traverse the graph

	return currResult
}
