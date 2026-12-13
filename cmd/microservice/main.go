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

func main() {
	gin.SetMode("release")

	config, err := util.LoadConfig(".")
	if err != nil {
		slog.Error("failed to load config", slog.String("error", err.Error()))
		return
	}

	if _, err = applog.Init(applog.Config{
		Level:           config.Logging.Level,
		ServiceName:     config.Logging.ServiceName,
		GelfHost:        config.Logging.GelfHost,
		GelfPort:        config.Logging.GelfPort,
		GelfCompression: config.Logging.GelfCompression,
	}); err != nil {
		slog.Error("failed to init logging", slog.String("error", err.Error()))
		return
	}

	logger := applog.Default()
	logger.Info("starting microservice", slog.Int("port", config.Microservice.Port))

	dbConnection, err := sql.Open("postgres", config.Database.ConnectionString)
	if err != nil {
		logger.Error("failed to open database", slog.String("error", err.Error()))
		return
	}
	if pingErr := dbConnection.Ping(); pingErr != nil {
		logger.Error("failed to ping database", slog.String("error", pingErr.Error()))
		return
	}
	logger.Info("database connection established")

	store := database.NewStore(dbConnection)

	ms := microservice.NewMicroservice(config.Microservice, store)
	if startErr := ms.Start(); startErr != nil {
		logger.Error("failed to start HTTP server", slog.String("error", startErr.Error()))
	}
}
