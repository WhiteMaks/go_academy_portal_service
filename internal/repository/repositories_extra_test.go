package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/stretchr/testify/require"
)

func (m *mockStore) CountGroupsV1(ctx context.Context, params database.CountGroupsV1Params) (int64, error) {
	if m.countGroupsV1Func != nil {
		return m.countGroupsV1Func(ctx, params)
	}
	return 0, nil
}

func (m *mockStore) SetGroupPricingV1(ctx context.Context, params database.SetGroupPricingV1Params) (database.SetGroupPricingV1Row, error) {
	if m.setGroupPricingV1Func != nil {
		return m.setGroupPricingV1Func(ctx, params)
	}
	return database.SetGroupPricingV1Row{}, nil
}

func (m *mockStore) CountSpecializationsV1(ctx context.Context, params database.CountSpecializationsV1Params) (int64, error) {
	if m.countSpecializationsV1Func != nil {
		return m.countSpecializationsV1Func(ctx, params)
	}
	return 0, nil
}

func (m *mockStore) GetCoachesV1(ctx context.Context, params database.GetCoachesV1Params) ([]database.GetCoachesV1Row, error) {
	if m.getCoachesV1Func != nil {
		return m.getCoachesV1Func(ctx, params)
	}
	return nil, nil
}

func (m *mockStore) DeleteGroupScheduleRuleV1(ctx context.Context, params database.DeleteGroupScheduleRuleV1Params) error {
	if m.deleteGroupScheduleRuleV1Func != nil {
		return m.deleteGroupScheduleRuleV1Func(ctx, params)
	}
	return nil
}

func TestRepositories_MiscDelegates(t *testing.T) {
	t.Run("group count", func(t *testing.T) {
		mock := &mockStore{
			countGroupsV1Func: func(ctx context.Context, params database.CountGroupsV1Params) (int64, error) {
				return 12, nil
			},
		}
		n, err := NewGroupRepository(mock).CountGroupsV1(context.Background(), database.CountGroupsV1Params{})
		require.NoError(t, err)
		require.Equal(t, int64(12), n)
	})

	t.Run("set pricing", func(t *testing.T) {
		mock := &mockStore{
			setGroupPricingV1Func: func(ctx context.Context, params database.SetGroupPricingV1Params) (database.SetGroupPricingV1Row, error) {
				return database.SetGroupPricingV1Row{GroupID: params.PGroupID}, nil
			},
		}
		row, err := NewPaymentRepository(mock).SetGroupPricingV1(context.Background(), database.SetGroupPricingV1Params{PGroupID: 3})
		require.NoError(t, err)
		require.Equal(t, int64(3), row.GroupID)
	})

	t.Run("specialization count error", func(t *testing.T) {
		errDB := errors.New("db")
		mock := &mockStore{
			countSpecializationsV1Func: func(ctx context.Context, params database.CountSpecializationsV1Params) (int64, error) {
				return 0, errDB
			},
		}
		_, err := NewSpecializationRepository(mock).CountSpecializationsV1(context.Background(), database.CountSpecializationsV1Params{})
		require.ErrorIs(t, err, errDB)
	})

	t.Run("coaches list", func(t *testing.T) {
		mock := &mockStore{
			getCoachesV1Func: func(ctx context.Context, params database.GetCoachesV1Params) ([]database.GetCoachesV1Row, error) {
				return []database.GetCoachesV1Row{{ID: 1}}, nil
			},
		}
		rows, err := NewCoachRepository(mock).GetCoachesV1(context.Background(), database.GetCoachesV1Params{})
		require.NoError(t, err)
		require.Len(t, rows, 1)
	})

	t.Run("delete schedule rule", func(t *testing.T) {
		mock := &mockStore{
			deleteGroupScheduleRuleV1Func: func(ctx context.Context, params database.DeleteGroupScheduleRuleV1Params) error {
				require.Equal(t, int64(2), params.PRuleID)
				return nil
			},
		}
		require.NoError(t, NewGroupRepository(mock).DeleteGroupScheduleRuleV1(context.Background(), database.DeleteGroupScheduleRuleV1Params{
			PGroupID: 1, PRuleID: 2,
		}))
	})
}

func (m *mockStore) GetPaymentsOverviewV1(ctx context.Context, params database.GetPaymentsOverviewV1Params) ([]database.GetPaymentsOverviewV1Row, error) {
	if m.getPaymentsOverviewV1Func != nil {
		return m.getPaymentsOverviewV1Func(ctx, params)
	}
	return nil, nil
}

func (m *mockStore) UpdateGroupV1(ctx context.Context, params database.UpdateGroupV1Params) (database.RootGroup, error) {
	if m.updateGroupV1Func != nil {
		return m.updateGroupV1Func(ctx, params)
	}
	return database.RootGroup{}, nil
}

func (m *mockStore) CountBranchHallsV1(ctx context.Context, params database.CountBranchHallsV1Params) (int64, error) {
	if m.countBranchHallsV1Func != nil {
		return m.countBranchHallsV1Func(ctx, params)
	}
	return 0, nil
}

func TestRepositories_SecondBatch(t *testing.T) {
	mock := &mockStore{
		getPaymentsOverviewV1Func: func(ctx context.Context, params database.GetPaymentsOverviewV1Params) ([]database.GetPaymentsOverviewV1Row, error) {
			return []database.GetPaymentsOverviewV1Row{{AthleteID: 1}}, nil
		},
		updateGroupV1Func: func(ctx context.Context, params database.UpdateGroupV1Params) (database.RootGroup, error) {
			return database.RootGroup{ID: params.PID}, nil
		},
		countBranchHallsV1Func: func(ctx context.Context, params database.CountBranchHallsV1Params) (int64, error) {
			return 4, nil
		},
	}
	rows, err := NewPaymentRepository(mock).GetPaymentsOverviewV1(context.Background(), database.GetPaymentsOverviewV1Params{})
	require.NoError(t, err)
	require.Len(t, rows, 1)

	g, err := NewGroupRepository(mock).UpdateGroupV1(context.Background(), database.UpdateGroupV1Params{PID: 5})
	require.NoError(t, err)
	require.Equal(t, int64(5), g.ID)

	n, err := NewHallRepository(mock).CountBranchHallsV1(context.Background(), database.CountBranchHallsV1Params{})
	require.NoError(t, err)
	require.Equal(t, int64(4), n)
}
