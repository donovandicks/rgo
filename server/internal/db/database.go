// Package db defines the db client and config, as well as
// database types and schemas.
package db

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/caarlos0/env/v11"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/plugin/opentelemetry/tracing"
)

type DatabaseOptions struct {
	Host string `env:"POSTGRES_HOST" envDefault:"localhost"`
	Port string `env:"POSTGRES_PORT" envDefault:"5432"`
	User string `env:"POSTGRES_USER" envDefault:"rgo"`
	Name string `env:"POSTGRES_DB" envDefault:"rgo"`

	MaxIdleConns    int           `env:"DB_MAX_IDLE_CONNS" envDefault:"10"`
	MaxOpenConns    int           `env:"DB_MAX_OPEN_CONNS" envDefault:"100"`
	MaxConnLifetime time.Duration `env:"DB_MAX_CONN_LIFETIME" envDefault:"1h"`
}

func LoadDatabaseOptions() *DatabaseOptions {
	var dbo DatabaseOptions
	if err := env.Parse(&dbo); err != nil {
		panic(err)
	}
	return &dbo
}

func (dbo *DatabaseOptions) String() string {
	return fmt.Sprintf(
		"postgresql://%s@%s:*****:%s/%s; maxIdle=%d maxOpen=%d maxLife=%s",
		dbo.Host,
		dbo.User,
		dbo.Port,
		dbo.Name,
		dbo.MaxIdleConns,
		dbo.MaxOpenConns,
		dbo.MaxConnLifetime,
	)
}

func (dbo *DatabaseOptions) password() string {
	if val := os.Getenv("POSTGRES_PASSWORD"); val != "" {
		return val
	}

	return "password"
}

func (dbo *DatabaseOptions) dsn() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s",
		dbo.Host,
		dbo.Port,
		dbo.User,
		dbo.password(),
		dbo.Name,
	)
}

var Client = sync.OnceValue(func() *gorm.DB {
	dbo := LoadDatabaseOptions()

	slog.Info("connecting to database", "options", dbo.String())
	db, err := gorm.Open(postgres.Open(dbo.dsn()), &gorm.Config{})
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
	sqlDB.SetMaxIdleConns(dbo.MaxIdleConns)
	sqlDB.SetMaxOpenConns(dbo.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(dbo.MaxConnLifetime)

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
