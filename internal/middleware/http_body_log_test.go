package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRedactJSONBody(t *testing.T) {
	raw := `{"username":"admin","password":"secret","nested":{"token":"x"}}`
	out := redactJSONBody(raw)
	require.NotContains(t, out, "secret")
	require.NotContains(t, out, `"x"`)
	require.Contains(t, out, `"admin"`)
	require.Contains(t, out, `[REDACTED]`)
}

func TestCaptureRequestBodyReread(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/users/v1", strings.NewReader(`{"name":"a"}`))
	c.Request.Header.Set("Content-Type", "application/json")

	body := captureRequestBody(c, 1024)
	require.JSONEq(t, `{"name":"a"}`, body)

	reread, err := ioReadAll(c.Request.Body)
	require.NoError(t, err)
	require.JSONEq(t, `{"name":"a"}`, string(reread))
}

func TestCaptureResponseBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	installResponseBodyCapture(c, 1024)

	_, err := c.Writer.Write([]byte(`{"ok":true}`))
	require.NoError(t, err)

	require.Equal(t, `{"ok":true}`, captureResponseBody(c, 1024))
}

func ioReadAll(r io.Reader) ([]byte, error) {
	return io.ReadAll(r)
}
