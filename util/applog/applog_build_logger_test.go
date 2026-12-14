package applog

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func resetApplogForTest(t *testing.T) {
	t.Helper()
	globalOnce = sync.Once{}
	defaultLog = nil
}

func TestBuildLogger_AllGelfBranches(t *testing.T) {
	log := buildLogger(Config{Level: "trace", ServiceName: "svc"})
	require.NotNil(t, log)

	log = buildLogger(Config{
		Level:           "info",
		ServiceName:     "",
		GelfHost:        "127.0.0.1",
		GelfPort:        9,
		GelfCompression: true,
	})
	require.NotNil(t, log)

	log = buildLogger(Config{Level: "info", GelfHost: "127.0.0.1", GelfPort: 1})
	require.NotNil(t, log)
}

func TestInit_RebuildViaReset(t *testing.T) {
	resetApplogForTest(t)
	logger, err := Init(Config{Level: "trace", ServiceName: "reset-test"})
	require.NoError(t, err)
	require.NotNil(t, logger)
}
