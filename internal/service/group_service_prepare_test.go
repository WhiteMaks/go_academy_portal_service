package service

import (
	"context"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/stretchr/testify/require"
)

func TestPrepareCreateGroupV1Params_Validation(t *testing.T) {
	_, err := prepareCreateGroupV1Params(model.PostGroupV1Request{
		Name: "", CoachIDs: []int64{1}, HallID: 1, SpecializationID: 1,
	})
	require.ErrorIs(t, err, ErrGroupValidation)

	_, err = prepareCreateGroupV1Params(model.PostGroupV1Request{
		Name: "G", CoachIDs: []int64{}, HallID: 1, SpecializationID: 1,
	})
	require.ErrorIs(t, err, ErrGroupValidation)

	_, err = prepareCreateGroupV1Params(model.PostGroupV1Request{
		Name: "G", CoachIDs: []int64{1, 1}, HallID: 1, SpecializationID: 1,
	})
	require.ErrorIs(t, err, ErrGroupValidation)

	params, err := prepareCreateGroupV1Params(model.PostGroupV1Request{
		Name: "G", CoachIDs: []int64{2}, HallID: 3, SpecializationID: 4,
	})
	require.NoError(t, err)
	require.Equal(t, int64(3), params.PHallID)
}

func TestPrepareUpdateGroupV1Params_InvalidActivity(t *testing.T) {
	_, err := prepareUpdateGroupV1Params(1, model.PutGroupV1Request{
		Name: "G", CoachIDs: []int64{1}, SpecializationID: 1, ActivityStatus: "paused",
	})
	require.ErrorIs(t, err, ErrGroupValidation)

	_, err = prepareUpdateGroupV1Params(1, model.PutGroupV1Request{
		Name: "G", CoachIDs: []int64{1, 1}, SpecializationID: 1, ActivityStatus: "active",
	})
	require.ErrorIs(t, err, ErrGroupValidation)

	params, err := prepareUpdateGroupV1Params(9, model.PutGroupV1Request{
		Name: "G2", CoachIDs: []int64{1}, SpecializationID: 2, ActivityStatus: "inactive",
	})
	require.NoError(t, err)
	require.Equal(t, int64(9), params.PID)
	require.Equal(t, "inactive", params.PActivityStatus)
}

func TestPrepareScheduleRuleParams_DailyAndOnce(t *testing.T) {
	start := model.TimeOnly{Time: time.Date(0, 1, 1, 9, 0, 0, 0, time.UTC)}
	end := model.TimeOnly{Time: time.Date(0, 1, 1, 10, 0, 0, 0, time.UTC)}
	once := model.DateOnly{Time: time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)}

	params, err := prepareScheduleRuleParams(1, 0, "daily", nil, nil, start, end, nil, nil)
	require.NoError(t, err)
	require.Equal(t, int64(1), params.PGroupID)
	require.Equal(t, "daily", params.PRecurrence)

	_, err = prepareScheduleRuleParams(1, 0, "once", nil, nil, start, end, nil, nil)
	require.ErrorIs(t, err, ErrGroupScheduleRuleValidation)

	params, err = prepareScheduleRuleParams(1, 0, "once", &once, nil, start, end, nil, nil)
	require.NoError(t, err)
	require.True(t, params.POnceDate.Valid)
}

func TestGroupService_UpdateGroupScheduleRuleV1_BadRecurrence(t *testing.T) {
	svc := NewGroupService(&mockGroupRepository{}, &mockPaymentRepository{})
	start := model.TimeOnly{Time: time.Date(0, 1, 1, 9, 0, 0, 0, time.UTC)}
	end := model.TimeOnly{Time: time.Date(0, 1, 1, 10, 0, 0, 0, time.UTC)}
	_, err := svc.UpdateGroupScheduleRuleV1(context.Background(), 1, 2, model.PutGroupScheduleRuleV1Request{
		Recurrence: "yearly", StartTime: start, EndTime: end,
	})
	require.ErrorIs(t, err, ErrGroupScheduleRuleValidation)
}

func TestInterfaceOptionalInt64_Types(t *testing.T) {
	n := int64(5)
	require.Equal(t, &n, interfaceToOptionalInt64(n))
	var i32 int32 = 3
	got := interfaceToOptionalInt64(i32)
	require.NotNil(t, got)
	require.Equal(t, int64(3), *got)
	require.Nil(t, interfaceToOptionalInt64(struct{}{}))
}
