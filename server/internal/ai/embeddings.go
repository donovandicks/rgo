package ai

import (
	"context"
	"fmt"

	"github.com/donovandicks/rgo/server/internal/db"
	"github.com/openai/openai-go"
	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Embedder handles vector embeddings for RAG.
type Embedder struct {
	client openai.Client
	db     *gorm.DB
}

func NewEmbedder(client *openai.Client, db *gorm.DB) *Embedder {
	return &Embedder{
		client: openai.NewClient(),
		db:     db,
	}
}

// castToFloat32 converts an embedding generated as a []float64 to a []float32.
func (e *Embedder) castToFloat32(embedding []float64) []float32 {
	casted := make([]float32, len(embedding))
	for i, val := range embedding {
		casted[i] = float32(val)
	}

	return casted
}

// NewEmbedding creates a new embedding for the given text.
func (e *Embedder) NewEmbedding(ctx context.Context, text string) ([]float64, error) {
	response, err := e.client.Embeddings.New(
		ctx,
		openai.EmbeddingNewParams{
			Model: "text-embedding-3-small",
			Input: openai.EmbeddingNewParamsInputUnion{
				OfString: openai.String(text),
			},
		},
	)
	if err != nil {
		return nil, err
	}

	return response.Data[0].Embedding, nil
}

// FindInsights retrieves items from the vector database based on vector comparison
// with an embedding of the given query.
func (e *Embedder) FindInsights(ctx context.Context, query string) ([]db.Insight, error) {
	queryEmbedding, err := e.NewEmbedding(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get query embedding: %w", err)
	}

	var insights []db.Insight
	err = e.db.WithContext(ctx).Clauses(clause.OrderBy{
		Expression: clause.Expr{
			SQL:  "embedding <-> ?",
			Vars: []any{pgvector.NewVector(e.castToFloat32(queryEmbedding))},
		},
	}).Limit(3).Find(&insights).Error
	if err != nil {
		return nil, err
	}

	return insights, nil
}

// StoreInsight creates an embedding for the given statement and stores it in the
// vector database.
func (e *Embedder) StoreInsight(ctx context.Context, statement string) error {
	stmtEmbedding, err := e.NewEmbedding(ctx, statement)
	if err != nil {
		return fmt.Errorf("failed to get statement embedding: %w", err)
	}

	return gorm.G[db.Insight](e.db).Create(ctx, &db.Insight{
		Content:   statement,
		Embedding: pgvector.NewVector(e.castToFloat32(stmtEmbedding)),
	})
}

// ListInsights retrieves all insights from the database.
func (e *Embedder) ListInsights(ctx context.Context) ([]db.Insight, error) {
	return gorm.G[db.Insight](e.db).Find(ctx)
}
