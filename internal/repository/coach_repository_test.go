package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/stretchr/testify/require"
)

func (m *mockStore) GetCoachV1(ctx context.Context, id int64) (database.GetCoachV1Row, error) {
	if m.getCoachV1Func != nil {
		return m.getCoachV1Func(ctx, id)
	}
	return database.GetCoachV1Row{}, nil
}

func (m *mockStore) CountCoachesV1(ctx context.Context, pQ sql.NullString) (int64, error) {
	if m.countCoachesV1Func != nil {
		return m.countCoachesV1Func(ctx, pQ)
	}
	return 0, nil
}

func TestCoachRepository_Delegates(t *testing.T) {
	want := database.GetCoachV1Row{ID: 8}
	errDB := errors.New("db")

	mock := &mockStore{
		getCoachV1Func: func(ctx context.Context, id int64) (database.GetCoachV1Row, error) {
			return want, nil
		},
		countCoachesV1Func: func(ctx context.Context, pQ sql.NullString) (int64, error) {
			return 0, errDB
		},
	}

	repo := NewCoachRepository(mock)
	got, err := repo.GetCoachV1(context.Background(), 8)
	require.NoError(t, err)
	require.Equal(t, want, got)

	_, err = repo.CountCoachesV1(context.Background(), sql.NullString{})
	require.ErrorIs(t, err, errDB)
}

func (m *mockStore) CreateCoachV1(ctx context.Context, params database.CreateCoachV1Params) (database.RootCoach, error) {
	if m.createCoachV1Func != nil {
		return m.createCoachV1Func(ctx, params)
	}
	return database.RootCoach{}, nil
}

func TestCoachRepository_CreateCoachV1_Delegates(t *testing.T) {
	mock := &mockStore{
		createCoachV1Func: func(ctx context.Context, params database.CreateCoachV1Params) (database.RootCoach, error) {
			return database.RootCoach{ID: 1, LastName: params.PLastName}, nil
		},
	}
	got, err := NewCoachRepository(mock).CreateCoachV1(context.Background(), database.CreateCoachV1Params{PLastName: "Иванов"})
	require.NoError(t, err)
	require.Equal(t, "Иванов", got.LastName)
}
