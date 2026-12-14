package controller

import (
	"errors"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/internal/service"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

type bindProbe struct {
	Required string `validate:"required"`
}

func validationError(t *testing.T) error {
	t.Helper()
	err := validator.New().Struct(bindProbe{})
	require.Error(t, err)
	return err
}

func TestMapBindErrors_Validation(t *testing.T) {
	ve := validationError(t)

	require.ErrorIs(t, mapAthleteCreateBindError(ve), service.ErrAthleteValidation)
	require.ErrorIs(t, mapAthleteListBindError(ve), service.ErrAthleteListQuery)
	require.ErrorIs(t, mapBranchBindError(ve), service.ErrBranchValidation)
	require.ErrorIs(t, mapBranchListBindError(ve), service.ErrBranchListQuery)
	require.ErrorIs(t, mapCoachCreateBindError(ve), service.ErrCoachValidation)
	require.ErrorIs(t, mapCoachListBindError(ve), service.ErrCoachListQuery)
	require.ErrorIs(t, mapHallBindError(ve), service.ErrHallValidation)
	require.ErrorIs(t, mapHallListBindError(ve), service.ErrHallListQuery)
	require.ErrorIs(t, mapGroupBindError(ve), service.ErrGroupValidation)
	require.ErrorIs(t, mapGroupListBindError(ve), service.ErrGroupListQuery)
	require.ErrorIs(t, mapGroupMemberCandidatesBindError(ve), service.ErrAthleteListQuery)
	require.ErrorIs(t, mapGroupAttendanceBindError(ve), service.ErrGroupAttendanceValidation)
	require.ErrorIs(t, mapSpecializationBindError(ve), service.ErrSpecializationValidation)
	require.ErrorIs(t, mapSpecializationListBindError(ve), service.ErrSpecializationListQuery)
	require.ErrorIs(t, mapAttendanceSessionsSummaryBindError(ve), service.ErrGroupAttendanceValidation)
	require.ErrorIs(t, mapScheduleEventsBindError(ve), service.ErrScheduleEventsQuery)
	require.ErrorIs(t, mapPaymentBindError(ve), service.ErrPaymentValidation)
}

func TestMapBindErrors_Passthrough(t *testing.T) {
	plain := errors.New("plain")
	require.Equal(t, plain, mapAthleteListBindError(plain))
	require.Equal(t, plain, mapBranchBindError(plain))
	require.Equal(t, plain, mapBranchListBindError(plain))
	require.Equal(t, plain, mapCoachListBindError(plain))
	require.Equal(t, plain, mapHallListBindError(plain))
	require.Equal(t, plain, mapGroupListBindError(plain))
	require.Equal(t, plain, mapGroupMemberCandidatesBindError(plain))
	require.Equal(t, plain, mapScheduleEventsBindError(plain))
	require.Equal(t, plain, mapSpecializationListBindError(plain))
}
