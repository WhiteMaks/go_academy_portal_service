package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/stretchr/testify/require"
)

func (m *mockStore) CreateBranchV1(ctx context.Context, params database.CreateBranchV1Params) (database.RootBranch, error) {
	if m.createBranchV1Func != nil {
		return m.createBranchV1Func(ctx, params)
	}
	return database.RootBranch{}, nil
}

func (m *mockStore) GetBranchesV1(ctx context.Context, params database.GetBranchesV1Params) ([]database.GetBranchesV1Row, error) {
	if m.getBranchesV1Func != nil {
		return m.getBranchesV1Func(ctx, params)
	}
	return nil, nil
}

func (m *mockStore) CountBranchesV1(ctx context.Context, pQ sql.NullString) (int64, error) {
	if m.countBranchesV1Func != nil {
		return m.countBranchesV1Func(ctx, pQ)
	}
	return 0, nil
}

func (m *mockStore) GetBranchV1(ctx context.Context, id int64) (database.RootBranch, error) {
	if m.getBranchV1Func != nil {
		return m.getBranchV1Func(ctx, id)
	}
	return database.RootBranch{}, nil
}

func (m *mockStore) UpdateBranchV1(ctx context.Context, params database.UpdateBranchV1Params) (database.RootBranch, error) {
	if m.updateBranchV1Func != nil {
		return m.updateBranchV1Func(ctx, params)
	}
	return database.RootBranch{}, nil
}

func TestBranchRepository_GetBranchV1_Delegates(t *testing.T) {
	want := database.RootBranch{ID: 2, Name: "N"}
	errDB := errors.New("db")

	mock := &mockStore{
		getBranchV1Func: func(ctx context.Context, id int64) (database.RootBranch, error) {
			require.Equal(t, int64(2), id)
			return want, nil
		},
		updateBranchV1Func: func(ctx context.Context, params database.UpdateBranchV1Params) (database.RootBranch, error) {
			return database.RootBranch{}, errDB
		},
	}

	repo := NewBranchRepository(mock)
	got, err := repo.GetBranchV1(context.Background(), 2)
	require.NoError(t, err)
	require.Equal(t, want, got)

	_, err = repo.UpdateBranchV1(context.Background(), database.UpdateBranchV1Params{})
	require.ErrorIs(t, err, errDB)
}
