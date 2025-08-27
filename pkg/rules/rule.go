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
//	 rule := Rule{
//			Name: "Medium or Small"
//			Graph: &Node{
//				Condition: {
//					Attribute: "size"
//					Operation: OpEquals,
//					TestValue: "small",
//				}
//				Edges: {
//					EdgeKind: EdgeOr,
//					Nodes: []Node{
//						{
//							Condition: {
//								Attribute: "size",
//								Operation: OpEquals,
//								TestValue: "medium",
//							}
//						}
//					}
//				}
//			}
//		}
//
// ```
package rules

type Rule struct {
	Name  string `json:"name" yaml:"name"`
	Graph *Node  `json:"graph" yaml:"graph"`
}
