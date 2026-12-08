package controller

import (
	"context"
	"net/http"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/route"
	"github.com/WhiteMaks/go_academy_portal_service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGroupController_ListCreateUpdate_Edges(t *testing.T) {
	admin := testAdminUserService()
	gc := NewGroupController(&mockGroupService{}, &mockPaymentService{}, admin)

	t.Run("list bind error", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiGroupsV1, nil, nil)
		ctx.Request.URL.RawQuery = "activity_status=unknown"
		gc.GetGroupsV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("create bind error", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodPost, route.ApiGroupsV1, tJSONBody(map[string]any{"name": 1}), nil)
		gc.CreateGroupV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("update invalid id", func(t *testing.T) {
		body := model.PutGroupV1Request{Name: "G", CoachIDs: []int64{1}, SpecializationID: 1, ActivityStatus: "active"}
		ctx, rec := testGinAdminContext(http.MethodPut, route.ApiGroupByIDV1, tJSONBody(body), gin.Params{{Key: "id", Value: "x"}})
		gc.UpdateGroupV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("update bind error", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodPut, route.ApiGroupByIDV1, tJSONBody(map[string]any{"name": 1}), gin.Params{{Key: "id", Value: "1"}})
		gc.UpdateGroupV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestGroupController_AttendanceAndPricing_Edges(t *testing.T) {
	admin := testAdminUserService()

	t.Run("get attendance missing session", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiGroupAttendanceV1, nil, gin.Params{{Key: "id", Value: "1"}})
		ctx.Request.URL.RawQuery = "session_id=0"
		NewGroupController(&mockGroupService{}, &mockPaymentService{}, admin).GetGroupAttendanceV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("get attendance bind error", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiGroupAttendanceV1, nil, gin.Params{{Key: "id", Value: "1"}})
		ctx.Request.URL.RawQuery = "session_id=bad"
		NewGroupController(&mockGroupService{}, &mockPaymentService{}, admin).GetGroupAttendanceV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("put attendance invalid group id", func(t *testing.T) {
		body := model.PutGroupAttendanceV1Request{SessionID: 1, Marks: []model.AttendanceMarkV1{}}
		ctx, rec := testGinAdminContext(http.MethodPut, route.ApiGroupAttendanceV1, tJSONBody(body), gin.Params{{Key: "id", Value: "0"}})
		NewGroupController(&mockGroupService{}, &mockPaymentService{}, admin).PutGroupAttendanceV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("put attendance service error", func(t *testing.T) {
		mock := &mockGroupService{
			putGroupAttendanceV1Func: func(ctx context.Context, groupID int64, request model.PutGroupAttendanceV1Request) (model.GetGroupAttendanceV1Response, error) {
				return model.GetGroupAttendanceV1Response{}, context.Canceled
			},
		}
		body := model.PutGroupAttendanceV1Request{SessionID: 10, Marks: []model.AttendanceMarkV1{{AthleteID: 1, Status: "present"}}}
		ctx, rec := testGinAdminContext(http.MethodPut, route.ApiGroupAttendanceV1, tJSONBody(body), gin.Params{{Key: "id", Value: "1"}})
		NewGroupController(mock, &mockPaymentService{}, admin).PutGroupAttendanceV1(ctx)
		require.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("pricing success", func(t *testing.T) {
		pm := &mockPaymentService{
			getGroupPricingV1Func: func(ctx context.Context, groupID int64) (model.GroupPricingV1Response, error) {
				return model.GroupPricingV1Response{GroupID: groupID}, nil
			},
		}
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiGroupPricingV1, nil, gin.Params{{Key: "id", Value: "4"}})
		NewGroupController(&mockGroupService{}, pm, admin).GetGroupPricingV1(ctx)
		require.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("delete schedule rule success", func(t *testing.T) {
		mock := &mockGroupService{
			deleteGroupScheduleRuleV1Func: func(ctx context.Context, groupID, ruleID int64) error {
				return nil
			},
		}
		ctx, rec := testGinAdminContext(http.MethodDelete, route.ApiGroupScheduleRuleByIDV1, nil, gin.Params{{Key: "id", Value: "1"}, {Key: "rule_id", Value: "2"}})
		NewGroupController(mock, &mockPaymentService{}, admin).DeleteGroupScheduleRuleV1(ctx)
		require.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("add member success", func(t *testing.T) {
		mock := &mockGroupService{
			addGroupMemberV1Func: func(ctx context.Context, groupID int64, request model.PostGroupMemberV1Request) error {
				return nil
			},
		}
		ctx, rec := testGinAdminContext(http.MethodPost, route.ApiGroupMembersV1, tJSONBody(model.PostGroupMemberV1Request{AthleteID: 3}), gin.Params{{Key: "id", Value: "1"}})
		NewGroupController(mock, &mockPaymentService{}, admin).AddGroupMemberV1(ctx)
		require.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("members service error", func(t *testing.T) {
		mock := &mockGroupService{
			getGroupMembersV1Func: func(ctx context.Context, groupID int64) (model.GetGroupMembersV1Response, error) {
				return model.GetGroupMembersV1Response{}, service.ErrGroupNotFound
			},
		}
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiGroupMembersV1, nil, gin.Params{{Key: "id", Value: "1"}})
		NewGroupController(mock, &mockPaymentService{}, admin).GetGroupMembersV1(ctx)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}
