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

type AttendanceController interface {
	GetAttendanceSessionsSummaryV1(ctx *gin.Context)
}

type attendanceController struct {
	attendanceService service.AttendanceService
	userService       service.UserService
}

func NewAttendanceController(attendanceService service.AttendanceService, userService service.UserService) AttendanceController {
	return &attendanceController{
		attendanceService: attendanceService,
		userService:       userService,
	}
}

func (c *attendanceController) GetAttendanceSessionsSummaryV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}

	var query model.GetAttendanceSessionsSummaryV1Query
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapAttendanceSessionsSummaryBindError(err)))
		return
	}
	if query.OccurrenceDate.Time.IsZero() {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(service.ErrGroupAttendanceValidation))
		return
	}

	response, err := c.attendanceService.GetAttendanceSessionsSummaryV1(ctx.Request.Context(), query)
	if err != nil {
		writeAttendanceSessionsSummaryServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *attendanceController) requireAdmin(ctx *gin.Context) bool {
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

func mapAttendanceSessionsSummaryBindError(err error) error {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		return service.ErrGroupAttendanceValidation
	}
	return err
}

func writeAttendanceSessionsSummaryServiceError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrGroupAttendanceValidation):
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(err))
	default:
		logUnhandledServiceError(ctx, "attendance", err)
		ctx.JSON(http.StatusInternalServerError, service.PrepareErrorResponse(errors.New("internal server error")))
	}
}
