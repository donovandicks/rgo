package rules

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
)

type EdgeKind string

const (
	EdgeAnd EdgeKind = "and"
	EdgeOr  EdgeKind = "or"
)

// Edges represents the connections that one Node has with others.
type Edges struct {
	Kind  EdgeKind `json:"kind" yaml:"kind" enum:"and,or" dependentRequired:"nodes"` // The predicate quanitifer (and|or) used to combine the results of current node with its edges.
	Nodes []*Node  `json:"nodes" yaml:"nodes"`                                       // The list of nodes that the current node has an edge with.
}

// Count returns the number of nodes mapped by the current `Edges` object
func (e *Edges) Count() int { return len(e.Nodes) }

type Node struct {
	Condition Condition `json:"condition" yaml:"condition"`
	Edges     *Edges    `json:"edges,omitempty" yaml:"edges,omitempty"`
}

// HasEdges returns true if the current node has at least 1 edge.
func (n *Node) HasEdges() bool {
	return n.Edges != nil && n.Edges.Count() > 0
}

// Eval traverses the graph, evaluating the condition at each
// node against the given data.
func (n *Node) Eval(data map[string]any) bool {
	currResult := n.Condition.Eval(data)
	if !n.HasEdges() {
		return currResult
	}

	edgeResults := make([]bool, n.Edges.Count())
	for i, edge := range n.Edges.Nodes {
		edgeResults[i] = edge.Eval(data)
	}

	switch kind := n.Edges.Kind; kind {
	case EdgeAnd:
		return currResult && !slices.Contains(edgeResults, false)
	case EdgeOr:
		return currResult && slices.Contains(edgeResults, true)
	default:
		// Unreachable
		panic(fmt.Sprintf("unknown EdgeKind '%v'", kind))
	}
}

func (n *Node) hash(memo map[*Node]string) string {
	if hash, ok := memo[n]; ok {
		return hash
	}

	hasher := sha256.New()
	if !n.HasEdges() {
		hasher.Write([]byte(n.Condition.Hash()))
	} else {
		// Write the kind first to make it easier to preserve commutativity in the hashed value
		// e.g. (AND COND1 COND2) vs. (COND1 AND COND2)
		hasher.Write([]byte(n.Edges.Kind))

		hashes := make([]string, n.Edges.Count()+1)
		// Write all edge hashes
		for i, edge := range n.Edges.Nodes {
			if edge != nil {
				hashes[i] = edge.Condition.Hash()
			}
		}

		// Write the current hash
		hashes[len(hashes)-1] = n.Condition.Hash()

		// Sort the hashes to ignore the order of the current edge conditions
		slices.Sort(hashes)

		for _, hash := range hashes {
			hasher.Write([]byte(hash))
		}
	}

	encoded := hex.EncodeToString(hasher.Sum(nil))
	memo[n] = encoded
	return encoded
}
