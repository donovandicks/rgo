package db

import (
	"database/sql"
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Rule defines the SQL table for storing rules.
type Rule struct {
	gorm.Model
	ID   string         `gorm:"primaryKey;type:text"` // 12 character prefix from the hash
	Name string         `gorm:"not null"`             // User given name of the rule
	Rule datatypes.JSON `gorm:"not null"`             // Condition graph
	Hash string         `gorm:"unique;not null"`      // Full 256-bit hash of the condition graph
}

func (Rule) TableName() string {
	return "tbl_rules"
}

type EvaluationEvent struct {
	ID           uint           `gorm:"primaryKey;autoIncrement"`
	CreatedAt    time.Time      `gorm:"autoCreateTime"`
	RuleID       string         `gorm:"type:text;not null"`
	Result       bool           `gorm:"type:bool;not null"`
	Explanation  sql.NullString `gorm:"type:text"`
	LatencyMicro int64          `gorm:"type:integer;not null"`
}

func (EvaluationEvent) TableName() string {
	return "tbl_eval_events"
}
