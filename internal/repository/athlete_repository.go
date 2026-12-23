package repository

import (
	"context"
	"database/sql"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
)

type AthleteRepository interface {
	CreateAthleteV1(ctx context.Context, params database.CreateAthleteV1Params) (database.RootAthlete, error)
	GetAthletesV1(ctx context.Context, params database.GetAthletesV1Params) ([]database.GetAthletesV1Row, error)
	CountAthletesV1(ctx context.Context, params database.CountAthletesV1Params) (int64, error)
	GetAthleteV1(ctx context.Context, id int64) (database.RootAthlete, error)
	UpdateAthleteV1(ctx context.Context, params database.UpdateAthleteV1Params) (database.RootAthlete, error)
	GetAthleteLinkedPeersV1(ctx context.Context, athleteID int64) ([]database.GetAthleteLinkedPeersV1Row, error)
	GetAthleteLinkedPeerCandidatesV1(ctx context.Context, params database.GetAthleteLinkedPeerCandidatesV1Params) ([]database.RootAthlete, error)
	CountAthleteLinkedPeerCandidatesV1(ctx context.Context, athleteID int64, q sql.NullString) (int64, error)
	LinkAthletePeerV1(ctx context.Context, athleteID, linkedAthleteID int64) error
	UnlinkAthletePeerV1(ctx context.Context, athleteID, linkedAthleteID int64) error
}

type athleteRepository struct {
	store database.Store
}

func NewAthleteRepository(store database.Store) AthleteRepository {
	return &athleteRepository{store: store}
}

func (r *athleteRepository) CreateAthleteV1(ctx context.Context, params database.CreateAthleteV1Params) (database.RootAthlete, error) {
	return r.store.CreateAthleteV1(ctx, params)
}

func (r *athleteRepository) GetAthletesV1(ctx context.Context, params database.GetAthletesV1Params) ([]database.GetAthletesV1Row, error) {
	return r.store.GetAthletesV1(ctx, params)
}

func (r *athleteRepository) CountAthletesV1(ctx context.Context, params database.CountAthletesV1Params) (int64, error) {
	return r.store.CountAthletesV1(ctx, params)
}

func (r *athleteRepository) GetAthleteV1(ctx context.Context, id int64) (database.RootAthlete, error) {
	return r.store.GetAthleteV1(ctx, id)
}

func (r *athleteRepository) UpdateAthleteV1(ctx context.Context, params database.UpdateAthleteV1Params) (database.RootAthlete, error) {
	return r.store.UpdateAthleteV1(ctx, params)
}

func (r *athleteRepository) GetAthleteLinkedPeersV1(ctx context.Context, athleteID int64) ([]database.GetAthleteLinkedPeersV1Row, error) {
	return r.store.GetAthleteLinkedPeersV1(ctx, athleteID)
}

func (r *athleteRepository) GetAthleteLinkedPeerCandidatesV1(
	ctx context.Context,
	params database.GetAthleteLinkedPeerCandidatesV1Params,
) ([]database.RootAthlete, error) {
	return r.store.GetAthleteLinkedPeerCandidatesV1(ctx, params)
}

func (r *athleteRepository) CountAthleteLinkedPeerCandidatesV1(ctx context.Context, athleteID int64, q sql.NullString) (int64, error) {
	return r.store.CountAthleteLinkedPeerCandidatesV1(ctx, database.CountAthleteLinkedPeerCandidatesV1Params{
		PAthleteID: athleteID,
		PQ:         q,
	})
}

func (r *athleteRepository) LinkAthletePeerV1(ctx context.Context, athleteID, linkedAthleteID int64) error {
	return r.store.LinkAthletePeerV1(ctx, database.LinkAthletePeerV1Params{
		PAthleteID:       athleteID,
		PLinkedAthleteID: linkedAthleteID,
	})
}

func (r *athleteRepository) UnlinkAthletePeerV1(ctx context.Context, athleteID, linkedAthleteID int64) error {
	return r.store.UnlinkAthletePeerV1(ctx, database.UnlinkAthletePeerV1Params{
		PAthleteID:       athleteID,
		PLinkedAthleteID: linkedAthleteID,
	})
}
