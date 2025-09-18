package workers

import (
	"log/slog"
	"time"

	"github.com/donovandicks/rgo/internal/db"

	"gorm.io/gorm"
)

type PurgeWorker struct {
	db *gorm.DB
}

func NewPurgeWorker(db *gorm.DB) *PurgeWorker {
	return &PurgeWorker{db}
}

func (p *PurgeWorker) Start() {
	slog.Info("starting purge worker")

	for {
		result := p.db.
			Where("created_at < ?", time.Now().Add(-1*time.Minute)).
			Delete(&db.EvaluationEvent{})

		if result.Error != nil {
			slog.Error("failed to purge eval records", "error", result.Error)
		} else if result.RowsAffected > 0 {
			slog.Info("purged eval records", "records", result.RowsAffected)
		}

		time.Sleep(1 * time.Minute)
	}
}
