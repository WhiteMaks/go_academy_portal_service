package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/stretchr/testify/require"
)

func (m *mockStore) UpdateCoachV1(ctx context.Context, params database.UpdateCoachV1Params) (database.RootCoach, error) {
	if m.updateCoachV1Func != nil {
		return m.updateCoachV1Func(ctx, params)
	}
	return database.RootCoach{}, nil
}

func (m *mockStore) CreateGroupV1(ctx context.Context, params database.CreateGroupV1Params) (database.RootGroup, error) {
	if m.createGroupV1Func != nil {
		return m.createGroupV1Func(ctx, params)
	}
	return database.RootGroup{}, nil
}

func (m *mockStore) GetGroupsV1(ctx context.Context, params database.GetGroupsV1Params) ([]database.GetGroupsV1Row, error) {
	if m.getGroupsV1Func != nil {
		return m.getGroupsV1Func(ctx, params)
	}
	return nil, nil
}

func (m *mockStore) CreateGroupScheduleRuleV1(ctx context.Context, params database.CreateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error) {
	if m.createGroupScheduleRuleV1Func != nil {
		return m.createGroupScheduleRuleV1Func(ctx, params)
	}
	return database.RootGroupScheduleRule{}, nil
}

func (m *mockStore) UpdateGroupScheduleRuleV1(ctx context.Context, params database.UpdateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error) {
	if m.updateGroupScheduleRuleV1Func != nil {
		return m.updateGroupScheduleRuleV1Func(ctx, params)
	}
	return database.RootGroupScheduleRule{}, nil
}

func (m *mockStore) GetGroupAttendanceV1(ctx context.Context, params database.GetGroupAttendanceV1Params) ([]database.GetGroupAttendanceV1Row, error) {
	if m.getGroupAttendanceV1Func != nil {
		return m.getGroupAttendanceV1Func(ctx, params)
	}
	return nil, nil
}

func (m *mockStore) UpsertGroupAttendanceV1(ctx context.Context, params database.UpsertGroupAttendanceV1Params) ([]database.UpsertGroupAttendanceV1Row, error) {
	if m.upsertGroupAttendanceV1Func != nil {
		return m.upsertGroupAttendanceV1Func(ctx, params)
	}
	return nil, nil
}

func (m *mockStore) GetTrainingSessionV1(ctx context.Context, sessionID int64) (database.GetTrainingSessionV1Row, error) {
	if m.getTrainingSessionV1Func != nil {
		return m.getTrainingSessionV1Func(ctx, sessionID)
	}
	return database.GetTrainingSessionV1Row{}, nil
}

func (m *mockStore) UpdateHallV1(ctx context.Context, params database.UpdateHallV1Params) (database.RootHall, error) {
	if m.updateHallV1Func != nil {
		return m.updateHallV1Func(ctx, params)
	}
	return database.RootHall{}, nil
}

func (m *mockStore) UpsertAthleteBillingProfileV1(ctx context.Context, params database.UpsertAthleteBillingProfileV1Params) (database.UpsertAthleteBillingProfileV1Row, error) {
	if m.upsertAthleteBillingProfileV1Func != nil {
		return m.upsertAthleteBillingProfileV1Func(ctx, params)
	}
	return database.UpsertAthleteBillingProfileV1Row{}, nil
}

func (m *mockStore) GetAthletePaymentAlertsV1(ctx context.Context, athleteIDs []int64) ([]database.GetAthletePaymentAlertsV1Row, error) {
	if m.getAthletePaymentAlertsV1Func != nil {
		return m.getAthletePaymentAlertsV1Func(ctx, athleteIDs)
	}
	return nil, nil
}

func (m *mockStore) GetWalletLedgerTailV1(ctx context.Context, params database.GetWalletLedgerTailV1Params) ([]database.GetWalletLedgerTailV1Row, error) {
	if m.getWalletLedgerTailV1Func != nil {
		return m.getWalletLedgerTailV1Func(ctx, params)
	}
	return nil, nil
}

func (m *mockStore) CountWalletLedgerEntriesV1(ctx context.Context, athleteID int64) (int64, error) {
	if m.countWalletLedgerEntriesV1Func != nil {
		return m.countWalletLedgerEntriesV1Func(ctx, athleteID)
	}
	return 0, nil
}

func (m *mockStore) ListActiveAthleteSubscriptionsV1(ctx context.Context, athleteID int64) ([]database.ListActiveAthleteSubscriptionsV1Row, error) {
	if m.listActiveAthleteSubscriptionsV1Func != nil {
		return m.listActiveAthleteSubscriptionsV1Func(ctx, athleteID)
	}
	return nil, nil
}

