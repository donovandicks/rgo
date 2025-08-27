package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type HealthRoute struct{}

type LivenessInput struct{}

type LivenessOutput struct {
	Body struct {
		Status string `json:"status" enum:"ok,error"`
	}
}

type ReadinessInput struct{}

type ReadinessOutput struct {
	Body struct {
		Status string `json:"status" enum:"ok,error"`
	}
}

func (r *HealthRoute) Register(api huma.API) {
	group := huma.NewGroup(api, "/healthz")

	huma.Register(
		group,
		huma.Operation{
			OperationID: "liveness",
			Method:      http.MethodGet,
			Path:        "/liveness",
			Summary:     "Check if the service is live",
			Tags:        []string{"health"},
		},
		func(ctx context.Context, input *LivenessInput) (*LivenessOutput, error) {
			resp := &LivenessOutput{}
			resp.Body.Status = "ok"
			return resp, nil
		},
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID: "readiness",
			Method:      http.MethodGet,
			Path:        "/readiness",
			Summary:     "Check if the service is ready",
			Tags:        []string{"health"},
		},
		func(ctx context.Context, input *ReadinessInput) (*ReadinessOutput, error) {
			resp := &ReadinessOutput{}
			resp.Body.Status = "ok"
			return resp, nil
		},
	)
}
