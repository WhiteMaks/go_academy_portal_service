package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestHttpLogTarget(t *testing.T) {
	require.Equal(t, "", httpLogTarget(nil))

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/groups/v1/1", nil)
	require.Equal(t, "GET /api/groups/v1/1", httpLogTarget(c))

	c.Request = httptest.NewRequest(http.MethodGet, "/x?a=1&b=2", nil)
	require.Equal(t, "GET /x?a=1&b=2", httpLogTarget(c))
}

func TestRequestLogging_SetsTraceHeaderAndCallsNext(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(RequestLogging())
	r.GET("/ok", func(c *gin.Context) {
		c.String(http.StatusOK, "hi")
	})
	r.GET("/bad", func(c *gin.Context) {
		c.String(http.StatusBadRequest, "nope")
	})
	r.GET("/err", func(c *gin.Context) {
		c.String(http.StatusInternalServerError, "fail")
	})

	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	req.Header.Set(traceIDHeader, "trace-fixed")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "trace-fixed", w.Header().Get(traceIDHeader))

	req2 := httptest.NewRequest(http.MethodGet, "/bad", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusBadRequest, w2.Code)
	trace := strings.TrimSpace(w2.Header().Get(traceIDHeader))
	require.NotEmpty(t, trace)
	require.NotEqual(t, "trace-fixed", trace)

	req3 := httptest.NewRequest(http.MethodGet, "/err", nil)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	require.Equal(t, http.StatusInternalServerError, w3.Code)
}
