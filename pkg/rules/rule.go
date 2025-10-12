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

// Rule is a graph of condition nodes linked together to form a logical
// check that can be applied to arbitrary data.
type Rule struct {
	ID      string   `json:"id,omitempty" yaml:"id,omitempty"`                      // Unique identifier for a given rule. Only populated if it has been persisted.
	Hash    string   `json:"hash,omitempty" yaml:"hash,omitempty" required:"false"` // A unique 256-bit hash encoding the rule.
	Name    string   `json:"name" yaml:"name"`                                      // Human readable name describing the rule's intended target(s).
	Graph   *Node    `json:"graph" yaml:"graph" required:"true"`                    // The node condition graph that encodes the rule's logic.
	Active  *bool    `json:"active,omitempty" yaml:"active,omitempty"`              // Whether the rule is available for evaluation.
	Outcome *Outcome `json:"outcome,omitempty" yaml:"outcome,omitempty"`            // Business outcomes for targets that match the rule.
}

// Eval executes the rule graph against the given data.
func (r *Rule) Eval(data map[string]any) (bool, *Outcome) {
	result := r.Graph.Eval(data)
	if r.Outcome == nil {
		return result, nil
	}

	return result, &Outcome{
		Static:  r.Outcome.Static,
		Dynamic: r.Outcome.Templatize(data),
	}
}

// GenerateHash generates a hash of the rule graph that can be used to compare
// two rules for equivalence. If two Rules have equal hashes, their
// conditions are equivalent.
func (r *Rule) GenerateHash() string {
	return r.Graph.hash(make(map[*Node]string))
}

// ToORM converts the current Rule object into the Gorm model for a Rule.
func (r *Rule) ToORM() (*db.Rule, error) {
	graphJSON, err := json.Marshal(r.Graph)
	if err != nil {
		return nil, err
	}

	hash := r.GenerateHash()
	id := hash[:12]

	return &db.Rule{
		ID:   id,
		Name: r.Name,
		Rule: datatypes.JSON(graphJSON),
		Hash: hash,
	}, nil
}

// FromORM converts a given Gorm Rule into the API model for a Rule.
func (r *Rule) FromORM(rule *db.Rule) (*Rule, error) {
	r.ID = rule.ID
	isActive := !rule.DeletedAt.Valid
	r.Active = &isActive
	r.Name = rule.Name
	r.Hash = rule.Hash
	if err := json.Unmarshal(rule.Rule, &r.Graph); err != nil {
		return nil, err
	}

	return r, nil
}

// FromORM converts an ORM Rule into an API Rule.
func FromORM(rule *db.Rule) (*Rule, error) {
	return new(Rule).FromORM(rule)
}
