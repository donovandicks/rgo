// Package db defines the db client and config, as well as
// database types and schemas.
package db

import (
	"fmt"
	"log/slog"
	"sync"

	"github.com/donovandicks/rgo/internal/env"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/plugin/opentelemetry/tracing"
)

var Client = sync.OnceValue(func() *gorm.DB {
	dbhost := env.GetEnvOr("POSTGRES_HOST", "localhost")
	dbport := env.GetEnvOr("POSTGRES_PORT", "5432")
	dbuser := env.GetEnvOr("POSTGRES_USER", "rgo")
	dbpass := env.GetEnvOr("POSTGRES_PASSWORD", "password")
	dbname := env.GetEnvOr("POSTGRES_DB", "rgo")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s",
		dbhost,
		dbport,
		dbuser,
		dbpass,
		dbname,
	)

	slog.Debug("connecting to database")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		slog.Error("failed to open database connection", "error", err)
		panic(err)
	}

	if err := db.Use(tracing.NewPlugin()); err != nil {
		slog.Error("failed to setup database tracing", "error", err)
	}

	slog.Info("applying database migrations")
	if err := migrate(db); err != nil {
		slog.Error("failed to apply database migrations", "error", err)
		panic(err)
	}

	return db
})

func migrate(db *gorm.DB) error {
	return db.AutoMigrate(&Rule{}, &EvaluationEvent{}, &Aggregate{})
}
