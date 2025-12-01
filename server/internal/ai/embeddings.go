package ai

import (
	"context"
	"errors"
	"fmt"

	"github.com/donovandicks/rgo/server/internal/db"
	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// castToFloat32 converts an embedding generated as a []float64 to a []float32.
func castToFloat32(embedding []float64) []float32 {
	casted := make([]float32, len(embedding))
	for i, val := range embedding {
		casted[i] = float32(val)
	}

	return casted
}

// Embedder handles vector embeddings for RAG.
type Embedder interface {
	EmbedDocument(ctx context.Context, text string) ([]float32, error)
	EmbedQuery(ctx context.Context, text string) ([]float32, error)
}

type EmbeddingService struct {
	embedder Embedder
	db       *gorm.DB
}

func NewEmbeddingService(embedder Embedder, db *gorm.DB) *EmbeddingService {
	return &EmbeddingService{
		embedder: embedder,
		db:       db,
	}
}

// FindInsights retrieves items from the vector database based on vector comparison
// with an embedding of the given query.
func (e *EmbeddingService) FindInsights(ctx context.Context, query string) ([]db.Insight, error) {
	queryEmbedding, err := e.embedder.EmbedQuery(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get query embedding: %w", err)
	}

	vector := pgvector.NewVector(queryEmbedding)

	var insights []db.Insight
	err = e.db.
		WithContext(ctx).
		Select("*, 1 - (embedding <=> ?) as similarity", vector).
		// TODO: Parameterize minimum score
		Where("1 - (embedding <=> ?) > ?", vector, 0.8).
		Order(gorm.Expr("embedding <=> ?", vector)).
		Limit(3).
		Find(&insights).
		Error
	if err != nil {
		return nil, err
	}

	return insights, nil
}

// StoreInsight creates an embedding for the given statement and stores it in the
// vector database.
func (e *EmbeddingService) StoreInsight(ctx context.Context, statement string) error {
	stmtEmbedding, err := e.embedder.EmbedDocument(ctx, statement)
	if err != nil {
		return fmt.Errorf("failed to get statement embedding: %w", err)
	}

	return gorm.G[db.Insight](e.db).Create(ctx, &db.Insight{
		Content:   statement,
		Embedding: pgvector.NewVector(stmtEmbedding),
	})
}

// ListInsights retrieves all insights from the database.
func (e *EmbeddingService) ListInsights(ctx context.Context) ([]db.Insight, error) {
	return gorm.G[db.Insight](e.db).Find(ctx)
}

func (e *EmbeddingService) DeleteInsight(ctx context.Context, id uuid.UUID) error {
	filter := db.Insight{ID: datatypes.UUID(id)}

	err := e.db.Unscoped().
		WithContext(ctx).
		Where(&filter).
		Delete(&filter).
		Error

	if err == nil || errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}

	return err
}
