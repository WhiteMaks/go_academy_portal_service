package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/util/applog"
	"github.com/stretchr/testify/require"
)

func TestWithOperation_AttachesLogger(t *testing.T) {
	base := applog.Default()
	ctx := applog.WithLogger(context.Background(), base)
	ctx = WithOperation(ctx, "athlete", "CreateAthleteV1")
	require.NotSame(t, base, applog.FromContext(ctx))
}

func TestLogUnexpectedServiceError(t *testing.T) {
	LogUnexpectedServiceError(context.Background(), "test", nil)

	ctx := applog.WithLogger(context.Background(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	require.NotPanics(t, func() {
		LogUnexpectedServiceError(ctx, "payment", errors.New("boom"))
	})
}
