package service

import (
	"context"
	"errors"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestClassifyAthleteError(t *testing.T) {
	require.ErrorIs(t, classifyAthleteError(context.Background(), &pq.Error{Code: database.PgErrNoDataFound}), ErrAthleteNotFound)
	require.ErrorIs(t, classifyAthleteError(context.Background(), &pq.Error{Code: database.PgErrUniqueViolation}), ErrAthletePhoneConflict)
	require.ErrorIs(t, classifyAthleteError(context.Background(), &pq.Error{Code: database.PgErrCheckViolation}), ErrAthleteValidation)
	require.ErrorIs(t, classifyAthleteError(context.Background(), &pq.Error{Code: database.PgErrNoDataFound, Message: "linked peer not found"}), ErrAthleteLinkedPeerNotFound)
	require.ErrorIs(t, classifyAthleteError(context.Background(), &pq.Error{Code: database.PgErrUniqueViolation, Message: "athletes already linked"}), ErrAthleteLinkedAlreadyExists)
	require.ErrorIs(t, classifyAthleteError(context.Background(), &pq.Error{Code: database.PgErrInvalidParameterValue, Message: "cannot link athlete to self"}), ErrAthleteLinkedSelf)
	require.ErrorIs(t, classifyAthleteError(context.Background(), &pq.Error{Code: database.PgErrInvalidParameterValue, Message: "parent block"}), ErrAthleteParentPartial)
	require.ErrorIs(t, classifyAthleteError(context.Background(), &pq.Error{Code: database.PgErrInvalidParameterValue, Message: "fill all identity fields"}), ErrAthleteIdentityPartial)

	plain := errors.New("db")
	require.ErrorIs(t, classifyAthleteError(context.Background(), plain), plain)
}

func TestIsIdentityKindSet(t *testing.T) {
	empty := ""
	require.False(t, isIdentityKindSet(nil))
	require.False(t, isIdentityKindSet(&empty))
	kind := "passport"
	require.True(t, isIdentityKindSet(&kind))
}
