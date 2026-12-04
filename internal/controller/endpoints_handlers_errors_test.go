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

func TestSmokeHandlers_ServiceErrors(t *testing.T) {
	admin := testAdminUserService()

	t.Run("coach update 409", func(t *testing.T) {
		m := &mockCoachService{
			updateCoachV1Func: func(ctx context.Context, id int64, request model.PutCoachV1Request) (model.CoachV1Response, error) {
				return model.CoachV1Response{}, service.ErrCoachPhoneConflict
			},
		}
		ctx, rec := testGinAdminContext(http.MethodPut, route.ApiCoachesV1+"/1", tJSONBody(model.PutCoachV1Request{
			LastName: "A", FirstName: "B", BirthDate: coachCtrlBirthDate, Phone: "+79001234567",
			SpecializationIDs: []int64{1}, ActivityStatus: "active",
		}), gin.Params{{Key: "id", Value: "1"}})
		NewCoachController(m, admin).UpdateCoachV1(ctx)
		require.Equal(t, http.StatusConflict, rec.Code)
	})

	t.Run("hall update 409", func(t *testing.T) {
		m := &mockHallService{
			updateHallV1Func: func(ctx context.Context, id int64, request model.PutHallV1Request) (model.HallV1Response, error) {
				return model.HallV1Response{}, service.ErrHallNameConflict
			},
		}
		ctx, rec := testGinAdminContext(http.MethodPut, "/api/halls/v1/1", tJSONBody(model.PutHallV1Request{Name: "Z", ActivityStatus: "active"}), gin.Params{{Key: "id", Value: "1"}})
		NewHallController(m, admin).UpdateHallV1(ctx)
		require.Equal(t, http.StatusConflict, rec.Code)
	})

	t.Run("group members 404 athlete not in group", func(t *testing.T) {
		m := &mockGroupService{
			removeGroupMemberV1Func: func(ctx context.Context, groupID, athleteID int64) error {
				return service.ErrGroupMemberNotFound
			},
		}
		ctx, rec := testGinAdminContext(http.MethodDelete, route.ApiGroupMemberByAthleteV1, nil, gin.Params{{Key: "id", Value: "1"}, {Key: "athlete_id", Value: "2"}})
		NewGroupController(m, &mockPaymentService{}, admin).RemoveGroupMemberV1(ctx)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("group schedule rule 404", func(t *testing.T) {
		m := &mockGroupService{
			deleteGroupScheduleRuleV1Func: func(ctx context.Context, groupID, ruleID int64) error {
				return service.ErrGroupScheduleRuleNotFound
			},
		}
		ctx, rec := testGinAdminContext(http.MethodDelete, "/api/groups/v1/1/schedule-rules/v1/9", nil, gin.Params{{Key: "id", Value: "1"}, {Key: "rule_id", Value: "9"}})
		NewGroupController(m, &mockPaymentService{}, admin).DeleteGroupScheduleRuleV1(ctx)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("group pricing 404", func(t *testing.T) {
		pm := &mockPaymentService{
			getGroupPricingV1Func: func(ctx context.Context, groupID int64) (model.GroupPricingV1Response, error) {
				return model.GroupPricingV1Response{}, service.ErrGroupNotFound
			},
		}
		ctx, rec := testGinAdminContext(http.MethodGet, "/api/groups/v1/1/pricing/v1", nil, gin.Params{{Key: "id", Value: "1"}})
		NewGroupController(&mockGroupService{}, pm, admin).GetGroupPricingV1(ctx)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("specialization update 409", func(t *testing.T) {
		m := &mockSpecializationService{
			updateSpecializationV1Func: func(ctx context.Context, id int64, request model.PutSpecializationV1Request) (model.SpecializationV1Response, error) {
				return model.SpecializationV1Response{}, service.ErrSpecializationNameConflict
			},
		}
		ctx, rec := testGinAdminContext(http.MethodPut, route.ApiSpecializationsV1+"/1", tJSONBody(model.PutSpecializationV1Request{Name: "X", ActivityStatus: "active"}), gin.Params{{Key: "id", Value: "1"}})
		NewSpecializationController(m, admin).UpdateSpecializationV1(ctx)
		require.Equal(t, http.StatusConflict, rec.Code)
	})

	t.Run("athlete billing patch 400 validation", func(t *testing.T) {
		pm := &mockPaymentService{
			patchAthleteBillingProfileFunc: func(ctx context.Context, athleteID int64, request model.PatchAthleteBillingProfileV1Request) (model.AthleteBillingProfileV1Response, error) {
				return model.AthleteBillingProfileV1Response{}, service.ErrPaymentValidation
			},
		}
		ctx, rec := testGinAdminContext(http.MethodPatch, route.ApiAthletesV1+"/1/billing-profile", tJSONBody(model.PatchAthleteBillingProfileV1Request{
			BillingMode: "monthly", TariffOverride: "inherit_group", TrainingAccessWhenInDebt: "deny",
		}), gin.Params{{Key: "id", Value: "1"}})
		NewAthleteController(&mockAthleteService{}, pm, admin).PatchAthleteBillingProfileV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("branch get invalid id", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiBranchesV1+"/0", nil, gin.Params{{Key: "id", Value: "0"}})
		NewBranchController(&mockBranchService{}, admin).GetBranchV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("coach list 400 invalid limit", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiCoachesV1+"?limit=999", nil, nil)
		ctx.Request.URL.RawQuery = "limit=999"
		NewCoachController(&mockCoachService{}, admin).GetCoachesV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})
}
