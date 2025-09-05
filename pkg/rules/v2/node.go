package v2

import (
	"fmt"
	"slices"
	"strings"
)

type Condition struct {
	Attribute string `json:"attribute"`
	Operation OpCode `json:"operation"`
	TestValue any    `json:"testValue"`
}

func (c Condition) Apply(data map[string]any) bool {
	targetValue := data[c.Attribute]
	return c.Operation.Apply(c.TestValue, targetValue)
}

func (c Condition) Hash() string {
	return fmt.Sprintf("%s_%s_%v", c.Attribute, c.Operation, c.TestValue)
}

type Node struct {
	Condition Condition        `json:"condition"`
	EdgeKind  EdgeKind         `json:"edgeKind"`
	Edges     map[int]struct{} `json:"edges"`
}

func (n Node) Evaluate(data map[string]any) bool {
	return n.Condition.Apply(data)
}

func (n Node) HasEdges() bool { return len(n.Edges) > 0 }

func (n Node) Hash(nodes []Node) string {
	if !n.HasEdges() {
		return n.Condition.Hash()
	}

	hashes := make([]string, 0, len(n.Edges)+2)
	hashes = append(hashes, n.EdgeKind.String())
	hashes = append(hashes, n.Condition.Hash())
	for edgeIndex := range n.Edges {
		edge := nodes[edgeIndex]
		hashes = append(hashes, edge.Hash(nodes))
	}

	slices.Sort(hashes)
	return strings.Join(hashes, "_")
}

func (g *Graph) Hash() string {
	root := g.Nodes[0]
	return root.Hash(g.Nodes)
}
