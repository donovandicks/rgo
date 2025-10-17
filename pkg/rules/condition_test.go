//go:build unit

package rules_test

import (
	"testing"

	"github.com/donovandicks/rgo/pkg/rules"
	"github.com/stretchr/testify/assert"
)

func compareErrors(t *testing.T, actual, expected rules.ValidationErrors) {
	assert.Equal(t, len(expected), len(actual))
	assert.ElementsMatch(t, actual, expected)
}

type TestValue struct{ data string }

func TestCondition_validation(t *testing.T) {
	cases := map[string]struct {
		condition rules.Condition
		expected  *rules.ValidationErrors
	}{
		"valid condition": {
			condition: rules.NewCondition("team", rules.OpEquals, "Gold Team"),
		},
		"missing attribute": {
			condition: rules.Condition{
				Operation: rules.OpEquals,
				TestValue: "Black Team",
			},
			expected: &rules.ValidationErrors{
				{
					Path:    "$.attribute",
					Code:    rules.CodeRequiredField,
					Message: "attribute is required and cannot be empty",
				},
			},
		},
		"empty attribute": {
			condition: rules.Condition{
				Attribute: "",
				Operation: rules.OpEquals,
				TestValue: "Gold Team",
			},
			expected: &rules.ValidationErrors{
				{
					Path:    "$.attribute",
					Code:    rules.CodeRequiredField,
					Message: "attribute is required and cannot be empty",
				},
			},
		},
		"missing operation": {
			condition: rules.Condition{
				Attribute: "team",
				TestValue: "Gold Team",
			},
			expected: &rules.ValidationErrors{
				{
					Path:    "$.operation",
					Code:    rules.CodeRequiredField,
					Message: "operation is required and cannot be empty",
				},
			},
		},
		"empty operation": {
			condition: rules.Condition{
				Attribute: "team",
				Operation: "",
				TestValue: "Gold Team",
			},
			expected: &rules.ValidationErrors{
				{
					Path:    "$.operation",
					Code:    rules.CodeRequiredField,
					Message: "operation is required and cannot be empty",
				},
			},
		},
		"invalid operation": {
			condition: rules.Condition{
				Attribute: "team",
				Operation: "OP_INVALID",
				TestValue: "Gold Team",
			},
			expected: &rules.ValidationErrors{
				{
					Path:    "$.operation",
					Code:    rules.CodeInvalidOperation,
					Message: "operation 'OP_INVALID' is not supported",
				},
			},
		},
		"incomparable test value": {
			condition: rules.Condition{
				Attribute: "team",
				Operation: rules.OpEquals,
				TestValue: []string{"a", "b", "c"},
			},
			expected: &rules.ValidationErrors{
				{
					Path:    "$.testValue",
					Code:    rules.CodeInvalidTestValue,
					Message: "test value for 'equals' must be a string, bool, or number; got: []string",
				},
			},
		},
		"non-array test value for array operation": {
			condition: rules.Condition{
				Attribute: "team",
				Operation: rules.OpOneOf,
				TestValue: "a,b,c",
			},
			expected: &rules.ValidationErrors{
				{
					Path:    "$.testValue",
					Code:    rules.CodeInvalidTestValue,
					Message: "test value for 'oneOf' must be an array; got: string",
				},
			},
		},
		"empty array for array operation": {
			condition: rules.Condition{
				Attribute: "team",
				Operation: rules.OpOneOf,
				TestValue: []string{},
			},
			expected: &rules.ValidationErrors{
				{
					Path:    "$.testValue",
					Code:    rules.CodeInvalidTestValue,
					Message: "test value array for 'oneOf' cannot be empty",
				},
			},
		},
		"invalid array elements": {
			condition: rules.Condition{
				Attribute: "team",
				Operation: rules.OpOneOf,
				TestValue: []TestValue{{data: "Helo"}, {data: "world!"}},
			},
			expected: &rules.ValidationErrors{
				{
					Path:    "$.testValue[0]",
					Code:    rules.CodeInvalidTestValue,
					Message: "array element must be a string, bool, or number; got rules_test.TestValue",
				},
				{
					Path:    "$.testValue[1]",
					Code:    rules.CodeInvalidTestValue,
					Message: "array element must be a string, bool, or number; got rules_test.TestValue",
				},
			},
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			var errs rules.ValidationErrors
			tc.condition.Validate("$", &errs)

			if tc.expected == nil {
				assert.Nil(t, errs)
			} else {
				compareErrors(t, errs, *tc.expected)
			}
		})
	}
}
