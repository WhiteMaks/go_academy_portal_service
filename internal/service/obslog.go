package service

import (
	"context"
	"log/slog"

	"github.com/WhiteMaks/go_academy_portal_service/util/applog"
)

func WithOperation(ctx context.Context, component, operation string) context.Context {
	logger := applog.FromContext(ctx).With(
		slog.String("component", component),
		slog.String("operation", operation),
	)
	return applog.WithLogger(ctx, logger)
}

func LogUnexpectedServiceError(ctx context.Context, component string, err error) {
	if err == nil {
		return
	}
	applog.FromContext(ctx).Error("unclassified service error",
		slog.String("component", component),
		slog.String("error", err.Error()),
	)
}
