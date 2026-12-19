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

func TestSpecializationService_GetSpecializationsV1_Success(t *testing.T) {
	now := time.Now().UTC()
	archived := now.Add(-time.Hour)
	mock := &mockSpecializationRepository{
		getSpecializationsV1Func: func(ctx context.Context, params database.GetSpecializationsV1Params) ([]database.GetSpecializationsV1Row, error) {
			return []database.GetSpecializationsV1Row{{
				ID: 1, Name: "Дзюдо", ActivityStatus: database.RootSpecializationActivityStatusActive,
				GroupsCount: 2, CoachesCount: 1, ArchivedAt: archived, CreatedAt: now, UpdatedAt: now,
			}}, nil
		},
		countSpecializationsV1Func: func(ctx context.Context, params database.CountSpecializationsV1Params) (int64, error) {
			return 1, nil
		},
	}
	svc := NewSpecializationService(mock)
	resp, err := svc.GetSpecializationsV1(context.Background(), model.GetSpecializationsV1Query{})
	require.NoError(t, err)
	require.Len(t, resp.Specializations, 1)
	require.NotNil(t, resp.Specializations[0].GroupsCount)
	require.Equal(t, int64(2), *resp.Specializations[0].GroupsCount)
	require.NotNil(t, resp.Specializations[0].CoachesCount)
	require.NotNil(t, resp.Specializations[0].ArchivedAt)
}

func TestSpecializationService_GetSpecializationV1_NotFound(t *testing.T) {
	mock := &mockSpecializationRepository{
		getSpecializationV1Func: func(ctx context.Context, id int64) (database.RootSpecialization, error) {
			return database.RootSpecialization{}, &pq.Error{Code: database.PgErrNoDataFound}
		},
	}
	svc := NewSpecializationService(mock)
	_, err := svc.GetSpecializationV1(context.Background(), 99)
	require.ErrorIs(t, err, ErrSpecializationNotFound)
}

func TestSpecializationService_UpdateSpecializationV1_Success(t *testing.T) {
	mock := &mockSpecializationRepository{
		updateSpecializationV1Func: func(ctx context.Context, params database.UpdateSpecializationV1Params) (database.RootSpecialization, error) {
			require.Equal(t, "Каратэ", params.PName)
			return database.RootSpecialization{ID: params.PID, Name: params.PName, ActivityStatus: database.RootSpecializationActivityStatusActive}, nil
		},
	}
	svc := NewSpecializationService(mock)
	resp, err := svc.UpdateSpecializationV1(context.Background(), 3, model.PutSpecializationV1Request{
		Name: "Каратэ", ActivityStatus: "active",
	})
	require.NoError(t, err)
	require.Equal(t, "Каратэ", resp.Name)
}

func TestSpecializationService_GetSpecializationsV1_InvalidLimit(t *testing.T) {
	svc := NewSpecializationService(&mockSpecializationRepository{})
	_, err := svc.GetSpecializationsV1(context.Background(), model.GetSpecializationsV1Query{Limit: model.SpecializationsListMaxLimit + 1})
	require.ErrorIs(t, err, ErrSpecializationListQuery)
}

func TestSpecializationService_CreateSpecializationV1_Success(t *testing.T) {
	now := time.Now().UTC()
	mock := &mockSpecializationRepository{
		createSpecializationV1Func: func(ctx context.Context, name string) (database.RootSpecialization, error) {
			require.Equal(t, "Дзюдо", name)
			return database.RootSpecialization{
				ID: 10, Name: name, ActivityStatus: database.RootSpecializationActivityStatusActive,
				CreatedAt: now, UpdatedAt: now,
			}, nil
		},
	}
	svc := NewSpecializationService(mock)
	resp, err := svc.CreateSpecializationV1(context.Background(), model.PostSpecializationV1Request{Name: "  Дзюдо  "})
	require.NoError(t, err)
	require.Equal(t, int64(10), resp.ID)
}

func TestSpecializationService_CreateSpecializationV1_NameConflict(t *testing.T) {
	mock := &mockSpecializationRepository{
		createSpecializationV1Func: func(ctx context.Context, name string) (database.RootSpecialization, error) {
			return database.RootSpecialization{}, &pq.Error{Code: database.PgErrUniqueViolation}
		},
	}
	svc := NewSpecializationService(mock)
	_, err := svc.CreateSpecializationV1(context.Background(), model.PostSpecializationV1Request{Name: "Дубль"})
	require.ErrorIs(t, err, ErrSpecializationNameConflict)
}

func TestSpecializationService_CreateSpecializationV1_EmptyName(t *testing.T) {
	svc := NewSpecializationService(&mockSpecializationRepository{})
	_, err := svc.CreateSpecializationV1(context.Background(), model.PostSpecializationV1Request{Name: "   "})
	require.ErrorIs(t, err, ErrSpecializationValidation)
}

func TestSpecializationService_GetSpecializationV1_Success(t *testing.T) {
	now := time.Now().UTC()
	archived := now.Add(-time.Hour)
	mock := &mockSpecializationRepository{
		getSpecializationV1Func: func(ctx context.Context, id int64) (database.RootSpecialization, error) {
			return database.RootSpecialization{
				ID: id, Name: "Бокс", ActivityStatus: database.RootSpecializationActivityStatusInactive,
				ArchivedAt: sql.NullTime{Time: archived, Valid: true},
				CreatedAt:  now, UpdatedAt: now,
			}, nil
		},
	}
	svc := NewSpecializationService(mock)
	resp, err := svc.GetSpecializationV1(context.Background(), 5)
	require.NoError(t, err)
	require.NotNil(t, resp.ArchivedAt)
}

func TestSpecializationService_UpdateSpecializationV1_InvalidStatus(t *testing.T) {
	svc := NewSpecializationService(&mockSpecializationRepository{})
	_, err := svc.UpdateSpecializationV1(context.Background(), 1, model.PutSpecializationV1Request{
		Name: "X", ActivityStatus: "paused",
	})
	require.ErrorIs(t, err, ErrSpecializationValidation)
}

func TestSpecializationService_GetSpecializationsV1_WithFilters(t *testing.T) {
	active := "active"
	includeArchived := true
	mock := &mockSpecializationRepository{
		getSpecializationsV1Func: func(ctx context.Context, params database.GetSpecializationsV1Params) ([]database.GetSpecializationsV1Row, error) {
			require.True(t, params.PQ.Valid)
			require.True(t, params.PActivityStatus.Valid)
			require.True(t, params.PIncludeArchived.Valid)
			return nil, nil
		},
		countSpecializationsV1Func: func(ctx context.Context, params database.CountSpecializationsV1Params) (int64, error) {
			return 0, nil
		},
	}
	svc := NewSpecializationService(mock)
	_, err := svc.GetSpecializationsV1(context.Background(), model.GetSpecializationsV1Query{
		Q: "дз", ActivityStatus: &active, IncludeArchived: &includeArchived,
	})
	require.NoError(t, err)
}

func TestClassifySpecializationError(t *testing.T) {
	require.ErrorIs(t, classifySpecializationError(context.Background(), &pq.Error{Code: database.PgErrNoDataFound}), ErrSpecializationNotFound)
	require.ErrorIs(t, classifySpecializationError(context.Background(), &pq.Error{Code: database.PgErrUniqueViolation}), ErrSpecializationNameConflict)
	require.ErrorIs(t, classifySpecializationError(context.Background(), &pq.Error{Code: database.PgErrInvalidParameterValue}), ErrSpecializationValidation)
	require.Equal(t, errors.New("x"), classifySpecializationError(context.Background(), errors.New("x")))
}
