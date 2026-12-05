package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/stretchr/testify/require"
)

func (m *mockStore) GetHallV1(ctx context.Context, id int64) (database.RootHall, error) {
	if m.getHallV1Func != nil {
		return m.getHallV1Func(ctx, id)
	}
	return database.RootHall{}, nil
}

func TestHallRepository_GetHallV1_Delegates(t *testing.T) {
	want := database.RootHall{ID: 11, Name: "Main"}
	mock := &mockStore{
		getHallV1Func: func(ctx context.Context, id int64) (database.RootHall, error) {
			require.Equal(t, int64(11), id)
			return want, nil
		},
	}
	got, err := NewHallRepository(mock).GetHallV1(context.Background(), 11)
	require.NoError(t, err)
	require.Equal(t, want, got)

	mock = &mockStore{
		getHallV1Func: func(ctx context.Context, id int64) (database.RootHall, error) {
			return database.RootHall{}, errors.New("db")
		},
	}
	_, err = NewHallRepository(mock).GetHallV1(context.Background(), 1)
	require.Error(t, err)
}

func (m *mockStore) CreateHallV1(ctx context.Context, params database.CreateHallV1Params) (database.RootHall, error) {
	if m.createHallV1Func != nil {
		return m.createHallV1Func(ctx, params)
	}
	return database.RootHall{}, nil
}

func (m *mockStore) GetBranchHallsV1(ctx context.Context, params database.GetBranchHallsV1Params) ([]database.GetBranchHallsV1Row, error) {
	if m.getBranchHallsV1Func != nil {
		return m.getBranchHallsV1Func(ctx, params)
	}
	return nil, nil
}

func TestHallRepository_CreateAndList_Delegates(t *testing.T) {
	mock := &mockStore{
		createHallV1Func: func(ctx context.Context, params database.CreateHallV1Params) (database.RootHall, error) {
			return database.RootHall{ID: 1, Name: params.PName}, nil
		},
		getBranchHallsV1Func: func(ctx context.Context, params database.GetBranchHallsV1Params) ([]database.GetBranchHallsV1Row, error) {
			require.Equal(t, int64(2), params.PBranchID)
			return []database.GetBranchHallsV1Row{{ID: 1}}, nil
		},
	}
	repo := NewHallRepository(mock)
	hall, err := repo.CreateHallV1(context.Background(), database.CreateHallV1Params{PName: "A"})
	require.NoError(t, err)
	require.Equal(t, "A", hall.Name)

	rows, err := repo.GetBranchHallsV1(context.Background(), database.GetBranchHallsV1Params{PBranchID: 2})
	require.NoError(t, err)
	require.Len(t, rows, 1)
}
