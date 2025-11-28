// Package workers defines various background workers.
package workers

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/donovandicks/rgo/server/internal/db"
	"github.com/donovandicks/rgo/server/internal/o11y"
	"github.com/donovandicks/rgo/server/pkg/rules"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/codes"
	"gorm.io/gorm"
)

type EvalEvent struct {
	Rule         *rules.Rule
	Result       bool
	Explanation  *string
	LatencyMicro int64
}

// EventWorker receives `EvalEvent`s and stores them in the database.
type EventWorker struct {
	db     *gorm.DB
	events <-chan EvalEvent
}

func NewEventWorker(db *gorm.DB, jobs <-chan EvalEvent) *EventWorker {
	return &EventWorker{db, jobs}
}

func eventToORM(e EvalEvent) *db.EvaluationEvent {
	var ruleID uuid.UUID
	if e.Rule.ID == nil || e.Rule.ID.String() == "" {
		ruleID = uuid.New()
	} else {
		ruleID = *e.Rule.ID
	}

	dbEvent := &db.EvaluationEvent{
		RuleID:       ruleID,
		Result:       e.Result,
		LatencyMicro: e.LatencyMicro,
	}

	if e.Explanation != nil && *e.Explanation != "" {
		dbEvent.Explanation = sql.NullString{String: *e.Explanation, Valid: true}
	}

	return dbEvent
}

// flushBatch saves a given batch of events to the database.
func (e *EventWorker) flushBatch(ctx context.Context, batch []*db.EvaluationEvent) {
	ctx, span := o11y.Tracer.Start(ctx, "event-worker::flushBatch")
	defer span.End()

	if err := e.db.WithContext(ctx).Create(batch).Error; err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
}

// Start tells the EventWorker to begin listening for events.
//
// NOTE: Blocking. Should be run in a goroutine.
func (e *EventWorker) Start() {
	slog.Info("starting events worker")
	ctx := context.Background()

	maxBatchSize := 100
	batch := make([]*db.EvaluationEvent, 0, maxBatchSize)
	ticker := time.NewTicker(5 * time.Second)

	for {
		select {
		case event := <-e.events:
			batch = append(batch, eventToORM(event))
			if len(batch) >= maxBatchSize {
				e.flushBatch(ctx, batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				e.flushBatch(ctx, batch)
				batch = batch[:0]
			}
		}
	}
}
