package service

import (
	"context"
	"database/sql"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
)

type mockGroupRepository struct {
	createGroupV1Func                func(ctx context.Context, params database.CreateGroupV1Params) (database.RootGroup, error)
	getGroupsV1Func                  func(ctx context.Context, params database.GetGroupsV1Params) ([]database.GetGroupsV1Row, error)
	countGroupsV1Func                func(ctx context.Context, params database.CountGroupsV1Params) (int64, error)
	getGroupV1Func                   func(ctx context.Context, id int64) (database.GetGroupV1Row, error)
	updateGroupV1Func                func(ctx context.Context, params database.UpdateGroupV1Params) (database.RootGroup, error)
	getGroupMembersV1Func            func(ctx context.Context, groupID int64) ([]database.GetGroupMembersV1Row, error)
	getGroupMemberCandidatesV1Func   func(ctx context.Context, params database.GetGroupMemberCandidatesV1Params) ([]database.RootAthlete, error)
	countGroupMemberCandidatesV1Func func(ctx context.Context, groupID int64, q sql.NullString) (int64, error)
	addGroupMemberV1Func             func(ctx context.Context, params database.AddGroupMemberV1Params) (database.RootGroupMember, error)
	removeGroupMemberV1Func          func(ctx context.Context, params database.RemoveGroupMemberV1Params) error
	createGroupScheduleRuleV1Func    func(ctx context.Context, params database.CreateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error)
	getGroupScheduleRulesV1Func      func(ctx context.Context, groupID int64) ([]database.RootGroupScheduleRule, error)
	updateGroupScheduleRuleV1Func    func(ctx context.Context, params database.UpdateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error)
	deleteGroupScheduleRuleV1Func    func(ctx context.Context, params database.DeleteGroupScheduleRuleV1Params) error
	getGroupAttendanceV1Func         func(ctx context.Context, params database.GetGroupAttendanceV1Params) ([]database.GetGroupAttendanceV1Row, error)
	upsertGroupAttendanceV1Func      func(ctx context.Context, params database.UpsertGroupAttendanceV1Params) ([]database.UpsertGroupAttendanceV1Row, error)
	getTrainingSessionV1Func         func(ctx context.Context, sessionID int64) (database.GetTrainingSessionV1Row, error)
	listGroupTrainingSessionsV1Func  func(ctx context.Context, params database.ListGroupTrainingSessionsV1Params) ([]database.ListGroupTrainingSessionsV1Row, error)
	cancelTrainingSessionsV1Func     func(ctx context.Context, params database.CancelTrainingSessionsV1Params) error
	restoreTrainingSessionsV1Func    func(ctx context.Context, params database.RestoreTrainingSessionsV1Params) error
}

func (m *mockGroupRepository) CreateGroupV1(ctx context.Context, params database.CreateGroupV1Params) (database.RootGroup, error) {
	return m.createGroupV1Func(ctx, params)
}

func (m *mockGroupRepository) GetGroupsV1(ctx context.Context, params database.GetGroupsV1Params) ([]database.GetGroupsV1Row, error) {
	return m.getGroupsV1Func(ctx, params)
}

func (m *mockGroupRepository) CountGroupsV1(ctx context.Context, params database.CountGroupsV1Params) (int64, error) {
	return m.countGroupsV1Func(ctx, params)
}

func (m *mockGroupRepository) GetGroupV1(ctx context.Context, id int64) (database.GetGroupV1Row, error) {
	return m.getGroupV1Func(ctx, id)
}

func (m *mockGroupRepository) UpdateGroupV1(ctx context.Context, params database.UpdateGroupV1Params) (database.RootGroup, error) {
	return m.updateGroupV1Func(ctx, params)
}

func (m *mockGroupRepository) GetGroupMembersV1(ctx context.Context, groupID int64) ([]database.GetGroupMembersV1Row, error) {
	return m.getGroupMembersV1Func(ctx, groupID)
}

