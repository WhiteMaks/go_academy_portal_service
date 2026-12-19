package applog

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func LogHTTPError(c *gin.Context, domain string, err error, status int, extra ...slog.Attr) {
	logger := FromGin(c).With(
		slog.String("domain", domain),
		slog.Int("status", status),
	)
	if c != nil && c.Request != nil {
		logger = logger.With(
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
		)
	}
	if c != nil && c.FullPath() != "" {
		logger = logger.With(slog.String("route", c.FullPath()))
	}
	args := []any{slog.String("error", err.Error())}
	for _, attr := range extra {
		args = append(args, attr)
	}

	switch {
	case status >= http.StatusInternalServerError:
		logger.Error("request failed", args...)
	case status >= http.StatusBadRequest:
		logger.Warn("client error", args...)
	default:
		logger.Info("request completed with status", args...)
	}
}
