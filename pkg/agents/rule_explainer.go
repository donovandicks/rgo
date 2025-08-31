package agents

import (
	"os"

	"github.com/donovandicks/rgo/internal/ai"
)

const explainerPrompt = `
<role>You are a helpful assistant.</role>
<task>
	Respond to user requests to explain a rule or the results of the rule engine.
	<list>
		<item>The result of the rule engine is a single boolean value.</item>
		<item>Assume that any results of the rule engine are correct.</item>
	</list>
	<output-format>Respond with a single clear and concise sentence.</output-format>
</task>
`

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
