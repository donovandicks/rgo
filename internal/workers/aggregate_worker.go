package workers

import (
	"context"
	"log/slog"
	"time"

	"github.com/donovandicks/rgo/internal/db"

	"gorm.io/gorm"
)

const (
	DefaultWindowSize time.Duration = 1 * time.Minute
)

type AggregateWorker struct {
	db         *gorm.DB
	windowSize time.Duration
}

func NewAggregateWorker(db *gorm.DB) *AggregateWorker {
	// TODO: Parameterize window size
	return &AggregateWorker{db: db, windowSize: DefaultWindowSize}
}

type AggregateKey struct {
	RuleID      string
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
	var lastRollup time.Time
	p.db.Table(db.Aggregate{}.TableName()).Select("MAX(window_end)").Take(&lastRollup)

	events, err := gorm.G[db.EvaluationEvent](p.db).
		Where("created_at > ?", lastRollup).
		Find(ctx)
	if err != nil {
		slog.Error("failed to get events for rollup period", "lastRollup", lastRollup)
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
			RuleID:         key.RuleID,
			WindowStart:    key.WindowStart,
			WindowEnd:      key.WindowEnd,
			ExecCount:      value.ExecCount,
			PassCount:      value.PassCount,
			FailCount:      value.FailCount,
			AverageLatency: avgLatency,
		}); err != nil {
			slog.Error("failed to write rollup for rule", "rule", key.RuleID)
		}
	}

	return nil
}

func (p *AggregateWorker) purgeEvents() {
	result := p.db.
		Where("created_at < ?", time.Now().Add(-p.windowSize)).
		Delete(&db.EvaluationEvent{})

	if result.Error != nil {
		slog.Error("failed to purge eval records", "error", result.Error)
		return
	}

	if result.RowsAffected > 0 {
		slog.Info("purged eval records", "records", result.RowsAffected)
		return
	}
}

func (p *AggregateWorker) Start() {
	ctx := context.Background()
	slog.Info("starting aggregate worker")

	for {
		err := p.aggregateEvents(ctx)
		if err == nil {
			p.purgeEvents()
		}

		time.Sleep(p.windowSize)
	}
}
