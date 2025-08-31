package db

import (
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
