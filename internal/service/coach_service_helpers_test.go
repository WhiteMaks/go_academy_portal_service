package service

import (
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestStringSliceFromDB(t *testing.T) {
	require.Equal(t, []string{"judo"}, stringSliceFromDB([]string{"judo"}))
	require.Equal(t, []string{"judo"}, stringSliceFromDB(pq.StringArray{"judo"}))
	require.Nil(t, stringSliceFromDB(nil))
	require.Nil(t, stringSliceFromDB(123))
}

func TestParsePostgresStringArrayBytes_Empty(t *testing.T) {
	require.Nil(t, parsePostgresStringArrayBytes(nil))
	require.Nil(t, parsePostgresStringArrayBytes([]byte{}))
}

func TestClassifyCoachError(t *testing.T) {
	require.ErrorIs(t, classifyCoachError(&pq.Error{Code: database.PgErrNoDataFound, Message: "coach"}), ErrCoachNotFound)
	require.ErrorIs(t, classifyCoachError(&pq.Error{Code: database.PgErrUniqueViolation}), ErrCoachPhoneConflict)
	require.ErrorIs(t, classifyCoachError(&pq.Error{Code: database.PgErrInvalidParameterValue, Message: "phone invalid"}), ErrCoachValidation)
}
