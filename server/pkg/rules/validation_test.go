//go:build unit

package rules_test

import (
	"encoding/json"
	"testing"

	"github.com/donovandicks/rgo/server/pkg/rules"
	"github.com/stretchr/testify/assert"
)

func TestValidationCode_String(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		code     rules.ValidationCode
		expected string
	}{
		"INVALID_OPERATION":   {rules.CodeInvalidOperation, "INVALID_OPERATION"},
		"REQUIRED_FIELD":      {rules.CodeRequiredField, "REQUIRED_FIELD"},
		"INVALID_TEST_VALUE":  {rules.CodeInvalidTestValue, "INVALID_TEST_VALUE"},
		"EMPTY_KEY":           {rules.CodeEmptyKey, "EMPTY_KEY"},
		"EMPTY_VALUES":        {rules.CodeEmptyValues, "EMPTY_VALUES"},
		"EMPTY_VALUE":         {rules.CodeEmptyValue, "EMPTY_VALUE"},
		"INVALID_TEMPLATE":    {rules.CodeInvalidTemplate, "INVALID_TEMPLATE"},
		"CYCLE_DETECTED":      {rules.CodeCycleDetected, "CYCLE_DETECTED"},
		"EMPTY_EDGES":         {rules.CodeEmptyEdges, "EMPTY_EDGES"},
		"INVALID_EDGE_KIND":   {rules.CodeInvalidEdgeKind, "INVALID_EDGE_KIND"},
		"EMPTY_NODE":          {rules.CodeEmptyNode, "EMPTY_NODE"},
		"GRAPH_SIZE_EXCEEDED": {rules.CodeGraphSizeExceeded, "GRAPH_SIZE_EXCEEDED"},
		"unknown code":        {rules.ValidationCode(999), "UNKNOWN(999)"},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			actual := tc.code.String()
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestValidationCode_MarshalJSON(t *testing.T) {
	t.Parallel()

	code := rules.CodeInvalidOperation
	data, err := json.Marshal(code)
	assert.NoError(t, err)
	assert.Equal(t, `"INVALID_OPERATION"`, string(data))
}

func TestValidationCode_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input       string
		expected    rules.ValidationCode
		expectError bool
	}{
		"valid code": {
			input:    `"INVALID_OPERATION"`,
			expected: rules.CodeInvalidOperation,
		},
		"another valid code": {
			input:    `"REQUIRED_FIELD"`,
			expected: rules.CodeRequiredField,
		},
		"invalid code": {
			input:       `"UNKNOWN_CODE"`,
			expectError: true,
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			var code rules.ValidationCode
			err := json.Unmarshal([]byte(tc.input), &code)

			if tc.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, code)
			}
		})
	}
}

func TestValidationError_Error(t *testing.T) {
	t.Parallel()

	err := rules.ValidationError{
		Path:    "$.condition.attribute",
		Code:    rules.CodeRequiredField,
		Message: "attribute is required",
	}

	expected := "REQUIRED_FIELD: attribute is required at $.condition.attribute"
	assert.Equal(t, expected, err.Error())
}

func TestValidationErrors_Error(t *testing.T) {
	t.Parallel()

	errs := rules.ValidationErrors{
		{
			Path:    "$.condition.attribute",
			Code:    rules.CodeRequiredField,
			Message: "attribute is required",
		},
		{
			Path:    "$.condition.operation",
			Code:    rules.CodeInvalidOperation,
			Message: "operation is invalid",
		},
	}

	result := errs.Error()
	assert.Contains(t, result, "Validation errors:")
	assert.Contains(t, result, "REQUIRED_FIELD: attribute is required at $.condition.attribute")
	assert.Contains(t, result, "INVALID_OPERATION: operation is invalid at $.condition.operation")
}

func TestNewValidationError(t *testing.T) {
	t.Parallel()

	err := rules.NewValidationError("$.test", rules.CodeEmptyKey, "test message")
	assert.Equal(t, "$.test", err.Path)
	assert.Equal(t, rules.CodeEmptyKey, err.Code)
	assert.Equal(t, "test message", err.Message)
}
