package controller

import (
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

func TestSpecializationController_CreateSpecializationV1_201(t *testing.T) {
	expected := model.SpecializationV1Response{ID: 1, Name: "Каратэ", ActivityStatus: "active"}
	specMock := &mockSpecializationService{
		createSpecializationV1Func: func(ctx context.Context, request model.PostSpecializationV1Request) (model.SpecializationV1Response, error) {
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
	testContext.Request = tPreparePostRequest(route.ApiSpecializationV1, model.PostSpecializationV1Request{Name: "Каратэ"})
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewSpecializationController(specMock, userMock).CreateSpecializationV1(testContext)
	require.Equal(t, http.StatusCreated, recorder.Code)
}

func TestSpecializationController_GetSpecializationsV1_403(t *testing.T) {
	specMock := &mockSpecializationService{}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return false
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = tPrepareGetRequest(route.ApiSpecializationsV1)
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("coach", string(database.RootUserRoleCoach), time.Minute))

	NewSpecializationController(specMock, userMock).GetSpecializationsV1(testContext)
	require.Equal(t, http.StatusForbidden, recorder.Code)
}

func TestSpecializationController_GetSpecializationV1_404(t *testing.T) {
	specMock := &mockSpecializationService{
		getSpecializationV1Func: func(ctx context.Context, id int64) (model.SpecializationV1Response, error) {
			return model.SpecializationV1Response{}, service.ErrSpecializationNotFound
		},
	}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = tPrepareGetRequest(route.ApiSpecializationsV1 + "/99")
	testContext.Params = gin.Params{{Key: "id", Value: "99"}}
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewSpecializationController(specMock, userMock).GetSpecializationV1(testContext)
	require.Equal(t, http.StatusNotFound, recorder.Code)
}

func TestSpecializationController_CreateSpecializationV1_409(t *testing.T) {
	specMock := &mockSpecializationService{
		createSpecializationV1Func: func(ctx context.Context, request model.PostSpecializationV1Request) (model.SpecializationV1Response, error) {
			return model.SpecializationV1Response{}, service.ErrSpecializationNameConflict
		},
	}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = tPreparePostRequest(route.ApiSpecializationV1, model.PostSpecializationV1Request{Name: "Каратэ"})
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewSpecializationController(specMock, userMock).CreateSpecializationV1(testContext)
	require.Equal(t, http.StatusConflict, recorder.Code)
}
