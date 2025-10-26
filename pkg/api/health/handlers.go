// Package health defines the API routes for the /health/* endpoints.
package health

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

type HealthRoute struct {
	db *gorm.DB
}

func NewRoute(db *gorm.DB) *HealthRoute {
	return &HealthRoute{db}
}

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

func (r *HealthRoute) Register(api huma.API) error {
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
		r.CheckLiveness,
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
		r.CheckReadiness,
	)

	return nil
}

func (r *HealthRoute) CheckLiveness(ctx context.Context, input *LivenessInput) (*LivenessOutput, error) {
	resp := &LivenessOutput{}
	resp.Body.Status = "ok"
	return resp, nil
}

func (r *HealthRoute) CheckReadiness(ctx context.Context, input *ReadinessInput) (*ReadinessOutput, error) {
	resp := &ReadinessOutput{}

	sqlDB, err := r.db.DB()
	if err != nil {
		slog.Error("failed to acquire sql db handle", "error", err)
		return nil, huma.Error500InternalServerError("Internal Server Error")
	}

	if err := sqlDB.PingContext(ctx); err != nil {
		slog.Error("failed to ping db", "error", err)
		return nil, huma.Error500InternalServerError("Internal Server Error")
	}

	resp.Body.Status = "ok"
	return resp, nil
}
