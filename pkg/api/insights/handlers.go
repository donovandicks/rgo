package insights

import (
	"context"

	"github.com/donovandicks/rgo/pkg/api/errors"
)

type AddInsightInput struct {
	Body struct {
		Statement string `json:"statement"`
	}
}

type AddInsightOutput struct{}

func (r *InsightsRoute) AddInsight(ctx context.Context, input *AddInsightInput) (*AddInsightOutput, error) {
	err := r.embedder.StoreInsight(ctx, input.Body.Statement)
	if err != nil {
		return nil, errors.NewInternalServerError(ctx, err)
	}

	return &AddInsightOutput{}, nil
}
