package repository

import (
	"context"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/stretchr/testify/require"
)

func TestBranchRepository_CreateBranchV1_Delegates(t *testing.T) {
	mock := &mockStore{
		createBranchV1Func: func(ctx context.Context, params database.CreateBranchV1Params) (database.RootBranch, error) {
			return database.RootBranch{ID: 1, Name: params.PName}, nil
		},
	}
	got, err := NewBranchRepository(mock).CreateBranchV1(context.Background(), database.CreateBranchV1Params{PName: "Центр", PAddress: "Адрес"})
	require.NoError(t, err)
	require.Equal(t, "Центр", got.Name)
}
