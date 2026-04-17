package postgres

import (
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func RunMigrations(dsn, migrationsPath string) error {
	m, err := migrate.New(
		migrationsPath,
		dsn,
	)
	if err != nil {
		return fmt.Errorf("init migrate: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		if downErr := m.Steps(-1); downErr != nil {
			return fmt.Errorf("migration failed and rollback failed: %w (rollback: %v)", err, downErr)
		}
		return fmt.Errorf("run migrations: %w", err)
	}

	return nil
}

func ForceVersion(dsn, migrationsPath string, version uint) error {
	m, err := migrate.New(migrationsPath, dsn)
	if err != nil {
		return err
	}
	return m.Force(int(version))
}

func GetVersion(dsn, migrationsPath string) (uint, bool, error) {
	m, err := migrate.New(migrationsPath, dsn)
	if err != nil {
		return 0, false, err
	}
	return m.Version()
}
