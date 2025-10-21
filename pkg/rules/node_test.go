//go:build unit

package rules_test

import (
	"testing"

	"github.com/donovandicks/rgo/pkg/rules"
	"github.com/stretchr/testify/assert"
)

func TestNode_HasEdges(t *testing.T) {
	cases := map[string]struct {
		node     rules.Node
		expected bool
	}{
		"node with nil edges": {
			node:     rules.Node{Condition: rules.NewCondition("team", rules.OpEquals, "Gold")},
			expected: false,
		},
		"node with empty edges": {
			node: rules.Node{
				Condition: rules.NewCondition("team", rules.OpEquals, "Gold"),
				Edges:     &rules.Edges{Kind: rules.EdgeAnd, Nodes: []*rules.Node{}},
			},
			expected: false,
		},
		"node with one edge": {
			node: rules.Node{
				Condition: rules.NewCondition("team", rules.OpEquals, "Gold"),
				Edges: &rules.Edges{
					Kind: rules.EdgeAnd,
					Nodes: []*rules.Node{
						{Condition: rules.NewCondition("dept", rules.OpEquals, "Engineering")},
					},
				},
			},
			expected: true,
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			actual := tc.node.HasEdges()
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestNode_Eval_AND(t *testing.T) {
	cases := map[string]struct {
		node     rules.Node
		data     map[string]any
		expected bool
	}{
		"current true, all children true": {
			node: rules.Node{
				Condition: rules.NewCondition("team", rules.OpEquals, "Gold"),
				Edges: &rules.Edges{
					Kind: rules.EdgeAnd,
					Nodes: []*rules.Node{
						{Condition: rules.NewCondition("dept", rules.OpEquals, "Engineering")},
						{Condition: rules.NewCondition("active", rules.OpEquals, true)},
					},
				},
			},
			data:     map[string]any{"team": "Gold", "dept": "Engineering", "active": true},
			expected: true,
		},
		"current true, one child false": {
			node: rules.Node{
				Condition: rules.NewCondition("team", rules.OpEquals, "Gold"),
				Edges: &rules.Edges{
					Kind: rules.EdgeAnd,
					Nodes: []*rules.Node{
						{Condition: rules.NewCondition("dept", rules.OpEquals, "Engineering")},
						{Condition: rules.NewCondition("active", rules.OpEquals, true)},
					},
				},
			},
			data:     map[string]any{"team": "Gold", "dept": "Sales", "active": true},
			expected: false,
		},
		"current false, children true": {
			node: rules.Node{
				Condition: rules.NewCondition("team", rules.OpEquals, "Gold"),
				Edges: &rules.Edges{
					Kind: rules.EdgeAnd,
					Nodes: []*rules.Node{
						{Condition: rules.NewCondition("dept", rules.OpEquals, "Engineering")},
					},
				},
			},
			data:     map[string]any{"team": "Silver", "dept": "Engineering"},
			expected: false,
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			actual := tc.node.Eval(tc.data)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestNode_Eval_OR(t *testing.T) {
	cases := map[string]struct {
		node     rules.Node
		data     map[string]any
		expected bool
	}{
		"current true, at least one child true": {
			node: rules.Node{
				Condition: rules.NewCondition("team", rules.OpEquals, "Gold"),
				Edges: &rules.Edges{
					Kind: rules.EdgeOr,
					Nodes: []*rules.Node{
						{Condition: rules.NewCondition("dept", rules.OpEquals, "Engineering")},
						{Condition: rules.NewCondition("dept", rules.OpEquals, "Sales")},
					},
				},
			},
			data:     map[string]any{"team": "Gold", "dept": "Engineering"},
			expected: true,
		},
		"current true, all children false": {
			node: rules.Node{
				Condition: rules.NewCondition("team", rules.OpEquals, "Gold"),
				Edges: &rules.Edges{
					Kind: rules.EdgeOr,
					Nodes: []*rules.Node{
						{Condition: rules.NewCondition("dept", rules.OpEquals, "Engineering")},
						{Condition: rules.NewCondition("dept", rules.OpEquals, "Sales")},
					},
				},
			},
			data:     map[string]any{"team": "Gold", "dept": "Support"},
			expected: false,
		},
		"current false, child true": {
			node: rules.Node{
				Condition: rules.NewCondition("team", rules.OpEquals, "Gold"),
				Edges: &rules.Edges{
					Kind: rules.EdgeOr,
					Nodes: []*rules.Node{
						{Condition: rules.NewCondition("dept", rules.OpEquals, "Engineering")},
					},
				},
			},
			data:     map[string]any{"team": "Silver", "dept": "Engineering"},
			expected: false,
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			actual := tc.node.Eval(tc.data)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestNode_Eval_InvalidEdgeKind(t *testing.T) {
	node := rules.Node{
		Condition: rules.NewCondition("team", rules.OpEquals, "Gold"),
		Edges: &rules.Edges{
			Kind: "invalid",
			Nodes: []*rules.Node{
				{Condition: rules.NewCondition("dept", rules.OpEquals, "Engineering")},
			},
		},
	}

	assert.Panics(t, func() {
		node.Eval(map[string]any{"team": "Gold", "dept": "Engineering"})
	})
}

func TestNode_Hash_ChildOrderIndependence(t *testing.T) {
	child1 := &rules.Node{Condition: rules.NewCondition("dept", rules.OpEquals, "Engineering")}
	child2 := &rules.Node{Condition: rules.NewCondition("active", rules.OpEquals, true)}

	node1 := &rules.Node{
		Condition: rules.NewCondition("team", rules.OpEquals, "Gold"),
		Edges: &rules.Edges{
			Kind:  rules.EdgeAnd,
			Nodes: []*rules.Node{child1, child2},
		},
	}

	node2 := &rules.Node{
		Condition: rules.NewCondition("team", rules.OpEquals, "Gold"),
		Edges: &rules.Edges{
			Kind:  rules.EdgeAnd,
			Nodes: []*rules.Node{child2, child1},
		},
	}

	hash1 := node1.Hash()
	hash2 := node2.Hash()

	assert.Equal(t, hash1, hash2, "hashes should be equal regardless of child order")
}

func TestEdges_Count(t *testing.T) {
	cases := map[string]struct {
		edges    rules.Edges
		expected int
	}{
		"empty edges": {
			edges:    rules.Edges{Kind: rules.EdgeAnd, Nodes: []*rules.Node{}},
			expected: 0,
		},
		"one node": {
			edges: rules.Edges{
				Kind:  rules.EdgeAnd,
				Nodes: []*rules.Node{{Condition: rules.NewCondition("a", rules.OpEquals, "b")}},
			},
			expected: 1,
		},
		"multiple nodes": {
			edges: rules.Edges{
				Kind: rules.EdgeOr,
				Nodes: []*rules.Node{
					{Condition: rules.NewCondition("a", rules.OpEquals, "b")},
					{Condition: rules.NewCondition("c", rules.OpEquals, "d")},
				},
			},
			expected: 2,
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			actual := tc.edges.Count()
			assert.Equal(t, tc.expected, actual)
		})
	}
}
