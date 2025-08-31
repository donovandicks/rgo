package agents

import (
	"os"

	"github.com/donovandicks/rgo/internal/ai"
	"github.com/donovandicks/rgo/pkg/rules"
)

const (
	generatorPrompt string = `
<role>You are a perceptive assistant.</role>
<task>
	Generate rules for a rule engine that satisfy a user's request.
	<output-format>Respond with the generated rule JSON without additional characters or punctuation.</output-format>
</task>
<examples>
	<example>
		<input>Create a rule to match any size smalls</input>
		<output>
		{
			"name": "Things of size small",
			"graph": {
				"condition": {
					"attribute": "size",
					"operation": "equals",
					"testValue": "small"
				}
			}
		}
		</output>
	</example>
	<example>
		<input>Create a rule to group all members of team Gold Team and Silver Team</input>
		<output>
		{
			"name": "Gold and Silver team members",
			"graph": {
				"condition": {
					"attribute": "team",
					"operation": "oneOf",
					"testValue": ["Gold Team", "Silver Team"]
				}
			}
	  }
		</output>
	</example>
	<example>
		<input>Create a rule to group all members of team Gold Team and Silver Team who wear size small</input>
		<output>
		{
			"name": "Gold and Silver Team members who wear size Small",
			"graph": {
				"condition": {
					"attribute": "team",
					"operation": "oneOf",
					"testValue": ["Gold Team", "Silver Team"]
				},
				"edges": {
					"kind": "and",
					"nodes": [
						{
							"condition": {
								"attribute": "team",
								"operation": "oneOf",
								"testValue": ["Gold Team", "Silver Team"]
							}
						}
					]
				}
			}
		}
		</output>
	</example>
</examples>
`
)

func NewGeneratorAgent() (ai.Agent, error) {
	return ai.NewAgentBuilder().
		WithModel("gpt-5").
		WithName("rule-generator").
		WithProvider(ai.ProviderOpenAI).
		WithReasoningLevel(ai.ReasoningMedium).
		WithResponseSchema("rule_schema", "The desired schema of the generated rule", rules.RuleSchema()).
		WithSystemPrompt(generatorPrompt).
		WithTracing(os.Getenv("AGENT_TRACING_ENABLED") == "true").
		Build()
}
