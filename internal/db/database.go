package db

import (
	"fmt"

	"github.com/donovandicks/rgo/internal/env"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var Client *gorm.DB

func init() {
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

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	Client = db
}
