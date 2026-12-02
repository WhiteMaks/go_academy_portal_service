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

const groupAttendancePath = "/api/groups/v1/5/attendance/v1"

func TestGroupController_GetGroupAttendanceV1_200(t *testing.T) {
	expected := model.GetGroupAttendanceV1Response{
		GroupID:   5,
		SessionID: 42,
		Marks: []model.AttendanceMarkResponseV1{
			{AthleteID: 10, Status: "present", UpdatedAt: time.Now()},
		},
	}

	groupMock := &mockGroupService{
		getGroupAttendanceV1Func: func(ctx context.Context, groupID int64, query model.GetGroupAttendanceV1Query) (model.GetGroupAttendanceV1Response, error) {
			require.Equal(t, int64(5), groupID)
			require.Equal(t, int64(42), query.SessionID)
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
	testContext.Request = httptest.NewRequest(http.MethodGet, groupAttendancePath+"?session_id=42", nil)
	testContext.Params = gin.Params{{Key: "id", Value: "5"}}
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).GetGroupAttendanceV1(testContext)

	require.Equal(t, http.StatusOK, recorder.Code)
}

func TestGroupController_GetGroupAttendanceV1_400_missingSessionID(t *testing.T) {
	groupMock := &mockGroupService{}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = httptest.NewRequest(http.MethodGet, groupAttendancePath, nil)
	testContext.Params = gin.Params{{Key: "id", Value: "5"}}
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).GetGroupAttendanceV1(testContext)

	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestGroupController_GetGroupAttendanceV1_400_invalidSessionID(t *testing.T) {
	groupMock := &mockGroupService{}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = httptest.NewRequest(http.MethodGet, groupAttendancePath+"?session_id=0", nil)
	testContext.Params = gin.Params{{Key: "id", Value: "5"}}
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).GetGroupAttendanceV1(testContext)

	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestGroupController_GetGroupAttendanceV1_403(t *testing.T) {
	groupMock := &mockGroupService{}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return false
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = httptest.NewRequest(http.MethodGet, groupAttendancePath+"?session_id=42", nil)
	testContext.Params = gin.Params{{Key: "id", Value: "5"}}
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("coach", string(database.RootUserRoleCoach), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).GetGroupAttendanceV1(testContext)

	require.Equal(t, http.StatusForbidden, recorder.Code)
}

func TestGroupController_PutGroupAttendanceV1_200(t *testing.T) {
	expected := model.GetGroupAttendanceV1Response{GroupID: 5, SessionID: 42, Marks: []model.AttendanceMarkResponseV1{}}

	groupMock := &mockGroupService{
		putGroupAttendanceV1Func: func(ctx context.Context, groupID int64, request model.PutGroupAttendanceV1Request) (model.GetGroupAttendanceV1Response, error) {
			require.Equal(t, int64(5), groupID)
			require.Equal(t, int64(42), request.SessionID)
			require.Len(t, request.Marks, 1)
			require.Equal(t, "sick", request.Marks[0].Status)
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
	body := []byte(`{"session_id":42,"marks":[{"athlete_id":10,"status":"sick"}]}`)
	testContext.Request = httptest.NewRequest(http.MethodPut, groupAttendancePath, bytes.NewReader(body))
	testContext.Request.Header.Set("Content-Type", "application/json")
	testContext.Params = gin.Params{{Key: "id", Value: "5"}}
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).PutGroupAttendanceV1(testContext)

	require.Equal(t, http.StatusOK, recorder.Code)
}

func TestGroupController_PutGroupAttendanceV1_400_invalidStatus(t *testing.T) {
	groupMock := &mockGroupService{}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	body := []byte(`{"session_id":42,"marks":[{"athlete_id":10,"status":"unknown"}]}`)
	testContext.Request = httptest.NewRequest(http.MethodPut, route.ApiGroupAttendanceV1, bytes.NewReader(body))
	testContext.Request.Header.Set("Content-Type", "application/json")
	testContext.Params = gin.Params{{Key: "id", Value: "5"}}
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).PutGroupAttendanceV1(testContext)

	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestGroupController_PutGroupAttendanceV1_200_emptyMarksAllowed(t *testing.T) {
	groupMock := &mockGroupService{
		putGroupAttendanceV1Func: func(ctx context.Context, groupID int64, request model.PutGroupAttendanceV1Request) (model.GetGroupAttendanceV1Response, error) {
			require.Empty(t, request.Marks)
			return model.GetGroupAttendanceV1Response{GroupID: 5, SessionID: 42, Marks: nil}, nil
		},
	}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	body := []byte(`{"session_id":42,"marks":[]}`)
	testContext.Request = httptest.NewRequest(http.MethodPut, groupAttendancePath, bytes.NewReader(body))
	testContext.Request.Header.Set("Content-Type", "application/json")
	testContext.Params = gin.Params{{Key: "id", Value: "5"}}
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).PutGroupAttendanceV1(testContext)

	require.Equal(t, http.StatusOK, recorder.Code)
}

func TestGroupController_GetGroupAttendanceV1_404_groupNotFound(t *testing.T) {
	groupMock := &mockGroupService{
		getGroupAttendanceV1Func: func(ctx context.Context, groupID int64, query model.GetGroupAttendanceV1Query) (model.GetGroupAttendanceV1Response, error) {
			return model.GetGroupAttendanceV1Response{}, service.ErrGroupNotFound
		},
	}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = httptest.NewRequest(http.MethodGet, groupAttendancePath+"?session_id=42", nil)
	testContext.Params = gin.Params{{Key: "id", Value: "5"}}
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewGroupController(groupMock, &mockPaymentService{}, userMock).GetGroupAttendanceV1(testContext)

	require.Equal(t, http.StatusNotFound, recorder.Code)
}
