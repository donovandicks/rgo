// Package apirules defines all rule endpoints and handler functions.
package apirules

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/donovandicks/rgo/server/internal/agents"
	"github.com/donovandicks/rgo/server/internal/ai"
	"github.com/donovandicks/rgo/server/internal/o11y"
	"github.com/donovandicks/rgo/server/internal/workers"
	"github.com/donovandicks/rgo/server/pkg/rules"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

type RulesRoute struct {
	explainer ai.Agent
	generator ai.Agent
	embedder  *ai.EmbeddingService
	db        *gorm.DB
	events    chan<- workers.EvalEvent
}

// SetExplainer sets the explainer agent for testing purposes.
func (r *RulesRoute) SetExplainer(explainer ai.Agent) {
	r.explainer = explainer
}

// Evaluate exposes the evaluate method for testing purposes.
func (r *RulesRoute) Evaluate(ctx context.Context, data map[string]any, explain bool, rules <-chan *rules.Rule, results chan<- *EvaluateResult, events chan<- workers.EvalEvent) {
	r.events = events
	r.evaluate(ctx, data, explain, rules, results)
}

func NewRoute(db *gorm.DB, events chan<- workers.EvalEvent) *RulesRoute {
	embedder, err := ai.NewGeminiEmbedder()
	if err != nil {
		// TODO: Handle
		panic(err)
	}

	route := &RulesRoute{
		embedder: ai.NewEmbeddingService(embedder, db),
		db:       db,
		events:   events,
	}

	explainerAgent, err := agents.NewExplainerAgent()
	if err != nil {
		slog.Error("failed to construct explainer agent", "error", err)
	} else {
		route.explainer = explainerAgent
	}

	generatorAgent, err := agents.NewGeneratorAgent()
	if err != nil {
		slog.Error("failed to construct generator agent", "error", err)
	} else {
		route.generator = generatorAgent
	}

	return route
}

func (r *RulesRoute) Register(api huma.API) error {
	group := huma.NewGroup(api, "/rules")

	huma.Register(
		group,
		huma.Operation{
			OperationID: "rules-format",
			Method:      http.MethodPost,
			Path:        "/format",
			Summary:     "Format a rule",
			Tags:        []string{"rules"},
		},
		o11y.TraceRoute("format rule", FormatRule),
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID: "rules-validate",
			Method:      http.MethodPost,
			Path:        "/validate",
			Summary:     "Validate a rule",
			Tags:        []string{"rules"},
		},
		o11y.TraceRoute("validate rule", ValidateRule),
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID: "rules-evaluate",
			Method:      http.MethodPost,
			Path:        "/evaluate",
			Summary:     "Evaluate a rule",
			Tags:        []string{"rules"},
		},
		o11y.TraceRoute("evaluate ephemeral rule", r.EvaluateRules),
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID: "rules-explain",
			Method:      http.MethodPost,
			Path:        "/explain",
			Summary:     "Explain a rule",
			Tags:        []string{"rules"},
		},
		o11y.TraceRoute("explain rule", r.ExplainRule),
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID: "rules-generate",
			Method:      http.MethodPost,
			Path:        "/generate",
			Summary:     "Generate a rule",
			Tags:        []string{"rules"},
		},
		o11y.TraceRoute("generate rule", r.GenerateRule, o11y.WithInput[GenerateRuleInput, GenerateRuleOutput]()),
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID: "rules-list",
			Method:      http.MethodGet,
			Path:        "/",
			Summary:     "List rules",
			Tags:        []string{"rules"},
		},
		o11y.TraceRoute("list rules", r.ListRules),
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID:   "rules-create",
			Method:        http.MethodPost,
			Path:          "/",
			Summary:       "Create a new rule",
			Tags:          []string{"rules"},
			DefaultStatus: 201,
		},
		o11y.TraceRoute("create rule", r.SaveRule),
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID:   "rules-update",
			Method:        http.MethodPut,
			Path:          "/",
			Summary:       "Update an existing rule",
			Tags:          []string{"rules"},
			DefaultStatus: 200,
		},
		o11y.TraceRoute("update rule", r.UpdateRule),
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID: "rules-get",
			Method:      http.MethodGet,
			Path:        "/{id}",
			Summary:     "Get a rule from the database",
			Tags:        []string{"rules"},
		},
		o11y.TraceRoute("get rule", r.GetRule, o11y.WithInput[GetRuleInput, GetRuleOutput]()),
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID: "rules-id-evaluate",
			Method:      http.MethodPost,
			Path:        "/{id}/evaluate",
			Summary:     "Evaluate data using a stored rule referenced by ID",
			Tags:        []string{"rules"},
		},
		o11y.TraceRoute("evaluate stored rule", r.EvaluateRuleByID),
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID: "rules-disable",
			Method:      http.MethodDelete,
			Path:        "/{id}",
			Summary:     "Disable a rule",
			Tags:        []string{"rules"},
		},
		o11y.TraceRoute("disable rule", r.DisableRule, o11y.WithInput[DisableRuleInput, DisableRuleOutput]()),
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID: "rules-stats",
			Method:      http.MethodGet,
			Path:        "/{id}/stats",
			Summary:     "Retrieve execution stats for a rule",
			Tags:        []string{"rules"},
		},
		o11y.TraceRoute("get rule stats", r.GetRuleStats),
	)

	return nil
}
