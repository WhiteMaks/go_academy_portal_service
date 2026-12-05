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

func TestHallService_CreateHallV1_Success(t *testing.T) {
	hallID := int64(5)
	branchID := int64(1)
	hallRecord := database.RootHall{
		ID:             hallID,
		BranchID:       branchID,
		Name:           "Основной зал",
		ActivityStatus: database.RootHallActivityStatusActive,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}
	branchRecord := database.RootBranch{
		ID:      branchID,
		Name:    "Центральный",
		Address: "Саранск",
	}

	hallMock := &mockHallRepository{
		createHallV1Func: func(ctx context.Context, params database.CreateHallV1Params) (database.RootHall, error) {
			require.Equal(t, branchID, params.PBranchID)
			require.Equal(t, "Основной зал", params.PName)
			return hallRecord, nil
		},
	}
	branchMock := &mockBranchRepository{
		getBranchV1Func: func(ctx context.Context, id int64) (database.RootBranch, error) {
			return branchRecord, nil
		},
	}

	svc := NewHallService(hallMock, branchMock)
	response, err := svc.CreateHallV1(context.Background(), model.PostHallV1Request{
		BranchID: branchID,
		Name:     "Основной зал",
	})

	require.NoError(t, err)
	require.Equal(t, hallID, response.ID)
	require.NotNil(t, response.BranchName)
	require.Equal(t, "Центральный", *response.BranchName)
}

func TestHallService_UpdateHallV1_SuccessWithoutBranchIDInBody(t *testing.T) {
	hallID := int64(3)
	branchID := int64(1)
	hallRecord := database.RootHall{
		ID:             hallID,
		BranchID:       branchID,
		Name:           "Малый зал",
		ActivityStatus: database.RootHallActivityStatusInactive,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}
	branchRecord := database.RootBranch{ID: branchID, Name: "Центральный", Address: "Саранск"}

	hallMock := &mockHallRepository{
		updateHallV1Func: func(ctx context.Context, params database.UpdateHallV1Params) (database.RootHall, error) {
			require.Equal(t, hallID, params.PID)
			require.Equal(t, "Малый зал", params.PName)
			require.Equal(t, "inactive", params.PActivityStatus)
			return hallRecord, nil
		},
	}
	branchMock := &mockBranchRepository{
		getBranchV1Func: func(ctx context.Context, id int64) (database.RootBranch, error) {
			return branchRecord, nil
		},
	}

	svc := NewHallService(hallMock, branchMock)
	response, err := svc.UpdateHallV1(context.Background(), hallID, model.PutHallV1Request{
		Name:           "Малый зал",
		ActivityStatus: "inactive",
	})

	require.NoError(t, err)
	require.Equal(t, hallID, response.ID)
	require.Equal(t, "inactive", response.ActivityStatus)
}

func TestHallService_CreateHallV1_EmptyName(t *testing.T) {
	svc := NewHallService(&mockHallRepository{}, &mockBranchRepository{})
	_, err := svc.CreateHallV1(context.Background(), model.PostHallV1Request{BranchID: 1, Name: "   "})
	require.ErrorIs(t, err, ErrHallValidation)
}

func TestHallService_UpdateHallV1_EmptyName(t *testing.T) {
	svc := NewHallService(&mockHallRepository{}, &mockBranchRepository{})
	_, err := svc.UpdateHallV1(context.Background(), 1, model.PutHallV1Request{Name: " ", ActivityStatus: "active"})
	require.ErrorIs(t, err, ErrHallValidation)
}

func TestHallService_CreateHallV1_InvalidBranchID(t *testing.T) {
	svc := NewHallService(&mockHallRepository{}, &mockBranchRepository{})
	_, err := svc.CreateHallV1(context.Background(), model.PostHallV1Request{
		BranchID: 0,
		Name:     "Зал",
	})

	require.ErrorIs(t, err, ErrHallValidation)
}

func TestHallService_GetBranchHallsV1_Success(t *testing.T) {
	now := time.Now().UTC()
	branchID := int64(2)
	hallMock := &mockHallRepository{
		getBranchHallsV1Func: func(ctx context.Context, params database.GetBranchHallsV1Params) ([]database.GetBranchHallsV1Row, error) {
			require.Equal(t, branchID, params.PBranchID)
			return []database.GetBranchHallsV1Row{{
				ID: branchID, BranchID: branchID, Name: "Зал А",
				ActivityStatus: database.RootHallActivityStatusActive,
				CreatedAt:      now, UpdatedAt: now, GroupsCount: 3,
			}}, nil
		},
		countBranchHallsFunc: func(ctx context.Context, params database.CountBranchHallsV1Params) (int64, error) {
			return 1, nil
		},
	}
	branchMock := &mockBranchRepository{
		getBranchV1Func: func(ctx context.Context, id int64) (database.RootBranch, error) {
			return database.RootBranch{ID: branchID, Name: "Центр", Address: "Адрес"}, nil
		},
	}
	svc := NewHallService(hallMock, branchMock)
	resp, err := svc.GetBranchHallsV1(context.Background(), branchID, model.GetBranchHallsV1Query{})
	require.NoError(t, err)
	require.Len(t, resp.Halls, 1)
	require.NotNil(t, resp.Halls[0].GroupsCount)
	require.Equal(t, int64(3), *resp.Halls[0].GroupsCount)
}

func TestHallService_GetHallV1_Success(t *testing.T) {
	now := time.Now().UTC()
	hallID := int64(8)
	branchID := int64(1)
	hallMock := &mockHallRepository{
		getHallV1Func: func(ctx context.Context, id int64) (database.RootHall, error) {
			return database.RootHall{
				ID: hallID, BranchID: branchID, Name: "Большой",
				ActivityStatus: database.RootHallActivityStatusActive,
				CreatedAt:      now, UpdatedAt: now,
			}, nil
		},
	}
	branchMock := &mockBranchRepository{
		getBranchV1Func: func(ctx context.Context, id int64) (database.RootBranch, error) {
			return database.RootBranch{ID: branchID, Name: "Центр", Address: "Саранск"}, nil
		},
	}
	svc := NewHallService(hallMock, branchMock)
	resp, err := svc.GetHallV1(context.Background(), hallID)
	require.NoError(t, err)
	require.Equal(t, hallID, resp.ID)
	require.NotNil(t, resp.BranchName)
}

func TestHallService_GetHallV1_NotFound(t *testing.T) {
	hallMock := &mockHallRepository{
		getHallV1Func: func(ctx context.Context, id int64) (database.RootHall, error) {
			return database.RootHall{}, &pq.Error{Code: database.PgErrNoDataFound}
		},
	}
	svc := NewHallService(hallMock, &mockBranchRepository{})
	_, err := svc.GetHallV1(context.Background(), 999)
	require.ErrorIs(t, err, ErrHallNotFound)
}
