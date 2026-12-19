package applog

import (
	"context"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Graylog2/go-gelf/gelf"
)

const (
	TraceLevel slog.Level = -8
)

type traceIDKey struct{}

var (
	globalOnce sync.Once
	defaultLog *slog.Logger
)

type Config struct {
	Level           string
	ServiceName     string
	GelfHost        string
	GelfPort        int
	GelfCompression bool
}

func buildLogger(cfg Config) *slog.Logger {
	minLevel := ParseLevel(cfg.Level)
	replaceAttr := func(groups []string, a slog.Attr) slog.Attr {
		if a.Key == slog.LevelKey {
			level := a.Value.Any().(slog.Level)
			if level == TraceLevel {
				return slog.String(slog.LevelKey, "TRACE")
			}
		}
		return a
	}
	handlerOpts := &slog.HandlerOptions{
		Level:       minLevel,
		AddSource:   true,
		ReplaceAttr: replaceAttr,
	}

	stdoutHandler := slog.NewJSONHandler(os.Stdout, handlerOpts)
	handlers := []slog.Handler{stdoutHandler}

	if cfg.GelfHost != "" {
		addr := cfg.GelfHost
		if cfg.GelfPort > 0 {
			addr = addr + ":" + strconv.Itoa(cfg.GelfPort)
		}
		w, err := gelf.NewWriter(addr)
		if err != nil {
			slog.New(slog.NewJSONHandler(os.Stdout, nil)).Warn("gelf writer disabled", "error", err.Error(), "addr", addr)
		} else {
			w.CompressionType = gelf.CompressNone
			if cfg.GelfCompression {
				w.CompressionType = gelf.CompressGzip
			}
			if cfg.ServiceName != "" {
				w.Facility = cfg.ServiceName
			}
			host := cfg.ServiceName
			if host == "" {
				host, _ = os.Hostname()
			}
			handlers = append(handlers, newGelfHandler(w, host, minLevel, true, replaceAttr))
			slog.New(slog.NewJSONHandler(os.Stdout, nil)).Info(
				"gelf log shipping enabled",
				"addr", addr,
				"protocol", "udp",
				"format", "structured",
			)
		}
	}

	logger := slog.New(newFanoutHandler(handlers...))
	if cfg.ServiceName != "" {
		logger = logger.With("service", cfg.ServiceName)
	}
	return logger
}

func Init(cfg Config) (*slog.Logger, error) {
	globalOnce.Do(func() {
		defaultLog = buildLogger(cfg)
		slog.SetDefault(defaultLog)
	})
	return defaultLog, nil
}

func Default() *slog.Logger {
	if defaultLog == nil {
		defaultLog = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
		slog.SetDefault(defaultLog)
	}
	return defaultLog
}

type contextKey struct{}

func WithLogger(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, contextKey{}, logger)
}

func FromContext(ctx context.Context) *slog.Logger {
	if ctx == nil {
		return Default()
	}
	if logger, ok := ctx.Value(contextKey{}).(*slog.Logger); ok && logger != nil {
		return logger
	}
	return Default()
}

func ContextWithTraceID(ctx context.Context, traceID string) context.Context {
	ctx = context.WithValue(ctx, traceIDKey{}, traceID)
	logger := FromContext(ctx).With("trace_id", traceID)
	return WithLogger(ctx, logger)
}

func TraceIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(traceIDKey{}).(string); ok {
		return v
	}
	return ""
}

func ParseLevel(raw string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "trace":
		return TraceLevel
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func DurationAttr(key string, d time.Duration) slog.Attr {
	return slog.String(key, d.String())
}
