package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/stretchr/testify/require"
)

func (m *mockStore) CreateAthleteV1(ctx context.Context, params database.CreateAthleteV1Params) (database.RootAthlete, error) {
	if m.createAthleteV1Func != nil {
		return m.createAthleteV1Func(ctx, params)
	}
	return database.RootAthlete{}, nil
}

func (m *mockStore) GetAthletesV1(ctx context.Context, params database.GetAthletesV1Params) ([]database.GetAthletesV1Row, error) {
	if m.getAthletesV1Func != nil {
		return m.getAthletesV1Func(ctx, params)
	}
	return nil, nil
}

func (m *mockStore) CountAthletesV1(ctx context.Context, params database.CountAthletesV1Params) (int64, error) {
	if m.countAthletesV1Func != nil {
		return m.countAthletesV1Func(ctx, params)
	}
	return 0, nil
}

func (m *mockStore) GetAthleteV1(ctx context.Context, id int64) (database.RootAthlete, error) {
	if m.getAthleteV1Func != nil {
		return m.getAthleteV1Func(ctx, id)
	}
	return database.RootAthlete{}, nil
}

func (m *mockStore) UpdateAthleteV1(ctx context.Context, params database.UpdateAthleteV1Params) (database.RootAthlete, error) {
	if m.updateAthleteV1Func != nil {
		return m.updateAthleteV1Func(ctx, params)
	}
	return database.RootAthlete{}, nil
}

func TestAthleteRepository_DelegatesToStore(t *testing.T) {
	ctx := context.Background()
	want := database.RootAthlete{ID: 3}
	dbErr := errors.New("db")

	mock := &mockStore{
		getAthleteV1Func: func(ctx context.Context, id int64) (database.RootAthlete, error) {
			require.Equal(t, int64(3), id)
			return want, nil
		},
		countAthletesV1Func: func(ctx context.Context, params database.CountAthletesV1Params) (int64, error) {
			return 7, dbErr
		},
	}

	repo := NewAthleteRepository(mock)
	got, err := repo.GetAthleteV1(ctx, 3)
	require.NoError(t, err)
	require.Equal(t, want, got)

	_, err = repo.CountAthletesV1(ctx, database.CountAthletesV1Params{})
	require.ErrorIs(t, err, dbErr)
}

func TestAthleteRepository_CreateAndUpdate_Delegates(t *testing.T) {
	mock := &mockStore{
		createAthleteV1Func: func(ctx context.Context, params database.CreateAthleteV1Params) (database.RootAthlete, error) {
			return database.RootAthlete{ID: 8, LastName: params.PLastName}, nil
		},
		updateAthleteV1Func: func(ctx context.Context, params database.UpdateAthleteV1Params) (database.RootAthlete, error) {
			return database.RootAthlete{ID: params.PID, FirstName: params.PFirstName}, nil
		},
	}
	repo := NewAthleteRepository(mock)
	created, err := repo.CreateAthleteV1(context.Background(), database.CreateAthleteV1Params{PLastName: "X"})
	require.NoError(t, err)
	require.Equal(t, int64(8), created.ID)

	updated, err := repo.UpdateAthleteV1(context.Background(), database.UpdateAthleteV1Params{PID: 8, PFirstName: "Y"})
	require.NoError(t, err)
	require.Equal(t, "Y", updated.FirstName)
}
