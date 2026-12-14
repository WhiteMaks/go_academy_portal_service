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

type GroupController interface {
	CreateGroupV1(ctx *gin.Context)
	GetGroupsV1(ctx *gin.Context)
	GetGroupV1(ctx *gin.Context)
	UpdateGroupV1(ctx *gin.Context)

	GetGroupMembersV1(ctx *gin.Context)
	GetGroupMemberCandidatesV1(ctx *gin.Context)
	AddGroupMemberV1(ctx *gin.Context)
	RemoveGroupMemberV1(ctx *gin.Context)

	CreateGroupScheduleRuleV1(ctx *gin.Context)
	GetGroupScheduleRulesV1(ctx *gin.Context)
	UpdateGroupScheduleRuleV1(ctx *gin.Context)
	DeleteGroupScheduleRuleV1(ctx *gin.Context)

	GetGroupAttendanceV1(ctx *gin.Context)
	PutGroupAttendanceV1(ctx *gin.Context)

	GetGroupTrainingSessionsV1(ctx *gin.Context)
	CancelGroupTrainingSessionsV1(ctx *gin.Context)
	RestoreGroupTrainingSessionsV1(ctx *gin.Context)

	GetGroupPricingV1(ctx *gin.Context)
	PutGroupPricingV1(ctx *gin.Context)
}

type groupController struct {
	groupService   service.GroupService
	paymentService service.PaymentService
	userService    service.UserService
}

func NewGroupController(groupService service.GroupService, paymentService service.PaymentService, userService service.UserService) GroupController {
	return &groupController{
		groupService:   groupService,
		paymentService: paymentService,
		userService:    userService,
	}
}

func (c *groupController) CreateGroupV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	var request model.PostGroupV1Request
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapGroupBindError(err)))
		return
	}
	response, err := c.groupService.CreateGroupV1(ctx.Request.Context(), request)
	if err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, response)
}

func (c *groupController) GetGroupsV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	var query model.GetGroupsV1Query
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapGroupListBindError(err)))
		return
	}
	response, err := c.groupService.GetGroupsV1(ctx.Request.Context(), query)
	if err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c *groupController) GetGroupV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	id, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	response, err := c.groupService.GetGroupV1(ctx.Request.Context(), id)
	if err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c *groupController) UpdateGroupV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	id, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	var request model.PutGroupV1Request
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapGroupBindError(err)))
		return
	}
	response, err := c.groupService.UpdateGroupV1(ctx.Request.Context(), id, request)
	if err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c *groupController) GetGroupMembersV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	groupID, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	response, err := c.groupService.GetGroupMembersV1(ctx.Request.Context(), groupID)
	if err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c *groupController) GetGroupMemberCandidatesV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	groupID, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	var query model.GetGroupMemberCandidatesV1Query
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapGroupMemberCandidatesBindError(err)))
		return
	}
	response, err := c.groupService.GetGroupMemberCandidatesV1(ctx.Request.Context(), groupID, query)
	if err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c *groupController) AddGroupMemberV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	groupID, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	var request model.PostGroupMemberV1Request
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapGroupBindError(err)))
		return
	}
	if err := c.groupService.AddGroupMemberV1(ctx.Request.Context(), groupID, request); err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, service.PrepareEmptyResponse())
}

func (c *groupController) RemoveGroupMemberV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	groupID, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	athleteID, err := parsePositiveID(ctx.Param("athlete_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid athlete id")))
		return
	}
	if err := c.groupService.RemoveGroupMemberV1(ctx.Request.Context(), groupID, athleteID); err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, service.PrepareEmptyResponse())
}

func (c *groupController) CreateGroupScheduleRuleV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	groupID, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	var request model.PostGroupScheduleRuleV1Request
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapGroupBindError(err)))
		return
	}
	response, err := c.groupService.CreateGroupScheduleRuleV1(ctx.Request.Context(), groupID, request)
	if err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, response)
}

func (c *groupController) GetGroupScheduleRulesV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	groupID, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	response, err := c.groupService.GetGroupScheduleRulesV1(ctx.Request.Context(), groupID)
	if err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c *groupController) UpdateGroupScheduleRuleV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	groupID, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	ruleID, err := parsePositiveID(ctx.Param("rule_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid schedule rule id")))
		return
	}
	var request model.PutGroupScheduleRuleV1Request
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapGroupBindError(err)))
		return
	}
	response, err := c.groupService.UpdateGroupScheduleRuleV1(ctx.Request.Context(), groupID, ruleID, request)
	if err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c *groupController) GetGroupAttendanceV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	groupID, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	var query model.GetGroupAttendanceV1Query
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapGroupAttendanceBindError(err)))
		return
	}
	if query.SessionID <= 0 {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(service.ErrGroupAttendanceValidation))
		return
	}
	response, err := c.groupService.GetGroupAttendanceV1(ctx.Request.Context(), groupID, query)
	if err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c *groupController) PutGroupAttendanceV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	groupID, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	var request model.PutGroupAttendanceV1Request
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapGroupAttendanceBindError(err)))
		return
	}
	response, err := c.groupService.PutGroupAttendanceV1(ctx.Request.Context(), groupID, request)
	if err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c *groupController) GetGroupTrainingSessionsV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	groupID, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	var query model.GetGroupTrainingSessionsV1Query
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapGroupTrainingSessionsBindError(err)))
		return
	}
	response, err := c.groupService.GetGroupTrainingSessionsV1(ctx.Request.Context(), groupID, query)
	if err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c *groupController) CancelGroupTrainingSessionsV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	groupID, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	var request model.PostGroupTrainingSessionsCancelV1Request
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapGroupTrainingSessionsBindError(err)))
		return
	}
	if err := c.groupService.CancelGroupTrainingSessionsV1(ctx.Request.Context(), groupID, request); err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, service.PrepareEmptyResponse())
}

