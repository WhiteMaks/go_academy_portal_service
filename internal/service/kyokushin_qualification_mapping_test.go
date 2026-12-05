package service

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestKyokushinQualificationNullString(t *testing.T) {
	t.Parallel()

	require.False(t, kyokushinQualificationNullString(nil).Valid)

	empty := ""
	require.False(t, kyokushinQualificationNullString(&empty).Valid)

	spaces := "   "
	require.False(t, kyokushinQualificationNullString(&spaces).Valid)

	code := "  kyu_3  "
	ns := kyokushinQualificationNullString(&code)
	require.True(t, ns.Valid)
	require.Equal(t, "kyu_3", ns.String)
}

func TestKyokushinQualificationPtrFromDB(t *testing.T) {
	t.Parallel()

	require.Nil(t, kyokushinQualificationPtrFromDB(nil))
	require.Nil(t, kyokushinQualificationPtrFromDB(sql.NullString{}))
	require.Nil(t, kyokushinQualificationPtrFromDB(sql.NullString{String: " ", Valid: true}))
	require.Nil(t, kyokushinQualificationPtrFromDB(""))
	require.Nil(t, kyokushinQualificationPtrFromDB("   "))
	require.Nil(t, kyokushinQualificationPtrFromDB([]byte("")))
	require.Nil(t, kyokushinQualificationPtrFromDB(42))

	ns := sql.NullString{String: "dan_5", Valid: true}
	require.Equal(t, "dan_5", *kyokushinQualificationPtrFromDB(ns))

	require.Equal(t, "kyu_10", *kyokushinQualificationPtrFromDB("kyu_10"))
	require.Equal(t, "kyu_1", *kyokushinQualificationPtrFromDB([]byte(" kyu_1 ")))

	s := "dan_2"
	require.Equal(t, "dan_2", *kyokushinQualificationPtrFromDB(&s))

	blank := " "
	require.Nil(t, kyokushinQualificationPtrFromDB(&blank))
}
