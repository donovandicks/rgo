package rules

import "slices"

type OpName string

const (
	OpEquals    OpName = "equals"
	OpNotEquals OpName = "notEquals"
	OpOneOf     OpName = "oneOf"
	OpAllOf     OpName = "allOf"
)

// TODO: Enhance type safety on operations

type OpRegistry map[OpName]func(a, b any) bool

// Ops defines the implementations for a given Operation.
var Ops OpRegistry = OpRegistry{
	OpEquals:    func(a, b any) bool { return a == b },
	OpNotEquals: func(a, b any) bool { return a != b },
	OpOneOf: func(a, b any) bool {
		haystack, ok := b.([]any)
		if !ok {
			return false
		}

		return slices.Contains(haystack, a)
	},
	OpAllOf: func(a, b any) bool {
		haystack, ok := b.([]any)
		if !ok {
			return false
		}

		for _, e := range haystack {
			if a != e {
				return false
			}
		}
		return true
	},
}
