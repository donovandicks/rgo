package v2

import (
	"encoding/json"
	"fmt"
	"slices"
)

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

func (g *Graph) deserialize(node *nodeJSON) int {
	parent := g.AddNode(node.Condition)
	for _, edge := range node.Edges {
		child := g.deserialize(edge)
		g.AddEdge(parent, child, node.EdgeKind)
	}
	return parent
}

func (g *Graph) MarshalJSON() ([]byte, error) {
	return json.Marshal(graphJSON{Graph: g.serialize(g.Nodes)})
}

func (g *Graph) UnmarshalJSON(data []byte) error {
	var graphJSON graphJSON
	if err := json.Unmarshal(data, &graphJSON); err != nil {
		return err
	}

	g.deserialize(graphJSON.Graph)
	return nil
}

func (g *Graph) Hash() string {
	root := g.Nodes[0]
	return root.Hash(g.Nodes)
}
