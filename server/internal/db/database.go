// Package db defines the db client and config, as well as
// database types and schemas.
package db

import (
	"database/sql"
	"fmt"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/donovandicks/rgo/server/internal/env"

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

	fmt.Printf("connecting to database dsn=%s\n", dsn)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		slog.Error("failed to open database connection", "error", err)
		panic(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		slog.Error("failed to get *sql.DB from gorm.DB")
		panic(err)
	}
	// Connection pooling settings
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(1 * time.Hour)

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

func NewMockDB(t *testing.T) (*sql.DB, *gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database: %v", err)
	}

	gDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm database: %v", err)
	}

	return db, gDB, mock
}
