// Package insights defines the API routes for the /insights/* endpoints
package insights

import (
	"context"

	"github.com/donovandicks/rgo/server/internal/db"
	apierr "github.com/donovandicks/rgo/server/pkg/api/errors"
)

func (r *InsightsRoute) CreateInsight(ctx context.Context, input *AddInsightInput) (*AddInsightOutput, error) {
	err := r.embedder.StoreInsight(ctx, input.Body.Statement)
	if err != nil {
		return nil, apierr.NewInternalServerError(ctx, err)
	}

	return &AddInsightOutput{}, nil
}

func (r *InsightsRoute) ListInsights(ctx context.Context, input *ListInsightsInput) (*ListInsightsOutput, error) {
	var insights []db.Insight
	var err error

	if input.Query == "" {
		insights, err = r.embedder.ListInsights(ctx)
	} else {
		insights, err = r.embedder.FindInsights(ctx, input.Query)
	}

	if err != nil {
		return nil, apierr.NewInternalServerError(ctx, err)
	}

	response := &ListInsightsOutput{}
	response.Body.Insights = make([]Insight, 0, len(insights))
	for _, in := range insights {
		response.Body.Insights = append(response.Body.Insights, *new(Insight).FromORM(in))
	}

	return response, nil
}

func (r *InsightsRoute) DeleteInsight(ctx context.Context, input *DeleteInsightInput) (*DeleteInsightOutput, error) {
	err := r.embedder.DeleteInsight(ctx, input.ID)
	if err != nil {
		return nil, apierr.NewInternalServerError(ctx, err)
	}

	return &DeleteInsightOutput{}, nil
}
