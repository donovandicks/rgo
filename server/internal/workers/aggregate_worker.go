package workers

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/donovandicks/rgo/server/internal/db"
	"github.com/donovandicks/rgo/server/internal/o11y"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	DefaultWindowSize time.Duration = 1 * time.Minute
)

// AggregateWorker scans events over the last window and creates higher
// level statistical aggregates in the database.
type AggregateWorker struct {
	db         *gorm.DB
	windowSize time.Duration
}

func NewAggregateWorker(db *gorm.DB) *AggregateWorker {
	// TODO: Parameterize window size
	return &AggregateWorker{db: db, windowSize: DefaultWindowSize}
}

type AggregateKey struct {
	RuleID      uuid.UUID
	WindowStart time.Time
	WindowEnd   time.Time
}

type AggregateValue struct {
	ExecCount  int
	PassCount  int
	FailCount  int
	LatencySum int64
}

type AggregateBuckets map[AggregateKey]*AggregateValue

func (p *AggregateWorker) aggregateEvents(ctx context.Context) error {
	span := trace.SpanFromContext(ctx)
	var lastRollup sql.NullTime
	p.db.WithContext(ctx).Table(db.Aggregate{}.TableName()).Select("MAX(window_end)").Take(&lastRollup)

	if !lastRollup.Valid {
		// Use zero time if MAX(window_end) is null
		lastRollup.Time = time.Time{}
		lastRollup.Valid = true
	}

	events, err := gorm.G[db.EvaluationEvent](p.db).
		Where("created_at > ?", lastRollup).
		Find(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return err
	}

	buckets := make(AggregateBuckets)
	for _, e := range events {
		windowStart := time.Unix(e.CreatedAt.Unix()-(e.CreatedAt.Unix()%int64(p.windowSize.Seconds())), 0)
		windowEnd := windowStart.Add(p.windowSize)

		key := AggregateKey{RuleID: e.RuleID, WindowStart: windowStart, WindowEnd: windowEnd}
		value := &AggregateValue{}
		if curValue, ok := buckets[key]; !ok {
			buckets[key] = &AggregateValue{}
		} else {
			value = curValue
		}

		value.LatencySum += e.LatencyMicro
		value.ExecCount++
		if e.Result {
			value.PassCount++
		} else {
			value.FailCount++
		}
	}

	for key, value := range buckets {
		var avgLatency float64 = 0
		if value.ExecCount > 0 {
			avgLatency = float64(value.LatencySum) / float64(value.ExecCount)
		}

		if err := gorm.G[db.Aggregate](p.db).Create(ctx, &db.Aggregate{
			RuleID:         datatypes.UUID(key.RuleID),
			WindowStart:    key.WindowStart,
			WindowEnd:      key.WindowEnd,
			ExecCount:      value.ExecCount,
			PassCount:      value.PassCount,
			FailCount:      value.FailCount,
			AverageLatency: avgLatency,
		}); err != nil {
			slog.Error("failed to write rollup for rule", "rule", key.RuleID)
			span.RecordError(err)
		}
	}

	return nil
}

// purgeEvents cleans up events from the database older than the
// start of the last window so records are removed after being
// aggregated.
func (p *AggregateWorker) purgeEvents(ctx context.Context) error {
	result := p.db.
		WithContext(ctx).
		Where("created_at < ?", time.Now().Add(-p.windowSize)).
		Delete(&db.EvaluationEvent{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected > 0 {
		span := trace.SpanFromContext(ctx)
		span.AddEvent("purged_records")
		span.SetAttributes(attribute.Float64("records_purged", float64(result.RowsAffected)))
		return nil
	}

	return nil
}

func (p *AggregateWorker) execute(ctx context.Context) {
	ctx, span := o11y.Tracer.Start(ctx, "run aggregate-worker")
	defer span.End()

	if err := p.aggregateEvents(ctx); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return
	}

	if err := p.purgeEvents(ctx); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return
	}
}

// Start tells the AggregateWorker to begin listening for events.
//
// NOTE: Blocking. Should be run in a goroutine.
func (p *AggregateWorker) Start() {
	ctx := context.Background()
	slog.Info("starting aggregate worker")

	for {
		p.execute(ctx)
		time.Sleep(p.windowSize)
	}
}
