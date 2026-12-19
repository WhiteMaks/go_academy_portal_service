package applog

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/Graylog2/go-gelf/gelf"
	"github.com/stretchr/testify/require"
)

func TestGELFHandlerExtraFields(t *testing.T) {
	h := newGelfHandler(nil, "academy-portal-api", slog.LevelDebug, false, func(groups []string, a slog.Attr) slog.Attr {
		if a.Key == slog.LevelKey {
			level := a.Value.Any().(slog.Level)
			if level == TraceLevel {
				return slog.String(slog.LevelKey, "TRACE")
			}
		}
		return a
	})
	h = h.WithAttrs([]slog.Attr{slog.String("service", "academy-portal-api")}).(*gelfHandler)

	extra := make(map[string]interface{}, 8)
	for _, a := range h.attrs {
		h.putAttr(extra, h.groups, a)
	}
	h.putAttr(extra, nil, slog.String("trace_id", "e2fcec2a-51e6-407f-bbc8-5bb22c1d07f2"))
	extra[gelfFieldKey("log_level")] = formatLevel(slog.LevelInfo)

	require.Equal(t, "INFO", extra["_log_level"])
	require.Equal(t, "e2fcec2a-51e6-407f-bbc8-5bb22c1d07f2", extra["_trace_id"])
	require.Equal(t, "academy-portal-api", extra["_service"])
}

func TestFormatLevelTrace(t *testing.T) {
	require.Equal(t, "TRACE", formatLevel(TraceLevel))
	require.Equal(t, gelf.LOG_DEBUG, slogLevelToGELF(TraceLevel))
}

func TestFanoutHandlerClonePerChild(t *testing.T) {
	var stdoutCount int
	stdout := &countingHandler{level: slog.LevelInfo, onHandle: func() { stdoutCount++ }}
	gelfSide := &countingHandler{level: slog.LevelInfo, onHandle: func() {}}
	root := newFanoutHandler(stdout, gelfSide)

	record := slog.NewRecord(time.Now(), slog.LevelInfo, "hello", 0)
	require.NoError(t, root.Handle(context.Background(), record))
	require.Equal(t, 1, stdoutCount)
}

type countingHandler struct {
	level    slog.Level
	onHandle func()
}

func (c *countingHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= c.level
}

func (c *countingHandler) Handle(_ context.Context, _ slog.Record) error {
	c.onHandle()
	return nil
}

func (c *countingHandler) WithAttrs(attrs []slog.Attr) slog.Handler { return c }
func (c *countingHandler) WithGroup(name string) slog.Handler       { return c }
