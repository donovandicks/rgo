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

var ExplainerAgentOptions = []ai.AgentBuilderOption{
	ai.WithModel("gpt-5"),
	ai.WithName("rule-explainer"),
	ai.WithProvider(ai.ProviderOpenAI),
	ai.WithReasoningLevel(ai.ReasoningMedium),
	ai.WithSystemPrompt(explainerPrompt),
	ai.WithTracing(os.Getenv("AGENT_TRACING_ENABLED") == "true"),
}

func NewExplainerAgent() (ai.Agent, error) {
	return ai.NewAgentBuilder(ExplainerAgentOptions...).Build()
}
