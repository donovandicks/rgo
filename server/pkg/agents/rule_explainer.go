package agents

import (
	"os"

	"github.com/donovandicks/rgo/server/internal/ai"
)

var explainerPrompt = new(ai.PromptBuilder).
	WithRole("You are a helpful assistant.").
	WithTask(
		"Respond to the user's request to explain a rule or the results of the rule engine.",
		ai.WithItems(
			"The result of the rule engine is a single boolean value.",
			"Assume that any results of the rule engine are correct.",
		),
		ai.WithOutputFormat("Respond with a single clear and concise sentence."),
	).
	Build()

func NewExplainerAgent() (ai.Agent, error) {
	return ai.NewAgentBuilder().
		WithModel("gpt-5").
		WithName("rule-explainer").
		WithProvider(ai.ProviderOpenAI).
		WithReasoningLevel(ai.ReasoningMedium).
		WithSystemPrompt(explainerPrompt).
		WithTracing(os.Getenv("AGENT_TRACING_ENABLED") == "true").
		Build()
}
