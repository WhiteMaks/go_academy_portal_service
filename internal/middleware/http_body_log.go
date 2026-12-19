package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const defaultMaxHTTPBodyLogBytes = 16 << 10

var sensitiveJSONFieldKeys = map[string]struct{}{
	"password":         {},
	"token":            {},
	"access_token":     {},
	"refresh_token":    {},
	"secret":           {},
	"authorization":    {},
	"token_key":        {},
	"current_password": {},
	"new_password":     {},
}

type bodyCaptureWriter struct {
	gin.ResponseWriter
	buf *bytes.Buffer
	max int
}

func (w *bodyCaptureWriter) Write(data []byte) (int, error) {
	if w.buf != nil && w.buf.Len() < w.max {
		remain := w.max - w.buf.Len()
		if len(data) > remain {
			_, _ = w.buf.Write(data[:remain])
		} else {
			_, _ = w.buf.Write(data)
		}
	}
	return w.ResponseWriter.Write(data)
}

func captureRequestBody(c *gin.Context, max int) string {
	if c == nil || c.Request == nil || c.Request.Body == nil {
		return ""
	}
	switch c.Request.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return ""
	}
	ct := strings.ToLower(c.GetHeader("Content-Type"))
	if strings.HasPrefix(ct, "multipart/form-data") {
		return "[multipart body omitted]"
	}

	limited := io.LimitReader(c.Request.Body, int64(max)+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return "[request body read error]"
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(raw))

	truncated := len(raw) > max
	if truncated {
		raw = raw[:max]
	}
	text := formatHTTPBodyForLog(string(raw), truncated)
	return text
}

func captureResponseBody(c *gin.Context, max int) string {
	if c == nil {
		return ""
	}
	val, ok := c.Get(responseBodyCaptureKey)
	if !ok {
		return ""
	}
	buf, ok := val.(*bytes.Buffer)
	if !ok || buf == nil {
		return ""
	}
	raw := buf.Bytes()
	truncated := len(raw) >= max
	return formatHTTPBodyForLog(string(raw), truncated)
}

func formatHTTPBodyForLog(body string, truncated bool) string {
	body = strings.TrimSpace(body)
	if body == "" {
		return ""
	}
	body = redactJSONBody(body)
	if truncated {
		body += "...[truncated]"
	}
	return body
}

func redactJSONBody(body string) string {
	if !json.Valid([]byte(body)) {
		return body
	}
	var parsed any
	if err := json.Unmarshal([]byte(body), &parsed); err != nil {
		return body
	}
	redactJSONValue(parsed)
	out, err := json.Marshal(parsed)
	if err != nil {
		return body
	}
	return string(out)
}

func redactJSONValue(v any) {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if isSensitiveField(k) {
				t[k] = "[REDACTED]"
				continue
			}
			redactJSONValue(val)
		}
	case []any:
		for i := range t {
			redactJSONValue(t[i])
		}
	}
}

func isSensitiveField(key string) bool {
	_, ok := sensitiveJSONFieldKeys[strings.ToLower(strings.TrimSpace(key))]
	return ok
}

const responseBodyCaptureKey = "middleware.http_response_body_capture"

func installResponseBodyCapture(c *gin.Context, max int) {
	buf := &bytes.Buffer{}
	c.Set(responseBodyCaptureKey, buf)
	c.Writer = &bodyCaptureWriter{
		ResponseWriter: c.Writer,
		buf:            buf,
		max:            max,
	}
}
