package rules

type OpName string

const (
	OpEquals    OpName = "equals"
	OpNotEquals OpName = "notEquals"
)

type OpRegistry map[OpName]func(a, b string) bool

// TODO: Operations currently only support strings. If possible,
// this should be extended to handle more types. One of the
// challenges here may be type assertions/casting, which may
// carry certain performance tradeoffs.

// Ops defines the implementations for a given Operation
var Ops OpRegistry = OpRegistry{
	OpEquals:    func(a, b string) bool { return a == b },
	OpNotEquals: func(a, b string) bool { return a != b },
}
