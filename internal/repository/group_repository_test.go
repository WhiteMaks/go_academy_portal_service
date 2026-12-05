package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/stretchr/testify/require"
)

func (m *mockStore) GetGroupV1(ctx context.Context, id int64) (database.GetGroupV1Row, error) {
	if m.getGroupV1Func != nil {
		return m.getGroupV1Func(ctx, id)
	}
	return database.GetGroupV1Row{}, nil
}

func (m *mockStore) RemoveGroupMemberV1(ctx context.Context, params database.RemoveGroupMemberV1Params) error {
	if m.removeGroupMemberV1Func != nil {
		return m.removeGroupMemberV1Func(ctx, params)
	}
	return nil
}

func TestGroupRepository_Delegates(t *testing.T) {
	want := database.GetGroupV1Row{ID: 6, Name: "Team"}
	mock := &mockStore{
		getGroupV1Func: func(ctx context.Context, id int64) (database.GetGroupV1Row, error) {
			require.Equal(t, int64(6), id)
			return want, nil
		},
		removeGroupMemberV1Func: func(ctx context.Context, params database.RemoveGroupMemberV1Params) error {
			return errors.New("remove failed")
		},
	}
	repo := NewGroupRepository(mock)

	got, err := repo.GetGroupV1(context.Background(), 6)
	require.NoError(t, err)
	require.Equal(t, want.Name, got.Name)

	err = repo.RemoveGroupMemberV1(context.Background(), database.RemoveGroupMemberV1Params{PGroupID: 1, PAthleteID: 2})
	require.Error(t, err)
}

func (m *mockStore) GetGroupMembersV1(ctx context.Context, groupID int64) ([]database.GetGroupMembersV1Row, error) {
	if m.getGroupMembersV1Func != nil {
		return m.getGroupMembersV1Func(ctx, groupID)
	}
	return nil, nil
}

func (m *mockStore) AddGroupMemberV1(ctx context.Context, params database.AddGroupMemberV1Params) (database.RootGroupMember, error) {
	if m.addGroupMemberV1Func != nil {
		return m.addGroupMemberV1Func(ctx, params)
	}
	return database.RootGroupMember{}, nil
}

func (m *mockStore) GetGroupScheduleRulesV1(ctx context.Context, groupID int64) ([]database.RootGroupScheduleRule, error) {
	if m.getGroupScheduleRulesV1Func != nil {
		return m.getGroupScheduleRulesV1Func(ctx, groupID)
	}
	return nil, nil
}

func TestGroupRepository_MembersAndRules_Delegates(t *testing.T) {
	mock := &mockStore{
		getGroupMembersV1Func: func(ctx context.Context, groupID int64) ([]database.GetGroupMembersV1Row, error) {
			return []database.GetGroupMembersV1Row{{AthleteID: 9}}, nil
		},
		addGroupMemberV1Func: func(ctx context.Context, params database.AddGroupMemberV1Params) (database.RootGroupMember, error) {
			return database.RootGroupMember{GroupID: params.PGroupID, AthleteID: params.PAthleteID}, nil
		},
		getGroupScheduleRulesV1Func: func(ctx context.Context, groupID int64) ([]database.RootGroupScheduleRule, error) {
			return []database.RootGroupScheduleRule{{ID: 1, GroupID: groupID}}, nil
		},
	}
	repo := NewGroupRepository(mock)

	members, err := repo.GetGroupMembersV1(context.Background(), 4)
	require.NoError(t, err)
	require.Len(t, members, 1)

	member, err := repo.AddGroupMemberV1(context.Background(), database.AddGroupMemberV1Params{PGroupID: 4, PAthleteID: 9})
	require.NoError(t, err)
	require.Equal(t, int64(9), member.AthleteID)

	rules, err := repo.GetGroupScheduleRulesV1(context.Background(), 4)
	require.NoError(t, err)
	require.Len(t, rules, 1)
}
