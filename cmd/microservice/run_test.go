package main

import (
	"os"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/internal/microservice"
	"github.com/stretchr/testify/require"
)

func TestRun_ConfigNotFound(t *testing.T) {
	if got := Run("/nonexistent/config/dir"); got != 1 {
		t.Fatalf("Run() = %d, want 1 for missing config", got)
	}
}

func TestMain_CallsRun(t *testing.T) {
	var code int
	osExit = func(c int) { code = c }
	t.Cleanup(func() { osExit = os.Exit })

	main()

	require.Equal(t, 1, code)
}

func TestRun_StartsWhenDBOk(t *testing.T) {
	require.NoError(t, os.Chdir("../.."))
	t.Cleanup(func() { _ = os.Chdir("cmd/microservice") })

	startMicroservice = func(ms *microservice.Microservice) error { return nil }
	t.Cleanup(func() {
		startMicroservice = func(ms *microservice.Microservice) error { return ms.Start() }
	})

	require.Equal(t, 0, Run("."))
}

func TestRun_InvalidDatabasePing(t *testing.T) {
	require.NoError(t, os.Chdir("../.."))
	t.Cleanup(func() { _ = os.Chdir("cmd/microservice") })
	t.Setenv("DATABASE_CONNECTION_STRING", "postgres://user:password@127.0.0.1:9/missing?sslmode=disable")

	require.Equal(t, 1, Run("."))
}
