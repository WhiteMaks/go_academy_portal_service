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

type PaymentController interface {
	GetPaymentsOverviewV1(ctx *gin.Context)
	PostPaymentRecordV1(ctx *gin.Context)
}

type paymentController struct {
	paymentService service.PaymentService
	userService    service.UserService
}

func NewPaymentController(paymentService service.PaymentService, userService service.UserService) PaymentController {
	return &paymentController{
		paymentService: paymentService,
		userService:    userService,
	}
}

func (c *paymentController) GetPaymentsOverviewV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	var query model.GetPaymentsOverviewV1Query
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapPaymentBindError(err)))
		return
	}
	response, err := c.paymentService.GetPaymentsOverviewV1(ctx.Request.Context(), query)
	if err != nil {
		writePaymentServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c *paymentController) PostPaymentRecordV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	var request model.PostPaymentRecordV1Request
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapPaymentBindError(err)))
		return
	}
	response, err := c.paymentService.RecordPaymentV1(ctx.Request.Context(), request)
	if err != nil {
		writePaymentServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, response)
}

func (c *paymentController) requireAdmin(ctx *gin.Context) bool {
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

func mapPaymentBindError(err error) error {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		return service.ErrPaymentValidation
	}
	return err
}

func writePaymentServiceError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrPaymentValidation):
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(err))
	case errors.Is(err, service.ErrPaymentConflict):
		ctx.JSON(http.StatusConflict, service.PrepareErrorResponse(err))
	case errors.Is(err, service.ErrAthleteNotFound), errors.Is(err, service.ErrGroupNotFound), errors.Is(err, service.ErrPaymentNotFound):
		ctx.JSON(http.StatusNotFound, service.PrepareErrorResponse(err))
	default:
		logUnhandledServiceError(ctx, "payment", err)
		ctx.JSON(http.StatusInternalServerError, service.PrepareErrorResponse(errors.New("internal server error")))
	}
}
