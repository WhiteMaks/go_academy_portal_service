package applog

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/Graylog2/go-gelf/gelf"
	"github.com/stretchr/testify/require"
)

func TestFanoutHandler_EnabledAndWithGroup(t *testing.T) {
	disabled := &countingHandler{level: slog.LevelError}
	enabled := &countingHandler{level: slog.LevelInfo}
	root := newFanoutHandler(disabled, enabled)

	require.True(t, root.Enabled(context.Background(), slog.LevelInfo))
	require.False(t, root.Enabled(context.Background(), slog.LevelDebug))

	grouped := root.WithGroup("ops").(*fanoutHandler)
	require.NotNil(t, grouped)
	require.Len(t, grouped.handlers, 2)
}

func TestGELFHandler_EnabledHandleWithGroup(t *testing.T) {
	w, err := gelf.NewWriter("127.0.0.1:9")
	require.NoError(t, err)

	h := newGelfHandler(w, "", slog.LevelInfo, true, nil)
	require.True(t, h.Enabled(context.Background(), slog.LevelInfo))
	require.False(t, h.Enabled(context.Background(), slog.LevelDebug))

	record := slog.NewRecord(time.Now(), slog.LevelWarn, "gelf-test", 0)
	record.AddAttrs(
		slog.String("k", "v"),
		slog.Group("grp", slog.Int("n", 1)),
		slog.String(slog.LevelKey, "ignored"),
	)
	require.NoError(t, h.Handle(context.Background(), record))

	withGroup := h.WithGroup("tenant").(*gelfHandler)
	require.NotNil(t, withGroup)
	require.NoError(t, withGroup.WithGroup("").Handle(context.Background(), record))
}

func TestFanoutHandler_HandleSkipsDisabledChild(t *testing.T) {
	low := &countingHandler{level: slog.LevelError}
	high := &countingHandler{level: slog.LevelInfo, onHandle: func() {}}
	root := newFanoutHandler(low, high)
	record := slog.NewRecord(time.Now(), slog.LevelInfo, "msg", 0)
	require.NoError(t, root.Handle(context.Background(), record))
}

func TestGELFHelpers_ValueKinds(t *testing.T) {
	require.Equal(t, "_x", gelfFieldKey("x"))
	require.Equal(t, "", gelfFieldKey(""))
	require.Equal(t, "_already", gelfFieldKey("_already"))
	require.Equal(t, "a_b", attrKey([]string{"a"}, "b"))

	require.Equal(t, "s", valueToAny(slog.StringValue("s")))
	require.Equal(t, int64(3), valueToAny(slog.Int64Value(3)))
	require.Equal(t, uint64(4), valueToAny(slog.Uint64Value(4)))
	require.Equal(t, 1.5, valueToAny(slog.Float64Value(1.5)))
	require.Equal(t, true, valueToAny(slog.BoolValue(true)))
	require.Equal(t, time.Second.String(), valueToAny(slog.DurationValue(time.Second)))
	require.NotEmpty(t, valueToAny(slog.TimeValue(time.Now())))
	require.Equal(t, "any", valueToAny(slog.AnyValue("any")))
	require.Equal(t, "via-logvaluer", valueToAny(slog.AnyValue(logValuerStub{})))
	require.Equal(t, "INFO", formatLevel(slog.LevelInfo))
	require.Equal(t, int32(gelf.LOG_WARNING), slogLevelToGELF(slog.LevelWarn))
	require.Equal(t, int32(gelf.LOG_ERR), slogLevelToGELF(slog.LevelError+1))
	require.Equal(t, int32(gelf.LOG_DEBUG), slogLevelToGELF(TraceLevel-1))

	cloned := slicesCloneAttrs([]slog.Attr{slog.String("a", "b")})
	require.Len(t, cloned, 1)
	require.Nil(t, slicesCloneAttrs(nil))
}

type logValuerStub struct{}

func (logValuerStub) LogValue() slog.Value { return slog.StringValue("via-logvaluer") }

func TestInit_GelfCompressionBranch(t *testing.T) {
	logger, err := Init(Config{
		Level:           "debug",
		ServiceName:     "gzip-test",
		GelfHost:        "127.0.0.1",
		GelfPort:        9,
		GelfCompression: true,
	})
	require.NoError(t, err)
	require.NotNil(t, logger)
}
