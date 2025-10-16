package rules

import (
	"encoding/json"
	"fmt"
	"strings"
)

type ValidationCode int

const (
	CodeInvalidOperation ValidationCode = iota
	CodeRequiredField
	CodeInvalidTestValue
)

var (
	validationCodeName = map[ValidationCode]string{
		0: "INVALID_OPERATION",
		1: "REQUIRED_FIELD",
		2: "INVALID_TEST_VALUE",
	}

	validationCodeValue = map[string]ValidationCode{
		"INVALID_OPERATION":  0,
		"REQUIRED_FIELD":     1,
		"INVALID_TEST_VALUE": 2,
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
