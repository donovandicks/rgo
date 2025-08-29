package rules

// Condition defines an individual condition in a rule.
type Condition struct {
	// Attribute is the name of a specific field to search for the test value
	Attribute string `json:"attribute" yaml:"attribute"`
	// Operation defines how the test value should be compared to the actual value
	Operation OpName `json:"operation" yaml:"operation" enum:"equals,notEquals,oneOf,anyOf"`
	// TestValue is the desired value to compare against the actual value
	TestValue any `json:"testValue" yaml:"testValue"`
}

// NewCondition creates a new Condition from the given parameters.
func NewCondition(attr string, op OpName, val any) Condition {
	c := Condition{
		Attribute: attr,
		Operation: op,
		TestValue: val,
	}

	return c
}

// Eval applies the condition to the given set of data using the
// function retrieved from the operation registry.
func (c *Condition) Eval(data map[string]any) bool {
	fn := Ops[c.Operation]
	actual := data[c.Attribute]
	return fn(actual, c.TestValue)
}
