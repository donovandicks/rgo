package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/donovandicks/rgo/pkg/rules"

	"github.com/danielgtaylor/huma/v2"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"gopkg.in/yaml.v3"
)

type FormatRuleInput struct {
	Format string `query:"format" enum:"json,yaml"`
	Body   struct {
		Rule rules.Rule `json:"rule"`
	}
}

type FormatRuleOutput struct {
	Body struct {
		Rule string `json:"rule"`
	}
}

var formatters = map[string]func(v any) ([]byte, error){
	"json": json.Marshal,
	"yaml": yaml.Marshal,
}

// FormatRule serializes a given rule graph in the desired format (JSON|YAML).
func FormatRule(ctx context.Context, input *FormatRuleInput) (*FormatRuleOutput, error) {
	trace.SpanFromContext(ctx).SetAttributes(attribute.String("format", input.Format))

	resp := &FormatRuleOutput{}

	marshaler, ok := formatters[input.Format]
	if !ok {
		return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("Invalid format: '%s'", input.Format))
	}

	data, err := marshaler(input.Body.Rule)
	if err != nil {
		return nil, err
	}
	resp.Body.Rule = string(data)
	return resp, nil
}

type EvaluateRuleInput struct {
	Explain bool `query:"explain"`
	Body    struct {
		Rule rules.Rule     `json:"rule"`
		Data map[string]any `json:"data"`
	}
}

type EvaluateRuleOutput struct {
	Body struct {
		Result      bool   `json:"result"`
		Explanation string `json:"explanation,omitempty"`
	}
}

// EvaluateRule evaluates a single rule against a single input object.
func (r *RulesRoute) EvaluateRule(ctx context.Context, input *EvaluateRuleInput) (*EvaluateRuleOutput, error) {
	resp := &EvaluateRuleOutput{}
	resp.Body.Result = input.Body.Rule.Graph.Eval(input.Body.Data)

	if r.explainer != nil && input.Explain {
		explanation, err := r.ExplainRuleResult(ctx, input.Body.Rule.Graph, input.Body.Data, resp.Body.Result)
		if err != nil {
			slog.Error("failed to explain eval result", "error", err)
			explanation = "Could not explain conclusion"
		}
		resp.Body.Explanation = explanation
	}

	return resp, nil
}

// ExplainRuleResult asks an LLM to explain why a given result was reached from
// applying the rule to the data.
func (r *RulesRoute) ExplainRuleResult(ctx context.Context, rule *rules.Node, data map[string]any, conclusion bool) (string, error) {
	ruleJSON, _ := json.Marshal(rule)
	dataJSON, _ := json.Marshal(data)
	prompt := fmt.Sprintf(`
<system-msg>Explain how the result is dervied from the given rule and input data.</system-msg>
<rule>%s</rule>
<input-data>%s</input-data>
<result>%t</result>`,
		ruleJSON,
		dataJSON,
		conclusion,
	)

	return r.explainer.Run(ctx, prompt)
}

type ExplainRuleInput struct {
	Body struct {
		Rule rules.Node `json:"rule"`
	}
}

type ExplainRuleOutput struct {
	Body struct {
		Explanation string `json:"explanation"`
	}
}

/// TODO: Including context when explaining the rule will help the resulting
/// explanation be more approachable to users.
///
/// Contrived Example:
/// <rule>
/// { "attribute": "team", "operation": "equals", "testValue": "Gold Team" }
/// </rule>
///
/// Current explanations read like "this rule returns true if team is exactly equal to 'Gold Team'",
/// which is naturally obvious. Context around what the 'Gold Team' is in an organization, what it
/// does, or who is in it may lead to a more useful explanation.

func (r *RulesRoute) ExplainRule(ctx context.Context, input *ExplainRuleInput) (*ExplainRuleOutput, error) {
	resp := &ExplainRuleOutput{}

	if r.explainer == nil {
		return nil, huma.Error400BadRequest("AI features not enabled")
	}

	reason, err := r.ExplainRuleMeaning(ctx, &input.Body.Rule)
	if err != nil {
		slog.ErrorContext(ctx, "explaining the meaning of the rule", "error", err)
		return nil, huma.Error500InternalServerError("Internal Server Error")
	}

	resp.Body.Explanation = reason
	return resp, nil
}

// ExplainRuleMeaning asks an LLM to explain what a given rule means in plain English.
func (r *RulesRoute) ExplainRuleMeaning(ctx context.Context, rule *rules.Node) (string, error) {
	ruleJSON, _ := json.Marshal(rule)

	prompt := fmt.Sprintf(`
<system-msg>Explain what logic the given rule represents.</system-msg>
<rule>%s<rule>
`, ruleJSON)

	reason, err := r.explainer.Run(ctx, prompt)
	return reason, err
}
