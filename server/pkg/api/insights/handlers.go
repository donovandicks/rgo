// Package insights defines the API routes for the /insights/* endpoints
package insights

import (
	"context"

	"github.com/donovandicks/rgo/server/internal/db"
	"github.com/donovandicks/rgo/server/pkg/api/errors"
)

type AddInsightInput struct {
	Body struct {
		Statement string `json:"statement"`
	}
}

type AddInsightOutput struct{}

func (r *InsightsRoute) CreateInsight(ctx context.Context, input *AddInsightInput) (*AddInsightOutput, error) {
	err := r.embedder.StoreInsight(ctx, input.Body.Statement)
	if err != nil {
		return nil, errors.NewInternalServerError(ctx, err)
	}

	return &AddInsightOutput{}, nil
}

type ListInsightsInput struct{}

type ListInsightsOutput struct {
	Body struct {
		Insights []db.Insight `json:"insights"`
	}
}

func (r *InsightsRoute) ListInsights(ctx context.Context, input *ListInsightsInput) (*ListInsightsOutput, error) {
	insights, err := r.embedder.ListInsights(ctx)
	if err != nil {
		return nil, errors.NewInternalServerError(ctx, err)
	}

	response := &ListInsightsOutput{}
	response.Body.Insights = insights

	return response, nil
}
