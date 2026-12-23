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

func TestGroupController_PricingAndSchedule_Edges(t *testing.T) {
	admin := testAdminUserService()

	t.Run("put pricing invalid group id", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodPut, "/api/groups/v1/x/pricing/v1", tJSONBody(model.PutGroupPricingV1Request{}), gin.Params{{Key: "id", Value: "x"}})
		NewGroupController(&mockGroupService{}, &mockPaymentService{}, admin).PutGroupPricingV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("put pricing bind error", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodPut, "/api/groups/v1/1/pricing/v1", tJSONBody(map[string]any{"monthly_default_cents": "nope"}), gin.Params{{Key: "id", Value: "1"}})
		NewGroupController(&mockGroupService{}, &mockPaymentService{}, admin).PutGroupPricingV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("put pricing service error", func(t *testing.T) {
		pm := &mockPaymentService{
			putGroupPricingV1Func: func(ctx context.Context, groupID int64, request model.PutGroupPricingV1Request) (model.GroupPricingV1Response, error) {
				return model.GroupPricingV1Response{}, service.ErrGroupNotFound
			},
		}
		familyDiscount := int64(100_000)
		body := model.PutGroupPricingV1Request{
			MonthlyDefaultCents: 100, SessionDefaultCents: 50, SessionsPerMonth: 12,
			FamilyDiscountCents: &familyDiscount,
		}
		ctx, rec := testGinAdminContext(http.MethodPut, "/api/groups/v1/1/pricing/v1", tJSONBody(body), gin.Params{{Key: "id", Value: "1"}})
		NewGroupController(&mockGroupService{}, pm, admin).PutGroupPricingV1(ctx)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("create schedule rule success", func(t *testing.T) {
		gm := &mockGroupService{
			createGroupScheduleRuleV1Func: func(ctx context.Context, groupID int64, request model.PostGroupScheduleRuleV1Request) (model.GroupScheduleRuleV1Response, error) {
				return model.GroupScheduleRuleV1Response{ID: 9, GroupID: groupID}, nil
			},
		}
		body := model.PostGroupScheduleRuleV1Request{
			Recurrence: "weekly", DaysOfWeek: []int{1}, StartTime: groupCtrlRuleStart, EndTime: groupCtrlRuleEnd,
		}
		ctx, rec := testGinAdminContext(http.MethodPost, "/api/groups/v1/3/schedule-rules/v1", tJSONBody(body), gin.Params{{Key: "id", Value: "3"}})
		NewGroupController(gm, &mockPaymentService{}, admin).CreateGroupScheduleRuleV1(ctx)
		require.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("delete schedule rule success", func(t *testing.T) {
		gm := &mockGroupService{
			deleteGroupScheduleRuleV1Func: func(ctx context.Context, groupID, ruleID int64) error {
				return nil
			},
		}
		ctx, rec := testGinAdminContext(http.MethodDelete, "/api/groups/v1/1/schedule-rules/v1/2", nil, gin.Params{{Key: "id", Value: "1"}, {Key: "rule_id", Value: "2"}})
		NewGroupController(gm, &mockPaymentService{}, admin).DeleteGroupScheduleRuleV1(ctx)
		require.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("put attendance success", func(t *testing.T) {
		gm := &mockGroupService{
			putGroupAttendanceV1Func: func(ctx context.Context, groupID int64, request model.PutGroupAttendanceV1Request) (model.GetGroupAttendanceV1Response, error) {
				return model.GetGroupAttendanceV1Response{GroupID: groupID}, nil
			},
		}
		body := model.PutGroupAttendanceV1Request{SessionID: 10, Marks: []model.AttendanceMarkV1{}}
		ctx, rec := testGinAdminContext(http.MethodPut, route.ApiGroupAttendanceV1, tJSONBody(body), gin.Params{{Key: "id", Value: "1"}})
		NewGroupController(gm, &mockPaymentService{}, admin).PutGroupAttendanceV1(ctx)
		require.Equal(t, http.StatusOK, rec.Code)
	})
}
