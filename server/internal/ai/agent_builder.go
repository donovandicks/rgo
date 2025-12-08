package ai

import (
	"fmt"
	"log/slog"
	"slices"
)

type AgentBuilderOption func(*AgentBuilder)

// AgentBuilder is a helper object to construct a new agent with various options.
type AgentBuilder struct {
	Options *AgentOptions
}

func NewAgentBuilder(opts ...AgentBuilderOption) *AgentBuilder {
	ab := &AgentBuilder{
		Options: &AgentOptions{},
	}

	for _, opt := range opts {
		opt(ab)
	}

	return ab
}

// WithName gives a readable name for the agent.
func WithName(name string) AgentBuilderOption {
	return func(b *AgentBuilder) { b.Options.Name = name }
}

// WithModel sets the desired model for the agent.
func WithModel(model string) AgentBuilderOption {
	return func(b *AgentBuilder) { b.Options.Model = model }
}

// WithProvider sets the LLM provider to use for the agent.
func WithProvider(provider Provider) AgentBuilderOption {
	return func(b *AgentBuilder) { b.Options.Provider = provider }
}

// WithReasoningLevel sets the reasoning level for the agent.
//
// NOTE: The latest LLMs are capable of dynamically determining the required
// level of reasoning for a given task. It is typically effective to defer to
// the model provider for reasoning, but this option can be set to force the
// desired reasoning.
func WithReasoningLevel(level ReasoningLevel) AgentBuilderOption {
	return func(b *AgentBuilder) { b.Options.ReasoningLevel = level }
}

// WithResponseSchema sets the expected response schema for the agent.
func WithResponseSchema(name, description string, schema map[string]any) AgentBuilderOption {
	return func(b *AgentBuilder) {
		b.Options.ResponseSchema = &ResponseSchema{
			Name:        name,
			Description: description,
			Schema:      schema,
		}
	}
}

// WithSystemPrompt adds a system prompt to the agent.
func WithSystemPrompt(prompt string) AgentBuilderOption {
	return func(b *AgentBuilder) { b.Options.SystemPrompt = prompt }
}

// WithTracing enables tracing on all LLM calls the agent makes.
func WithTracing(enabled bool) AgentBuilderOption {
	return func(b *AgentBuilder) { b.Options.TracingEnabled = enabled }
}

// validateGlobalOptions validates options that apply to all model providers.
func (b *AgentBuilder) validateGlobalOptions() error {
	if b.Options.Name == "" {
		return NewInvalidAgentOptionError("Name", "agent name cannot be empty")
	}

	if b.Options.Provider == "" {
		return NewInvalidAgentOptionError("Provider", "agent provider cannot be empty")
	}

	if !slices.Contains(Providers, b.Options.Provider) {
		return NewInvalidAgentOptionError("Provider", "'%s' is not a valid provider", b.Options.Provider)
	}

	if b.Options.SystemPrompt == "" {
		return NewInvalidAgentOptionError("System Prompt", "system prompt cannot be empty")
	}

	return nil
}

// Validate verifies that all required options have been configured with valid options.
func (b *AgentBuilder) Validate() error {
	if err := b.validateGlobalOptions(); err != nil {
		return err
	}

	switch b.Options.Provider {
	case ProviderGemini:
		if b.Options.ReasoningLevel == ReasoningMedium {
			return NewInvalidAgentOptionError("Reasoning Level", "gemini currently only supports 'low' or 'high' reasoning")
		}

		if !IsValidGeminiModel(b.Options.Model) {
			return NewInvalidAgentOptionError("Model", "'%s' is not a valid gemini model", b.Options.Model)
		}
	case ProviderOpenAI:
		if !IsValidOpenAIModel(b.Options.Model) {
			return NewInvalidAgentOptionError("Model", "'%s' is not a valid openai model", b.Options.Model)
		}
	default:
	}

	return nil
}

// Build constructs an Agent with the configured options on the builder instance.
//
// Calls Validate as part of the build process.
func (b *AgentBuilder) Build() (Agent, error) {
	slog.Debug("validating AI agent options", "options", b.Options)
	if err := b.Validate(); err != nil {
		return nil, err
	}

	slog.Debug("building AI agent", "provider", b.Options.Provider)
	switch b.Options.Provider {
	case ProviderOpenAI:
		return NewOpenAIAgent(b.Options)
	case ProviderGemini:
		return NewGeminiAgent(b.Options)
	case ProviderMock:
		return NewMockAgent(b.Options)
	default:
		// Unreachable
		panic(fmt.Sprintf("'%s' is not a valid provider", b.Options.Provider))
	}
}
