package controller

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/route"
	"github.com/WhiteMaks/go_academy_portal_service/util"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// Smoke-тесты HTTP-ручек, у которых не было отдельного happy-path в controller_*_test.go.

func TestAthleteController_GetAthleteBillingProfileV1_200(t *testing.T) {
	paymentMock := &mockPaymentService{
		getAthleteBillingProfileFunc: func(ctx context.Context, athleteID int64) (model.AthleteBillingProfileV1Response, error) {
			require.Equal(t, int64(7), athleteID)
			return model.AthleteBillingProfileV1Response{AthleteID: athleteID, BillingMode: "monthly"}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, "/api/athletes/v1/7/billing-profile", nil, gin.Params{{Key: "id", Value: "7"}})
	NewAthleteController(&mockAthleteService{}, paymentMock, testAdminUserService()).GetAthleteBillingProfileV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestAthleteController_PatchAthleteBillingProfileV1_200(t *testing.T) {
	paymentMock := &mockPaymentService{
		patchAthleteBillingProfileFunc: func(ctx context.Context, athleteID int64, request model.PatchAthleteBillingProfileV1Request) (model.AthleteBillingProfileV1Response, error) {
			require.Equal(t, "monthly", request.BillingMode)
			require.True(t, request.RoundTariffToHundreds)
			return model.AthleteBillingProfileV1Response{AthleteID: athleteID, RoundTariffToHundreds: true}, nil
		},
	}
	body := model.PatchAthleteBillingProfileV1Request{
		BillingMode:              "monthly",
		TariffOverride:           "inherit_group",
		TrainingAccessWhenInDebt: "allow",
		RoundTariffToHundreds:    true,
	}
	ctx, rec := testGinAdminContext(http.MethodPatch, "/api/athletes/v1/7/billing-profile", tPreparePatchRequest("/api/athletes/v1/7/billing-profile", body).Body, gin.Params{{Key: "id", Value: "7"}})
	NewAthleteController(&mockAthleteService{}, paymentMock, testAdminUserService()).PatchAthleteBillingProfileV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestAthleteController_GetAthleteFamilyContextV1_200(t *testing.T) {
	paymentMock := &mockPaymentService{
		getAthleteFamilyContextV1Func: func(ctx context.Context, athleteID int64, months int32) (model.AthleteFamilyContextV1Response, error) {
			require.Equal(t, int64(7), athleteID)
			require.Equal(t, int32(1), months)
			return model.AthleteFamilyContextV1Response{MemberCount: 2, FamilyTariffActive: true, MonthlyPreviewCents: 900_000}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, "/api/athletes/v1/7/family-context", nil, gin.Params{{Key: "id", Value: "7"}})
	NewAthleteController(&mockAthleteService{}, paymentMock, testAdminUserService()).GetAthleteFamilyContextV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestAthleteController_GetAthleteBillingV1_200(t *testing.T) {
	paymentMock := &mockPaymentService{
		getAthleteBillingV1Func: func(ctx context.Context, athleteID int64, query model.GetAthleteBillingV1Query) (model.GetAthleteBillingV1Response, error) {
			return model.GetAthleteBillingV1Response{AthleteID: athleteID}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, "/api/athletes/v1/4/billing", nil, gin.Params{{Key: "id", Value: "4"}})
	NewAthleteController(&mockAthleteService{}, paymentMock, testAdminUserService()).GetAthleteBillingV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestCoachController_GetCoachesV1_200(t *testing.T) {
	coachMock := &mockCoachService{
		getCoachesV1Func: func(ctx context.Context, query model.GetCoachesV1Query) (model.GetCoachesV1Response, error) {
			return model.GetCoachesV1Response{Coaches: []model.CoachV1Response{}, Total: 0}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiCoachesV1, nil, nil)
	NewCoachController(coachMock, testAdminUserService()).GetCoachesV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestCoachController_GetCoachV1_200(t *testing.T) {
	coachMock := &mockCoachService{
		getCoachV1Func: func(ctx context.Context, id int64) (model.CoachV1Response, error) {
			return model.CoachV1Response{ID: id, LastName: "A", FirstName: "B", ActivityStatus: "active"}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiCoachesV1+"/2", nil, gin.Params{{Key: "id", Value: "2"}})
	NewCoachController(coachMock, testAdminUserService()).GetCoachV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestCoachController_UpdateCoachV1_200(t *testing.T) {
	coachMock := &mockCoachService{
		updateCoachV1Func: func(ctx context.Context, id int64, request model.PutCoachV1Request) (model.CoachV1Response, error) {
			return model.CoachV1Response{ID: id, LastName: request.LastName, FirstName: request.FirstName, ActivityStatus: request.ActivityStatus}, nil
		},
	}
	req := model.PutCoachV1Request{
		LastName:          "Ivanov",
		FirstName:         "Ivan",
		BirthDate:         coachCtrlBirthDate,
		Phone:             "+79001234567",
		SpecializationIDs: []int64{1},
		ActivityStatus:    "active",
	}
	ctx, rec := testGinAdminContext(http.MethodPut, route.ApiCoachesV1+"/2", tJSONBody(req), gin.Params{{Key: "id", Value: "2"}})
	NewCoachController(coachMock, testAdminUserService()).UpdateCoachV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestBranchController_GetBranchesV1_200(t *testing.T) {
	branchMock := &mockBranchService{
		getBranchesV1Func: func(ctx context.Context, query model.GetBranchesV1Query) (model.GetBranchesV1Response, error) {
			return model.GetBranchesV1Response{}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiBranchesV1, nil, nil)
	NewBranchController(branchMock, testAdminUserService()).GetBranchesV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestBranchController_GetBranchV1_200(t *testing.T) {
	branchMock := &mockBranchService{
		getBranchV1Func: func(ctx context.Context, id int64) (model.BranchV1Response, error) {
			return model.BranchV1Response{ID: id, Name: "Центр"}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiBranchesV1+"/1", nil, gin.Params{{Key: "id", Value: "1"}})
	NewBranchController(branchMock, testAdminUserService()).GetBranchV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestBranchController_UpdateBranchV1_200(t *testing.T) {
	branchMock := &mockBranchService{
		updateBranchV1Func: func(ctx context.Context, id int64, request model.PutBranchV1Request) (model.BranchV1Response, error) {
			return model.BranchV1Response{ID: id, Name: request.Name}, nil
		},
	}
	req := model.PutBranchV1Request{Name: "Север", Address: "ул. Ленина, 1", ActivityStatus: "active"}
	ctx, rec := testGinAdminContext(http.MethodPut, route.ApiBranchesV1+"/1", tJSONBody(req), gin.Params{{Key: "id", Value: "1"}})
	NewBranchController(branchMock, testAdminUserService()).UpdateBranchV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestHallController_GetBranchHallsV1_200(t *testing.T) {
	hallMock := &mockHallService{
		getBranchHallsV1Func: func(ctx context.Context, branchID int64, query model.GetBranchHallsV1Query) (model.GetBranchHallsV1Response, error) {
			require.Equal(t, int64(3), branchID)
			return model.GetBranchHallsV1Response{}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, "/api/branches/v1/3/halls/v1", nil, gin.Params{{Key: "id", Value: "3"}})
	NewHallController(hallMock, testAdminUserService()).GetBranchHallsV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestHallController_GetHallV1_200(t *testing.T) {
	hallMock := &mockHallService{
		getHallV1Func: func(ctx context.Context, id int64) (model.HallV1Response, error) {
			return model.HallV1Response{ID: id, Name: "Зал 1"}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, "/api/halls/v1/8", nil, gin.Params{{Key: "id", Value: "8"}})
	NewHallController(hallMock, testAdminUserService()).GetHallV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestHallController_UpdateHallV1_200(t *testing.T) {
	hallMock := &mockHallService{
		updateHallV1Func: func(ctx context.Context, id int64, request model.PutHallV1Request) (model.HallV1Response, error) {
			return model.HallV1Response{ID: id, Name: request.Name}, nil
		},
	}
	req := model.PutHallV1Request{Name: "Зал А", ActivityStatus: "active"}
	ctx, rec := testGinAdminContext(http.MethodPut, "/api/halls/v1/8", tJSONBody(req), gin.Params{{Key: "id", Value: "8"}})
	NewHallController(hallMock, testAdminUserService()).UpdateHallV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestGroupController_GetGroupsV1_200(t *testing.T) {
	groupMock := &mockGroupService{
		getGroupsV1Func: func(ctx context.Context, query model.GetGroupsV1Query) (model.GetGroupsV1Response, error) {
			return model.GetGroupsV1Response{}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiGroupsV1, nil, nil)
	NewGroupController(groupMock, &mockPaymentService{}, testAdminUserService()).GetGroupsV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestGroupController_GetGroupV1_200(t *testing.T) {
	groupMock := &mockGroupService{
		getGroupV1Func: func(ctx context.Context, id int64) (model.GroupV1Response, error) {
			return model.GroupV1Response{ID: id, Name: "G"}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiGroupsV1+"/9", nil, gin.Params{{Key: "id", Value: "9"}})
	NewGroupController(groupMock, &mockPaymentService{}, testAdminUserService()).GetGroupV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestGroupController_UpdateGroupV1_200(t *testing.T) {
	groupMock := &mockGroupService{
		updateGroupV1Func: func(ctx context.Context, id int64, request model.PutGroupV1Request) (model.GroupV1Response, error) {
			return model.GroupV1Response{ID: id, Name: request.Name}, nil
		},
	}
	req := model.PutGroupV1Request{
		Name:             "G2",
		CoachIDs:         []int64{1},
		SpecializationID: 1,
		ActivityStatus:   "active",
	}
	ctx, rec := testGinAdminContext(http.MethodPut, route.ApiGroupsV1+"/9", tJSONBody(req), gin.Params{{Key: "id", Value: "9"}})
	NewGroupController(groupMock, &mockPaymentService{}, testAdminUserService()).UpdateGroupV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestGroupController_GetGroupMemberCandidatesV1_200(t *testing.T) {
	groupMock := &mockGroupService{
		getGroupMemberCandidatesV1Func: func(ctx context.Context, groupID int64, query model.GetGroupMemberCandidatesV1Query) (model.GetAthletesV1Response, error) {
			require.Equal(t, int64(5), groupID)
			return model.GetAthletesV1Response{
				Athletes: []model.AthleteV1Response{},
				Total:    0,
				Limit:    model.GroupMemberCandidatesRecentDefaultLimit,
				Offset:   0,
			}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiGroupMemberCandidatesV1, nil, gin.Params{{Key: "id", Value: "5"}})
	NewGroupController(groupMock, &mockPaymentService{}, testAdminUserService()).GetGroupMemberCandidatesV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestGroupController_GetGroupMembersV1_200(t *testing.T) {
	groupMock := &mockGroupService{
		getGroupMembersV1Func: func(ctx context.Context, groupID int64) (model.GetGroupMembersV1Response, error) {
			return model.GetGroupMembersV1Response{Members: []model.GroupMemberV1Response{}}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, "/api/groups/v1/5/members/v1", nil, gin.Params{{Key: "id", Value: "5"}})
	NewGroupController(groupMock, &mockPaymentService{}, testAdminUserService()).GetGroupMembersV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestGroupController_AddGroupMemberV1_201(t *testing.T) {
	groupMock := &mockGroupService{
		addGroupMemberV1Func: func(ctx context.Context, groupID int64, request model.PostGroupMemberV1Request) error {
			require.Equal(t, int64(11), request.AthleteID)
			return nil
		},
	}
	req := model.PostGroupMemberV1Request{AthleteID: 11}
	ctx, rec := testGinAdminContext(http.MethodPost, "/api/groups/v1/5/members/v1", tJSONBody(req), gin.Params{{Key: "id", Value: "5"}})
	NewGroupController(groupMock, &mockPaymentService{}, testAdminUserService()).AddGroupMemberV1(ctx)
	require.Equal(t, http.StatusCreated, rec.Code)
}

func TestGroupController_RemoveGroupMemberV1_200(t *testing.T) {
	groupMock := &mockGroupService{
		removeGroupMemberV1Func: func(ctx context.Context, groupID, athleteID int64) error {
			require.Equal(t, int64(5), groupID)
			require.Equal(t, int64(11), athleteID)
			return nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodDelete, "/api/groups/v1/5/members/v1/11", nil, gin.Params{{Key: "id", Value: "5"}, {Key: "athlete_id", Value: "11"}})
	NewGroupController(groupMock, &mockPaymentService{}, testAdminUserService()).RemoveGroupMemberV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestGroupController_CreateGroupScheduleRuleV1_201(t *testing.T) {
	groupMock := &mockGroupService{
		createGroupScheduleRuleV1Func: func(ctx context.Context, groupID int64, request model.PostGroupScheduleRuleV1Request) (model.GroupScheduleRuleV1Response, error) {
			return model.GroupScheduleRuleV1Response{ID: 1, GroupID: groupID}, nil
		},
	}
	once := model.DateOnly{Time: time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)}
	req := model.PostGroupScheduleRuleV1Request{
		Recurrence: "once",
		OnceDate:   &once,
		StartTime:  groupCtrlRuleStart,
		EndTime:    groupCtrlRuleEnd,
	}
	ctx, rec := testGinAdminContext(http.MethodPost, "/api/groups/v1/5/schedule-rules/v1", tJSONBody(req), gin.Params{{Key: "id", Value: "5"}})
	NewGroupController(groupMock, &mockPaymentService{}, testAdminUserService()).CreateGroupScheduleRuleV1(ctx)
	require.Equal(t, http.StatusCreated, rec.Code)
}

func TestGroupController_GetGroupScheduleRulesV1_200(t *testing.T) {
	groupMock := &mockGroupService{
		getGroupScheduleRulesV1Func: func(ctx context.Context, groupID int64) (model.GetGroupScheduleRulesV1Response, error) {
			return model.GetGroupScheduleRulesV1Response{Rules: []model.GroupScheduleRuleV1Response{}}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, "/api/groups/v1/5/schedule-rules/v1", nil, gin.Params{{Key: "id", Value: "5"}})
	NewGroupController(groupMock, &mockPaymentService{}, testAdminUserService()).GetGroupScheduleRulesV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestGroupController_UpdateGroupScheduleRuleV1_200(t *testing.T) {
	groupMock := &mockGroupService{
		updateGroupScheduleRuleV1Func: func(ctx context.Context, groupID, ruleID int64, request model.PutGroupScheduleRuleV1Request) (model.GroupScheduleRuleV1Response, error) {
			return model.GroupScheduleRuleV1Response{ID: ruleID, GroupID: groupID}, nil
		},
	}
	once := model.DateOnly{Time: time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)}
	req := model.PutGroupScheduleRuleV1Request{
		Recurrence: "once",
		OnceDate:   &once,
		StartTime:  groupCtrlRuleStart,
		EndTime:    groupCtrlRuleEnd,
	}
	ctx, rec := testGinAdminContext(http.MethodPut, "/api/groups/v1/5/schedule-rules/v1/3", tJSONBody(req), gin.Params{{Key: "id", Value: "5"}, {Key: "rule_id", Value: "3"}})
	NewGroupController(groupMock, &mockPaymentService{}, testAdminUserService()).UpdateGroupScheduleRuleV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestGroupController_DeleteGroupScheduleRuleV1_200(t *testing.T) {
	groupMock := &mockGroupService{
		deleteGroupScheduleRuleV1Func: func(ctx context.Context, groupID, ruleID int64) error {
			return nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodDelete, "/api/groups/v1/5/schedule-rules/v1/3", nil, gin.Params{{Key: "id", Value: "5"}, {Key: "rule_id", Value: "3"}})
	NewGroupController(groupMock, &mockPaymentService{}, testAdminUserService()).DeleteGroupScheduleRuleV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestGroupController_GetGroupPricingV1_200(t *testing.T) {
	paymentMock := &mockPaymentService{
		getGroupPricingV1Func: func(ctx context.Context, groupID int64) (model.GroupPricingV1Response, error) {
			return model.GroupPricingV1Response{GroupID: groupID}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, "/api/groups/v1/5/pricing", nil, gin.Params{{Key: "id", Value: "5"}})
	NewGroupController(&mockGroupService{}, paymentMock, testAdminUserService()).GetGroupPricingV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestGroupController_PutGroupPricingV1_200(t *testing.T) {
	paymentMock := &mockPaymentService{
		putGroupPricingV1Func: func(ctx context.Context, groupID int64, request model.PutGroupPricingV1Request) (model.GroupPricingV1Response, error) {
			return model.GroupPricingV1Response{GroupID: groupID, MonthlyDefaultCents: request.MonthlyDefaultCents}, nil
		},
	}
	familyDiscount := int64(100_000)
	req := model.PutGroupPricingV1Request{
		MonthlyDefaultCents: 500000, SessionDefaultCents: 150000, SessionsPerMonth: 12,
		FamilyDiscountCents: &familyDiscount,
	}
	ctx, rec := testGinAdminContext(http.MethodPut, "/api/groups/v1/5/pricing", tJSONBody(req), gin.Params{{Key: "id", Value: "5"}})
	NewGroupController(&mockGroupService{}, paymentMock, testAdminUserService()).PutGroupPricingV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestSpecializationController_GetSpecializationsV1_200(t *testing.T) {
	specMock := &mockSpecializationService{
		getSpecializationsV1Func: func(ctx context.Context, query model.GetSpecializationsV1Query) (model.GetSpecializationsV1Response, error) {
			return model.GetSpecializationsV1Response{}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiSpecializationsV1, nil, nil)
	NewSpecializationController(specMock, testAdminUserService()).GetSpecializationsV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestSpecializationController_GetSpecializationV1_200(t *testing.T) {
	specMock := &mockSpecializationService{
		getSpecializationV1Func: func(ctx context.Context, id int64) (model.SpecializationV1Response, error) {
			return model.SpecializationV1Response{ID: id, Name: "Дзюдо"}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiSpecializationsV1+"/2", nil, gin.Params{{Key: "id", Value: "2"}})
	NewSpecializationController(specMock, testAdminUserService()).GetSpecializationV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestSpecializationController_UpdateSpecializationV1_200(t *testing.T) {
	specMock := &mockSpecializationService{
		updateSpecializationV1Func: func(ctx context.Context, id int64, request model.PutSpecializationV1Request) (model.SpecializationV1Response, error) {
			return model.SpecializationV1Response{ID: id, Name: request.Name}, nil
		},
	}
	req := model.PutSpecializationV1Request{Name: "Каратэ", ActivityStatus: "active"}
	ctx, rec := testGinAdminContext(http.MethodPut, route.ApiSpecializationsV1+"/2", tJSONBody(req), gin.Params{{Key: "id", Value: "2"}})
	NewSpecializationController(specMock, testAdminUserService()).UpdateSpecializationV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestPaymentController_GetPaymentsOverviewV1_403(t *testing.T) {
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return false
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiPaymentsOverviewV1, nil, nil)
	NewPaymentController(&mockPaymentService{}, userMock).GetPaymentsOverviewV1(ctx)
	require.Equal(t, http.StatusForbidden, rec.Code)
}