func (m *mockStore) GetSpecializationsV1(ctx context.Context, params database.GetSpecializationsV1Params) ([]database.GetSpecializationsV1Row, error) {
	if m.getSpecializationsV1Func != nil {
		return m.getSpecializationsV1Func(ctx, params)
	}
	return nil, nil
}

func (m *mockStore) UpdateSpecializationV1(ctx context.Context, params database.UpdateSpecializationV1Params) (database.RootSpecialization, error) {
	if m.updateSpecializationV1Func != nil {
		return m.updateSpecializationV1Func(ctx, params)
	}
	return database.RootSpecialization{}, nil
}

func TestRepositories_ThirdBatch_AllUncoveredDelegates(t *testing.T) {
	mock := &mockStore{
		getAthletesV1Func: func(ctx context.Context, params database.GetAthletesV1Params) ([]database.RootAthlete, error) {
			return []database.RootAthlete{{ID: 1}}, nil
		},
		getBranchesV1Func: func(ctx context.Context, params database.GetBranchesV1Params) ([]database.GetBranchesV1Row, error) {
			return []database.GetBranchesV1Row{{ID: 1}}, nil
		},
		countBranchesV1Func: func(ctx context.Context, pQ sql.NullString) (int64, error) {
			return 2, nil
		},
		updateCoachV1Func: func(ctx context.Context, params database.UpdateCoachV1Params) (database.RootCoach, error) {
			return database.RootCoach{ID: params.PID}, nil
		},
		createGroupV1Func: func(ctx context.Context, params database.CreateGroupV1Params) (database.RootGroup, error) {
			return database.RootGroup{ID: 1, Name: params.PName}, nil
		},
		getGroupsV1Func: func(ctx context.Context, params database.GetGroupsV1Params) ([]database.GetGroupsV1Row, error) {
			return []database.GetGroupsV1Row{{ID: 1}}, nil
		},
		createGroupScheduleRuleV1Func: func(ctx context.Context, params database.CreateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error) {
			return database.RootGroupScheduleRule{ID: 1, GroupID: params.PGroupID}, nil
		},
		updateGroupScheduleRuleV1Func: func(ctx context.Context, params database.UpdateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error) {
			return database.RootGroupScheduleRule{ID: params.PRuleID}, nil
		},
		getGroupAttendanceV1Func: func(ctx context.Context, params database.GetGroupAttendanceV1Params) ([]database.GetGroupAttendanceV1Row, error) {
			return []database.GetGroupAttendanceV1Row{{AthleteID: 1}}, nil
		},
		upsertGroupAttendanceV1Func: func(ctx context.Context, params database.UpsertGroupAttendanceV1Params) ([]database.UpsertGroupAttendanceV1Row, error) {
			return []database.UpsertGroupAttendanceV1Row{{AthleteID: 1}}, nil
		},
		getTrainingSessionV1Func: func(ctx context.Context, sessionID int64) (database.GetTrainingSessionV1Row, error) {
			return database.GetTrainingSessionV1Row{ID: sessionID}, nil
		},
		updateHallV1Func: func(ctx context.Context, params database.UpdateHallV1Params) (database.RootHall, error) {
			return database.RootHall{ID: params.PID}, nil
		},
		upsertAthleteBillingProfileV1Func: func(ctx context.Context, params database.UpsertAthleteBillingProfileV1Params) (database.UpsertAthleteBillingProfileV1Row, error) {
			return database.UpsertAthleteBillingProfileV1Row{AthleteID: params.PAthleteID}, nil
		},
		getAthletePaymentAlertsV1Func: func(ctx context.Context, athleteIDs []int64) ([]database.GetAthletePaymentAlertsV1Row, error) {
			return []database.GetAthletePaymentAlertsV1Row{{AthleteID: athleteIDs[0]}}, nil
		},
		getWalletLedgerTailV1Func: func(ctx context.Context, params database.GetWalletLedgerTailV1Params) ([]database.GetWalletLedgerTailV1Row, error) {
			return []database.GetWalletLedgerTailV1Row{{ID: 1}}, nil
		},
		countWalletLedgerEntriesV1Func: func(ctx context.Context, athleteID int64) (int64, error) {
			return 3, nil
		},
		listActiveAthleteSubscriptionsV1Func: func(ctx context.Context, athleteID int64) ([]database.ListActiveAthleteSubscriptionsV1Row, error) {
			return []database.ListActiveAthleteSubscriptionsV1Row{{ID: 1}}, nil
		},
		getSpecializationsV1Func: func(ctx context.Context, params database.GetSpecializationsV1Params) ([]database.GetSpecializationsV1Row, error) {
			return []database.GetSpecializationsV1Row{{ID: 1}}, nil
		},
		updateSpecializationV1Func: func(ctx context.Context, params database.UpdateSpecializationV1Params) (database.RootSpecialization, error) {
			return database.RootSpecialization{ID: params.PID, Name: params.PName}, nil
		},
	}

	ctx := context.Background()

	athletes, err := NewAthleteRepository(mock).GetAthletesV1(ctx, database.GetAthletesV1Params{})
	require.NoError(t, err)
	require.Len(t, athletes, 1)

	branches, err := NewBranchRepository(mock).GetBranchesV1(ctx, database.GetBranchesV1Params{})
	require.NoError(t, err)
	require.Len(t, branches, 1)
	n, err := NewBranchRepository(mock).CountBranchesV1(ctx, sql.NullString{})
	require.NoError(t, err)
	require.Equal(t, int64(2), n)

	coach, err := NewCoachRepository(mock).UpdateCoachV1(ctx, database.UpdateCoachV1Params{PID: 4})
	require.NoError(t, err)
	require.Equal(t, int64(4), coach.ID)

	group, err := NewGroupRepository(mock).CreateGroupV1(ctx, database.CreateGroupV1Params{PName: "G"})
	require.NoError(t, err)
	require.Equal(t, "G", group.Name)
	groups, err := NewGroupRepository(mock).GetGroupsV1(ctx, database.GetGroupsV1Params{})
	require.NoError(t, err)
	require.Len(t, groups, 1)

	rule, err := NewGroupRepository(mock).CreateGroupScheduleRuleV1(ctx, database.CreateGroupScheduleRuleV1Params{PGroupID: 2})
	require.NoError(t, err)
	require.Equal(t, int64(2), rule.GroupID)
	rule2, err := NewGroupRepository(mock).UpdateGroupScheduleRuleV1(ctx, database.UpdateGroupScheduleRuleV1Params{PRuleID: 5})
	require.NoError(t, err)
	require.Equal(t, int64(5), rule2.ID)

	attRows, err := NewGroupRepository(mock).GetGroupAttendanceV1(ctx, database.GetGroupAttendanceV1Params{})
	require.NoError(t, err)
	require.Len(t, attRows, 1)
	upsert, err := NewGroupRepository(mock).UpsertGroupAttendanceV1(ctx, database.UpsertGroupAttendanceV1Params{})
	require.NoError(t, err)
	require.Len(t, upsert, 1)
	_, err = NewGroupRepository(mock).GetTrainingSessionV1(ctx, 9)
	require.NoError(t, err)

	hall, err := NewHallRepository(mock).UpdateHallV1(ctx, database.UpdateHallV1Params{PID: 6})
	require.NoError(t, err)
	require.Equal(t, int64(6), hall.ID)

	pay := NewPaymentRepository(mock)
	prof, err := pay.UpsertAthleteBillingProfileV1(ctx, database.UpsertAthleteBillingProfileV1Params{PAthleteID: 1})
	require.NoError(t, err)
	require.Equal(t, int64(1), prof.AthleteID)
	alerts, err := pay.GetAthletePaymentAlertsV1(ctx, []int64{1})
	require.NoError(t, err)
	require.Len(t, alerts, 1)
	ledger, err := pay.GetWalletLedgerTailV1(ctx, database.GetWalletLedgerTailV1Params{PAthleteID: 1})
	require.NoError(t, err)
	require.Len(t, ledger, 1)
	total, err := pay.CountWalletLedgerEntriesV1(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, int64(3), total)
	subs, err := pay.ListActiveAthleteSubscriptionsV1(ctx, 1)
	require.NoError(t, err)
	require.Len(t, subs, 1)

	specs, err := NewSpecializationRepository(mock).GetSpecializationsV1(ctx, database.GetSpecializationsV1Params{})
	require.NoError(t, err)
	require.Len(t, specs, 1)
	spec, err := NewSpecializationRepository(mock).UpdateSpecializationV1(ctx, database.UpdateSpecializationV1Params{
		PID: 2, PName: "Judo", PActivityStatus: "active", PArchive: sql.NullBool{},
	})
	require.NoError(t, err)
	require.Equal(t, "Judo", spec.Name)
}
