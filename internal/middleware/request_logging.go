package middleware

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/util/applog"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const traceIDHeader = "X-Trace-Id"

func RequestLogging() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := strings.TrimSpace(c.GetHeader(traceIDHeader))
		if traceID == "" {
			traceID = uuid.NewString()
		}

		ctx := applog.ContextWithTraceID(c.Request.Context(), traceID)
		logger := applog.FromContext(ctx).With(
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.String("client_ip", c.ClientIP()),
		)
		ctx = applog.WithLogger(ctx, logger)
		c.Request = c.Request.WithContext(ctx)
		applog.SetGinLogger(c, logger)
		c.Header(traceIDHeader, traceID)

		installResponseBodyCapture(c, defaultMaxHTTPBodyLogBytes)
		requestBody := captureRequestBody(c, defaultMaxHTTPBodyLogBytes)

		target := httpLogTarget(c)
		start := time.Now()
		startMsg := fmt.Sprintf("HTTP %s started [trace_id=%s]", target, traceID)
		if requestBody != "" {
			logger.Log(ctx, applog.TraceLevel, startMsg, slog.String("request_body", requestBody))
		} else {
			logger.Log(ctx, applog.TraceLevel, startMsg)
		}

		c.Next()

		status := c.Writer.Status()
		duration := time.Since(start)
		latency := applog.DurationAttr("latency", duration)
		responseBody := captureResponseBody(c, defaultMaxHTTPBodyLogBytes)
		fields := []any{
			slog.Int("status", status),
			latency,
			slog.Int("response_bytes", c.Writer.Size()),
		}
		if requestBody != "" {
			fields = append(fields, slog.String("request_body", requestBody))
		}
		if responseBody != "" {
			fields = append(fields, slog.String("response_body", responseBody))
		}
		summary := fmt.Sprintf(
			"HTTP %s → %d in %s [trace_id=%s]",
			target,
			status,
			duration.Round(time.Millisecond),
			traceID,
		)

		switch {
		case status >= 500:
			logger.Error(summary, fields...)
		case status >= 400:
			logger.Warn(summary, fields...)
		default:
			logger.Info(summary, fields...)
		}
	}
}

func httpLogTarget(c *gin.Context) string {
	if c == nil || c.Request == nil || c.Request.URL == nil {
		return ""
	}
	target := c.Request.Method + " " + c.Request.URL.Path
	if q := c.Request.URL.RawQuery; q != "" {
		target += "?" + q
	}
	return target
}
