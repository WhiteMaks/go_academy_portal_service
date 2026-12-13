package service

import (
	"context"
	"errors"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestClassifyGroupError_Exhaustive(t *testing.T) {
	cases := []struct {
		err  error
		want error
	}{
		{&pq.Error{Code: database.PgErrNoDataFound, Message: "schedule rule x"}, ErrGroupScheduleRuleNotFound},
		{&pq.Error{Code: database.PgErrNoDataFound, Message: "training session"}, ErrGroupAttendanceValidation},
		{&pq.Error{Code: database.PgErrNoDataFound, Message: "session does not belong"}, ErrGroupAttendanceValidation},
		{&pq.Error{Code: database.PgErrNoDataFound, Message: "athlete is not in group"}, ErrGroupMemberNotFound},
		{&pq.Error{Code: database.PgErrNoDataFound, Message: "athlete x"}, ErrAthleteNotFound},
		{&pq.Error{Code: database.PgErrNoDataFound, Message: "coach x"}, ErrCoachNotFound},
		{&pq.Error{Code: database.PgErrNoDataFound, Message: "hall x"}, ErrHallNotFound},
		{&pq.Error{Code: database.PgErrNoDataFound, Message: "group x"}, ErrGroupNotFound},
		{&pq.Error{Code: database.PgErrUniqueViolation, Message: "duplicate name"}, ErrGroupNameConflict},
		{&pq.Error{Code: database.PgErrInvalidTextRepresentation}, ErrGroupAttendanceValidation},
		{&pq.Error{Code: database.PgErrInvalidParameterValue, Message: "coach must be active"}, ErrGroupValidation},
		{&pq.Error{Code: database.PgErrInvalidParameterValue, Message: "recurrence bad"}, ErrGroupScheduleRuleValidation},
	}
	for _, tc := range cases {
		got := classifyGroupError(context.Background(), tc.err)
		require.ErrorIs(t, got, tc.want)
	}
	plain := errors.New("plain")
	require.Equal(t, plain, classifyGroupError(context.Background(), plain))
}
