//go:build unit

package ai_test

import (
	"testing"

	"github.com/donovandicks/rgo/server/internal/ai"
	"github.com/stretchr/testify/assert"
)

func TestAgentBuilder(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		options       ai.AgentOptions
		expectedError error
	}{
		"valid options build successfully": {
			ai.AgentOptions{
				Model:        "test-model",
				Name:         "test-agent",
				Provider:     ai.ProviderMock,
				SystemPrompt: "this is a test",
			},
			nil,
		},
		"missing agent name": {
			ai.AgentOptions{
				Model:        "test-model",
				Provider:     ai.ProviderMock,
				SystemPrompt: "this is a test",
			},
			ai.NewInvalidAgentOptionError("Name", "agent name cannot be empty"),
		},
		"missing agent provider": {
			ai.AgentOptions{
				Model:        "test-model",
				Name:         "invalid provider",
				SystemPrompt: "this is a test",
			},
			ai.NewInvalidAgentOptionError("Provider", "agent provider cannot be empty"),
		},
		"invalid agent provider": {
			ai.AgentOptions{
				Model:        "test-model",
				Name:         "invalid provider",
				Provider:     "invalid",
				SystemPrompt: "this is a test",
			},
			ai.NewInvalidAgentOptionError("Provider", "'invalid' is not a valid provider"),
		},
		"missing system prompt": {
			ai.AgentOptions{
				Model:    "test-model",
				Name:     "invalid provider",
				Provider: ai.ProviderMock,
			},
			ai.NewInvalidAgentOptionError("System Prompt", "system prompt cannot be empty"),
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			ab := ai.NewAgentBuilder()
			ab.Options = &tc.options
			_, err := ab.Build()

			if tc.expectedError == nil {
				assert.Nil(t, err)
			} else {
				assert.EqualError(t, err, tc.expectedError.Error())
			}
		})
	}
}
