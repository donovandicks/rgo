package rules

import (
	"encoding/json"
	"sync"
)

var RuleSchema = sync.OnceValue(func() map[string]any {
	var schema map[string]any
	_ = json.Unmarshal([]byte(JSONSchema), &schema)
	return schema
})

const (
	// An adjusted JSON schema representation of the Rule data structure.
	// The schema is not as strict as the in-language representation due
	// to limitations of AI model providers.
	JSONSchema = `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"name": {
			"type": "string",
			"description": "The name of the rule."
		},
		"graph": {
			"$ref": "#/$defs/Node"
		}
	},
	"required": [
		"name",
		"graph"
	],
	"$defs": {
	  "Node": {
			"type": "object",
			"description": "A single node in a rule graph, containing a condition and, optionally, edges to other nodes in the graph.",
			"additionalProperties": false,
			"properties": {
				"condition": {
					"$ref": "#/$defs/Condition"
				},
				"edges": {
					"$ref": "#/$defs/Edges"
				}
			},
			"required": [
				"condition",
				"edges"
			]
		},
		"Condition": {
			"type": "object",
			"additionalProperties": false,
			"properties": {
				"attribute": {
					"type": "string",
					"description": "The name of a property in an object whose value is being tested against the testValue"
				},
				"operation": {
					"type": "string",
					"enum": [ "equals", "notEquals", "oneOf", "anyOf" ]
				},
				"testValue": {
					"anyOf": [
						{ "type": "string" },
						{
							"type": "array",
							"items": {
								"type": "string"
							}
						}
					]
				}
			},
			"required": [
				"attribute",
				"operation",
				"testValue"
			]
		},
		"Edges": {
			"type": [ "object", "null" ],
			"additionalProperties": false,
			"properties": {
				"kind": {
					"type": "string",
					"enum": [ "and", "or" ]
				},
				"nodes": {
					"type": [ "array", "null" ],
					"items": {
						"$ref": "#/$defs/Node"
					}
				}
			},
			"required": [
				"kind",
				"nodes"
			]
		}
	}
}
`
)
