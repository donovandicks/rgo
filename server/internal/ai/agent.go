// Package ai defines all LLM/AI related operations.
package ai

import (
	"context"
	"strings"

	_ "github.com/joho/godotenv/autoload"
)

type Provider string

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

// Agent abstracts the functionality of an AI Agent into a generic interface that
// can be used across LLM providers.
type Agent interface {
	Model() string                               // Model returns the name of the underlying model used by the agent.
	Name() string                                // Name returns the given name of the agent.
	Provider() Provider                          // Provider returns the current provider of the AI model.
	Run(context.Context, string) (string, error) // Run executes the agent using the given prompt.
}

// AgentOptions defines the available configurations that can be applied to an Agent.
type AgentOptions struct {
	Model          string          // The LLM model for the agent.
	Name           string          // The name of the agent.
	Provider       Provider        // The upstream provider of the model.
	ReasoningLevel ReasoningLevel  // Level of reasoning effort for the model. May not be applicable for all models and providers.
	ResponseSchema *ResponseSchema // The JSON Schema for structured responses, if desired.
	SystemPrompt   string          // The original system prompt for the agent.
	TracingEnabled bool            // Enable tracing of agent interactions by capturing chat messages.
}

// ResponseSchema defines the desired structured output for an Agent.
type ResponseSchema struct {
	Name        string         // A name to identify the response schema.
	Description string         // Plain language description of the response schema.
	Schema      map[string]any // A JSON-Schema document for the data model. Must be compatible with your desired model and provider.
}
