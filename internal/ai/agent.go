// Package ai defines all LLM/AI related operations.
package ai

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	_ "github.com/joho/godotenv/autoload"
)

type Provider string

const (
	ProviderOpenAI Provider = "openai"
)

var Providers []Provider = []Provider{ProviderOpenAI}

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
	Name        string
	Description string
	Schema      map[string]any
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

type AgentBuilder struct {
	Options *AgentOptions
}

func NewAgentBuilder() *AgentBuilder {
	return &AgentBuilder{
		Options: &AgentOptions{},
	}
}

func (b *AgentBuilder) WithName(name string) *AgentBuilder {
	b.Options.Name = name
	return b
}

func (b *AgentBuilder) WithModel(model string) *AgentBuilder {
	b.Options.Model = model
	return b
}

func (b *AgentBuilder) WithProvider(provider Provider) *AgentBuilder {
	b.Options.Provider = provider
	return b
}

func (b *AgentBuilder) WithReasoningLevel(level ReasoningLevel) *AgentBuilder {
	b.Options.ReasoningLevel = level
	return b
}

func (b *AgentBuilder) WithResponseSchema(name, description string, schema map[string]any) *AgentBuilder {
	b.Options.ResponseSchema = &ResponseSchema{
		Name:        name,
		Description: description,
		Schema:      schema,
	}

	return b
}

func (b *AgentBuilder) WithSystemPrompt(prompt string) *AgentBuilder {
	b.Options.SystemPrompt = prompt
	return b
}

func (b *AgentBuilder) WithTracing(enabled bool) *AgentBuilder {
	b.Options.TracingEnabled = enabled
	return b
}

// Validate verifies that all required options have been configured with valid options.
func (b *AgentBuilder) Validate() error {
	if b.Options.Name == "" {
		return NewInvalidAgentOptionError("Name", "agent name cannot be empty")
	}

	if b.Options.Provider == "" || !slices.Contains(Providers, b.Options.Provider) {
		return NewInvalidAgentOptionError("Provider", fmt.Sprintf("'%s' is not a valid provider", b.Options.Provider))
	}

	if b.Options.SystemPrompt == "" {
		return NewInvalidAgentOptionError("System Prompt", "system prompt cannot be empty")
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
	default:
		// Unreachable
		panic(fmt.Sprintf("'%s' is not a valid provider", b.Options.Provider))
	}
}
