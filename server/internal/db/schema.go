//go:generate go run github.com/donovandicks/rgo/server/cmd/migrations
package db

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Rule defines the SQL table for storing rules.
type Rule struct {
	gorm.Model
	ID      datatypes.UUID `gorm:"primaryKey;type:uuid;default:uuidv7()"` // Randomly geenrated UUID v7
	Name    string         `gorm:"not null;index"`                        // User given name of the rule
	Hash    string         `gorm:"unique;not null"`                       // Full 256-bit hash of the condition graph
	Version int16          `gorm:"type:smallint;check:version > 0"`       // The current version of this rule
	Rule    datatypes.JSON `gorm:"not null"`                              // Condition graph
	Outcome datatypes.JSON `gorm:""`                                      // Outcomes set on the rule
}

func (Rule) TableName() string {
	return "tbl_rules"
}

type EvaluationEvent struct {
	ID           uint           `gorm:"primaryKey;autoIncrement"`
	CreatedAt    time.Time      `gorm:"autoCreateTime"`
	RuleID       uuid.UUID      `gorm:"type:uuid;not null"`
	Result       bool           `gorm:"type:bool;not null"`
	Explanation  sql.NullString `gorm:"type:text"`
	LatencyMicro int64          `gorm:"type:bigint;not null"`
}

func (EvaluationEvent) TableName() string {
	return "tbl_eval_events"
}

type Aggregate struct {
	gorm.Model
	RuleID         datatypes.UUID `gorm:"type:uuid;not null;index:idx_rule_id_window_start"`
	WindowStart    time.Time      `gorm:"not null;index:idx_rule_id_window_start"`
	WindowEnd      time.Time      `gorm:"not null"`
	ExecCount      int            `gorm:"type:integer;not null"`
	PassCount      int            `gorm:"type:integer;not null"`
	FailCount      int            `gorm:"type:integer;not null"`
	AverageLatency float64        `gorm:"type:float(3);not null"` // Average evaluation latency in microseconds
}

func (Aggregate) TableName() string {
	return "tbl_aggregates"
}

type Insight struct {
	gorm.Model
	ID         datatypes.UUID  `gorm:"primaryKey;type:uuid;default:uuidv7()"` // Randomly geenrated UUID v7
	Content    string          `gorm:"type:text;not null" json:"content"`
	Embedding  pgvector.Vector `gorm:"type:vector(1536)" json:"-"`
	Similarity float32         `gorm:"->"`
}

func (Insight) TableName() string {
	return "tbl_insights"
}
