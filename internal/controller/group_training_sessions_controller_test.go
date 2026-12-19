package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/route"
	"github.com/WhiteMaks/go_academy_portal_service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGroupController_GetGroupTrainingSessionsV1_200(t *testing.T) {
	groupMock := &mockGroupService{
		getGroupTrainingSessionsV1Func: func(ctx context.Context, groupID int64, query model.GetGroupTrainingSessionsV1Query) (model.GetGroupTrainingSessionsV1Response, error) {
			require.Equal(t, int64(5), groupID)
			return model.GetGroupTrainingSessionsV1Response{Total: 0, From: query.From, To: query.To}, nil
		},
	}
	userMock := testAdminUserService()
	testContext, rec := testGinAdminContext(http.MethodGet, route.ApiGroupSessionsV1+"?from=2026-11-01&to=2026-11-30", nil,
		gin.Params{{Key: "id", Value: "5"}})
	NewGroupController(groupMock, &mockPaymentService{}, userMock).GetGroupTrainingSessionsV1(testContext)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestGroupController_GetGroupTrainingSessionsV1_400_span(t *testing.T) {
	groupMock := &mockGroupService{
		getGroupTrainingSessionsV1Func: func(ctx context.Context, groupID int64, query model.GetGroupTrainingSessionsV1Query) (model.GetGroupTrainingSessionsV1Response, error) {
			return model.GetGroupTrainingSessionsV1Response{}, service.ErrGroupTrainingSessionsQuery
		},
	}
	testContext, rec := testGinAdminContext(http.MethodGet, route.ApiGroupSessionsV1+"?from=2026-01-01&to=2026-05-01", nil,
		gin.Params{{Key: "id", Value: "1"}})
	NewGroupController(groupMock, &mockPaymentService{}, testAdminUserService()).GetGroupTrainingSessionsV1(testContext)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestGroupController_CancelGroupTrainingSessionsV1_200(t *testing.T) {
	groupMock := &mockGroupService{
		cancelGroupTrainingSessionsV1Func: func(ctx context.Context, groupID int64, request model.PostGroupTrainingSessionsCancelV1Request) error {
			require.Len(t, request.Slots, 1)
			return nil
		},
	}
	body := model.PostGroupTrainingSessionsCancelV1Request{
		Slots: []model.GroupTrainingSessionSlotV1{{
			RuleID:         1,
			OccurrenceDate: model.DateOnly{Time: time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)},
			StartTime:      model.TimeOnly{Time: time.Date(2000, 1, 1, 17, 0, 0, 0, time.UTC)},
		}},
	}
	testContext, rec := testGinAdminContext(http.MethodPost, route.ApiGroupSessionsCancelV1, tJSONBody(body),
		gin.Params{{Key: "id", Value: "1"}})
	NewGroupController(groupMock, &mockPaymentService{}, testAdminUserService()).CancelGroupTrainingSessionsV1(testContext)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestGroupController_PutGroupAttendanceV1_400_sessionCancelled(t *testing.T) {
	groupMock := &mockGroupService{
		putGroupAttendanceV1Func: func(ctx context.Context, groupID int64, request model.PutGroupAttendanceV1Request) (model.GetGroupAttendanceV1Response, error) {
			return model.GetGroupAttendanceV1Response{}, service.ErrSessionCancelled
		},
	}
	body := model.PutGroupAttendanceV1Request{SessionID: 10, Marks: []model.AttendanceMarkV1{}}
	testContext, rec := testGinAdminContext(http.MethodPut, route.ApiGroupAttendanceV1, tJSONBody(body),
		gin.Params{{Key: "id", Value: "1"}})
	NewGroupController(groupMock, &mockPaymentService{}, testAdminUserService()).PutGroupAttendanceV1(testContext)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	var errBody model.ErrorResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &errBody))
	require.Equal(t, "session_cancelled", errBody.Code)
}
