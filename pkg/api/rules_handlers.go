package api

import (
	"context"
	"encoding/json"
	"fmt"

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
	Body struct {
		Rule rules.Rule     `json:"rule"`
		Data map[string]any `json:"data"`
	}
}

type EvaluateRuleOutput struct {
	Body struct {
		Result bool `json:"result"`
	}
}

// EvaluateRule evaluates a single rule against a single input object.
func EvaluateRule(ctx context.Context, input *EvaluateRuleInput) (*EvaluateRuleOutput, error) {
	resp := &EvaluateRuleOutput{}
	resp.Body.Result = input.Body.Rule.Graph.Eval(input.Body.Data)
	return resp, nil
}
