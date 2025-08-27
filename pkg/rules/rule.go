// Package rules defines the core types behaviors for the Rule data structure
//
// A Rule is an acyclic graph of Conditions, where a Condition is a single
// comparison operation, such as `a == b`. Comparisons are performed on a
// given test value and an actual value retrieved from some data by the
// given attribute. For example, the following Condition checks whether the
// value of the attribute `size` is `medium`:
//
// ```go
//
//	Condition{
//		Attribute: "size",
//		Operation: OpEquals,
//		TestValue: "medium",
//	}
//
// ```
//
// Conditions can be combined via an Edge, which is either 'and' or 'or'.
// For instance, the expression `data.size == "small" || data.size == "medium"`
// can be expressed as the following rule:
//
// ```go
//
//	Node{
//		Condition: {
//			Attribute: "size"
//			Operation: OpEquals,
//			TestValue: "small",
//		}
//		Edges: {
//			EdgeKind: EdgeOr,
//			Nodes: []Node{
//				{
//					Condition: {
//						Attribute: "size",
//						Operation: OpEquals,
//						TestValue: "medium",
//					}
//				}
//			}
//		}
//	}
//
// ```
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
