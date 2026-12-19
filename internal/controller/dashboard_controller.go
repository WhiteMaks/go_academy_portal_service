package controller

import (
	"errors"
	"net/http"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/middleware"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/service"
	"github.com/WhiteMaks/go_academy_portal_service/util"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type DashboardController interface {
	GetDashboardBirthdaysV1(ctx *gin.Context)
}

type dashboardController struct {
	dashboardService service.DashboardService
	userService      service.UserService
}

func NewDashboardController(dashboardService service.DashboardService, userService service.UserService) DashboardController {
	return &dashboardController{
		dashboardService: dashboardService,
		userService:      userService,
	}
}

func (c *dashboardController) GetDashboardBirthdaysV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}

	var query model.GetDashboardBirthdaysV1Query
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapDashboardBirthdaysBindError(err)))
		return
	}

	response, err := c.dashboardService.GetDashboardBirthdaysV1(ctx.Request.Context(), query)
	if err != nil {
		writeDashboardBirthdaysServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *dashboardController) requireAdmin(ctx *gin.Context) bool {
	payload := ctx.MustGet(middleware.AuthorizationPayload).(*util.Payload)
	hasAccess := c.userService.HasAccess(
		ctx,
		payload,
		[]database.RootUserRole{database.RootUserRoleAdmin},
	)
	if !hasAccess {
		ctx.JSON(http.StatusForbidden, service.PrepareForbiddenErrorResponse())
		return false
	}
	return true
}

func mapDashboardBirthdaysBindError(err error) error {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		return model.ErrDashboardBirthdaysQuery
	}
	return err
}

func writeDashboardBirthdaysServiceError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, model.ErrDashboardBirthdaysQuery):
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(err))
	default:
		logUnhandledServiceError(ctx, "dashboard", err)
		ctx.JSON(http.StatusInternalServerError, service.PrepareErrorResponse(errors.New("internal server error")))
	}
}
