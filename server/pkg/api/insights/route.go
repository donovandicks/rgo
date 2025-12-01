package insights

import (
	"net/http"

	"github.com/donovandicks/rgo/server/internal/ai"
	"github.com/donovandicks/rgo/server/internal/o11y"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

type InsightsRoute struct {
	embedder *ai.EmbeddingService
}

func NewRoute(db *gorm.DB) *InsightsRoute {
	embedder, err := ai.NewGeminiEmbedder()
	if err != nil {
		// TODO: Handle
		panic(err)
	}

	return &InsightsRoute{
		embedder: ai.NewEmbeddingService(embedder, db),
	}
}

func (r *InsightsRoute) Register(api huma.API) error {
	group := huma.NewGroup(api, "/insights")

	huma.Register(
		group,
		huma.Operation{
			OperationID:   "insights-create",
			Method:        http.MethodPost,
			Path:          "/",
			Summary:       "Add a new insight",
			Tags:          []string{"insights"},
			DefaultStatus: 201,
		},
		o11y.TraceRoute("create insight", r.CreateInsight),
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID: "insights-list",
			Method:      http.MethodGet,
			Path:        "/",
			Summary:     "List insights",
			Tags:        []string{"insights"},
		},
		o11y.TraceRoute("list insights", r.ListInsights, o11y.WithInput[ListInsightsInput, ListInsightsOutput](), o11y.WithOutput[ListInsightsInput, ListInsightsOutput]()),
	)

	huma.Register(
		group,
		huma.Operation{
			OperationID:   "insights-delete",
			Method:        http.MethodDelete,
			Path:          "/{id}",
			Summary:       "Delete insight",
			Tags:          []string{"insights"},
			DefaultStatus: 204,
		},
		o11y.TraceRoute("delete insight", r.DeleteInsight, o11y.WithInput[DeleteInsightInput, DeleteInsightOutput]()),
	)

	return nil
}
