package ai

import "fmt"

type InvalidAgentOptionError struct {
	Option string
	Reason string
}

func (e InvalidAgentOptionError) Error() string {
	return fmt.Sprintf("Invalid value for Agent Option %s: %s", e.Option, e.Reason)
}

func NewInvalidAgentOptionError(option, reason string) InvalidAgentOptionError {
	return InvalidAgentOptionError{Option: option, Reason: reason}
}
