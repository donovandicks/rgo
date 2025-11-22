package rules

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/donovandicks/rgo/server/internal/jsonpath"
)

// Condition defines an individual condition in a rule.
type Condition struct {
	// Attribute is the name of a specific field to search for the test value
	Attribute string `json:"attribute" yaml:"attribute"`
	// Operation defines how the test value should be compared to the actual value
	Operation OpName `json:"operation" yaml:"operation" enum:"equals,notEquals,oneOf,allOf,exists,notExists"`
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

// StableString generates a stable string representation that can be used for hashing.
func (c *Condition) StableString() string {
	return fmt.Sprintf(
		"%s|%s|%s",
		strings.TrimSpace(c.Attribute),
		c.Operation,
		c.normalizeTestValue(),
	)
}

func (c *Condition) normalizeTestValue() string {
	// There's probably a more robust way to approach this but
	// it's also unlikely that we'll really need that.
	serialized, err := json.Marshal(c.TestValue)
	if err != nil {
		// NOTE: This should never happen
		return "<INVALID>"
	}
	return string(serialized)
}

// Eval applies the condition to the given set of data using the
// function retrieved from the operation registry.
func (c *Condition) Eval(data map[string]any) (bool, any) {
	fn := Ops[c.Operation]
	actual, found := jsonpath.Resolve(c.Attribute, data)
	if !found {
		return false, nil
	}
	return fn(actual, c.TestValue), actual
}

// Validate verifies that all components of the condition are valid.
func (c *Condition) Validate(path string, errs *ValidationErrors) {
	if err := c.validateAttribute(path); err != nil {
		*errs = append(*errs, *err)
	}

	if err := c.validateOperation(path); err != nil {
		*errs = append(*errs, *err)
	}

	c.validateTestValue(path, errs)
}

func (c *Condition) validateAttribute(path string) *ValidationError {
	if strings.TrimSpace(c.Attribute) == "" {
		return &ValidationError{
			path + ".attribute",
			CodeRequiredField,
			"attribute is required and cannot be empty",
		}
	}
	return nil
}

func (c *Condition) validateOperation(path string) *ValidationError {
	if c.Operation == "" {
		return &ValidationError{
			path + ".operation",
			CodeRequiredField,
			ErrOperationRequired,
		}
	}

	if !Ops.Exists(c.Operation) {
		return &ValidationError{
			path + ".operation",
			CodeInvalidOperation,
			fmt.Sprintf("operation '%s' is not supported", c.Operation),
		}
	}
	return nil
}

func (c *Condition) validateTestValue(path string, errs *ValidationErrors) {
	switch c.Operation {
	case OpExists, OpNotExists:
		if c.TestValue != nil {
			// This isn't strictly an error, the value will be ignored, so we do not return an error here.
			// TODO: Consider exposing Validation Warnings
			return
		}
	case OpEquals, OpNotEquals:
		if !isComparable(c.TestValue) {
			*errs = append(*errs, ValidationError{
				path + ".testValue",
				CodeInvalidTestValue,
				fmt.Sprintf("test value for '%s' must be a string, bool, or number; got: %T", c.Operation, c.TestValue),
			})
		}
	case OpOneOf, OpAllOf:
		refValue := reflect.ValueOf(c.TestValue)
		if refValue.Kind() != reflect.Slice {
			*errs = append(*errs, ValidationError{
				path + ".testValue",
				CodeInvalidTestValue,
				fmt.Sprintf("test value for '%s' must be an array; got: %T", c.Operation, c.TestValue),
			})
			return
		}

		if refValue.Len() == 0 {
			*errs = append(*errs, ValidationError{
				path + ".testValue",
				CodeInvalidTestValue,
				fmt.Sprintf("test value array for '%s' cannot be empty", c.Operation),
			})
			return
		}

		for idx := range refValue.Len() {
			elem := refValue.Index(idx).Interface()
			if !isComparable(elem) {
				*errs = append(*errs, ValidationError{
					fmt.Sprintf("%s.testValue[%d]", path, idx),
					CodeInvalidTestValue,
					fmt.Sprintf("array element must be a string, bool, or number; got %T", elem),
				})
			}
		}
	}
}
