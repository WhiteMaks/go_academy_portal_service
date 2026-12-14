package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/WhiteMaks/go_academy_portal_service/util"
	"github.com/WhiteMaks/go_academy_portal_service/util/applog"
	"github.com/golang-migrate/migrate/v4"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	_ "github.com/lib/pq"
)

func Run(configPath string) int {
	config, err := util.LoadConfig(configPath)
	if err != nil {
		slog.Error("failed to load config", slog.String("error", err.Error()))
		return 1
	}

	if _, err = applog.Init(applog.Config{
		Level:       config.Logging.Level,
		ServiceName: config.Logging.ServiceName,
		GelfHost:    config.Logging.GelfHost,
		GelfPort:    config.Logging.GelfPort,
	}); err != nil {
		slog.Error("failed to init logging", slog.String("error", err.Error()))
		return 1
	}

	logger := applog.Default()
	logger.Info("starting database migration")

	if err = migrateDatabase("file://.database/migrations", config.Database.ConnectionString); err != nil {
		logger.Error("schema migration failed", slog.String("error", err.Error()))
		return 1
	}
	logger.Info("schema migration completed")

	if err = migrateFunctions(".database/functions", config.Database.ConnectionString); err != nil {
		logger.Error("functions migration failed", slog.String("error", err.Error()))
		return 1
	}
	logger.Info("functions migration completed")
	return 0
}

func migrateDatabase(migrationsDir string, connectionString string) error {
	migrations, err := migrate.New(migrationsDir, connectionString)
	if err != nil {
		return err
	}

	err = migrations.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	return nil
}

func migrateFunctions(functionsDir string, connectionString string) error {
	dbConnection, err := sql.Open("postgres", connectionString)
	if err != nil {
		return err
	}
	defer dbConnection.Close()

	files, _ := filepath.Glob(filepath.Join(functionsDir, "*.sql"))
	for _, f := range files {
		logger := applog.Default()
		logger.Debug("applying function file", slog.String("file", f))
		sqlBytes, readErr := os.ReadFile(f)
		if readErr != nil {
			return readErr
		}
		_, err := dbConnection.Exec(string(sqlBytes))
		if err != nil {
			return fmt.Errorf("failed in %s: %w", f, err)
		}
	}
	return nil
}
