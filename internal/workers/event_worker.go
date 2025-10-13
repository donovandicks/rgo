// Package workers defines various background workers.
package workers

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/donovandicks/rgo/internal/db"
	"github.com/donovandicks/rgo/internal/o11y"
	"github.com/donovandicks/rgo/pkg/rules"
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
	var ruleID string
	if e.Rule.ID == "" {
		ruleID = e.Rule.GenerateHash()[:12]
	} else {
		ruleID = e.Rule.ID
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

// execute converts an event to the ORM model and stores it in the database.
func (e *EventWorker) execute(ctx context.Context, event EvalEvent) {
	ctx, span := o11y.Tracer.Start(ctx, "run event-worker")
	defer span.End()

	dbEvent := eventToORM(event)

	if err := gorm.G[db.EvaluationEvent](e.db).Create(ctx, dbEvent); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return
	}
}

// Start tells the EventWorker to begin listening for events.
//
// NOTE: Blocking. Should be run in a goroutine.
func (e *EventWorker) Start() {
	slog.Info("starting events worker")
	ctx := context.Background()

	for event := range e.events {
		e.execute(ctx, event)
	}
}
