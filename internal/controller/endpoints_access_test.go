package controller

import (
	"context"
	"net/http"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/route"
	"github.com/WhiteMaks/go_academy_portal_service/internal/service"
	"github.com/WhiteMaks/go_academy_portal_service/util"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func testForbiddenUserService() *mockUserService {
	return &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return false
		},
	}
}

func TestEndpoints_Forbidden_403(t *testing.T) {
	user := testForbiddenUserService()

	tests := []struct {
		name string
		run  func(ctx *gin.Context)
	}{
		{
			name: "coach list",
			run: func(ctx *gin.Context) {
				NewCoachController(&mockCoachService{}, user).GetCoachesV1(ctx)
			},
		},
		{
			name: "branch list",
			run: func(ctx *gin.Context) {
				NewBranchController(&mockBranchService{}, user).GetBranchesV1(ctx)
			},
		},
		{
			name: "hall list",
			run: func(ctx *gin.Context) {
				NewHallController(&mockHallService{}, user).GetBranchHallsV1(ctx)
			},
		},
		{
			name: "group list",
			run: func(ctx *gin.Context) {
				NewGroupController(&mockGroupService{}, &mockPaymentService{}, user).GetGroupsV1(ctx)
			},
		},
		{
			name: "specialization list",
			run: func(ctx *gin.Context) {
				NewSpecializationController(&mockSpecializationService{}, user).GetSpecializationsV1(ctx)
			},
		},
		{
			name: "schedule filter options",
			run: func(ctx *gin.Context) {
				NewScheduleController(&mockScheduleService{}, user).GetScheduleFilterOptionsV1(ctx)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, rec := testGinAdminContext(http.MethodGet, "/", nil, gin.Params{{Key: "branch_id", Value: "1"}, {Key: "id", Value: "1"}})
			tc.run(ctx)
			require.Equal(t, http.StatusForbidden, rec.Code)
		})
	}
}

func TestAthleteController_GetAthleteBillingProfileV1_403(t *testing.T) {
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiAthletesV1+"/1/billing-profile", nil, gin.Params{{Key: "id", Value: "1"}})
	NewAthleteController(&mockAthleteService{}, &mockPaymentService{}, testForbiddenUserService()).GetAthleteBillingProfileV1(ctx)
	require.Equal(t, http.StatusForbidden, rec.Code)
}

func TestCoachController_GetCoachV1_404(t *testing.T) {
	coachMock := &mockCoachService{
		getCoachV1Func: func(ctx context.Context, id int64) (model.CoachV1Response, error) {
			return model.CoachV1Response{}, service.ErrCoachNotFound
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiCoachesV1+"/9", nil, gin.Params{{Key: "id", Value: "9"}})
	NewCoachController(coachMock, testAdminUserService()).GetCoachV1(ctx)
	require.Equal(t, http.StatusNotFound, rec.Code)
}
