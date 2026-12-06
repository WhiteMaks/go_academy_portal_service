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

func TestGroupController_ScheduleRule_IDValidation(t *testing.T) {
	admin := testAdminUserService()
	body := model.PostGroupScheduleRuleV1Request{
		Recurrence: "weekly", DaysOfWeek: []int{1}, StartTime: groupCtrlRuleStart, EndTime: groupCtrlRuleEnd,
	}

	t.Run("create invalid group id", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodPost, "/api/groups/v1/x/schedule-rules/v1", tJSONBody(body), gin.Params{{Key: "id", Value: "x"}})
		NewGroupController(&mockGroupService{}, &mockPaymentService{}, admin).CreateGroupScheduleRuleV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("update invalid rule id", func(t *testing.T) {
		put := model.PutGroupScheduleRuleV1Request{
			Recurrence: "weekly", DaysOfWeek: []int{1}, StartTime: groupCtrlRuleStart, EndTime: groupCtrlRuleEnd,
		}
		ctx, rec := testGinAdminContext(http.MethodPut, "/api/groups/v1/1/schedule-rules/v1/y", tJSONBody(put), gin.Params{{Key: "id", Value: "1"}, {Key: "rule_id", Value: "y"}})
		NewGroupController(&mockGroupService{}, &mockPaymentService{}, admin).UpdateGroupScheduleRuleV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("update service 404", func(t *testing.T) {
		mock := &mockGroupService{
			updateGroupScheduleRuleV1Func: func(ctx context.Context, groupID, ruleID int64, request model.PutGroupScheduleRuleV1Request) (model.GroupScheduleRuleV1Response, error) {
				return model.GroupScheduleRuleV1Response{}, service.ErrGroupScheduleRuleNotFound
			},
		}
		put := model.PutGroupScheduleRuleV1Request{
			Recurrence: "weekly", DaysOfWeek: []int{1}, StartTime: groupCtrlRuleStart, EndTime: groupCtrlRuleEnd,
		}
		ctx, rec := testGinAdminContext(http.MethodPut, "/api/groups/v1/1/schedule-rules/v1/3", tJSONBody(put), gin.Params{{Key: "id", Value: "1"}, {Key: "rule_id", Value: "3"}})
		NewGroupController(mock, &mockPaymentService{}, admin).UpdateGroupScheduleRuleV1(ctx)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}
