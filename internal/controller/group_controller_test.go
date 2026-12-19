package controller

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/middleware"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/route"
	"github.com/WhiteMaks/go_academy_portal_service/internal/service"
	"github.com/WhiteMaks/go_academy_portal_service/util"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

var (
	groupCtrlRuleStart = model.TimeOnly{Time: time.Date(0, 1, 1, 10, 0, 0, 0, time.UTC)}
	groupCtrlRuleEnd   = model.TimeOnly{Time: time.Date(0, 1, 1, 11, 0, 0, 0, time.UTC)}
)

func TestGroupController_CreateGroupV1_201(t *testing.T) {
	expected := model.GroupV1Response{
		ID:             1,
		Name:           "Дзюдо 10–12",
		HallID:         2,
		ActivityStatus: "active",
		Coaches:        []model.GroupCoachEmbedV1{{ID: 1, LastName: "Ivanov", FirstName: "Ivan", ActivityStatus: "active"}},
	}

	groupMock := &mockGroupService{
		createGroupV1Func: func(ctx context.Context, request model.PostGroupV1Request) (model.GroupV1Response, error) {
			require.Equal(t, "Дзюдо 10–12", request.Name)
			return expected, nil
		},
	}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = tPreparePostRequest(route.ApiGroupV1, model.PostGroupV1Request{
		Name:             "Дзюдо 10–12",
		CoachIDs:         []int64{1},
		HallID:           2,
		SpecializationID: 1,
	})
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).CreateGroupV1(testContext)

	require.Equal(t, http.StatusCreated, recorder.Code)
}

func TestGroupController_CreateGroupV1_400_missingSpecializationID(t *testing.T) {
	groupMock := &mockGroupService{}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	body := []byte(`{"name":"Группа","coach_ids":[1],"hall_id":2}`)
	testContext.Request = httptest.NewRequest(http.MethodPost, route.ApiGroupV1, bytes.NewReader(body))
	testContext.Request.Header.Set("Content-Type", "application/json")
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).CreateGroupV1(testContext)
	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestGroupController_CreateGroupV1_400_bind(t *testing.T) {
	groupMock := &mockGroupService{}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	body := []byte(`{"name":"Группа","coach_ids":[],"hall_id":2}`)
	testContext.Request = httptest.NewRequest(http.MethodPost, route.ApiGroupV1, bytes.NewReader(body))
	testContext.Request.Header.Set("Content-Type", "application/json")
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).CreateGroupV1(testContext)

	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestGroupController_CreateGroupV1_403(t *testing.T) {
	groupMock := &mockGroupService{}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return false
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = tPreparePostRequest(route.ApiGroupV1, model.PostGroupV1Request{
		Name:             "Группа",
		CoachIDs:         []int64{1},
		HallID:           2,
		SpecializationID: 1,
	})
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("coach", string(database.RootUserRoleCoach), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).CreateGroupV1(testContext)

	require.Equal(t, http.StatusForbidden, recorder.Code)
}

func TestGroupController_UpdateGroupV1_409_nameConflict(t *testing.T) {
	groupMock := &mockGroupService{
		updateGroupV1Func: func(ctx context.Context, id int64, request model.PutGroupV1Request) (model.GroupV1Response, error) {
			return model.GroupV1Response{}, service.ErrGroupNameConflict
		},
	}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = tPreparePutRequest(route.ApiGroupByIDV1, model.PutGroupV1Request{
		Name:             "Дубль",
		CoachIDs:         []int64{1},
		SpecializationID: 1,
		ActivityStatus:   "active",
	})
	testContext.Params = gin.Params{{Key: "id", Value: "1"}}
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).UpdateGroupV1(testContext)

	require.Equal(t, http.StatusConflict, recorder.Code)
}

func TestGroupController_UpdateGroupV1_400_inactiveHall(t *testing.T) {
	groupMock := &mockGroupService{
		updateGroupV1Func: func(ctx context.Context, id int64, request model.PutGroupV1Request) (model.GroupV1Response, error) {
			return model.GroupV1Response{}, service.ErrGroupCannotActivateInactiveHall
		},
	}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = tPreparePutRequest(route.ApiGroupByIDV1, model.PutGroupV1Request{
		Name:             "Группа",
		CoachIDs:         []int64{1},
		SpecializationID: 1,
		ActivityStatus:   "active",
	})
	testContext.Params = gin.Params{{Key: "id", Value: "1"}}
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).UpdateGroupV1(testContext)

	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestGroupController_AddGroupMemberV1_409_duplicate(t *testing.T) {
	groupMock := &mockGroupService{
		addGroupMemberV1Func: func(ctx context.Context, groupID int64, request model.PostGroupMemberV1Request) error {
			return service.ErrGroupMemberAlreadyExists
		},
	}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = tPreparePostRequest(route.ApiGroupMembersV1, model.PostGroupMemberV1Request{AthleteID: 5})
	testContext.Params = gin.Params{{Key: "id", Value: "1"}}
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).AddGroupMemberV1(testContext)

	require.Equal(t, http.StatusConflict, recorder.Code)
}

func TestGroupController_CreateGroupScheduleRuleV1_400_weeklyValidation(t *testing.T) {
	groupMock := &mockGroupService{
		createGroupScheduleRuleV1Func: func(ctx context.Context, groupID int64, request model.PostGroupScheduleRuleV1Request) (model.GroupScheduleRuleV1Response, error) {
			return model.GroupScheduleRuleV1Response{}, service.ErrGroupScheduleRuleValidation
		},
	}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = tPreparePostRequest(route.ApiGroupScheduleRulesV1, model.PostGroupScheduleRuleV1Request{
		Recurrence: "weekly",
		StartTime:  groupCtrlRuleStart,
		EndTime:    groupCtrlRuleEnd,
	})
	testContext.Params = gin.Params{{Key: "id", Value: "1"}}
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).CreateGroupScheduleRuleV1(testContext)

	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestGroupController_GetGroupsV1_400_limit(t *testing.T) {
	groupMock := &mockGroupService{}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = httptest.NewRequest(http.MethodGet, route.ApiGroupsV1+"?limit=25", nil)
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).GetGroupsV1(testContext)

	require.Equal(t, http.StatusBadRequest, recorder.Code)
}
