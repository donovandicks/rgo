package rules

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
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
		0:  "INVALID_OPERATION",
		1:  "REQUIRED_FIELD",
		2:  "INVALID_TEST_VALUE",
		3:  "EMPTY_KEY",
		4:  "EMPTY_VALUES",
		5:  "EMPTY_VALUE",
		6:  "INVALID_TEMPLATE",
		7:  "CYCLE_DETECTED",
		8:  "EMPTY_EDGES",
		9:  "INVALID_EDGE_KIND",
		10: "EMPTY_NODE",
		11: "GRAPH_SIZE_EXCEEDED",
	}

	validationCodeValue = map[string]ValidationCode{
		"INVALID_OPERATION":   0,
		"REQUIRED_FIELD":      1,
		"INVALID_TEST_VALUE":  2,
		"EMPTY_KEY":           3,
		"EMPTY_VALUES":        4,
		"EMPTY_VALUE":         5,
		"INVALID_TEMPLATE":    6,
		"CYCLE_DETECTED":      7,
		"EMPTY_EDGES":         8,
		"INVALID_EDGE_KIND":   9,
		"EMPTY_NODE":          10,
		"GRAPH_SIZE_EXCEEDED": 11,
	}
)

func (v ValidationCode) String() string {
	return validationCodeName[v]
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
