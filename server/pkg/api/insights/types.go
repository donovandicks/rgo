package insights

import (
	"time"

	"github.com/donovandicks/rgo/server/internal/db"
	"github.com/google/uuid"
)

type Insight struct {
	ID         string  `json:"id"`
	Content    string  `json:"content"`
	Similarity float32 `json:"similarity"`
	CreatedAt  string  `json:"createdAt"`
	UpdatedAt  string  `json:"updatedAt"`
}

func (i *Insight) FromORM(in db.Insight) *Insight {
	i.ID = in.ID.String()
	i.Content = in.Content
	i.Similarity = in.Similarity
	i.CreatedAt = in.CreatedAt.Format(time.RFC3339)
	i.UpdatedAt = in.UpdatedAt.Format(time.RFC3339)

	return i
}

type AddInsightInput struct {
	Body struct {
		Statement string `json:"statement"`
	}
}

type AddInsightOutput struct{}

type ListInsightsInput struct {
	Query string `query:"query"`
}

type ListInsightsOutput struct {
	Body struct {
		Insights []Insight `json:"insights"`
	}
}

type DeleteInsightInput struct {
	ID uuid.UUID `path:"id"`
}

type DeleteInsightOutput struct{}
