package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/stretchr/testify/require"
)

func (m *mockStore) RecordPaymentV1(ctx context.Context, params database.RecordPaymentV1Params) (database.RecordPaymentV1Row, error) {
	if m.recordPaymentV1Func != nil {
		return m.recordPaymentV1Func(ctx, params)
	}
	return database.RecordPaymentV1Row{}, nil
}

func (m *mockStore) GetAthleteBillingProfileV1(ctx context.Context, athleteID int64) (database.GetAthleteBillingProfileV1Row, error) {
	if m.getAthleteBillingProfileV1Func != nil {
		return m.getAthleteBillingProfileV1Func(ctx, athleteID)
	}
	return database.GetAthleteBillingProfileV1Row{}, nil
}

func (m *mockStore) GetGroupPricingV1(ctx context.Context, groupID int64) (database.GetGroupPricingV1Row, error) {
	if m.getGroupPricingV1Func != nil {
		return m.getGroupPricingV1Func(ctx, groupID)
	}
	return database.GetGroupPricingV1Row{}, nil
}

func (m *mockStore) ListAthleteBillingTimelineV1(ctx context.Context, params database.ListAthleteBillingTimelineV1Params) ([]database.ListAthleteBillingTimelineV1Row, error) {
	if m.listAthleteBillingTimelineV1Func != nil {
		return m.listAthleteBillingTimelineV1Func(ctx, params)
	}
	return nil, nil
}

func (m *mockStore) ListAthleteMemberGroupsV1(ctx context.Context, athleteID int64) ([]database.ListAthleteMemberGroupsV1Row, error) {
	if m.listAthleteMemberGroupsV1Func != nil {
		return m.listAthleteMemberGroupsV1Func(ctx, athleteID)
	}
	return nil, nil
}

func (m *mockStore) GetGroupMemberCandidatesV1(ctx context.Context, params database.GetGroupMemberCandidatesV1Params) ([]database.RootAthlete, error) {
	if m.getGroupMemberCandidatesV1Func != nil {
		return m.getGroupMemberCandidatesV1Func(ctx, params)
	}
	return nil, nil
}

func (m *mockStore) CountGroupMemberCandidatesV1(ctx context.Context, params database.CountGroupMemberCandidatesV1Params) (int64, error) {
	if m.countGroupMemberCandidatesV1Func != nil {
		return m.countGroupMemberCandidatesV1Func(ctx, params)
	}
	return 0, nil
}

func (m *mockStore) GetAthleteLinkedPeerCandidatesV1(
	ctx context.Context,
	params database.GetAthleteLinkedPeerCandidatesV1Params,
) ([]database.RootAthlete, error) {
	return nil, nil
}

func (m *mockStore) CountAthleteLinkedPeerCandidatesV1(
	ctx context.Context,
	params database.CountAthleteLinkedPeerCandidatesV1Params,
) (int64, error) {
	return 0, nil
}

func TestPaymentRepository_RemainingDelegates(t *testing.T) {
	ctx := context.Background()
	mock := &mockStore{
		recordPaymentV1Func: func(ctx context.Context, params database.RecordPaymentV1Params) (database.RecordPaymentV1Row, error) {
			return database.RecordPaymentV1Row{ID: 9}, nil
		},
		getAthleteBillingProfileV1Func: func(ctx context.Context, athleteID int64) (database.GetAthleteBillingProfileV1Row, error) {
			return database.GetAthleteBillingProfileV1Row{AthleteID: athleteID}, nil
		},
		getGroupPricingV1Func: func(ctx context.Context, groupID int64) (database.GetGroupPricingV1Row, error) {
			return database.GetGroupPricingV1Row{GroupID: groupID}, nil
		},
		listAthleteBillingTimelineV1Func: func(ctx context.Context, params database.ListAthleteBillingTimelineV1Params) ([]database.ListAthleteBillingTimelineV1Row, error) {
			return []database.ListAthleteBillingTimelineV1Row{{}}, nil
		},
		listAthleteMemberGroupsV1Func: func(ctx context.Context, athleteID int64) ([]database.ListAthleteMemberGroupsV1Row, error) {
			return []database.ListAthleteMemberGroupsV1Row{{ID: 1, Name: "G"}}, nil
		},
	}
	repo := NewPaymentRepository(mock)

	row, err := repo.RecordPaymentV1(ctx, database.RecordPaymentV1Params{})
	require.NoError(t, err)
	require.Equal(t, int64(9), row.ID)

	profile, err := repo.GetAthleteBillingProfileV1(ctx, 3)
	require.NoError(t, err)
	require.Equal(t, int64(3), profile.AthleteID)

	pricing, err := repo.GetGroupPricingV1(ctx, 4)
	require.NoError(t, err)
	require.Equal(t, int64(4), pricing.GroupID)

	timeline, err := repo.ListAthleteBillingTimelineV1(ctx, database.ListAthleteBillingTimelineV1Params{PAthleteID: 1})
	require.NoError(t, err)
	require.Len(t, timeline, 1)

	groups, err := repo.ListAthleteMemberGroupsV1(ctx, 2)
	require.NoError(t, err)
	require.Len(t, groups, 1)
}

func TestGroupRepository_MemberCandidatesDelegates(t *testing.T) {
	ctx := context.Background()
	mock := &mockStore{
		getGroupMemberCandidatesV1Func: func(ctx context.Context, params database.GetGroupMemberCandidatesV1Params) ([]database.RootAthlete, error) {
			return []database.RootAthlete{{ID: 5}}, nil
		},
		countGroupMemberCandidatesV1Func: func(ctx context.Context, params database.CountGroupMemberCandidatesV1Params) (int64, error) {
			return 7, nil
		},
	}
	repo := NewGroupRepository(mock)

	candidates, err := repo.GetGroupMemberCandidatesV1(ctx, database.GetGroupMemberCandidatesV1Params{PGroupID: 1})
	require.NoError(t, err)
	require.Len(t, candidates, 1)

	n, err := repo.CountGroupMemberCandidatesV1(ctx, 1, sql.NullString{})
	require.NoError(t, err)
	require.Equal(t, int64(7), n)
}
