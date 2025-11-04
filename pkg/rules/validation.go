package rules

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

const (
	ErrRuleNameRequired  = "rule name is required and cannot be empty"
	ErrRuleGraphRequired = "rule graph is required"
	ErrEdgeNodesMissing  = "edges must contain at least one node"
	ErrEmptyNode         = "edge node cannot be null"
	ErrRuleGraphHasCycle = "rule graph cannot contain a cycle"
	ErrOperationRequired = "operation is required and cannot be empty"
)

type ValidationCode int

const (
	CodeInvalidOperation ValidationCode = iota
	CodeRequiredField
	CodeInvalidTestValue
	CodeEmptyKey
	CodeEmptyValues
	CodeEmptyValue
	CodeInvalidTemplate
	CodeCycleDetected
	CodeEmptyEdges
	CodeInvalidEdgeKind
	CodeEmptyNode
	CodeGraphSizeExceeded
)

var (
	validationCodeName = map[ValidationCode]string{
		CodeInvalidOperation:  "INVALID_OPERATION",
		CodeRequiredField:     "REQUIRED_FIELD",
		CodeInvalidTestValue:  "INVALID_TEST_VALUE",
		CodeEmptyKey:          "EMPTY_KEY",
		CodeEmptyValues:       "EMPTY_VALUES",
		CodeEmptyValue:        "EMPTY_VALUE",
		CodeInvalidTemplate:   "INVALID_TEMPLATE",
		CodeCycleDetected:     "CYCLE_DETECTED",
		CodeEmptyEdges:        "EMPTY_EDGES",
		CodeInvalidEdgeKind:   "INVALID_EDGE_KIND",
		CodeEmptyNode:         "EMPTY_NODE",
		CodeGraphSizeExceeded: "GRAPH_SIZE_EXCEEDED",
	}

	validationCodeValue = map[string]ValidationCode{
		"INVALID_OPERATION":   CodeInvalidOperation,
		"REQUIRED_FIELD":      CodeRequiredField,
		"INVALID_TEST_VALUE":  CodeInvalidTestValue,
		"EMPTY_KEY":           CodeEmptyKey,
		"EMPTY_VALUES":        CodeEmptyValues,
		"EMPTY_VALUE":         CodeEmptyValue,
		"INVALID_TEMPLATE":    CodeInvalidTemplate,
		"CYCLE_DETECTED":      CodeCycleDetected,
		"EMPTY_EDGES":         CodeEmptyEdges,
		"INVALID_EDGE_KIND":   CodeInvalidEdgeKind,
		"EMPTY_NODE":          CodeEmptyNode,
		"GRAPH_SIZE_EXCEEDED": CodeGraphSizeExceeded,
	}
)

func (v ValidationCode) String() string {
	if s, ok := validationCodeName[v]; ok {
		return s
	}
	return fmt.Sprintf("UNKNOWN(%d)", int(v))
}

func (v ValidationCode) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.String())
}

func (v *ValidationCode) UnmarshalJSON(bs []byte) error {
	var codeName string
	if err := json.Unmarshal(bs, &codeName); err != nil {
		return err
	}

	code, ok := validationCodeValue[codeName]
	if !ok {
		return fmt.Errorf("invalid validation code '%s'", codeName)
	}

	*v = code
	return nil
}

type ValidationError struct {
	Path    string         // JSONPath to the invalid property
	Code    ValidationCode // Identifying error code
	Message string         // Error details
}

func (v ValidationError) Error() string {
	return fmt.Sprintf("%s: %s at %s", v.Code, v.Message, v.Path)
}

func NewValidationError(path string, code ValidationCode, msg string) ValidationError {
	return ValidationError{
		Path:    path,
		Code:    code,
		Message: msg,
	}
}

type ValidationErrors []ValidationError

func (v ValidationErrors) Error() string {
	var sb strings.Builder

	sb.WriteString("Validation errors:\n")
	for _, err := range v {
		sb.WriteString(err.Error())
		sb.WriteString("\n")
	}

	return sb.String()
}

func isComparable(v any) bool {
	if v == nil {
		return false
	}

	switch v.(type) {
	case string, bool,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64:
		return true
	default:
		return false
	}
}

func isComparableRuntime(v any) bool {
	if v == nil {
		return true
	}

	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Map, reflect.Func:
		return false
	default:
		return true
	}
}
