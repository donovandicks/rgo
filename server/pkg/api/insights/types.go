package insights

import (
	"time"

	"github.com/donovandicks/rgo/server/internal/db"
)

type Insight struct {
	Content    string  `json:"content"`
	Similarity float32 `json:"similarity"`
	CreatedAt  string  `json:"createdAt"`
	UpdatedAt  string  `json:"updatedAt"`
}

func (i *Insight) FromORM(in db.Insight) *Insight {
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
