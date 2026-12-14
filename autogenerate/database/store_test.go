package database

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewStore_WrapsDB(t *testing.T) {
	db, err := sql.Open("postgres", "postgres://invalid?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	store := NewStore(db)
	require.NotNil(t, store)
	_, ok := store.(Store)
	require.True(t, ok)
}
