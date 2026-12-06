package util

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func TestLoadConfig_envOverrides(t *testing.T) {
	t.Cleanup(viper.Reset)

	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{
  "microservice": {
    "port": 8080,
    "token_key": "from_file",
    "token_life_time": "720h"
  },
  "database": {
    "connection_string": "postgres://user:password@localhost:5432/db?sslmode=disable"
  }
}`), 0o600)
	require.NoError(t, err)

	t.Setenv("DATABASE_CONNECTION_STRING", "postgres://override:secret@db:5432/app?sslmode=disable")
	t.Setenv("MICROSERVICE_TOKEN_KEY", "env_token")
	t.Setenv("MICROSERVICE_PORT", "9090")
	t.Setenv("MICROSERVICE_CORS_ALLOW_ORIGINS", "http://prod.example")

	cfg, err := LoadConfig(dir)
	require.NoError(t, err)
	require.Equal(t, "postgres://override:secret@db:5432/app?sslmode=disable", cfg.Database.ConnectionString)
	require.Equal(t, "env_token", cfg.Microservice.TokenKey)
	require.Equal(t, 9090, cfg.Microservice.Port)
	require.Equal(t, "http://prod.example", cfg.Microservice.CorsAllowOrigins)
}

func TestLoadConfig_corsFromFile(t *testing.T) {
	t.Cleanup(viper.Reset)

	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{
  "microservice": {
    "port": 8080,
    "token_key": "from_file",
    "token_life_time": "720h",
    "cors_allow_origins": "http://localhost:3000"
  },
  "database": {
    "connection_string": "postgres://user:password@localhost:5432/db?sslmode=disable"
  }
}`), 0o600)
	require.NoError(t, err)

	cfg, err := LoadConfig(dir)
	require.NoError(t, err)
	require.Equal(t, "http://localhost:3000", cfg.Microservice.CorsAllowOrigins)
}
