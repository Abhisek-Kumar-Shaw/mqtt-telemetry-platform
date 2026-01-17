package migrations

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

// Run executes pending migrations
func Run(dbURL string) error {
	// Get migrations directory path
	migrationsPath := "file://" + filepath.Join(os.Getenv("PWD"), "migrations")

	m, err := migrate.New(
		migrationsPath,
		dbURL,
	)
	if err != nil {
		return fmt.Errorf("migration init failed: %w", err)
	}
	defer m.Close()

	// Run up migrations
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migration up failed: %w", err)
	}

	return nil
}

// Version returns current schema version
func Version(dbURL string) (uint, bool, error) {
	migrationsPath := "file://" + filepath.Join(os.Getenv("PWD"), "migrations")

	m, err := migrate.New(
		migrationsPath,
		dbURL,
	)
	if err != nil {
		return 0, false, fmt.Errorf("migration init failed: %w", err)
	}
	defer m.Close()

	version, dirty, err := m.Version()
	return version, dirty, err
}

// Down rolls back all migrations
func Down(dbURL string) error {
	migrationsPath := "file://" + filepath.Join(os.Getenv("PWD"), "migrations")

	m, err := migrate.New(
		migrationsPath,
		dbURL,
	)
	if err != nil {
		return fmt.Errorf("migration init failed: %w", err)
	}
	defer m.Close()

	if err := m.Down(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migration down failed: %w", err)
	}

	return nil
}
