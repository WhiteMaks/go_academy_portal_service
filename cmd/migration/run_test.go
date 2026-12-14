package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRun_MissingConfig(t *testing.T) {
	require.Equal(t, 1, Run("/no/such/config"))
}

func TestMigrateDatabase_InvalidSource(t *testing.T) {
	err := migrateDatabase("file:///no/such/migrations", "postgres://invalid?sslmode=disable")
	require.Error(t, err)
}

func TestMain_CallsRun(t *testing.T) {
	require.NoError(t, os.Chdir("../.."))
	t.Cleanup(func() { _ = os.Chdir("cmd/migration") })

	var code int
	osExit = func(c int) { code = c }
	t.Cleanup(func() { osExit = os.Exit })

	main()

	require.Equal(t, 0, code)
}

func TestMigrateFunctions_ReadAndExec(t *testing.T) {
	dir := t.TempDir()
	sqlPath := filepath.Join(dir, "one.sql")
	require.NoError(t, os.WriteFile(sqlPath, []byte("SELECT 1"), 0o600))

	err := migrateFunctions(dir, "postgres://user:password@localhost:15432/academy_portal_service?sslmode=disable")
	require.NoError(t, err)
}