func (m *mockGroupRepository) GetGroupMemberCandidatesV1(ctx context.Context, params database.GetGroupMemberCandidatesV1Params) ([]database.RootAthlete, error) {
	if m.getGroupMemberCandidatesV1Func == nil {
		return nil, nil
	}
	return m.getGroupMemberCandidatesV1Func(ctx, params)
}

func (m *mockGroupRepository) CountGroupMemberCandidatesV1(ctx context.Context, groupID int64, q sql.NullString) (int64, error) {
	if m.countGroupMemberCandidatesV1Func == nil {
		return 0, nil
	}
	return m.countGroupMemberCandidatesV1Func(ctx, groupID, q)
}

func (m *mockGroupRepository) AddGroupMemberV1(ctx context.Context, params database.AddGroupMemberV1Params) (database.RootGroupMember, error) {
	return m.addGroupMemberV1Func(ctx, params)
}

func (m *mockGroupRepository) RemoveGroupMemberV1(ctx context.Context, params database.RemoveGroupMemberV1Params) error {
	return m.removeGroupMemberV1Func(ctx, params)
}

func (m *mockGroupRepository) CreateGroupScheduleRuleV1(ctx context.Context, params database.CreateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error) {
	return m.createGroupScheduleRuleV1Func(ctx, params)
}

func (m *mockGroupRepository) GetGroupScheduleRulesV1(ctx context.Context, groupID int64) ([]database.RootGroupScheduleRule, error) {
	return m.getGroupScheduleRulesV1Func(ctx, groupID)
}

func (m *mockGroupRepository) UpdateGroupScheduleRuleV1(ctx context.Context, params database.UpdateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error) {
	return m.updateGroupScheduleRuleV1Func(ctx, params)
}

func (m *mockGroupRepository) DeleteGroupScheduleRuleV1(ctx context.Context, params database.DeleteGroupScheduleRuleV1Params) error {
	return m.deleteGroupScheduleRuleV1Func(ctx, params)
}

func (m *mockGroupRepository) GetGroupAttendanceV1(ctx context.Context, params database.GetGroupAttendanceV1Params) ([]database.GetGroupAttendanceV1Row, error) {
	if m.getGroupAttendanceV1Func == nil {
		return nil, nil
	}
	return m.getGroupAttendanceV1Func(ctx, params)
}

func (m *mockGroupRepository) UpsertGroupAttendanceV1(ctx context.Context, params database.UpsertGroupAttendanceV1Params) ([]database.UpsertGroupAttendanceV1Row, error) {
	if m.upsertGroupAttendanceV1Func == nil {
		return nil, nil
	}
	return m.upsertGroupAttendanceV1Func(ctx, params)
}

func (m *mockGroupRepository) GetTrainingSessionV1(ctx context.Context, sessionID int64) (database.GetTrainingSessionV1Row, error) {
	if m.getTrainingSessionV1Func == nil {
		return database.GetTrainingSessionV1Row{}, nil
	}
	return m.getTrainingSessionV1Func(ctx, sessionID)
}

func (m *mockGroupRepository) ListGroupTrainingSessionsV1(ctx context.Context, params database.ListGroupTrainingSessionsV1Params) ([]database.ListGroupTrainingSessionsV1Row, error) {
	if m.listGroupTrainingSessionsV1Func == nil {
		return nil, nil
	}
	return m.listGroupTrainingSessionsV1Func(ctx, params)
}

func (m *mockGroupRepository) CancelTrainingSessionsV1(ctx context.Context, params database.CancelTrainingSessionsV1Params) error {
	if m.cancelTrainingSessionsV1Func == nil {
		return nil
	}
	return m.cancelTrainingSessionsV1Func(ctx, params)
}

func (m *mockGroupRepository) RestoreTrainingSessionsV1(ctx context.Context, params database.RestoreTrainingSessionsV1Params) error {
	if m.restoreTrainingSessionsV1Func == nil {
		return nil
	}
	return m.restoreTrainingSessionsV1Func(ctx, params)
}
