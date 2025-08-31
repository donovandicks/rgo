package db

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Rule defines the SQL table for storing rules.
type Rule struct {
	gorm.Model
	Name string         `gorm:"unique;not null"`
	Rule datatypes.JSON `gorm:"not null"`
	Hash string         `gorm:"unique;not null"`
}
