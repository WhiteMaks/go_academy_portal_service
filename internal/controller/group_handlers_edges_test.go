package controller

import (
	"context"
	"net/http"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGroupController_InvalidIDs(t *testing.T) {
	admin := testAdminUserService()
	gc := NewGroupController(&mockGroupService{}, &mockPaymentService{}, admin)

	t.Run("members invalid group", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodGet, "/api/groups/v1/x/members/v1", nil, gin.Params{{Key: "id", Value: "x"}})
		gc.GetGroupMembersV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("candidates invalid group", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodGet, "/api/groups/v1/x/members/candidates/v1", nil, gin.Params{{Key: "id", Value: "x"}})
		gc.GetGroupMemberCandidatesV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("candidates invalid limit query", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodGet, "/api/groups/v1/1/members/candidates/v1?limit=-1", nil, gin.Params{{Key: "id", Value: "1"}})
		gc.GetGroupMemberCandidatesV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("add member invalid body", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodPost, "/api/groups/v1/1/members/v1", tJSONBody(map[string]any{}), gin.Params{{Key: "id", Value: "1"}})
		gc.AddGroupMemberV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("remove member invalid athlete", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodDelete, "/api/groups/v1/1/members/v1/x", nil, gin.Params{{Key: "id", Value: "1"}, {Key: "athlete_id", Value: "x"}})
		gc.RemoveGroupMemberV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestGroupController_MembersAndRules_ServicePaths(t *testing.T) {
	admin := testAdminUserService()
	mock := &mockGroupService{
		getGroupMembersV1Func: func(ctx context.Context, groupID int64) (model.GetGroupMembersV1Response, error) {
			return model.GetGroupMembersV1Response{Members: []model.GroupMemberV1Response{{AthleteID: 1}}}, nil
		},
		getGroupScheduleRulesV1Func: func(ctx context.Context, groupID int64) (model.GetGroupScheduleRulesV1Response, error) {
			return model.GetGroupScheduleRulesV1Response{}, service.ErrGroupNotFound
		},
		updateGroupScheduleRuleV1Func: func(ctx context.Context, groupID, ruleID int64, request model.PutGroupScheduleRuleV1Request) (model.GroupScheduleRuleV1Response, error) {
			return model.GroupScheduleRuleV1Response{}, service.ErrGroupScheduleRuleValidation
		},
	}
	gc := NewGroupController(mock, &mockPaymentService{}, admin)

	ctx, rec := testGinAdminContext(http.MethodGet, "/api/groups/v1/2/members/v1", nil, gin.Params{{Key: "id", Value: "2"}})
	gc.GetGroupMembersV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)

	ctx, rec = testGinAdminContext(http.MethodGet, "/api/groups/v1/2/schedule-rules/v1", nil, gin.Params{{Key: "id", Value: "2"}})
	gc.GetGroupScheduleRulesV1(ctx)
	require.Equal(t, http.StatusNotFound, rec.Code)

	ctx, rec = testGinAdminContext(http.MethodPut, "/api/groups/v1/2/schedule-rules/v1/1", tJSONBody(model.PutGroupScheduleRuleV1Request{
		Recurrence: "weekly", DaysOfWeek: []int{1}, StartTime: groupCtrlRuleStart, EndTime: groupCtrlRuleEnd,
	}), gin.Params{{Key: "id", Value: "2"}, {Key: "rule_id", Value: "1"}})
	gc.UpdateGroupScheduleRuleV1(ctx)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}
