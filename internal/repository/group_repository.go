package repository

import (
	"context"
	"database/sql"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
)

type GroupRepository interface {
	CreateGroupV1(ctx context.Context, params database.CreateGroupV1Params) (database.RootGroup, error)
	GetGroupsV1(ctx context.Context, params database.GetGroupsV1Params) ([]database.GetGroupsV1Row, error)
	CountGroupsV1(ctx context.Context, params database.CountGroupsV1Params) (int64, error)
	GetGroupV1(ctx context.Context, id int64) (database.GetGroupV1Row, error)
	UpdateGroupV1(ctx context.Context, params database.UpdateGroupV1Params) (database.RootGroup, error)

	GetGroupMembersV1(ctx context.Context, groupID int64) ([]database.GetGroupMembersV1Row, error)
	GetGroupMemberCandidatesV1(ctx context.Context, params database.GetGroupMemberCandidatesV1Params) ([]database.RootAthlete, error)
	CountGroupMemberCandidatesV1(ctx context.Context, groupID int64, q sql.NullString) (int64, error)
	AddGroupMemberV1(ctx context.Context, params database.AddGroupMemberV1Params) (database.RootGroupMember, error)
	RemoveGroupMemberV1(ctx context.Context, params database.RemoveGroupMemberV1Params) error

	CreateGroupScheduleRuleV1(ctx context.Context, params database.CreateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error)
	GetGroupScheduleRulesV1(ctx context.Context, groupID int64) ([]database.RootGroupScheduleRule, error)
	UpdateGroupScheduleRuleV1(ctx context.Context, params database.UpdateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error)
	DeleteGroupScheduleRuleV1(ctx context.Context, params database.DeleteGroupScheduleRuleV1Params) error

	GetGroupAttendanceV1(ctx context.Context, params database.GetGroupAttendanceV1Params) ([]database.GetGroupAttendanceV1Row, error)
	UpsertGroupAttendanceV1(ctx context.Context, params database.UpsertGroupAttendanceV1Params) ([]database.UpsertGroupAttendanceV1Row, error)
	GetTrainingSessionV1(ctx context.Context, sessionID int64) (database.GetTrainingSessionV1Row, error)

	ListGroupTrainingSessionsV1(ctx context.Context, params database.ListGroupTrainingSessionsV1Params) ([]database.ListGroupTrainingSessionsV1Row, error)
	CancelTrainingSessionsV1(ctx context.Context, params database.CancelTrainingSessionsV1Params) error
	RestoreTrainingSessionsV1(ctx context.Context, params database.RestoreTrainingSessionsV1Params) error
}

type groupRepository struct {
	store database.Store
}

func NewGroupRepository(store database.Store) GroupRepository {
	return &groupRepository{store: store}
}

func (r *groupRepository) CreateGroupV1(ctx context.Context, params database.CreateGroupV1Params) (database.RootGroup, error) {
	return r.store.CreateGroupV1(ctx, params)
}

func (r *groupRepository) GetGroupsV1(ctx context.Context, params database.GetGroupsV1Params) ([]database.GetGroupsV1Row, error) {
	return r.store.GetGroupsV1(ctx, params)
}

func (r *groupRepository) CountGroupsV1(ctx context.Context, params database.CountGroupsV1Params) (int64, error) {
	return r.store.CountGroupsV1(ctx, params)
}

func (r *groupRepository) GetGroupV1(ctx context.Context, id int64) (database.GetGroupV1Row, error) {
	return r.store.GetGroupV1(ctx, id)
}

func (r *groupRepository) UpdateGroupV1(ctx context.Context, params database.UpdateGroupV1Params) (database.RootGroup, error) {
	return r.store.UpdateGroupV1(ctx, params)
}

func (r *groupRepository) GetGroupMembersV1(ctx context.Context, groupID int64) ([]database.GetGroupMembersV1Row, error) {
	return r.store.GetGroupMembersV1(ctx, groupID)
}

func (r *groupRepository) GetGroupMemberCandidatesV1(ctx context.Context, params database.GetGroupMemberCandidatesV1Params) ([]database.RootAthlete, error) {
	return r.store.GetGroupMemberCandidatesV1(ctx, params)
}

func (r *groupRepository) CountGroupMemberCandidatesV1(ctx context.Context, groupID int64, q sql.NullString) (int64, error) {
	return r.store.CountGroupMemberCandidatesV1(ctx, database.CountGroupMemberCandidatesV1Params{
		PGroupID: groupID,
		PQ:       q,
	})
}

func (r *groupRepository) AddGroupMemberV1(ctx context.Context, params database.AddGroupMemberV1Params) (database.RootGroupMember, error) {
	return r.store.AddGroupMemberV1(ctx, params)
}

func (r *groupRepository) RemoveGroupMemberV1(ctx context.Context, params database.RemoveGroupMemberV1Params) error {
	return r.store.RemoveGroupMemberV1(ctx, params)
}

func (r *groupRepository) CreateGroupScheduleRuleV1(ctx context.Context, params database.CreateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error) {
	return r.store.CreateGroupScheduleRuleV1(ctx, params)
}

func (r *groupRepository) GetGroupScheduleRulesV1(ctx context.Context, groupID int64) ([]database.RootGroupScheduleRule, error) {
	return r.store.GetGroupScheduleRulesV1(ctx, groupID)
}

func (r *groupRepository) UpdateGroupScheduleRuleV1(ctx context.Context, params database.UpdateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error) {
	return r.store.UpdateGroupScheduleRuleV1(ctx, params)
}

func (r *groupRepository) DeleteGroupScheduleRuleV1(ctx context.Context, params database.DeleteGroupScheduleRuleV1Params) error {
	return r.store.DeleteGroupScheduleRuleV1(ctx, params)
}

func (r *groupRepository) GetGroupAttendanceV1(ctx context.Context, params database.GetGroupAttendanceV1Params) ([]database.GetGroupAttendanceV1Row, error) {
	return r.store.GetGroupAttendanceV1(ctx, params)
}

func (r *groupRepository) UpsertGroupAttendanceV1(ctx context.Context, params database.UpsertGroupAttendanceV1Params) ([]database.UpsertGroupAttendanceV1Row, error) {
	return r.store.UpsertGroupAttendanceV1(ctx, params)
}

func (r *groupRepository) GetTrainingSessionV1(ctx context.Context, sessionID int64) (database.GetTrainingSessionV1Row, error) {
	return r.store.GetTrainingSessionV1(ctx, sessionID)
}

func (r *groupRepository) ListGroupTrainingSessionsV1(ctx context.Context, params database.ListGroupTrainingSessionsV1Params) ([]database.ListGroupTrainingSessionsV1Row, error) {
	return r.store.ListGroupTrainingSessionsV1(ctx, params)
}

func (r *groupRepository) CancelTrainingSessionsV1(ctx context.Context, params database.CancelTrainingSessionsV1Params) error {
	return r.store.CancelTrainingSessionsV1(ctx, params)
}

func (r *groupRepository) RestoreTrainingSessionsV1(ctx context.Context, params database.RestoreTrainingSessionsV1Params) error {
	return r.store.RestoreTrainingSessionsV1(ctx, params)
}
