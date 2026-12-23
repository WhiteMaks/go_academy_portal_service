package controller

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
)

type mockAthleteService struct {
	createAthleteV1Func                  func(ctx context.Context, request model.PostAthleteV1Request) (model.AthleteV1Response, error)
	getAthletesV1Func                    func(ctx context.Context, query model.GetAthletesV1Query) (model.GetAthletesV1Response, error)
	getAthleteV1Func                     func(ctx context.Context, id int64) (model.AthleteV1Response, error)
	updateAthleteV1Func                  func(ctx context.Context, id int64, request model.PutAthleteV1Request) (model.AthleteV1Response, error)
	getAthleteLinkedPeersV1Func          func(ctx context.Context, athleteID int64) (model.GetAthleteLinkedPeersV1Response, error)
	getAthleteLinkedPeerCandidatesV1Func func(ctx context.Context, athleteID int64, query model.GetAthleteLinkedPeerCandidatesV1Query) (model.GetAthletesV1Response, error)
	linkAthletePeerV1Func                func(ctx context.Context, athleteID int64, request model.PostAthleteLinkedPeerV1Request) error
	unlinkAthletePeerV1Func              func(ctx context.Context, athleteID, linkedAthleteID int64) error
}

func (m *mockAthleteService) CreateAthleteV1(ctx context.Context, request model.PostAthleteV1Request) (model.AthleteV1Response, error) {
	return m.createAthleteV1Func(ctx, request)
}

func (m *mockAthleteService) GetAthletesV1(ctx context.Context, query model.GetAthletesV1Query) (model.GetAthletesV1Response, error) {
	return m.getAthletesV1Func(ctx, query)
}

func (m *mockAthleteService) GetAthleteV1(ctx context.Context, id int64) (model.AthleteV1Response, error) {
	return m.getAthleteV1Func(ctx, id)
}

func (m *mockAthleteService) UpdateAthleteV1(ctx context.Context, id int64, request model.PutAthleteV1Request) (model.AthleteV1Response, error) {
	if m.updateAthleteV1Func == nil {
		return model.AthleteV1Response{}, nil
	}
	return m.updateAthleteV1Func(ctx, id, request)
}

func (m *mockAthleteService) GetAthleteLinkedPeersV1(ctx context.Context, athleteID int64) (model.GetAthleteLinkedPeersV1Response, error) {
	if m.getAthleteLinkedPeersV1Func == nil {
		return model.GetAthleteLinkedPeersV1Response{}, nil
	}
	return m.getAthleteLinkedPeersV1Func(ctx, athleteID)
}

func (m *mockAthleteService) GetAthleteLinkedPeerCandidatesV1(
	ctx context.Context,
	athleteID int64,
	query model.GetAthleteLinkedPeerCandidatesV1Query,
) (model.GetAthletesV1Response, error) {
	if m.getAthleteLinkedPeerCandidatesV1Func == nil {
		return model.GetAthletesV1Response{}, nil
	}
	return m.getAthleteLinkedPeerCandidatesV1Func(ctx, athleteID, query)
}

func (m *mockAthleteService) LinkAthletePeerV1(ctx context.Context, athleteID int64, request model.PostAthleteLinkedPeerV1Request) error {
	if m.linkAthletePeerV1Func == nil {
		return nil
	}
	return m.linkAthletePeerV1Func(ctx, athleteID, request)
}

func (m *mockAthleteService) UnlinkAthletePeerV1(ctx context.Context, athleteID, linkedAthleteID int64) error {
	if m.unlinkAthletePeerV1Func == nil {
		return nil
	}
	return m.unlinkAthletePeerV1Func(ctx, athleteID, linkedAthleteID)
}
