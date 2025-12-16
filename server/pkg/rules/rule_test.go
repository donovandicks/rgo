//go:build unit

package rules_test

import (
	"context"
	"errors"
	"testing"

	"github.com/donovandicks/rgo/server/pkg/rules"
	"github.com/stretchr/testify/assert"
)

func BenchmarkRuleEval(b *testing.B) {
	rule := rules.Rule{
		Graph: &rules.Node{
			Condition: rules.NewCondition("team", rules.OpEquals, "Gold Team"),
		},
	}

	data := map[string]any{"team": "Gold Team", "jobTitle": "Software Engineer"}

	var result bool
	for b.Loop() {
		result = rule.Eval(context.Background(), data).Passed
	}

	assert.True(b, result)
}

func TestRule_validate(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		rule     rules.Rule
		expected rules.ValidationErrors
	}{
		"valid rule with all elements": {
			rules.Rule{
				Name: "Rule XYZ",
				Outcome: &rules.Outcome{
					Static:  map[string][]string{"groups": {"dept-engineering"}},
					Dynamic: map[string][]string{"groups": {"team-{{.team}}"}},
				},
				Graph: &rules.Node{
					Condition: rules.Condition{Attribute: "team", Operation: rules.OpEquals, TestValue: "Gold Team"},
					Edges: &rules.Edges{
						Kind: rules.EdgeAnd,
						Nodes: []*rules.Node{
							{
								Condition: rules.Condition{Attribute: "department", Operation: rules.OpOneOf, TestValue: []string{"Engineering", "Solutions"}},
							},
						},
					},
				},
			},
			nil,
		},
		"empty rule": {
			rules.Rule{},
			rules.ValidationErrors{
				{Path: "$.name", Code: 1, Message: "rule name is required and cannot be empty"},
				{Path: "$.graph", Code: 1, Message: "rule graph is required"},
			},
		},
		"invalid node and edge construction": {
			rules.Rule{
				Name: "xyz",
				Graph: &rules.Node{
					Edges: &rules.Edges{
						Kind: "other",
					},
				},
			},
			rules.ValidationErrors{
				{
					Path:    "$.graph.root.condition.attribute",
					Code:    1,
					Message: "attribute is required and cannot be empty",
				},
				{
					Path:    "$.graph.root.condition.operation",
					Code:    1,
					Message: "operation is required and cannot be empty",
				},
				{
					Path:    "$.graph.root.edges.kind",
					Code:    9,
					Message: "edge kind must be 'and' or 'or', got 'other'",
				},
				{
					Path:    "$.graph.root.edges.nodes",
					Code:    8,
					Message: "edges must contain at least one node",
				},
			},
		},
		"node cycle": {
			(func() rules.Rule {
				node := &rules.Node{Condition: rules.NewCondition("team", rules.OpEquals, "Gold Team")}
				node.Edges = &rules.Edges{
					Kind:  "and",
					Nodes: []*rules.Node{node},
				}
				return rules.Rule{
					Name:  "Test",
					Graph: node,
				}
			})(),
			rules.ValidationErrors{
				{
					Path:    "$.graph.root.edges.nodes[0]",
					Code:    7,
					Message: "rule graph cannot contain a cycle",
				},
			},
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			actual := tc.rule.Validate()

			if tc.expected == nil {
				assert.Nil(t, actual)
			} else {
				assert.NotNil(t, actual)
				var errs rules.ValidationErrors
				assert.True(t, errors.As(actual, &errs))
				compareErrors(t, errs, tc.expected)
			}
		})
	}
}

