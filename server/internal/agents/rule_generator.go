package agents

import (
	"encoding/json"
	"os"

	"github.com/donovandicks/rgo/server/internal/ai"
	"github.com/donovandicks/rgo/server/pkg/rules"
)

var (
	SizeSmallExampleRule, _ = json.Marshal(rules.Rule{
		Name: "Things that have size 'small'",
		Graph: &rules.Node{
			Condition: rules.NewCondition("size", "equals", "small"),
		},
	})

	GoldAndSilverTeamExampleRule, _ = json.Marshal(rules.Rule{
		Name: "Gold and Silver team",
		Graph: &rules.Node{
			Condition: rules.NewCondition("team", "oneOf", []string{"Gold Team", "Silver Teeam"}),
		},
	})

	GoldAndSilverTeamWithSizeSmallExampleRule, _ = json.Marshal(rules.Rule{
		Name: "Gold and Silver Team members wearing size small",
		Graph: &rules.Node{
			Condition: rules.NewCondition("team", "oneOf", []string{"Gold Team", "Silver Teeam"}),
			Edges: &rules.Edges{
				Kind: rules.EdgeAnd,
				Nodes: []*rules.Node{
					{
						Condition: rules.NewCondition("size", "equals", "small"),
					},
				},
			},
		},
	})
)

var generatorPrompt string = new(ai.PromptBuilder).
	WithRole("You are a perceptive assistant.").
	WithTask(
		"Generate rules for a rule engine that satisfy the user's request.",
		ai.WithOutputFormat("Respond with the generated rule JSON without additional characters or punctuation."),
	).
	WithExamples([]ai.Example{
		{
			Input:  "Create a rule to match any size smalls",
			Output: string(SizeSmallExampleRule),
		},
		{
			Input:  "Create a rule to group all members of team Gold Team and Silver Team",
			Output: string(GoldAndSilverTeamExampleRule),
		},
		{
			Input:  "Create a rule to group all members of team Gold Team and Silver Team who wear size small",
			Output: string(GoldAndSilverTeamWithSizeSmallExampleRule),
		},
	}).
	Build()

var GeneratorOptions = []ai.AgentBuilderOption{
	ai.WithProvider(ai.ProviderGemini),
	ai.WithModel(ai.Gemini3ProPreview),
	ai.WithName("rule-generator"),
	ai.WithResponseSchema("rule_schema", "The desired schema of the generated rule", rules.RuleSchema()),
	ai.WithSystemPrompt(generatorPrompt),
	ai.WithTracing(os.Getenv("AGENT_TRACING_ENABLED") == "true"),
}

func NewGeneratorAgent() (ai.Agent, error) {
	return ai.NewAgentBuilder(GeneratorOptions...).Build()
}
