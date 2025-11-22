//go:build unit

package rules_test

import (
	"testing"

	"github.com/donovandicks/rgo/server/pkg/rules"
	"github.com/stretchr/testify/assert"
)

func compareErrors(t *testing.T, actual, expected rules.ValidationErrors) {
	assert.Equal(t, len(expected), len(actual))
	assert.ElementsMatch(t, actual, expected)
}

type TestValue struct{ data string }

func TestCondition_Eval(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		condition      rules.Condition
		data           map[string]any
		expectedResult bool
		expectedValue  any
	}{
		"equals true": {
			condition:      rules.NewCondition("team", rules.OpEquals, "Gold Team"),
			data:           map[string]any{"team": "Gold Team"},
			expectedResult: true,
			expectedValue:  "Gold Team",
		},
		"equals false": {
			condition:      rules.NewCondition("team", rules.OpEquals, "Gold Team"),
			data:           map[string]any{"team": "Silver Team"},
			expectedResult: false,
			expectedValue:  "Silver Team",
		},
		"notEquals true": {
			condition:      rules.NewCondition("team", rules.OpNotEquals, "Gold Team"),
			data:           map[string]any{"team": "Silver Team"},
			expectedResult: true,
			expectedValue:  "Silver Team",
		},
		"notEquals false": {
			condition:      rules.NewCondition("team", rules.OpNotEquals, "Gold Team"),
			data:           map[string]any{"team": "Gold Team"},
			expectedResult: false,
			expectedValue:  "Gold Team",
		},
		"exists with attribute present and non-nil": {
			condition:      rules.NewCondition("team", rules.OpExists, nil),
			data:           map[string]any{"team": "Gold Team"},
			expectedResult: true,
			expectedValue:  "Gold Team",
		},
		"exists with attribute missing": {
			condition:      rules.NewCondition("team", rules.OpExists, nil),
			data:           map[string]any{"department": "Engineering"},
			expectedResult: false,
			expectedValue:  nil,
		},
		"notExists with attribute present": {
			condition:      rules.NewCondition("team", rules.OpNotExists, nil),
			data:           map[string]any{"team": "Gold Team"},
			expectedResult: false,
			expectedValue:  "Gold Team",
		},
		"notExists with attribute missing": {
			condition:      rules.NewCondition("team", rules.OpNotExists, nil),
			data:           map[string]any{"department": "Engineering"},
			expectedResult: false,
			expectedValue:  nil,
		},
		"oneOf with match": {
			condition:      rules.NewCondition("team", rules.OpOneOf, []any{"Gold Team", "Silver Team"}),
			data:           map[string]any{"team": "Gold Team"},
			expectedResult: true,
			expectedValue:  "Gold Team",
		},
		"oneOf without match": {
			condition:      rules.NewCondition("team", rules.OpOneOf, []any{"Bronze Team", "Silver Team"}),
			data:           map[string]any{"team": "Gold Team"},
			expectedResult: false,
			expectedValue:  "Gold Team",
		},
		"allOf with all matching": {
			condition:      rules.NewCondition("team", rules.OpAllOf, []any{"Gold Team", "Gold Team"}),
			data:           map[string]any{"team": "Gold Team"},
			expectedResult: true,
			expectedValue:  "Gold Team",
		},
		"allOf with some not matching": {
			condition:      rules.NewCondition("team", rules.OpAllOf, []any{"Gold Team", "Silver Team"}),
			data:           map[string]any{"team": "Gold Team"},
			expectedResult: false,
			expectedValue:  "Gold Team",
		},
		"attribute not found": {
			condition:      rules.NewCondition("team", rules.OpEquals, "Gold Team"),
			data:           map[string]any{"department": "Engineering"},
			expectedResult: false,
			expectedValue:  nil,
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			result, actual := tc.condition.Eval(tc.data)
			assert.Equal(t, tc.expectedResult, result)
			assert.Equal(t, tc.expectedValue, actual)
		})
	}
}

func TestCondition_StableString(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		condition rules.Condition
		expected  string
	}{
		"simple string": {
			condition: rules.NewCondition("team", rules.OpEquals, "Gold Team"),
			expected:  "team|equals|\"Gold Team\"",
		},
		"trimmed attribute": {
			condition: rules.Condition{Attribute: "  team  ", Operation: rules.OpEquals, TestValue: "Gold"},
			expected:  "team|equals|\"Gold\"",
		},
		"numeric value": {
			condition: rules.NewCondition("count", rules.OpEquals, 42),
			expected:  "count|equals|42",
		},
		"boolean value": {
			condition: rules.NewCondition("active", rules.OpEquals, true),
			expected:  "active|equals|true",
		},
		"array value": {
			condition: rules.NewCondition("teams", rules.OpOneOf, []string{"a", "b"}),
			expected:  "teams|oneOf|[\"a\",\"b\"]",
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			actual := tc.condition.StableString()
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestCondition_validation(t *testing.T) {
	t.Parallel()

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
