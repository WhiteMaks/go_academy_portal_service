package controller

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func testGinRecorder() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	return c, w
}

func TestWriteGroupServiceError_AllBranches(t *testing.T) {
	cases := []struct {
		err  error
		code int
	}{
		{service.ErrGroupListQuery, http.StatusBadRequest},
		{service.ErrAthleteListQuery, http.StatusBadRequest},
		{service.ErrGroupValidation, http.StatusBadRequest},
		{service.ErrGroupScheduleRuleValidation, http.StatusBadRequest},
		{service.ErrGroupAttendanceValidation, http.StatusBadRequest},
		{service.ErrGroupAttendanceAthleteNotInGroup, http.StatusBadRequest},
		{service.ErrGroupCannotActivateInactiveHall, http.StatusBadRequest},
		{service.ErrGroupNotFound, http.StatusNotFound},
		{service.ErrGroupScheduleRuleNotFound, http.StatusNotFound},
		{service.ErrGroupMemberNotFound, http.StatusNotFound},
		{service.ErrAthleteNotFound, http.StatusNotFound},
		{service.ErrCoachNotFound, http.StatusNotFound},
		{service.ErrHallNotFound, http.StatusNotFound},
		{service.ErrGroupNameConflict, http.StatusConflict},
		{service.ErrGroupMemberAlreadyExists, http.StatusConflict},
		{context.Canceled, http.StatusInternalServerError},
	}
	for _, tc := range cases {
		c, w := testGinRecorder()
		writeGroupServiceError(c, tc.err)
		require.Equal(t, tc.code, w.Code, "err=%v", tc.err)
	}
}

func TestWriteBranchServiceError_AllBranches(t *testing.T) {
	cases := []struct {
		err  error
		code int
	}{
		{service.ErrBranchListQuery, http.StatusBadRequest},
		{service.ErrBranchValidation, http.StatusBadRequest},
		{service.ErrBranchNotFound, http.StatusNotFound},
		{service.ErrBranchNameConflict, http.StatusConflict},
		{errors.New("db"), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		c, w := testGinRecorder()
		writeBranchServiceError(c, tc.err)
		require.Equal(t, tc.code, w.Code)
	}
}

func TestWriteHallServiceError_AllBranches(t *testing.T) {
	cases := []struct {
		err  error
		code int
	}{
		{service.ErrHallListQuery, http.StatusBadRequest},
		{service.ErrHallValidation, http.StatusBadRequest},
		{service.ErrHallCannotActivateInactiveBranch, http.StatusBadRequest},
		{service.ErrBranchNotFound, http.StatusNotFound},
		{service.ErrHallNotFound, http.StatusNotFound},
		{service.ErrHallNameConflict, http.StatusConflict},
		{errors.New("x"), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		c, w := testGinRecorder()
		writeHallServiceError(c, tc.err)
		require.Equal(t, tc.code, w.Code)
	}
}

func TestWriteCoachServiceError_AllBranches(t *testing.T) {
	cases := []struct {
		err  error
		code int
	}{
		{service.ErrCoachListQuery, http.StatusBadRequest},
		{service.ErrCoachValidation, http.StatusBadRequest},
		{service.ErrCoachNotFound, http.StatusNotFound},
		{service.ErrCoachPhoneConflict, http.StatusConflict},
		{errors.New("x"), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		c, w := testGinRecorder()
		writeCoachServiceError(c, tc.err)
		require.Equal(t, tc.code, w.Code)
	}
}

func TestWriteAthleteServiceError_AllBranches(t *testing.T) {
	cases := []struct {
		err  error
		code int
	}{
		{service.ErrAthleteListQuery, http.StatusBadRequest},
		{service.ErrAthleteValidation, http.StatusBadRequest},
		{service.ErrAthleteParentPartial, http.StatusBadRequest},
		{service.ErrAthleteIdentityPartial, http.StatusBadRequest},
		{service.ErrAthleteNotFound, http.StatusNotFound},
		{service.ErrAthletePhoneConflict, http.StatusConflict},
		{errors.New("x"), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		c, w := testGinRecorder()
		writeAthleteServiceError(c, tc.err)
		require.Equal(t, tc.code, w.Code)
	}
}

func TestWriteSpecializationServiceError_AllBranches(t *testing.T) {
	cases := []struct {
		err  error
		code int
	}{
		{service.ErrSpecializationListQuery, http.StatusBadRequest},
		{service.ErrSpecializationValidation, http.StatusBadRequest},
		{service.ErrSpecializationNotFound, http.StatusNotFound},
		{service.ErrSpecializationNameConflict, http.StatusConflict},
		{errors.New("x"), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		c, w := testGinRecorder()
		writeSpecializationServiceError(c, tc.err)
		require.Equal(t, tc.code, w.Code)
	}
}

func TestWritePaymentServiceError_AllBranches(t *testing.T) {
	cases := []struct {
		err  error
		code int
	}{
		{service.ErrPaymentValidation, http.StatusBadRequest},
		{service.ErrPaymentConflict, http.StatusConflict},
		{service.ErrAthleteNotFound, http.StatusNotFound},
		{service.ErrGroupNotFound, http.StatusNotFound},
		{service.ErrPaymentNotFound, http.StatusNotFound},
		{errors.New("x"), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		c, w := testGinRecorder()
		writePaymentServiceError(c, tc.err)
		require.Equal(t, tc.code, w.Code)
	}
}

func TestWriteAttendanceSessionsSummaryServiceError(t *testing.T) {
	c, w := testGinRecorder()
	writeAttendanceSessionsSummaryServiceError(c, service.ErrGroupAttendanceValidation)
	require.Equal(t, http.StatusBadRequest, w.Code)

	c, w = testGinRecorder()
	writeAttendanceSessionsSummaryServiceError(c, errors.New("db"))
	require.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestWriteScheduleServiceError(t *testing.T) {
	c, w := testGinRecorder()
	writeScheduleServiceError(c, service.ErrScheduleEventsQuery)
	require.Equal(t, http.StatusBadRequest, w.Code)

	c, w = testGinRecorder()
	writeScheduleServiceError(c, errors.New("db"))
	require.Equal(t, http.StatusInternalServerError, w.Code)
}
