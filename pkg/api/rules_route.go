package api

import (
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/donovandicks/rgo/internal/ai"
	"github.com/donovandicks/rgo/pkg/agents"
)

type RulesRoute struct {
	explainer ai.Agent
	generator ai.Agent
}

func NewRulesRoute() *RulesRoute {
	route := &RulesRoute{}

	explainerAgent, err := agents.NewExplainerAgent()
	if err != nil {
		slog.Error("failed to construct explainer agent", "error", err)
		return route
	}
	route.explainer = explainerAgent

	generatorAgent, err := agents.NewGeneratorAgent()
	if err != nil {
		slog.Error("failed to construct generator agent", "error", err)
		return route
	}
	route.generator = generatorAgent

	return route
}

func (r *RulesRoute) Register(api huma.API) {
	group := huma.NewGroup(api, "/rules")

	huma.Register(
		group,
		huma.Operation{
			OperationID: "rules-format",
			Method:      http.MethodPost,
			Path:        "/format",
			Summary:     "Format a rule.",
			Tags:        []string{"rules"},
		},
		TraceRoute("format rule", FormatRule),
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID: "rules-evaluate",
			Method:      http.MethodPost,
			Path:        "/evaluate",
			Summary:     "Evaluate a rule.",
			Tags:        []string{"rules"},
		},
		TraceRoute("evaluate rule", r.EvaluateRule),
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID: "rules-explain",
			Method:      http.MethodPost,
			Path:        "/explain",
			Summary:     "Explain a rule.",
			Tags:        []string{"rules"},
		},
		TraceRoute("explain rule", r.ExplainRule),
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID: "rules-generate",
			Method:      http.MethodPost,
			Path:        "/generate",
			Summary:     "Generate a rule.",
			Tags:        []string{"rules"},
		},
		TraceRoute("generate rule", r.GenerateRule),
	)
}
