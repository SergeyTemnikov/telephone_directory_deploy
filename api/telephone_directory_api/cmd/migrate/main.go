package main

import (
	"flag"
	"fmt"
	"log"
	"phone_directory_api/internal/config"
	"phone_directory_api/internal/postgres"

	"github.com/golang-migrate/migrate/v4"
)

func main() {
	command := flag.String("command", "up", "Migration command: up, down, version, force")
	steps := flag.Int("steps", 1, "Number of steps for up/down")
	version := flag.Uint("version", 0, "Target version for force")
	flag.Parse()

	cfg := config.MustLoad()
	sslMode := cfg.StorageConfig.SSLMode
	if sslMode == "" {
		sslMode = "disable"
	}
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.StorageConfig.User,
		cfg.StorageConfig.Password,
		cfg.StorageConfig.Host,
		cfg.StorageConfig.Port,
		cfg.StorageConfig.DBName,
		sslMode,
	)
	migrationsPath := "file://migrations"

	switch *command {
	case "up":
		if err := postgres.RunMigrations(dsn, migrationsPath); err != nil {
			log.Fatal("Migration up failed:", err)
		}
		fmt.Println("Migrations applied successfully")

	case "down":
		m, err := migrate.New(migrationsPath, dsn)
		if err != nil {
			log.Fatal(err)
		}
		if err := m.Steps(-*steps); err != nil && err != migrate.ErrNoChange {
			log.Fatal("Migration down failed:", err)
		}
		fmt.Printf("Rolled back %d step(s)\n", *steps)

	case "version":
		m, err := migrate.New(migrationsPath, dsn)
		if err != nil {
			log.Fatal(err)
		}
		v, dirty, err := m.Version()
		if err != nil {
			log.Fatal("Failed to get version:", err)
		}
		fmt.Printf("Current version: %d (dirty: %v)\n", v, dirty)

	case "force":
		if *version == 0 {
			log.Fatal("Version flag is required for force command")
		}
		if err := postgres.ForceVersion(dsn, migrationsPath, *version); err != nil {
			log.Fatal("Force failed:", err)
		}
		fmt.Printf("Version forced to %d\n", *version)

	case "fix":
		fmt.Println("Fixing dirty migration state...")
		m, err := migrate.New(migrationsPath, dsn)
		if err != nil {
			log.Fatal(err)
		}
		v, dirty, err := m.Version()
		if err != nil {
			log.Fatal("Failed to get version:", err)
		}
		if !dirty {
			fmt.Println("Database is not dirty, nothing to fix")
			return
		}

		if err := m.Force(int(v)); err != nil {
			log.Fatal("Force failed:", err)
		}
		fmt.Printf("Fixed dirty state at version %d\n", v)
		fmt.Println("Check your database for partial changes!")

	default:
		log.Fatal("Unknown command:", *command)
	}
}
