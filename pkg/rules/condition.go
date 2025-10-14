package rules

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"

	"github.com/donovandicks/rgo/internal/jsonpath"
)

// Condition defines an individual condition in a rule.
type Condition struct {
	// Attribute is the name of a specific field to search for the test value
	Attribute string `json:"attribute" yaml:"attribute"`
	// Operation defines how the test value should be compared to the actual value
	Operation OpName `json:"operation" yaml:"operation" enum:"equals,notEquals,oneOf,anyOf"`
	// TestValue is the desired value to compare against the actual value
	TestValue any `json:"testValue" yaml:"testValue"`

	hash string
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
	actual, found := jsonpath.Resolve(c.Attribute, data)
	if !found {
		return false
	}
	return fn(actual, c.TestValue)
}

// Hash generates a hex-encoded hash of the condition.
func (c *Condition) Hash() string {
	if c.hash == "" {
		hasher := sha256.New()
		_, err := fmt.Fprintf(hasher, "%s_%s_%v", c.Attribute, string(c.Operation), c.TestValue)
		if err != nil {
			slog.Error("failed to write the condition hash", "error", err)
			// TODO: This should be pretty unlikely but we might want to handle this better
		}
		c.hash = hex.EncodeToString(hasher.Sum(nil))
	}
	return c.hash
}
