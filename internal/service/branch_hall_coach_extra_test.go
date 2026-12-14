package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestBranchService_GetBranchV1_Success(t *testing.T) {
	now := time.Now().UTC()
	mock := &mockBranchRepository{
		getBranchV1Func: func(ctx context.Context, id int64) (database.RootBranch, error) {
			return database.RootBranch{
				ID: id, Name: "Центр", Address: "Адрес",
				ActivityStatus: database.RootBranchActivityStatusActive,
				CreatedAt:      now, UpdatedAt: now,
			}, nil
		},
	}
	resp, err := NewBranchService(mock).GetBranchV1(context.Background(), 1)
	require.NoError(t, err)
	require.Equal(t, "active", resp.ActivityStatus)
}

func TestClassifyBranchError(t *testing.T) {
	require.ErrorIs(t, classifyBranchError(context.Background(), &pq.Error{Code: database.PgErrNoDataFound}), ErrBranchNotFound)
	require.ErrorIs(t, classifyBranchError(context.Background(), &pq.Error{Code: database.PgErrUniqueViolation}), ErrBranchNameConflict)
	require.ErrorIs(t, classifyBranchError(context.Background(), &pq.Error{Code: database.PgErrInvalidParameterValue}), ErrBranchValidation)
	plain := errors.New("db down")
	require.Equal(t, plain, classifyBranchError(context.Background(), plain))
}

func TestHallService_ClassifyHallError(t *testing.T) {
	require.ErrorIs(t, classifyHallError(context.Background(), &pq.Error{Code: database.PgErrNoDataFound, Message: "branch"}), ErrBranchNotFound)
	require.ErrorIs(t, classifyHallError(context.Background(), &pq.Error{Code: database.PgErrNoDataFound, Message: "hall missing"}), ErrHallNotFound)
	require.ErrorIs(t, classifyHallError(context.Background(), &pq.Error{Code: database.PgErrUniqueViolation}), ErrHallNameConflict)
	require.ErrorIs(t, classifyHallError(context.Background(), &pq.Error{Code: database.PgErrInvalidParameterValue, Message: "cannot activate hall while branch is inactive"}), ErrHallCannotActivateInactiveBranch)
	require.ErrorIs(t, classifyHallError(context.Background(), &pq.Error{Code: database.PgErrInvalidParameterValue, Message: "bad name"}), ErrHallValidation)
	plain := errors.New("timeout")
	require.Equal(t, plain, classifyHallError(context.Background(), plain))
}

func TestHallService_GetBranchHallsV1_InvalidQuery(t *testing.T) {
	svc := NewHallService(&mockHallRepository{}, &mockBranchRepository{})
	_, err := svc.GetBranchHallsV1(context.Background(), 1, model.GetBranchHallsV1Query{Limit: model.HallsListMaxLimit + 1})
	require.ErrorIs(t, err, ErrHallListQuery)
}

func TestHallService_MapHallWithOptionalFields(t *testing.T) {
	now := time.Now().UTC()
	subtitle := "подвал"
	note := "заметка"
	hallMock := &mockHallRepository{
		getHallV1Func: func(ctx context.Context, id int64) (database.RootHall, error) {
			return database.RootHall{
				ID: 1, BranchID: 2, Name: "Зал",
				Subtitle:       sql.NullString{String: subtitle, Valid: true},
				Note:           sql.NullString{String: note, Valid: true},
				ActivityStatus: database.RootHallActivityStatusActive,
				CreatedAt:      now, UpdatedAt: now,
			}, nil
		},
	}
	branchMock := &mockBranchRepository{
		getBranchV1Func: func(ctx context.Context, id int64) (database.RootBranch, error) {
			return database.RootBranch{ID: 2, Name: "Филиал", Address: "A"}, nil
		},
	}
	resp, err := NewHallService(hallMock, branchMock).GetHallV1(context.Background(), 1)
	require.NoError(t, err)
	require.NotNil(t, resp.Subtitle)
	require.NotNil(t, resp.Note)
}

func TestGroupService_AddGroupMemberV1_Validation(t *testing.T) {
	svc := NewGroupService(&mockGroupRepository{}, nil)
	err := svc.AddGroupMemberV1(context.Background(), 1, model.PostGroupMemberV1Request{AthleteID: 0})
	require.ErrorIs(t, err, ErrGroupValidation)
}

func TestGroupService_CreateGroupScheduleRuleV1_Daily(t *testing.T) {
	now := time.Now().UTC()
	mock := &mockGroupRepository{
		createGroupScheduleRuleV1Func: func(ctx context.Context, params database.CreateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error) {
			require.Equal(t, "daily", params.PRecurrence)
			return database.RootGroupScheduleRule{
				ID: 1, GroupID: 1, Recurrence: database.RootGroupScheduleRecurrenceDaily,
				StartTime: groupRuleStart.Time, EndTime: groupRuleEnd.Time,
				CreatedAt: now, UpdatedAt: now,
			}, nil
		},
	}
	resp, err := NewGroupService(mock, nil).CreateGroupScheduleRuleV1(context.Background(), 1, model.PostGroupScheduleRuleV1Request{
		Recurrence: "daily", StartTime: groupRuleStart, EndTime: groupRuleEnd,
	})
	require.NoError(t, err)
	require.Equal(t, "daily", resp.Recurrence)
}
