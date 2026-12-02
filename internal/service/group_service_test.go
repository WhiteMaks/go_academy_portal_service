package service

import (
	"context"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func enrichedGroupRow(id int64) database.GetGroupV1Row {
	now := time.Now().UTC()
	return database.GetGroupV1Row{
		ID:                     id,
		Name:                   "Дзюдо 10–12",
		CoachID:                1,
		HallID:                 2,
		SpecializationID:       1,
		SpecializationName:     "Дзюдо",
		SpecializationArchived: false,
		ActivityStatus:         database.RootGroupActivityStatusActive,
		CreatedAt:              now,
		UpdatedAt:              now,
		CoachLastName:          "Ivanov",
		CoachFirstName:         "Ivan",
		CoachActivityStatus:    database.RootCoachActivityStatusActive,
		HallName:               "Зал 1",
		HallActivityStatus:     database.RootHallActivityStatusActive,
	}
}

var (
	groupRuleStart = model.TimeOnly{Time: time.Date(0, 1, 1, 10, 0, 0, 0, time.UTC)}
	groupRuleEnd   = model.TimeOnly{Time: time.Date(0, 1, 1, 11, 0, 0, 0, time.UTC)}
)

func TestGroupService_CreateGroupV1_Success(t *testing.T) {
	groupID := int64(5)
	mock := &mockGroupRepository{
		createGroupV1Func: func(ctx context.Context, params database.CreateGroupV1Params) (database.RootGroup, error) {
			require.Equal(t, "Дзюдо 10–12", params.PName)
			require.Equal(t, int64(1), params.PCoachID)
			require.Equal(t, int64(2), params.PHallID)
			return database.RootGroup{ID: groupID}, nil
		},
		getGroupV1Func: func(ctx context.Context, id int64) (database.GetGroupV1Row, error) {
			require.Equal(t, groupID, id)
			return enrichedGroupRow(id), nil
		},
	}

	svc := NewGroupService(mock, nil)
	response, err := svc.CreateGroupV1(context.Background(), model.PostGroupV1Request{
		Name:             "Дзюдо 10–12",
		CoachID:          1,
		HallID:           2,
		SpecializationID: 1,
	})

	require.NoError(t, err)
	require.Equal(t, groupID, response.ID)
	require.Equal(t, "active", response.ActivityStatus)
}

func TestGroupService_CreateGroupV1_NameConflict(t *testing.T) {
	mock := &mockGroupRepository{
		createGroupV1Func: func(ctx context.Context, params database.CreateGroupV1Params) (database.RootGroup, error) {
			return database.RootGroup{}, &pq.Error{Code: database.PgErrUniqueViolation, Message: "duplicate group name"}
		},
	}

	svc := NewGroupService(mock, nil)
	_, err := svc.CreateGroupV1(context.Background(), model.PostGroupV1Request{
		Name:             "Дубль",
		CoachID:          1,
		HallID:           2,
		SpecializationID: 1,
	})

	require.ErrorIs(t, err, ErrGroupNameConflict)
}

func TestGroupService_CreateGroupV1_ValidationEmptyName(t *testing.T) {
	svc := NewGroupService(&mockGroupRepository{}, nil)
	_, err := svc.CreateGroupV1(context.Background(), model.PostGroupV1Request{
		Name:             "   ",
		CoachID:          1,
		HallID:           2,
		SpecializationID: 1,
	})
	require.ErrorIs(t, err, ErrGroupValidation)
}

func TestGroupService_UpdateGroupV1_CannotActivateInactiveHall(t *testing.T) {
	mock := &mockGroupRepository{
		updateGroupV1Func: func(ctx context.Context, params database.UpdateGroupV1Params) (database.RootGroup, error) {
			return database.RootGroup{}, &pq.Error{
				Code:    database.PgErrInvalidParameterValue,
				Message: "cannot activate group while hall is inactive",
			}
		},
	}

	svc := NewGroupService(mock, nil)
	_, err := svc.UpdateGroupV1(context.Background(), 1, model.PutGroupV1Request{
		Name:             "Группа",
		CoachID:          1,
		SpecializationID: 1,
		ActivityStatus:   "active",
	})

	require.ErrorIs(t, err, ErrGroupCannotActivateInactiveHall)
}

func TestGroupService_AddGroupMemberV1_Duplicate(t *testing.T) {
	mock := &mockGroupRepository{
		addGroupMemberV1Func: func(ctx context.Context, params database.AddGroupMemberV1Params) (database.RootGroupMember, error) {
			return database.RootGroupMember{}, &pq.Error{
				Code:    database.PgErrUniqueViolation,
				Message: "athlete already in group",
			}
		},
	}

	svc := NewGroupService(mock, nil)
	err := svc.AddGroupMemberV1(context.Background(), 1, model.PostGroupMemberV1Request{AthleteID: 99})

	require.ErrorIs(t, err, ErrGroupMemberAlreadyExists)
}

func TestGroupService_CreateGroupScheduleRuleV1_WeeklyMissingDays(t *testing.T) {
	svc := NewGroupService(&mockGroupRepository{}, nil)
	_, err := svc.CreateGroupScheduleRuleV1(context.Background(), 1, model.PostGroupScheduleRuleV1Request{
		Recurrence: "weekly",
		StartTime:  groupRuleStart,
		EndTime:    groupRuleEnd,
	})

	require.ErrorIs(t, err, ErrGroupScheduleRuleValidation)
}

func TestGroupService_CreateGroupScheduleRuleV1_WeeklySuccess(t *testing.T) {
	now := time.Now().UTC()
	mock := &mockGroupRepository{
		createGroupScheduleRuleV1Func: func(ctx context.Context, params database.CreateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error) {
			require.Equal(t, "weekly", params.PRecurrence)
			require.Equal(t, []int32{1, 3}, params.PDaysOfWeek)
			return database.RootGroupScheduleRule{
				ID:         7,
				GroupID:    params.PGroupID,
				Recurrence: database.RootGroupScheduleRecurrenceWeekly,
				StartTime:  groupRuleStart.Time,
				EndTime:    groupRuleEnd.Time,
				DaysOfWeek: []int32{1, 3},
				CreatedAt:  now,
				UpdatedAt:  now,
			}, nil
		},
	}

	svc := NewGroupService(mock, nil)
	response, err := svc.CreateGroupScheduleRuleV1(context.Background(), 1, model.PostGroupScheduleRuleV1Request{
		Recurrence: "weekly",
		DaysOfWeek: []int{1, 3},
		StartTime:  groupRuleStart,
		EndTime:    groupRuleEnd,
	})

	require.NoError(t, err)
	require.Equal(t, int64(7), response.ID)
	require.Equal(t, []int{1, 3}, response.DaysOfWeek)
}

func TestGroupService_GetGroupsV1_InvalidLimit(t *testing.T) {
	svc := NewGroupService(&mockGroupRepository{}, nil)
	_, err := svc.GetGroupsV1(context.Background(), model.GetGroupsV1Query{Limit: 25})
	require.ErrorIs(t, err, ErrGroupListQuery)
}
