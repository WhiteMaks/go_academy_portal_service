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

type SpecializationController interface {
	CreateSpecializationV1(ctx *gin.Context)
	GetSpecializationsV1(ctx *gin.Context)
	GetSpecializationV1(ctx *gin.Context)
	UpdateSpecializationV1(ctx *gin.Context)
}

type specializationController struct {
	specializationService service.SpecializationService
	userService           service.UserService
}

func NewSpecializationController(specializationService service.SpecializationService, userService service.UserService) SpecializationController {
	return &specializationController{
		specializationService: specializationService,
		userService:           userService,
	}
}

func (c *specializationController) CreateSpecializationV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}

	var request model.PostSpecializationV1Request
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapSpecializationBindError(err)))
		return
	}

	response, err := c.specializationService.CreateSpecializationV1(ctx.Request.Context(), request)
	if err != nil {
		writeSpecializationServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, response)
}

func (c *specializationController) GetSpecializationsV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}

	var query model.GetSpecializationsV1Query
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapSpecializationListBindError(err)))
		return
	}

	response, err := c.specializationService.GetSpecializationsV1(ctx.Request.Context(), query)
	if err != nil {
		writeSpecializationServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *specializationController) GetSpecializationV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}

	id, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid specialization id")))
		return
	}

	response, err := c.specializationService.GetSpecializationV1(ctx.Request.Context(), id)
	if err != nil {
		writeSpecializationServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *specializationController) UpdateSpecializationV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}

	id, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid specialization id")))
		return
	}

	var request model.PutSpecializationV1Request
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapSpecializationBindError(err)))
		return
	}

	response, err := c.specializationService.UpdateSpecializationV1(ctx.Request.Context(), id, request)
	if err != nil {
		writeSpecializationServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *specializationController) requireAdmin(ctx *gin.Context) bool {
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

func mapSpecializationBindError(err error) error {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		return service.ErrSpecializationValidation
	}
	return err
}

func mapSpecializationListBindError(err error) error {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		return service.ErrSpecializationListQuery
	}
	return err
}

func writeSpecializationServiceError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrSpecializationListQuery):
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(err))
	case errors.Is(err, service.ErrSpecializationValidation):
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(err))
	case errors.Is(err, service.ErrSpecializationNotFound):
		ctx.JSON(http.StatusNotFound, service.PrepareErrorResponse(errors.New("specialization not found")))
	case errors.Is(err, service.ErrSpecializationNameConflict):
		ctx.JSON(http.StatusConflict, service.PrepareErrorResponse(service.ErrSpecializationNameConflict))
	default:
		logUnhandledServiceError(ctx, "specialization", err)
		ctx.JSON(http.StatusInternalServerError, service.PrepareErrorResponse(errors.New("internal server error")))
	}
}
