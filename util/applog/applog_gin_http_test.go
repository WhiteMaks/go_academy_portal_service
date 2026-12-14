package applog

import (
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestFromGin_AllBranches(t *testing.T) {
	gin.SetMode(gin.TestMode)

	require.Same(t, Default(), FromGin(nil))

	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	require.Same(t, Default(), FromGin(ctx))

	child := slog.New(slog.NewTextHandler(nil, nil))
	ctx.Set(GinLoggerKey, child)
	require.Same(t, child, FromGin(ctx))

	ctx2, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx2.Request = httptest.NewRequest(http.MethodGet, "/x", nil)
	require.Same(t, Default(), FromGin(ctx2))

	ctx3, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx3.Request = httptest.NewRequest(http.MethodGet, "/x", nil)
	traceCtx := ContextWithTraceID(ctx3.Request.Context(), "trace-xyz")
	ctx3.Request = ctx3.Request.WithContext(traceCtx)
	logger := FromGin(ctx3)
	require.NotNil(t, logger)
}

func TestSetGinLogger(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	custom := slog.New(slog.NewTextHandler(nil, nil))
	SetGinLogger(ctx, custom)
	raw, ok := ctx.Get(GinLoggerKey)
	require.True(t, ok)
	require.Same(t, custom, raw)
}

func TestLogHTTPError_StatusBranches(t *testing.T) {
	gin.SetMode(gin.TestMode)
	err := errors.New("boom")

	for _, status := range []int{http.StatusOK, http.StatusBadRequest, http.StatusInternalServerError} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			rec := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rec)
			ctx.Request = httptest.NewRequest(http.MethodPost, "/api/test", nil)
			LogHTTPError(ctx, "test", err, status, slog.String("detail", "x"))
		})
	}

	LogHTTPError(nil, "test", err, http.StatusTeapot, slog.String("k", "v"))
}
