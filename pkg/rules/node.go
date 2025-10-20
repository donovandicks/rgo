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

func (n *Node) Hash() [32]byte {
	hasher := sha256.New()

	hasher.Write([]byte(n.Condition.StableString()))

	if n.HasEdges() {
		_, _ = fmt.Fprintf(hasher, "|%s|", n.Edges.Kind)

		childHashes := make([]string, len(n.Edges.Nodes))
		for idx, child := range n.Edges.Nodes {
			if child != nil {
				childHash := child.Hash()
				childHashes[idx] = hex.EncodeToString(childHash[:])
			}
		}

		slices.Sort(childHashes)
		for _, hash := range childHashes {
			_, _ = fmt.Fprintf(hasher, "%s|", hash)
		}
	}

	return sha256.Sum256(hasher.Sum(nil))
}
