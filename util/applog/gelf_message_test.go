package applog

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/Graylog2/go-gelf/gelf"
	"github.com/stretchr/testify/require"
)

func TestGELFMessageWireLevelIsStringOnly(t *testing.T) {
	extra := map[string]interface{}{
		"_log_level": formatLevel(slog.LevelInfo),
	}
	buf := &bytes.Buffer{}
	require.NoError(t, (&gelf.Message{
		Version:  "1.1",
		Host:     "test",
		Short:    "hello",
		TimeUnix: 1,
		Level:    slogLevelToGELF(slog.LevelInfo),
		Extra:    extra,
	}).MarshalJSONBuf(buf))

	wire := buf.String()
	require.Contains(t, wire, `"level":6`)
	require.Contains(t, wire, `"_log_level":"INFO"`)
	require.False(t, strings.Contains(wire, `"level":"INFO"`), "wire: %s", wire)
}
