package v2

import (
	"encoding/json"
	"fmt"
	"slices"
)

type EdgeKind int

const (
	EdgeKindUnset EdgeKind = iota
	EdgeKindAnd
	EdgeKindOr
)

var edgeKindNames = map[EdgeKind]string{
	EdgeKindUnset: "",
	EdgeKindAnd:   "and",
	EdgeKindOr:    "or",
}

func (ek EdgeKind) String() string { return edgeKindNames[ek] }

func (ek EdgeKind) MarshalJSON() ([]byte, error) { return json.Marshal(ek.String()) }

type OpCode int

const (
	OpCodeEquals OpCode = iota
	OpCodeNotEquals
)

var opCodeNames = map[OpCode]string{
	OpCodeEquals:    "equals",
	OpCodeNotEquals: "notEquals",
}

var opCodeFuncs = map[OpCode]func(a, b any) bool{
	OpCodeEquals:    func(a, b any) bool { return a == b },
	OpCodeNotEquals: func(a, b any) bool { return a != b },
}

func (oc OpCode) String() string { return opCodeNames[oc] }

func (oc OpCode) MarshalJSON() ([]byte, error) { return json.Marshal(oc.String()) }

func (oc OpCode) Apply(a, b any) bool { return opCodeFuncs[oc](a, b) }

type Condition struct {
	Attribute string `json:"attribute"`
	Operation OpCode `json:"operation"`
	TestValue any    `json:"testValue"`
}

func (c Condition) Apply(data map[string]any) bool {
	targetValue := data[c.Attribute]
	return c.Operation.Apply(c.TestValue, targetValue)
}

type Node struct {
	Condition Condition
	EdgeKind  EdgeKind
	Edges     map[int]struct{}
}

func (n Node) Evaluate(data map[string]any) bool {
	return n.Condition.Apply(data)
}

type Graph struct {
	Nodes []Node
}

func (g *Graph) AddNode(data Condition) int {
	g.Nodes = append(g.Nodes, Node{Condition: data})
	return len(g.Nodes) - 1
}

func (g *Graph) AddEdge(parent, child int, edgeKind EdgeKind) {
	if g.Nodes[parent].Edges == nil {
		g.Nodes[parent].Edges = make(map[int]struct{})
	}
	g.Nodes[parent].EdgeKind = edgeKind
	g.Nodes[parent].Edges[child] = struct{}{}
}

func (g *Graph) Evaluate(data map[string]any) bool {
	root := g.Nodes[0]
	result := root.Evaluate(data)
	if len(root.Edges) == 0 {
		return result
	}

	edgeResults := make([]bool, 0, len(root.Edges))
	for edgeIndex := range root.Edges {
		edge := g.Nodes[edgeIndex]
		edgeResults = append(edgeResults, edge.Evaluate(data))
	}

	switch kind := root.EdgeKind; kind {
	case EdgeKindAnd:
		return result && !slices.Contains(edgeResults, false)
	case EdgeKindOr:
		return result && slices.Contains(edgeResults, true)
	default:
		panic(fmt.Sprintf("unsupported edge kind: %s", kind))
	}
}

type nodeJSON struct {
	Condition Condition   `json:"condition"`
	EdgeKind  EdgeKind    `json:"edgeKind,omitempty"`
	Edges     []*nodeJSON `json:"edges,omitempty"`
}

type graphJSON struct {
	Graph *nodeJSON `json:"graph"`
}

func (g *Graph) serialize(nodes []Node) *nodeJSON {
	root := nodes[0]
	rootJSON := &nodeJSON{
		Condition: root.Condition,
		EdgeKind:  root.EdgeKind,
		Edges:     make([]*nodeJSON, len(root.Edges)),
	}

	for idx := range rootJSON.Edges {
		rootJSON.Edges[idx] = g.serialize(nodes[1:])
	}

	return rootJSON
}

func (g *Graph) MarshalJSON() ([]byte, error) {
	return json.Marshal(graphJSON{Graph: g.serialize(g.Nodes)})
}
