package repository

import (
	"context"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/stretchr/testify/require"
)

func (m *mockStore) GetSpecializationV1(ctx context.Context, id int64) (database.RootSpecialization, error) {
	if m.getSpecializationV1Func != nil {
		return m.getSpecializationV1Func(ctx, id)
	}
	return database.RootSpecialization{}, nil
}

func TestSpecializationRepository_GetSpecializationV1(t *testing.T) {
	want := database.RootSpecialization{ID: 4, Name: "Дзюдо"}
	mock := &mockStore{
		getSpecializationV1Func: func(ctx context.Context, id int64) (database.RootSpecialization, error) {
			return want, nil
		},
	}
	got, err := NewSpecializationRepository(mock).GetSpecializationV1(context.Background(), 4)
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func (m *mockStore) CreateSpecializationV1(ctx context.Context, name string) (database.RootSpecialization, error) {
	if m.createSpecializationV1Func != nil {
		return m.createSpecializationV1Func(ctx, name)
	}
	return database.RootSpecialization{}, nil
}

func TestSpecializationRepository_Create(t *testing.T) {
	mock := &mockStore{
		createSpecializationV1Func: func(ctx context.Context, name string) (database.RootSpecialization, error) {
			return database.RootSpecialization{Name: name}, nil
		},
	}
	got, err := NewSpecializationRepository(mock).CreateSpecializationV1(context.Background(), "Самбо")
	require.NoError(t, err)
	require.Equal(t, "Самбо", got.Name)
}
