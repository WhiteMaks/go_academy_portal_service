package main

import (
	"database/sql"
	"log/slog"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/microservice"
	"github.com/WhiteMaks/go_academy_portal_service/util"
	"github.com/WhiteMaks/go_academy_portal_service/util/applog"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func Run(configPath string) int {
	gin.SetMode("release")

	config, err := util.LoadConfig(configPath)
	if err != nil {
		slog.Error("failed to load config", slog.String("error", err.Error()))
		return 1
	}

	if _, err = applog.Init(applog.Config{
		Level:           config.Logging.Level,
		ServiceName:     config.Logging.ServiceName,
		GelfHost:        config.Logging.GelfHost,
		GelfPort:        config.Logging.GelfPort,
		GelfCompression: config.Logging.GelfCompression,
	}); err != nil {
		slog.Error("failed to init logging", slog.String("error", err.Error()))
		return 1
	}

	logger := applog.Default()
	logger.Info("starting microservice", slog.Int("port", config.Microservice.Port))

	dbConnection, err := sql.Open("postgres", config.Database.ConnectionString)
	if err != nil {
		logger.Error("failed to open database", slog.String("error", err.Error()))
		return 1
	}
	if pingErr := dbConnection.Ping(); pingErr != nil {
		logger.Error("failed to ping database", slog.String("error", pingErr.Error()))
		return 1
	}
	logger.Info("database connection established")

	store := database.NewStore(dbConnection)

	ms := microservice.NewMicroservice(config.Microservice, store)
	if startErr := startMicroservice(ms); startErr != nil {
		logger.Error("failed to start HTTP server", slog.String("error", startErr.Error()))
		return 1
	}
	return 0
}

var startMicroservice = func(ms *microservice.Microservice) error {
	return ms.Start()
}
