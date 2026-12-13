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

type ScheduleController interface {
	GetScheduleEventsV1(ctx *gin.Context)
	GetScheduleFilterOptionsV1(ctx *gin.Context)
}

type scheduleController struct {
	scheduleService service.ScheduleService
	userService     service.UserService
}

func NewScheduleController(scheduleService service.ScheduleService, userService service.UserService) ScheduleController {
	return &scheduleController{
		scheduleService: scheduleService,
		userService:     userService,
	}
}

func (c *scheduleController) GetScheduleEventsV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}

	var query model.GetScheduleEventsV1Query
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapScheduleEventsBindError(err)))
		return
	}

	response, err := c.scheduleService.GetScheduleEventsV1(ctx.Request.Context(), query)
	if err != nil {
		writeScheduleServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *scheduleController) GetScheduleFilterOptionsV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}

	var query model.GetScheduleFilterOptionsV1Query
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(err))
		return
	}

	response, err := c.scheduleService.GetScheduleFilterOptionsV1(ctx.Request.Context(), query)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, service.PrepareErrorResponse(errors.New("internal server error")))
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *scheduleController) requireAdmin(ctx *gin.Context) bool {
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

func mapScheduleEventsBindError(err error) error {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		return service.ErrScheduleEventsQuery
	}
	return err
}

func writeScheduleServiceError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrScheduleEventsQuery):
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(err))
	default:
		logUnhandledServiceError(ctx, "schedule", err)
		ctx.JSON(http.StatusInternalServerError, service.PrepareErrorResponse(errors.New("internal server error")))
	}
}
