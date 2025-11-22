//go:build unit

package ai_test

import (
	"testing"

	"github.com/donovandicks/rgo/server/internal/ai"
	"github.com/stretchr/testify/assert"
)

func TestPromptBuilder(t *testing.T) {
	t.Parallel()

	prompt := new(ai.PromptBuilder).
		WithRole("You are a helpful assistant.").
		WithTask(
			"Respond to the user's request to explain a rule or the results of the rule engine.",
			ai.WithItems(
				"The result of the rule engine is a single boolean value.",
				"Assume that any results of the rule engine are correct.",
			),
			ai.WithOutputFormat("Respond with a single clear and concise sentence."),
		).
		WithExamples([]ai.Example{
			{
				Input:  `Explain what this rule means:\n{"name": "Size Small", "graph": { "condition": { "attribute": "size", "operation": "equals", "testValue": "small" } } }`,
				Output: "The rule evaluates whether the given input data has a field named 'size' with a value of 'small'",
			},
		}).
		Build()

	assert.Equal(
		t,
		`<role>You are a helpful assistant.</role>
<task>Respond to the user's request to explain a rule or the results of the rule engine.
<list>
<item>The result of the rule engine is a single boolean value.</item>
<item>Assume that any results of the rule engine are correct.</item>
</list>
<output-format>Respond with a single clear and concise sentence.</output-format>
</task>
<examples>
<example>
<input>Explain what this rule means:\n{"name": "Size Small", "graph": { "condition": { "attribute": "size", "operation": "equals", "testValue": "small" } } }</input>
<output>The rule evaluates whether the given input data has a field named 'size' with a value of 'small'</output>
</example>
</examples>`,
		prompt,
	)
}