func TestRule_Eval(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		rule            rules.Rule
		data            map[string]any
		expectedResult  bool
		expectedOutcome *rules.Outcome
		expectedTraces  []rules.EvalTrace
	}{
		"rule with outcome": {
			rule: rules.Rule{
				Graph: &rules.Node{
					Condition: rules.NewCondition("team", rules.OpEquals, "Gold Team"),
				},
				Outcome: &rules.Outcome{
					Static:  map[string][]string{"groups": {"dept-engineering"}},
					Dynamic: map[string][]string{"groups": {"team-{{.team}}"}},
				},
			},
			data:           map[string]any{"team": "Gold Team"},
			expectedResult: true,
			expectedOutcome: &rules.Outcome{
				Static:  map[string][]string{"groups": {"dept-engineering"}},
				Dynamic: map[string][]string{"groups": {"team-Gold Team"}},
			},
		},
		"rule without outcome": {
			rule: rules.Rule{
				Graph: &rules.Node{
					Condition: rules.NewCondition("team", rules.OpEquals, "Gold Team"),
				},
			},
			data:            map[string]any{"team": "Gold Team"},
			expectedResult:  true,
			expectedOutcome: nil,
		},
		"rule with nested conditions": {
			data:            map[string]any{"department": "Engineering", "team": "Gold Team"},
			expectedResult:  true,
			expectedOutcome: nil,
			expectedTraces: []rules.EvalTrace{
				{
					Condition: &rules.Condition{
						Attribute: "department",
						Operation: "equals",
						TestValue: "Engineering",
					},
					ActualValue: "Engineering",
					Result:      true,
				},
				{
					Condition: &rules.Condition{
						Attribute: "team",
						Operation: "equals",
						TestValue: "Gold Team",
					},
					ActualValue: "Gold Team",
					Result:      true,
				},
			},
			rule: rules.Rule{
				Graph: &rules.Node{
					Condition: rules.NewCondition("department", rules.OpEquals, "Engineering"),
					Edges: &rules.Edges{
						Kind: rules.EdgeAnd,
						Nodes: []*rules.Node{
							{
								Condition: rules.NewCondition("team", rules.OpEquals, "Gold Team"),
								Edges: &rules.Edges{
									Kind: rules.EdgeOr,
									Nodes: []*rules.Node{
										{
											Condition: rules.NewCondition("team", rules.OpEquals, "Silver Team"),
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			result := tc.rule.Eval(context.Background(), tc.data)

			assert.Equal(t, tc.expectedResult, result.Passed)
			assert.Equal(t, tc.expectedOutcome, result.Outcome)

			if tc.expectedTraces != nil {
				assert.ElementsMatch(t, tc.expectedTraces, result.Traces)
			}
		})
	}
}

func TestRule_size(t *testing.T) {
	t.Parallel()

	root := &rules.Node{Condition: rules.NewCondition("team", rules.OpEquals, "Gold")}
	current := root

	for range 32 {
		next := &rules.Node{Condition: rules.NewCondition("team", rules.OpEquals, "Gold")}
		current.Edges = &rules.Edges{Kind: rules.EdgeAnd, Nodes: []*rules.Node{next}}
		current = next
	}

	rule := rules.Rule{
		Name:  "Large Graph",
		Graph: root,
	}

	assert.Equal(t, 33, rule.Size())
}

func TestRule_graphSizeExceeded(t *testing.T) {
	t.Parallel()

	root := &rules.Node{Condition: rules.NewCondition("team", rules.OpEquals, "Gold")}
	current := root

	for range 32 {
		next := &rules.Node{Condition: rules.NewCondition("team", rules.OpEquals, "Gold")}
		current.Edges = &rules.Edges{Kind: rules.EdgeAnd, Nodes: []*rules.Node{next}}
		current = next
	}

	rule := rules.Rule{
		Name:  "Large Graph",
		Graph: root,
	}

	err := rule.Validate()
	assert.NotNil(t, err)

	var verrs rules.ValidationErrors
	assert.True(t, errors.As(err, &verrs))
	found := false
	for _, e := range verrs {
		if e.Code == rules.CodeGraphSizeExceeded {
			found = true
			break
		}
	}
	assert.True(t, found, "expected CodeGraphSizeExceeded error")
}

func TestRule_emptyChildNode(t *testing.T) {
	t.Parallel()

	rule := rules.Rule{
		Name: "Rule with nil child",
		Graph: &rules.Node{
			Condition: rules.NewCondition("team", rules.OpEquals, "Gold Team"),
			Edges: &rules.Edges{
				Kind:  rules.EdgeAnd,
				Nodes: []*rules.Node{nil},
			},
		},
	}

	err := rule.Validate()
	assert.NotNil(t, err)

	var verrs rules.ValidationErrors
	assert.True(t, errors.As(err, &verrs))
	found := false
	for _, e := range verrs {
		if e.Code == rules.CodeEmptyNode && e.Path == "$.graph.root.edges.nodes[0]" {
			found = true
			break
		}
	}
	assert.True(t, found, "expected CodeEmptyNode error at $.graph.root.edges.nodes[0]")
}

func TestRule_GenerateHashNilGraph(t *testing.T) {
	t.Parallel()

	rule := rules.Rule{Name: "Empty Rule"}
	hash := rule.GenerateHash()
	assert.Equal(t, "", hash)
}

func TestRule_hash(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		a        rules.Rule
		b        rules.Rule
		expected bool
	}{
		"rules with equal conditions have equal hashes": {
			a: rules.Rule{
				Name: "Rule 1",
				Graph: &rules.Node{
					Condition: rules.Condition{"Team", rules.OpEquals, "Gold Team"},
				},
			},
			b: rules.Rule{
				Name: "Rule 2",
				Graph: &rules.Node{
					Condition: rules.Condition{"Team", rules.OpEquals, "Gold Team"},
				},
			},
			expected: true,
		},
		"rules with different conditions have different hashes": {
			a: rules.Rule{
				Name: "Rule 1",
				Graph: &rules.Node{
					Condition: rules.Condition{"Team", rules.OpEquals, "Gold Team"},
				},
			},
			b: rules.Rule{
				Name: "Rule 2",
				Graph: &rules.Node{
					Condition: rules.Condition{"Team", rules.OpNotEquals, "Gold Team"},
				},
			},
			expected: false,
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			hashA := tc.a.GenerateHash()
			hashB := tc.b.GenerateHash()
			assert.Equal(t, tc.expected, hashA == hashB)
		})
	}
}
