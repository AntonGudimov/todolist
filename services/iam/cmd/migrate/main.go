package main

import (
	"errors"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"github.com/AntonGudimov/todolist/services/iam/internal/database"
)

func main() {
	databaseURL := os.Getenv("IAM_DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("IAM_DATABASE_URL is required")
	}

	source, err := iofs.New(database.MigrationFiles, "migrations")
	if err != nil {
		log.Fatal(err)
	}

	m, err := migrate.NewWithSourceInstance(
		"embedded",
		source,
		databaseURL,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		sourceErr, databaseErr := m.Close()

		if err := errors.Join(sourceErr, databaseErr); err != nil {
			log.Printf("failed to close migration resources: %v", err)
		}
	}()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatal(err)
	}
}
