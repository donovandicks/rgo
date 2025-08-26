package rules

// Condition defines an individual condition in a rule.
type Condition struct {
	// Attribute is the name of a specific field to search for the test value
	Attribute string `json:"attribute" yaml:"attribute"`
	// Operation defines how the test value should be compared to the actual value
	Operation OpName `json:"operation" yaml:"operation"`
	// TestValue is the desired value to compare against the actual value
	TestValue string `json:"testValue" yaml:"testValue"`
}
