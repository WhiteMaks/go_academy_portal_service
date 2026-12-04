package repository

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
)

type mockStore struct {
	database.Store
	createAdminV1Func            func(ctx context.Context, arg database.CreateAdminV1Params) (database.RootUser, error)
	createUserV1Func             func(ctx context.Context, params database.CreateUserV1Params) (database.RootUser, error)
	isAdminCreationAllowedV1Func func(ctx context.Context) (sql.NullBool, error)
	getUserByUsernameV1Func      func(ctx context.Context, pUsername string) (database.RootUser, error)
	createAthleteV1Func          func(ctx context.Context, params database.CreateAthleteV1Params) (database.RootAthlete, error)
	getAthletesV1Func            func(ctx context.Context, params database.GetAthletesV1Params) ([]database.RootAthlete, error)
	countAthletesV1Func          func(ctx context.Context, pQ sql.NullString) (int64, error)
	getAthleteV1Func             func(ctx context.Context, id int64) (database.RootAthlete, error)
	updateAthleteV1Func          func(ctx context.Context, params database.UpdateAthleteV1Params) (database.RootAthlete, error)
	createBranchV1Func           func(ctx context.Context, params database.CreateBranchV1Params) (database.RootBranch, error)
	getBranchesV1Func            func(ctx context.Context, params database.GetBranchesV1Params) ([]database.GetBranchesV1Row, error)
	countBranchesV1Func          func(ctx context.Context, pQ sql.NullString) (int64, error)
	getBranchV1Func              func(ctx context.Context, id int64) (database.RootBranch, error)
	updateBranchV1Func           func(ctx context.Context, params database.UpdateBranchV1Params) (database.RootBranch, error)
}

func (m *mockStore) CreateAdminV1(ctx context.Context, arg database.CreateAdminV1Params) (database.RootUser, error) {
	return m.createAdminV1Func(ctx, arg)
}

func (m *mockStore) CreateUserV1(ctx context.Context, params database.CreateUserV1Params) (database.RootUser, error) {
	return m.createUserV1Func(ctx, params)
}

func (m *mockStore) IsAdminCreationAllowedV1(ctx context.Context) (sql.NullBool, error) {
	return m.isAdminCreationAllowedV1Func(ctx)
}

func (m *mockStore) GetUserByUsernameV1(ctx context.Context, pUsername string) (database.RootUser, error) {
	return m.getUserByUsernameV1Func(ctx, pUsername)
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
