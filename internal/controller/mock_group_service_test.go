package controller

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
)

type mockGroupService struct {
	createGroupV1Func                  func(ctx context.Context, request model.PostGroupV1Request) (model.GroupV1Response, error)
	getGroupsV1Func                    func(ctx context.Context, query model.GetGroupsV1Query) (model.GetGroupsV1Response, error)
	getGroupV1Func                     func(ctx context.Context, id int64) (model.GroupV1Response, error)
	updateGroupV1Func                  func(ctx context.Context, id int64, request model.PutGroupV1Request) (model.GroupV1Response, error)
	getGroupMembersV1Func              func(ctx context.Context, groupID int64) (model.GetGroupMembersV1Response, error)
	getGroupMemberCandidatesV1Func     func(ctx context.Context, groupID int64, query model.GetGroupMemberCandidatesV1Query) (model.GetAthletesV1Response, error)
	addGroupMemberV1Func               func(ctx context.Context, groupID int64, request model.PostGroupMemberV1Request) error
	removeGroupMemberV1Func            func(ctx context.Context, groupID, athleteID int64) error
	createGroupScheduleRuleV1Func      func(ctx context.Context, groupID int64, request model.PostGroupScheduleRuleV1Request) (model.GroupScheduleRuleV1Response, error)
	getGroupScheduleRulesV1Func        func(ctx context.Context, groupID int64) (model.GetGroupScheduleRulesV1Response, error)
	updateGroupScheduleRuleV1Func      func(ctx context.Context, groupID, ruleID int64, request model.PutGroupScheduleRuleV1Request) (model.GroupScheduleRuleV1Response, error)
	deleteGroupScheduleRuleV1Func      func(ctx context.Context, groupID, ruleID int64) error
	getGroupAttendanceV1Func           func(ctx context.Context, groupID int64, query model.GetGroupAttendanceV1Query) (model.GetGroupAttendanceV1Response, error)
	putGroupAttendanceV1Func           func(ctx context.Context, groupID int64, request model.PutGroupAttendanceV1Request) (model.GetGroupAttendanceV1Response, error)
	getGroupTrainingSessionsV1Func     func(ctx context.Context, groupID int64, query model.GetGroupTrainingSessionsV1Query) (model.GetGroupTrainingSessionsV1Response, error)
	cancelGroupTrainingSessionsV1Func  func(ctx context.Context, groupID int64, request model.PostGroupTrainingSessionsCancelV1Request) error
	restoreGroupTrainingSessionsV1Func func(ctx context.Context, groupID int64, request model.PostGroupTrainingSessionsRestoreV1Request) error
}

func (m *mockGroupService) CreateGroupV1(ctx context.Context, request model.PostGroupV1Request) (model.GroupV1Response, error) {
	if m.createGroupV1Func == nil {
		return model.GroupV1Response{}, nil
	}
	return m.createGroupV1Func(ctx, request)
}

func (m *mockGroupService) GetGroupsV1(ctx context.Context, query model.GetGroupsV1Query) (model.GetGroupsV1Response, error) {
	if m.getGroupsV1Func == nil {
		return model.GetGroupsV1Response{}, nil
	}
	return m.getGroupsV1Func(ctx, query)
}

func (m *mockGroupService) GetGroupV1(ctx context.Context, id int64) (model.GroupV1Response, error) {
	if m.getGroupV1Func == nil {
		return model.GroupV1Response{}, nil
	}
	return m.getGroupV1Func(ctx, id)
}

func (m *mockGroupService) UpdateGroupV1(ctx context.Context, id int64, request model.PutGroupV1Request) (model.GroupV1Response, error) {
	if m.updateGroupV1Func == nil {
		return model.GroupV1Response{}, nil
	}
	return m.updateGroupV1Func(ctx, id, request)
}

func (m *mockGroupService) GetGroupMembersV1(ctx context.Context, groupID int64) (model.GetGroupMembersV1Response, error) {
	if m.getGroupMembersV1Func == nil {
		return model.GetGroupMembersV1Response{}, nil
	}
	return m.getGroupMembersV1Func(ctx, groupID)
}

