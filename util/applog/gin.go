package applog

import (
	"log/slog"

	"github.com/gin-gonic/gin"
)

const GinLoggerKey = "applog"

func FromGin(c *gin.Context) *slog.Logger {
	if c == nil {
		return Default()
	}
	if raw, ok := c.Get(GinLoggerKey); ok {
		if logger, ok := raw.(*slog.Logger); ok && logger != nil {
			return logger
		}
	}
	if c.Request == nil {
		return Default()
	}
	traceID := TraceIDFromContext(c.Request.Context())
	if traceID == "" {
		return Default()
	}
	return Default().With("trace_id", traceID)
}

func SetGinLogger(c *gin.Context, logger *slog.Logger) {
	c.Set(GinLoggerKey, logger)
}
