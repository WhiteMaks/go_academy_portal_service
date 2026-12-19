package applog

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestParseLevel_AllBranches(t *testing.T) {
	require.Equal(t, TraceLevel, ParseLevel("trace"))
	require.Equal(t, slog.LevelDebug, ParseLevel("DEBUG"))
	require.Equal(t, slog.LevelWarn, ParseLevel("warning"))
	require.Equal(t, slog.LevelError, ParseLevel(" error "))
	require.Equal(t, slog.LevelInfo, ParseLevel("info"))
	require.Equal(t, slog.LevelInfo, ParseLevel("unknown"))
}

func TestDefaultAndContextLogger(t *testing.T) {
	log := Default()
	require.NotNil(t, log)

	child := slog.New(slog.NewTextHandler(nil, nil))
	ctx := WithLogger(context.Background(), child)
	require.Same(t, child, FromContext(ctx))
	require.Same(t, log, FromContext(nil))
	require.Same(t, log, FromContext(context.Background()))

	ctx = ContextWithTraceID(context.Background(), "tid-1")
	require.Equal(t, "tid-1", TraceIDFromContext(ctx))
	require.Equal(t, "", TraceIDFromContext(nil))
	require.Equal(t, "", TraceIDFromContext(context.Background()))
}

func TestDurationAttr(t *testing.T) {
	d := DurationAttr("elapsed", 2*time.Second)
	require.Equal(t, "elapsed", d.Key)
	require.Equal(t, "2s", d.Value.String())
}

func TestInit_StdoutOnly(t *testing.T) {
	logger, err := Init(Config{
		Level:       "trace",
		ServiceName: "test-applog",
	})
	require.NoError(t, err)
	require.NotNil(t, logger)
}

func TestInit_GelfDisabledOnBadAddress(t *testing.T) {
	logger, err := Init(Config{
		Level:       "info",
		ServiceName: "gelf-off",
		GelfHost:    "127.0.0.1",
		GelfPort:    1,
	})
	require.NoError(t, err)
	require.NotNil(t, logger)
}
