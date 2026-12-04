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

func TestSpecializationService_GetSpecializationsV1_Success(t *testing.T) {
	now := time.Now().UTC()
	mock := &mockSpecializationRepository{
		getSpecializationsV1Func: func(ctx context.Context, params database.GetSpecializationsV1Params) ([]database.GetSpecializationsV1Row, error) {
			return []database.GetSpecializationsV1Row{{
				ID: 1, Name: "Дзюдо", ActivityStatus: database.RootSpecializationActivityStatusActive,
				GroupsCount: 2, CreatedAt: now, UpdatedAt: now,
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
