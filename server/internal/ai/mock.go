package ai

import "context"

const ProviderMock Provider = "mock"

// MockAgent is a stub for the agent interface that can be used in local testing.
type MockAgent struct {
	name           string
	model          string
	reasoningLevel ReasoningLevel
	systemPrompt   string
	tracingEnabled bool
}

func NewMockAgent(opts *AgentOptions) (Agent, error) {
	return &MockAgent{
		name:           opts.Name,
		model:          opts.Model,
		reasoningLevel: opts.ReasoningLevel,
		systemPrompt:   opts.SystemPrompt,
		tracingEnabled: opts.TracingEnabled,
	}, nil
}

func (m MockAgent) Model() string                               { return m.model }
func (m MockAgent) Name() string                                { return m.name }
func (m MockAgent) Provider() Provider                          { return ProviderMock }
func (m MockAgent) Run(context.Context, string) (string, error) { return "executed", nil }
