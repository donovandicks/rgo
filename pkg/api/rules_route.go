package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type RulesRoute struct{}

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
		TraceRoute("evaluate rule", EvaluateRule),
	)
}
