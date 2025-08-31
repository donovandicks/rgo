package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/donovandicks/rgo/internal/db"
	"github.com/donovandicks/rgo/pkg/rules"
	"gorm.io/gorm"

	"github.com/danielgtaylor/huma/v2"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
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
			slog.ErrorContext(ctx, "failed to explain eval result", "error", err)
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

// ExplainRule asks an LLM to explain in plain language what the given rule is
// intended to capture.
func (r *RulesRoute) ExplainRule(ctx context.Context, input *ExplainRuleInput) (*ExplainRuleOutput, error) {
	resp := &ExplainRuleOutput{}

	if r.explainer == nil {
		return nil, huma.Error403Forbidden("AI features not enabled")
	}

	ruleJSON, _ := json.Marshal(input.Body.Rule)
	prompt := fmt.Sprintf(`
<system-msg>Explain what logic the given rule represents.</system-msg>
<rule>%s<rule>
`, ruleJSON)
	reason, err := r.explainer.Run(ctx, prompt)
	if err != nil {
		slog.ErrorContext(ctx, "explaining the meaning of the rule", "error", err)
		return nil, huma.Error500InternalServerError("Internal Server Error")
	}

	resp.Body.Explanation = reason
	return resp, nil
}

type GenerateRuleInput struct {
	Body struct {
		Prompt string `json:"prompt"`
	}
}

type GenerateRuleOutput struct {
	Body struct {
		Rule rules.Rule `json:"rule"`
	}
}

func (r *RulesRoute) GenerateRule(ctx context.Context, input *GenerateRuleInput) (*GenerateRuleOutput, error) {
	span := trace.SpanFromContext(ctx)

	if r.generator == nil {
		return nil, huma.Error403Forbidden("AI features not enabled")
	}

	prompt := fmt.Sprintf(`
<system-msg>The user has provided the following request to generate a rule.</system-msg>
<user-msg>%s</user-msg>
		`, input.Body.Prompt)

	ruleJSON, err := r.generator.Run(ctx, prompt)
	if err != nil {
		span.SetStatus(codes.Error, err.Error())
		span.RecordError(err)
		return nil, huma.Error500InternalServerError("Internal Server Error")
	}

	var rule rules.Rule
	if err := json.Unmarshal([]byte(ruleJSON), &rule); err != nil {
		span.SetStatus(codes.Error, err.Error())
		span.RecordError(err)
		return nil, huma.Error500InternalServerError("Internal Server Error")
	}

	resp := &GenerateRuleOutput{}
	resp.Body.Rule = rule
	return resp, nil
}

type SaveRuleInput struct {
	Body struct {
		Rule rules.Rule `json:"rule"`
	}
}

type SaveRuleOutput struct {
	Body struct {
		ID uint `json:"id"`
	}
}

func (r *RulesRoute) SaveRule(ctx context.Context, input *SaveRuleInput) (*SaveRuleOutput, error) {
	orm, err := input.Body.Rule.ToORM()
	if err != nil {
		return nil, huma.Error400BadRequest("Invalid Rule")
	}

	if err = gorm.G[db.Rule](r.db).Create(ctx, orm); err != nil {
		return nil, huma.Error500InternalServerError("Internal Server Error")
	}

	resp := &SaveRuleOutput{}
	resp.Body.ID = orm.ID
	return resp, nil
}

type ListRuleInput struct {
	// TODO: Add filters
}

type ListRuleOutput struct {
	Body struct {
		Rules []*rules.Rule `json:"rules"`
	}
}

func (r *RulesRoute) ListRules(ctx context.Context, _ *ListRuleInput) (*ListRuleOutput, error) {
	results, err := gorm.G[db.Rule](r.db).Find(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("Internal Server Error")
	}

	resp := &ListRuleOutput{}
	resp.Body.Rules = make([]*rules.Rule, len(results))
	for i, ruleORM := range results {
		ruleDTO, err := rules.FromORM(&ruleORM)
		if err != nil {
			return nil, huma.Error500InternalServerError("Internal Server Error")
		}

		resp.Body.Rules[i] = ruleDTO
	}

	return resp, nil
}

type GetRuleInput struct {
	Name string `path:"name"`
}

type GetRuleOutput struct {
	Body struct {
		Rule *rules.Rule `json:"rule"`
	}
}

func (r *RulesRoute) GetRule(ctx context.Context, input *GetRuleInput) (*GetRuleOutput, error) {
	ruleORM, err := gorm.G[db.Rule](r.db).Where(&db.Rule{Name: input.Name}).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Rule not found")
		}
		return nil, huma.Error500InternalServerError("Internal Server Error")
	}

	resp := &GetRuleOutput{}
	ruleDTO, err := rules.FromORM(&ruleORM)
	if err != nil {
		return nil, huma.Error500InternalServerError("Internal Server Error")
	}
	resp.Body.Rule = ruleDTO
	return resp, nil
}
