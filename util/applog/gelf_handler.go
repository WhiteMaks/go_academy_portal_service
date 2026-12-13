package applog

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"
	"strings"
	"time"

	"github.com/Graylog2/go-gelf/gelf"
)

type gelfHandler struct {
	w           *gelf.Writer
	host        string
	minLevel    slog.Level
	attrs       []slog.Attr
	groups      []string
	addSource   bool
	replaceAttr func(groups []string, a slog.Attr) slog.Attr
}

func newGelfHandler(w *gelf.Writer, host string, minLevel slog.Level, addSource bool, replaceAttr func([]string, slog.Attr) slog.Attr) *gelfHandler {
	if host == "" {
		host = "localhost"
	}
	return &gelfHandler{
		w:           w,
		host:        host,
		minLevel:    minLevel,
		addSource:   addSource,
		replaceAttr: replaceAttr,
	}
}

func (h *gelfHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.minLevel
}

func (h *gelfHandler) Handle(_ context.Context, r slog.Record) error {
	extra := make(map[string]interface{}, 16)

	for _, a := range h.attrs {
		h.putAttr(extra, h.groups, a)
	}
	r.Attrs(func(a slog.Attr) bool {
		h.putAttr(extra, h.groups, a)
		return true
	})

	// syslog level — число (контракт GELF); строка для UI — log_level (_log_level в wire).
	extra[gelfFieldKey("log_level")] = formatLevel(r.Level)

	if h.addSource && r.PC != 0 {
		frames := runtime.CallersFrames([]uintptr{r.PC})
		frame, _ := frames.Next()
		if frame.File != "" {
			extra[gelfFieldKey("source_file")] = frame.File
		}
		if frame.Line > 0 {
			extra[gelfFieldKey("source_line")] = frame.Line
		}
		if frame.Function != "" {
			extra[gelfFieldKey("source_function")] = frame.Function
		}
	}

	msg := &gelf.Message{
		Version:  "1.1",
		Host:     h.host,
		Short:    r.Message,
		TimeUnix: float64(r.Time.UnixNano()) / float64(time.Second),
		Level:    slogLevelToGELF(r.Level),
		Facility: h.w.Facility,
		Extra:    extra,
	}

	if err := h.w.WriteMessage(msg); err != nil {
		return nil
	}
	return nil
}

func (h *gelfHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := *h
	next.attrs = append(slicesCloneAttrs(h.attrs), attrs...)
	return &next
}

func (h *gelfHandler) WithGroup(name string) slog.Handler {
	next := *h
	if name != "" {
		next.groups = append(append([]string(nil), h.groups...), name)
	}
	return &next
}

func (h *gelfHandler) putAttr(extra map[string]interface{}, groups []string, a slog.Attr) {
	a.Value = a.Value.Resolve()
	if h.replaceAttr != nil {
		a = h.replaceAttr(groups, a)
	}
	if a.Equal(slog.Attr{}) {
		return
	}
	if a.Key == slog.LevelKey {
		return
	}
	if a.Value.Kind() == slog.KindGroup {
		grp := a.Value.Group()
		prefix := groups
		if a.Key != "" {
			prefix = append(append([]string(nil), groups...), a.Key)
		}
		for _, child := range grp {
			h.putAttr(extra, prefix, child)
		}
		return
	}
	key := attrKey(groups, a.Key)
	extra[gelfFieldKey(key)] = valueToAny(a.Value)
}

func attrKey(groups []string, key string) string {
	if len(groups) == 0 {
		return key
	}
	return strings.Join(append(groups, key), "_")
}

func gelfFieldKey(key string) string {
	if key == "" {
		return key
	}
	if strings.HasPrefix(key, "_") {
		return key
	}
	return "_" + key
}

func valueToAny(v slog.Value) interface{} {
	switch v.Kind() {
	case slog.KindString:
		return v.String()
	case slog.KindInt64:
		return v.Int64()
	case slog.KindUint64:
		return v.Uint64()
	case slog.KindFloat64:
		return v.Float64()
	case slog.KindBool:
		return v.Bool()
	case slog.KindDuration:
		return v.Duration().String()
	case slog.KindTime:
		return v.Time().Format(time.RFC3339Nano)
	case slog.KindAny:
		return fmt.Sprint(v.Any())
	case slog.KindLogValuer:
		logValuer := v.Any().(slog.LogValuer)
		return valueToAny(logValuer.LogValue())
	default:
		return v.String()
	}
}

func formatLevel(level slog.Level) string {
	if level == TraceLevel {
		return "TRACE"
	}
	return strings.ToUpper(level.String())
}

func slogLevelToGELF(level slog.Level) int32 {
	switch {
	case level <= TraceLevel:
		return gelf.LOG_DEBUG
	case level <= slog.LevelDebug:
		return gelf.LOG_DEBUG
	case level <= slog.LevelInfo:
		return gelf.LOG_INFO
	case level <= slog.LevelWarn:
		return gelf.LOG_WARNING
	default:
		return gelf.LOG_ERR
	}
}

func slicesCloneAttrs(in []slog.Attr) []slog.Attr {
	if len(in) == 0 {
		return nil
	}
	out := make([]slog.Attr, len(in))
	copy(out, in)
	return out
}
