package service

import (
	"context"
	"database/sql"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
)

type mockAthleteRepository struct {
	createAthleteV1Func func(ctx context.Context, params database.CreateAthleteV1Params) (database.RootAthlete, error)
	getAthletesV1Func   func(ctx context.Context, params database.GetAthletesV1Params) ([]database.GetAthletesV1Row, error)
	countAthletesV1Func func(ctx context.Context, params database.CountAthletesV1Params) (int64, error)
	getAthleteV1Func    func(ctx context.Context, id int64) (database.RootAthlete, error)
	updateAthleteV1Func func(ctx context.Context, params database.UpdateAthleteV1Params) (database.RootAthlete, error)
}

func (m *mockAthleteRepository) CreateAthleteV1(ctx context.Context, params database.CreateAthleteV1Params) (database.RootAthlete, error) {
	return m.createAthleteV1Func(ctx, params)
}

func (m *mockAthleteRepository) GetAthletesV1(ctx context.Context, params database.GetAthletesV1Params) ([]database.GetAthletesV1Row, error) {
	if m.getAthletesV1Func == nil {
		return nil, nil
	}
	return m.getAthletesV1Func(ctx, params)
}

func (m *mockAthleteRepository) CountAthletesV1(ctx context.Context, params database.CountAthletesV1Params) (int64, error) {
	if m.countAthletesV1Func == nil {
		return 0, nil
	}
	return m.countAthletesV1Func(ctx, params)
}

func (m *mockAthleteRepository) GetAthleteV1(ctx context.Context, id int64) (database.RootAthlete, error) {
	return m.getAthleteV1Func(ctx, id)
}

func (m *mockAthleteRepository) UpdateAthleteV1(ctx context.Context, params database.UpdateAthleteV1Params) (database.RootAthlete, error) {
	if m.updateAthleteV1Func == nil {
		return database.RootAthlete{}, nil
	}
	return m.updateAthleteV1Func(ctx, params)
}

func (m *mockAthleteRepository) GetAthleteLinkedPeersV1(ctx context.Context, athleteID int64) ([]database.GetAthleteLinkedPeersV1Row, error) {
	return nil, nil
}

func (m *mockAthleteRepository) GetAthleteLinkedPeerCandidatesV1(
	ctx context.Context,
	params database.GetAthleteLinkedPeerCandidatesV1Params,
) ([]database.RootAthlete, error) {
	return nil, nil
}

func (m *mockAthleteRepository) CountAthleteLinkedPeerCandidatesV1(ctx context.Context, athleteID int64, q sql.NullString) (int64, error) {
	return 0, nil
}

func (m *mockAthleteRepository) LinkAthletePeerV1(ctx context.Context, athleteID, linkedAthleteID int64) error {
	return nil
}

func (m *mockAthleteRepository) UnlinkAthletePeerV1(ctx context.Context, athleteID, linkedAthleteID int64) error {
	return nil
}
