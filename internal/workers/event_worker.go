package workers

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/donovandicks/rgo/internal/db"
	"github.com/donovandicks/rgo/pkg/rules"
	"gorm.io/gorm"
)

type EvalEvent struct {
	Rule         *rules.Rule
	Result       bool
	Explanation  *string
	LatencyMicro int64
}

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

func (e *EventWorker) Start() {
	slog.Info("starting events worker")
	ctx := context.Background()

	for event := range e.events {
		dbEvent := eventToORM(event)

		if err := gorm.G[db.EvaluationEvent](e.db).Create(ctx, dbEvent); err != nil {
			slog.Error("recording eval event", "error", err)
			continue
		}

		slog.Debug("inserted eval event")
	}
}
