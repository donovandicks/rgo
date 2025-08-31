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

import (
	"encoding/json"

	"github.com/donovandicks/rgo/internal/db"
	"gorm.io/datatypes"
)

type Rule struct {
	Name  string `json:"name" yaml:"name"`
	Graph *Node  `json:"graph" yaml:"graph"`
}

// Eval executes the rule graph against the given data.
func (r *Rule) Eval(data map[string]any) bool {
	return r.Graph.Eval(data)
}

// ToORM converts the current Rule object into the Gorm model for a Rule.
func (r *Rule) ToORM() (*db.Rule, error) {
	graphJSON, err := json.Marshal(r.Graph)
	if err != nil {
		return nil, err
	}

	return &db.Rule{
		Name: r.Name,
		Rule: datatypes.JSON(graphJSON),
	}, nil
}

// FromORM converst a given Gorm Rule into the API model for a Rule.
func (r *Rule) FromORM(rule *db.Rule) (*Rule, error) {
	r.Name = rule.Name
	if err := json.Unmarshal(rule.Rule, &r.Graph); err != nil {
		return nil, err
	}

	return r, nil
}

func FromORM(rule *db.Rule) (*Rule, error) {
	r := &Rule{}
	return r.FromORM(rule)
}
