// Package ai defines all LLM/AI related operations.
package ai

import (
	"context"
	"errors"
	"log/slog"

	_ "github.com/joho/godotenv/autoload"
)

type Provider string

const (
	ProviderOpenAI Provider = "openai"
)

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
	// Model returns the name of the underlying model used by the agent.
	Model() string
	// Name returns the given name of the agent.
	Name() string
	// Provider returns the current provider of the AI model.
	Provider() Provider
	// Run executes the agent using the given prompt.
	Run(context.Context, string) (string, error)
}

type ResponseSchema struct {
	Name        string
	Description string
	Schema      map[string]any
}

type AgentOptions struct {
	Model          string
	Name           string
	ReasoningLevel ReasoningLevel
	ResponseSchema *ResponseSchema
	SystemPrompt   string
	TracingEnabled bool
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

func (b *AgentBuilder) Build(provider Provider) (Agent, error) {
	slog.Debug("building AI agent", "provider", provider)
	switch provider {
	case ProviderOpenAI:
		return NewOpenAIAgent(b.Options)
	default:
		// Unreachable
		return nil, errors.New("received invalid model provider")
	}
}
