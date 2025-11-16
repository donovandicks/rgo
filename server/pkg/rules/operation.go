package rules

import "slices"

type OpName string

const (
	OpEquals    OpName = "equals"
	OpNotEquals OpName = "notEquals"
	OpOneOf     OpName = "oneOf"
	OpAllOf     OpName = "allOf"
	OpExists    OpName = "exists"
	OpNotExists OpName = "notExists"
)

type OpRegistry map[OpName]func(a, b any) bool

// Exists exposes a convenience method to check if an operation is registered.
func (o OpRegistry) Exists(op OpName) bool {
	_, ok := o[op]
	return ok
}

// Ops defines the implementations for a given Operation.
var Ops OpRegistry = OpRegistry{
	OpExists:    func(a, b any) bool { return a != nil },
	OpNotExists: func(a, b any) bool { return a == nil },
	OpEquals:    func(a, b any) bool { return validateOperands(a, b) && a == b },
	OpNotEquals: func(a, b any) bool { return validateOperands(a, b) && a != b },
	// TODO: Validate operands when comparing slice elements or ensure that users
	// cannot define slices with complex types as elements.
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

// validateOperands checks if both operands are comparable at runtime.
func validateOperands(a, b any) bool {
	return isComparableRuntime(a) && isComparableRuntime(b)
}
