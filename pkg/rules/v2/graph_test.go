package v2_test

import (
	"encoding/json"
	"testing"

	v2 "github.com/donovandicks/rgo/pkg/rules/v2"
	"github.com/stretchr/testify/assert"
)

func TestGraph(t *testing.T) {
	g := v2.Graph{}

	parent := g.AddNode(v2.Condition{})
	assert.Equal(t, 0, parent, "parent not at 0: %v", g.Nodes)

	child := g.AddNode(v2.Condition{})
	assert.Equal(t, 1, child, "child not at 1: %v", g.Nodes)

	g.AddEdge(parent, child, v2.EdgeKindAnd)
	assert.Equal(t, 1, len(g.Nodes[parent].Edges), "edge not registered")
}

func TestGraphMarshal(t *testing.T) {
	g := v2.Graph{}

	parent := g.AddNode(v2.Condition{Attribute: "team", Operation: v2.OpCodeEquals, TestValue: "Gold Team"})
	child := g.AddNode(v2.Condition{Attribute: "title", Operation: v2.OpCodeNotEquals, TestValue: "Manager"})
	subChild := g.AddNode(v2.Condition{Attribute: "department", Operation: v2.OpCodeEquals, TestValue: "Engineering"})
	g.AddEdge(parent, child, v2.EdgeKindAnd)
	g.AddEdge(child, subChild, v2.EdgeKindAnd)

	serde, err := json.MarshalIndent(&g, "", "  ")
	assert.Nil(t, err, "error marshaling: %s", err)
	assert.Equal(t, `{
  "graph": {
    "condition": {
      "attribute": "team",
      "operation": "equals",
      "testValue": "Gold Team"
    },
    "edgeKind": "and",
    "edges": [
      {
        "condition": {
          "attribute": "title",
          "operation": "notEquals",
          "testValue": "Manager"
        },
        "edgeKind": "and",
        "edges": [
          {
            "condition": {
              "attribute": "department",
              "operation": "equals",
              "testValue": "Engineering"
            }
          }
        ]
      }
    ]
  }
}`, string(serde), "mismatch output")
}
