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

func TestGroupController_Attendance_QueryEdges(t *testing.T) {
	admin := testAdminUserService()
	gc := NewGroupController(&mockGroupService{}, &mockPaymentService{}, admin)

	t.Run("get attendance missing session_id", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiGroupAttendanceV1, nil, gin.Params{{Key: "id", Value: "1"}})
		gc.GetGroupAttendanceV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("get attendance service error", func(t *testing.T) {
		mock := &mockGroupService{
			getGroupAttendanceV1Func: func(ctx context.Context, groupID int64, query model.GetGroupAttendanceV1Query) (model.GetGroupAttendanceV1Response, error) {
				return model.GetGroupAttendanceV1Response{}, service.ErrGroupNotFound
			},
		}
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiGroupAttendanceV1, nil, gin.Params{{Key: "id", Value: "1"}})
		ctx.Request.URL.RawQuery = "session_id=5"
		NewGroupController(mock, &mockPaymentService{}, admin).GetGroupAttendanceV1(ctx)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}
