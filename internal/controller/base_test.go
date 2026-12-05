package controller

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
)

func tPreparePostRequest(url string, body any) *http.Request {
	jsonBody, _ := json.Marshal(body)

	return httptest.NewRequest(http.MethodPost, url, bytes.NewReader(jsonBody))
}

func tPrepareGetRequest(url string) *http.Request {
	return httptest.NewRequest(http.MethodGet, url, nil)
}

func tPreparePutRequest(url string, body any) *http.Request {
	jsonBody, _ := json.Marshal(body)
	return httptest.NewRequest(http.MethodPut, url, bytes.NewReader(jsonBody))
}

func tPreparePatchRequest(url string, body any) *http.Request {
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPatch, url, bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func tPrepareDeleteRequest(url string) *http.Request {
	return httptest.NewRequest(http.MethodDelete, url, nil)
}

func tJSONBody(body any) *bytes.Reader {
	jsonBody, _ := json.Marshal(body)
	return bytes.NewReader(jsonBody)
}

func tPrepareResponse(buffer *bytes.Buffer, response any) {
	responseBytes, _ := io.ReadAll(buffer)

	_ = json.Unmarshal(responseBytes, &response)
}
