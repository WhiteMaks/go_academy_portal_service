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

func TestGroupController_ScheduleAndPricing_Forbidden(t *testing.T) {
	user := testForbiddenUserService()
	gc := NewGroupController(&mockGroupService{}, &mockPaymentService{}, user)
	params := gin.Params{{Key: "id", Value: "1"}, {Key: "rule_id", Value: "2"}}

	tests := []struct {
		name string
		run  func(ctx *gin.Context)
	}{
		{"get schedule rules", func(ctx *gin.Context) { gc.GetGroupScheduleRulesV1(ctx) }},
		{"create schedule rule", func(ctx *gin.Context) {
			gc.CreateGroupScheduleRuleV1(ctx)
		}},
		{"update schedule rule", func(ctx *gin.Context) { gc.UpdateGroupScheduleRuleV1(ctx) }},
		{"delete schedule rule", func(ctx *gin.Context) { gc.DeleteGroupScheduleRuleV1(ctx) }},
		{"get pricing", func(ctx *gin.Context) { gc.GetGroupPricingV1(ctx) }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, rec := testGinAdminContext(http.MethodGet, route.ApiGroupsV1, tJSONBody(model.PostGroupScheduleRuleV1Request{
				Recurrence: "daily", StartTime: groupCtrlRuleStart, EndTime: groupCtrlRuleEnd,
			}), params)
			tc.run(ctx)
			require.Equal(t, http.StatusForbidden, rec.Code)
		})
	}
}

func TestGroupController_ScheduleRule_InvalidIDsAndBind(t *testing.T) {
	admin := testAdminUserService()
	gc := NewGroupController(&mockGroupService{}, &mockPaymentService{}, admin)

	t.Run("delete invalid rule id", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodDelete, route.ApiGroupScheduleRuleByIDV1, nil, gin.Params{{Key: "id", Value: "1"}, {Key: "rule_id", Value: "0"}})
		gc.DeleteGroupScheduleRuleV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("update bind error", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodPut, route.ApiGroupScheduleRuleByIDV1, tJSONBody(map[string]any{"recurrence": 1}), gin.Params{{Key: "id", Value: "1"}, {Key: "rule_id", Value: "1"}})
		gc.UpdateGroupScheduleRuleV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("create bind error", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodPost, route.ApiGroupScheduleRulesV1, tJSONBody(map[string]any{"recurrence": 1}), gin.Params{{Key: "id", Value: "1"}})
		gc.CreateGroupScheduleRuleV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("get attendance service error", func(t *testing.T) {
		mock := &mockGroupService{
			getGroupAttendanceV1Func: func(ctx context.Context, groupID int64, query model.GetGroupAttendanceV1Query) (model.GetGroupAttendanceV1Response, error) {
				return model.GetGroupAttendanceV1Response{}, context.Canceled
			},
		}
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiGroupAttendanceV1, nil, gin.Params{{Key: "id", Value: "1"}})
		ctx.Request.URL.RawQuery = "session_id=5"
		NewGroupController(mock, &mockPaymentService{}, admin).GetGroupAttendanceV1(ctx)
		require.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("remove member service error", func(t *testing.T) {
		mock := &mockGroupService{
			removeGroupMemberV1Func: func(ctx context.Context, groupID, athleteID int64) error {
				return service.ErrGroupValidation
			},
		}
		ctx, rec := testGinAdminContext(http.MethodDelete, route.ApiGroupMemberByAthleteV1, nil, gin.Params{{Key: "id", Value: "1"}, {Key: "athlete_id", Value: "3"}})
		NewGroupController(mock, &mockPaymentService{}, admin).RemoveGroupMemberV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})
}
