// Package ai defines all LLM/AI related operations.
package ai

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	_ "github.com/joho/godotenv/autoload"
)

type Provider string

const ProviderMock Provider = "mock"

var Providers []Provider = []Provider{ProviderOpenAI, ProviderGemini, ProviderMock}

// Role defines the source of the message in an AI chat.
type Role string

const (
	RoleAssistant Role = "assistant" // The LLM
	RoleHuman     Role = "human"     // The user
	RoleDeveloper Role = "developer" // The system
)

// ReasoningLevel controls the reasoning settings for the AI Model.
// Only applicable for supporting providers and models.
type ReasoningLevel string

func (rl ReasoningLevel) ToUpper() string {
	return strings.ToUpper(string(rl))
}

const (
	ReasoningHigh   ReasoningLevel = "high"
	ReasoningMedium ReasoningLevel = "medium"
	ReasoningLow    ReasoningLevel = "low"
)

type Agent interface {
	Model() string                               // Model returns the name of the underlying model used by the agent.
	Name() string                                // Name returns the given name of the agent.
	Provider() Provider                          // Provider returns the current provider of the AI model.
	Run(context.Context, string) (string, error) // Run executes the agent using the given prompt.
}

type ResponseSchema struct {
	Name        string         // A name to identify the response schema.
	Description string         // Plain language description of the response schema.
	Schema      map[string]any // A JSON-Schema document for the data model. Must be compatible with your desired model and provider.
}

type AgentOptions struct {
	Model          string          // The LLM model for the agent.
	Name           string          // The name of the agent.
	Provider       Provider        // The upstream provider of the model.
	ReasoningLevel ReasoningLevel  // Level of reasoning effort for the model. May not be applicable for all models and providers.
	ResponseSchema *ResponseSchema // The JSON Schema for structured responses, if desired.
	SystemPrompt   string          // The original system prompt for the agent.
	TracingEnabled bool            // Enable tracing of agent interactions by capturing chat messages.
}

// AgentBuilder is a helper object to construct a new agent with various options.
type AgentBuilder struct {
	Options *AgentOptions
}

func NewAgentBuilder() *AgentBuilder {
	return &AgentBuilder{
		Options: &AgentOptions{},
	}
}

// WithName gives a readable name for the agent.
func (b *AgentBuilder) WithName(name string) *AgentBuilder {
	b.Options.Name = name
	return b
}

// WithModel sets the desired model for the agent.
func (b *AgentBuilder) WithModel(model string) *AgentBuilder {
	b.Options.Model = model
	return b
}

// WithProvider sets the LLM provider to use for the agent.
func (b *AgentBuilder) WithProvider(provider Provider) *AgentBuilder {
	b.Options.Provider = provider
	return b
}

// WithReasoningLevel sets the reasoning level for the agent.
//
// NOTE: The latest LLMs are capable of dynamically determining the required
// level of reasoning for a given task. It is typically effective to defer to
// the model provider for reasoning, but this option can be set to force the
// desired reasoning.
func (b *AgentBuilder) WithReasoningLevel(level ReasoningLevel) *AgentBuilder {
	b.Options.ReasoningLevel = level
	return b
}

// WithResponseSchema sets the expected response schema for the agent.
func (b *AgentBuilder) WithResponseSchema(name, description string, schema map[string]any) *AgentBuilder {
	b.Options.ResponseSchema = &ResponseSchema{
		Name:        name,
		Description: description,
		Schema:      schema,
	}

	return b
}

// WithSystemPrompt adds a system prompt to the agent.
func (b *AgentBuilder) WithSystemPrompt(prompt string) *AgentBuilder {
	b.Options.SystemPrompt = prompt
	return b
}

// WithTracing enables tracing on all LLM calls the agent makes.
func (b *AgentBuilder) WithTracing(enabled bool) *AgentBuilder {
	b.Options.TracingEnabled = enabled
	return b
}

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
