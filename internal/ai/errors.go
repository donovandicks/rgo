package ai

import "fmt"

type InvalidProviderError struct {
	Provider string
}

func (e InvalidProviderError) Error() string {
	return fmt.Sprintf("Invalid model provider: %s", e.Provider)
}
