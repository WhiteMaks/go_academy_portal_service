package service

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestBranchService_CreateBranchV1_Success(t *testing.T) {
	branchID := int64(10)
	record := database.RootBranch{
		ID:             branchID,
		Name:           "Центральный",
		Address:        "Саранск, ул. Васенко, 9/2",
		ActivityStatus: database.RootBranchActivityStatusActive,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}

	mock := &mockBranchRepository{
		createBranchV1Func: func(ctx context.Context, params database.CreateBranchV1Params) (database.RootBranch, error) {
			require.Equal(t, "Центральный", params.PName)
			return record, nil
		},
	}

	svc := NewBranchService(mock)
	response, err := svc.CreateBranchV1(context.Background(), model.PostBranchV1Request{
		Name:    "Центральный",
		Address: "Саранск, ул. Васенко, 9/2",
	})

	require.NoError(t, err)
	require.Equal(t, branchID, response.ID)
	require.Equal(t, "active", response.ActivityStatus)
}

func TestBranchService_CreateBranchV1_NameConflict(t *testing.T) {
	mock := &mockBranchRepository{
		createBranchV1Func: func(ctx context.Context, params database.CreateBranchV1Params) (database.RootBranch, error) {
			return database.RootBranch{}, &pq.Error{Code: database.PgErrUniqueViolation}
		},
	}

	svc := NewBranchService(mock)
	_, err := svc.CreateBranchV1(context.Background(), model.PostBranchV1Request{
		Name:    "Дубль",
		Address: "Адрес",
	})

	require.ErrorIs(t, err, ErrBranchNameConflict)
}

func TestBranchService_GetBranchesV1_Success(t *testing.T) {
	mock := &mockBranchRepository{
		getBranchesV1Func: func(ctx context.Context, params database.GetBranchesV1Params) ([]database.GetBranchesV1Row, error) {
			return []database.GetBranchesV1Row{{ID: 1, Name: "Центр"}}, nil
		},
		countBranchesV1Func: func(ctx context.Context, pQ sql.NullString) (int64, error) {
			return 1, nil
		},
	}
	svc := NewBranchService(mock)
	resp, err := svc.GetBranchesV1(context.Background(), model.GetBranchesV1Query{})
	require.NoError(t, err)
	require.Len(t, resp.Branches, 1)
}

func TestBranchService_GetBranchV1_Success_WithOptionalFields(t *testing.T) {
	now := time.Now().UTC()
	archived := now.Add(-time.Hour)
	mock := &mockBranchRepository{
		getBranchV1Func: func(ctx context.Context, id int64) (database.RootBranch, error) {
			return database.RootBranch{
				ID:             id,
				Name:           "Центр",
				Address:        "Адрес",
				Note:           sql.NullString{String: "заметка", Valid: true},
				ActivityStatus: database.RootBranchActivityStatusActive,
				ArchivedAt:     sql.NullTime{Time: archived, Valid: true},
				CreatedAt:      now,
				UpdatedAt:      now,
			}, nil
		},
	}
	svc := NewBranchService(mock)
	resp, err := svc.GetBranchV1(context.Background(), 2)
	require.NoError(t, err)
	require.NotNil(t, resp.Note)
	require.Equal(t, "заметка", *resp.Note)
	require.NotNil(t, resp.ArchivedAt)
	require.Equal(t, archived, *resp.ArchivedAt)
}

func TestBranchService_GetBranchV1_NotFound(t *testing.T) {
	mock := &mockBranchRepository{
		getBranchV1Func: func(ctx context.Context, id int64) (database.RootBranch, error) {
			return database.RootBranch{}, &pq.Error{Code: database.PgErrNoDataFound}
		},
	}

	svc := NewBranchService(mock)
	_, err := svc.GetBranchV1(context.Background(), 999)

	require.ErrorIs(t, err, ErrBranchNotFound)
}

func TestBranchService_UpdateBranchV1_Success(t *testing.T) {
	now := time.Now().UTC()
	mock := &mockBranchRepository{
		updateBranchV1Func: func(ctx context.Context, params database.UpdateBranchV1Params) (database.RootBranch, error) {
			require.Equal(t, int64(4), params.PID)
			require.Equal(t, "Новое имя", params.PName)
			return database.RootBranch{
				ID:             4,
				Name:           params.PName,
				Address:        params.PAddress,
				ActivityStatus: database.RootBranchActivityStatusInactive,
				CreatedAt:      now,
				UpdatedAt:      now,
			}, nil
		},
	}
	svc := NewBranchService(mock)
	resp, err := svc.UpdateBranchV1(context.Background(), 4, model.PutBranchV1Request{
		Name:           "Новое имя",
		Address:        "Адрес",
		ActivityStatus: "inactive",
	})
	require.NoError(t, err)
	require.Equal(t, "inactive", resp.ActivityStatus)
}

func TestBranchService_UpdateBranchV1_Validation(t *testing.T) {
	svc := NewBranchService(&mockBranchRepository{})
	_, err := svc.UpdateBranchV1(context.Background(), 1, model.PutBranchV1Request{
		Name: "", Address: "A", ActivityStatus: "active",
	})
	require.ErrorIs(t, err, ErrBranchValidation)
}
