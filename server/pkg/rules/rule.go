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
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/donovandicks/rgo/server/internal/db"
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

const (
	MaxGraphSize int = 32
)

type EvalResult struct {
	Passed  bool        `json:"passed"`            // Whether the rule matched on the input data.
	Outcome *Outcome    `json:"outcome,omitempty"` // Outcomes of the evaluation, determined by the rule.
	Traces  []EvalTrace `json:"traces,omitempty"`  // Traces of the rule evaluation in order of conditions visited.
}

// Rule is a graph of condition nodes linked together to form a logical
// check that can be applied to arbitrary data.
type Rule struct {
	ID        *uuid.UUID `json:"id,omitempty" yaml:"id,omitempty"`                      // Unique identifier for a given rule. Only populated if it has been persisted.
	Name      string     `json:"name" yaml:"name"`                                      // Human readable name describing the rule's intended target(s).
	Hash      string     `json:"hash,omitempty" yaml:"hash,omitempty" required:"false"` // A unique 256-bit hash encoding the rule.
	Version   *int16     `json:"version,omitempty" yaml:"version,omitempty"`            // The current version of the rule.
	Graph     *Node      `json:"graph" yaml:"graph" required:"true"`                    // The node condition graph that encodes the rule's logic.
	Active    *bool      `json:"active,omitempty" yaml:"active,omitempty"`              // Whether the rule is available for evaluation.
	Outcome   *Outcome   `json:"outcome,omitempty" yaml:"outcome,omitempty"`            // Business outcomes for targets that match the rule.
	CreatedAt *time.Time `json:"createdAt,omitempty" yaml:"createdAt,omitempty"`        // When the rule was created.
	UpdatedAt *time.Time `json:"updatedAt,omitempty" yaml:"updatedAt,omitempty"`        // When the rule was updated.
}

// Eval executes the rule graph against the given data.
func (r *Rule) Eval(ctx context.Context, data map[string]any) *EvalResult {
	traces := []EvalTrace{}
	passed := r.Graph.Eval(data, &traces)

	result := &EvalResult{
		Passed: passed,
		Traces: traces,
	}

	if passed && r.Outcome != nil {
		result.Outcome = &Outcome{
			Static:  r.Outcome.Static,
			Dynamic: r.Outcome.Templatize(ctx, data),
		}
	}

	return result
}

func (r *Rule) Size() int {
	size := 0
	r.Graph.Walk(func(_ *Node) { size++ })
	return size
}

func (r *Rule) Validate() error {
	var errs ValidationErrors

	if strings.TrimSpace(r.Name) == "" {
		errs = append(errs, ValidationError{"$.name", CodeRequiredField, ErrRuleNameRequired})
	}

	if r.Graph == nil {
		errs = append(errs, ValidationError{"$.graph", CodeRequiredField, ErrRuleGraphRequired})
	}

	visited := make(map[*Node]bool)
	stack := make(map[*Node]bool)
	nodeCount := 0

	r.validateNode(r.Graph, "$.graph.root", visited, stack, &nodeCount, &errs)

	if nodeCount > MaxGraphSize {
		errs = append(errs, ValidationError{"$.graph", CodeGraphSizeExceeded, fmt.Sprintf("graph exceeds maximum node count (%d > %d)", nodeCount, MaxGraphSize)})
	}

	if r.Outcome != nil {
		r.Outcome.Validate("$.outcome", &errs)
	}

	if len(errs) > 0 {
		return errs
	}

	return nil
}

func (r *Rule) validateNode(n *Node, path string, visited, stack map[*Node]bool, count *int, errs *ValidationErrors) {
	if n == nil {
		return
	}

	if stack[n] {
		*errs = append(*errs, ValidationError{path, CodeCycleDetected, ErrRuleGraphHasCycle})
		return
	}

	if visited[n] {
		return
	}

	visited[n] = true
	stack[n] = true
	defer delete(stack, n)

	*count++

	n.Condition.Validate(path+".condition", errs)

	if n.Edges != nil {
		ePath := path + ".edges"

		if n.Edges.Kind != EdgeAnd && n.Edges.Kind != EdgeOr {
			*errs = append(*errs, ValidationError{ePath + ".kind", CodeInvalidEdgeKind, fmt.Sprintf("edge kind must be 'and' or 'or', got '%s'", n.Edges.Kind)})
		}

		if len(n.Edges.Nodes) == 0 {
			*errs = append(*errs, ValidationError{ePath + ".nodes", CodeEmptyEdges, ErrEdgeNodesMissing})
		}

		for idx, child := range n.Edges.Nodes {
			cPath := fmt.Sprintf("%s.nodes[%d]", ePath, idx)
			if child == nil {
				*errs = append(*errs, ValidationError{cPath, CodeEmptyNode, ErrEmptyNode})
				continue
			}
			r.validateNode(child, cPath, visited, stack, count, errs)
		}
	}
}

// GenerateHash generates a hash of the rule graph that can be used to compare
// two rules for equivalence. If two Rules have equal hashes, their
// conditions are equivalent.
func (r *Rule) GenerateHash() string {
	if r.Graph == nil {
		return ""
	}

	digest := r.Graph.Hash()
	return hex.EncodeToString(digest[:])
}

// ToORM converts the current Rule object into the Gorm model for a Rule.
func (r *Rule) ToORM() (*db.Rule, error) {
	graphJSON, err := json.Marshal(r.Graph)
	if err != nil {
		return nil, err
	}

	outcomeJSON, err := json.Marshal(r.Outcome)
	if err != nil {
		return nil, err
	}

	hash := r.GenerateHash()

	var version int16
	if r.Version != nil {
		version = max(*r.Version, 1)
	} else {
		version = 1
	}

	return &db.Rule{
		Name:    r.Name,
		Hash:    hash,
		Version: version,
		Rule:    datatypes.JSON(graphJSON),
		Outcome: datatypes.JSON(outcomeJSON),
	}, nil
}

// FromORM converts a given Gorm Rule into the API model for a Rule.
func (r *Rule) FromORM(rule *db.Rule) (*Rule, error) {
	parsed := uuid.MustParse(rule.ID.String())

	r.ID = &parsed
	isActive := !rule.DeletedAt.Valid
	r.Active = &isActive
	r.Name = rule.Name
	r.Hash = rule.Hash
	r.CreatedAt = &rule.CreatedAt
	r.UpdatedAt = &rule.UpdatedAt

	if err := json.Unmarshal(rule.Rule, &r.Graph); err != nil {
		return nil, err
	}

	if rule.Outcome != nil {
		if err := json.Unmarshal(rule.Outcome, &r.Outcome); err != nil {
			return nil, err
		}
	}

	return r, nil
}

// FromORM converts an ORM Rule into an API Rule.
func FromORM(rule *db.Rule) (*Rule, error) {
	return new(Rule).FromORM(rule)
}