func (m *mockGroupService) GetGroupMemberCandidatesV1(ctx context.Context, groupID int64, query model.GetGroupMemberCandidatesV1Query) (model.GetAthletesV1Response, error) {
	if m.getGroupMemberCandidatesV1Func == nil {
		return model.GetAthletesV1Response{}, nil
	}
	return m.getGroupMemberCandidatesV1Func(ctx, groupID, query)
}

func (m *mockGroupService) AddGroupMemberV1(ctx context.Context, groupID int64, request model.PostGroupMemberV1Request) error {
	if m.addGroupMemberV1Func == nil {
		return nil
	}
	return m.addGroupMemberV1Func(ctx, groupID, request)
}

func (m *mockGroupService) RemoveGroupMemberV1(ctx context.Context, groupID, athleteID int64) error {
	if m.removeGroupMemberV1Func == nil {
		return nil
	}
	return m.removeGroupMemberV1Func(ctx, groupID, athleteID)
}

func (m *mockGroupService) CreateGroupScheduleRuleV1(ctx context.Context, groupID int64, request model.PostGroupScheduleRuleV1Request) (model.GroupScheduleRuleV1Response, error) {
	if m.createGroupScheduleRuleV1Func == nil {
		return model.GroupScheduleRuleV1Response{}, nil
	}
	return m.createGroupScheduleRuleV1Func(ctx, groupID, request)
}

func (m *mockGroupService) GetGroupScheduleRulesV1(ctx context.Context, groupID int64) (model.GetGroupScheduleRulesV1Response, error) {
	if m.getGroupScheduleRulesV1Func == nil {
		return model.GetGroupScheduleRulesV1Response{}, nil
	}
	return m.getGroupScheduleRulesV1Func(ctx, groupID)
}

func (m *mockGroupService) UpdateGroupScheduleRuleV1(ctx context.Context, groupID, ruleID int64, request model.PutGroupScheduleRuleV1Request) (model.GroupScheduleRuleV1Response, error) {
	if m.updateGroupScheduleRuleV1Func == nil {
		return model.GroupScheduleRuleV1Response{}, nil
	}
	return m.updateGroupScheduleRuleV1Func(ctx, groupID, ruleID, request)
}

func (m *mockGroupService) DeleteGroupScheduleRuleV1(ctx context.Context, groupID, ruleID int64) error {
	if m.deleteGroupScheduleRuleV1Func == nil {
		return nil
	}
	return m.deleteGroupScheduleRuleV1Func(ctx, groupID, ruleID)
}

func (m *mockGroupService) GetGroupAttendanceV1(ctx context.Context, groupID int64, query model.GetGroupAttendanceV1Query) (model.GetGroupAttendanceV1Response, error) {
	if m.getGroupAttendanceV1Func == nil {
		return model.GetGroupAttendanceV1Response{}, nil
	}
	return m.getGroupAttendanceV1Func(ctx, groupID, query)
}

func (m *mockGroupService) PutGroupAttendanceV1(ctx context.Context, groupID int64, request model.PutGroupAttendanceV1Request) (model.GetGroupAttendanceV1Response, error) {
	if m.putGroupAttendanceV1Func == nil {
		return model.GetGroupAttendanceV1Response{}, nil
	}
	return m.putGroupAttendanceV1Func(ctx, groupID, request)
}

func (m *mockGroupService) GetGroupTrainingSessionsV1(ctx context.Context, groupID int64, query model.GetGroupTrainingSessionsV1Query) (model.GetGroupTrainingSessionsV1Response, error) {
	if m.getGroupTrainingSessionsV1Func == nil {
		return model.GetGroupTrainingSessionsV1Response{}, nil
	}
	return m.getGroupTrainingSessionsV1Func(ctx, groupID, query)
}

func (m *mockGroupService) CancelGroupTrainingSessionsV1(ctx context.Context, groupID int64, request model.PostGroupTrainingSessionsCancelV1Request) error {
	if m.cancelGroupTrainingSessionsV1Func == nil {
		return nil
	}
	return m.cancelGroupTrainingSessionsV1Func(ctx, groupID, request)
}

func (m *mockGroupService) RestoreGroupTrainingSessionsV1(ctx context.Context, groupID int64, request model.PostGroupTrainingSessionsRestoreV1Request) error {
	if m.restoreGroupTrainingSessionsV1Func == nil {
		return nil
	}
	return m.restoreGroupTrainingSessionsV1Func(ctx, groupID, request)
}