func (c *groupController) RestoreGroupTrainingSessionsV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	groupID, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	var request model.PostGroupTrainingSessionsRestoreV1Request
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapGroupTrainingSessionsBindError(err)))
		return
	}
	if err := c.groupService.RestoreGroupTrainingSessionsV1(ctx.Request.Context(), groupID, request); err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, service.PrepareEmptyResponse())
}

func (c *groupController) DeleteGroupScheduleRuleV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	groupID, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	ruleID, err := parsePositiveID(ctx.Param("rule_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid schedule rule id")))
		return
	}
	if err := c.groupService.DeleteGroupScheduleRuleV1(ctx.Request.Context(), groupID, ruleID); err != nil {
		writeGroupServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, service.PrepareEmptyResponse())
}

func (c *groupController) GetGroupPricingV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	groupID, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	response, err := c.paymentService.GetGroupPricingV1(ctx.Request.Context(), groupID)
	if err != nil {
		writePaymentServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c *groupController) PutGroupPricingV1(ctx *gin.Context) {
	if !c.requireAdmin(ctx) {
		return
	}
	groupID, err := parsePositiveID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(errors.New("invalid group id")))
		return
	}
	var request model.PutGroupPricingV1Request
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(mapPaymentBindError(err)))
		return
	}
	response, err := c.paymentService.PutGroupPricingV1(ctx.Request.Context(), groupID, request)
	if err != nil {
		writePaymentServiceError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

func (c *groupController) requireAdmin(ctx *gin.Context) bool {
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

func mapGroupBindError(err error) error {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		return service.ErrGroupValidation
	}
	return err
}

func mapGroupListBindError(err error) error {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		return service.ErrGroupListQuery
	}
	return err
}

func mapGroupMemberCandidatesBindError(err error) error {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		return service.ErrAthleteListQuery
	}
	return err
}

func mapGroupAttendanceBindError(err error) error {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		return service.ErrGroupAttendanceValidation
	}
	return err
}

func mapGroupTrainingSessionsBindError(err error) error {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		return service.ErrGroupTrainingSessionsQuery
	}
	return err
}

func writeGroupServiceError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrGroupListQuery), errors.Is(err, service.ErrAthleteListQuery):
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(err))
	case errors.Is(err, service.ErrGroupTrainingSessionsQuery):
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(err))
	case errors.Is(err, service.ErrPastSessionNotAllowed), errors.Is(err, service.ErrSlotNotInSchedule), errors.Is(err, service.ErrSessionNotCancelled):
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(err))
	case errors.Is(err, service.ErrSessionCancelled):
		ctx.JSON(http.StatusBadRequest, service.PrepareCodedErrorResponse("session_cancelled", err))
	case errors.Is(err, service.ErrGroupValidation), errors.Is(err, service.ErrGroupScheduleRuleValidation), errors.Is(err, service.ErrGroupAttendanceValidation):
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(err))
	case errors.Is(err, service.ErrGroupAttendanceAthleteNotInGroup):
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(err))
	case errors.Is(err, service.ErrGroupCannotActivateInactiveHall):
		ctx.JSON(http.StatusBadRequest, service.PrepareErrorResponse(err))
	case errors.Is(err, service.ErrGroupNotFound):
		ctx.JSON(http.StatusNotFound, service.PrepareErrorResponse(errors.New("group not found")))
	case errors.Is(err, service.ErrGroupScheduleRuleNotFound):
		ctx.JSON(http.StatusNotFound, service.PrepareErrorResponse(errors.New("schedule rule not found")))
	case errors.Is(err, service.ErrGroupMemberNotFound):
		ctx.JSON(http.StatusNotFound, service.PrepareErrorResponse(errors.New("athlete is not in group")))
	case errors.Is(err, service.ErrAthleteNotFound):
		ctx.JSON(http.StatusNotFound, service.PrepareErrorResponse(errors.New("athlete not found")))
	case errors.Is(err, service.ErrCoachNotFound):
		ctx.JSON(http.StatusNotFound, service.PrepareErrorResponse(errors.New("coach not found")))
	case errors.Is(err, service.ErrHallNotFound):
		ctx.JSON(http.StatusNotFound, service.PrepareErrorResponse(errors.New("hall not found")))
	case errors.Is(err, service.ErrGroupNameConflict), errors.Is(err, service.ErrGroupMemberAlreadyExists):
		ctx.JSON(http.StatusConflict, service.PrepareErrorResponse(err))
	default:
		logUnhandledServiceError(ctx, "group", err)
		ctx.JSON(http.StatusInternalServerError, service.PrepareErrorResponse(errors.New("internal server error")))
	}
}
