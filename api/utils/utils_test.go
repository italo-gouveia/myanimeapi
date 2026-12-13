package utils_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"myanimeapi/api/middleware"
	"myanimeapi/api/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---- ParseUint --------------------------------------------------------------

func TestParseUint_Valid(t *testing.T) {
	v, err := utils.ParseUint("42")
	require.NoError(t, err)
	assert.Equal(t, uint(42), v)
}

func TestParseUint_Zero(t *testing.T) {
	v, err := utils.ParseUint("0")
	require.NoError(t, err)
	assert.Equal(t, uint(0), v)
}

func TestParseUint_Invalid(t *testing.T) {
	_, err := utils.ParseUint("abc")
	assert.Error(t, err)
}

func TestParseUint_Negative(t *testing.T) {
	_, err := utils.ParseUint("-1")
	assert.Error(t, err)
}

// ---- WriteErrorResponse -----------------------------------------------------

func TestWriteErrorResponse(t *testing.T) {
	w := httptest.NewRecorder()
	utils.WriteErrorResponse(w, http.StatusBadRequest, "bad input")

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var body map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, "bad input", body["error"])
}

func TestWriteErrorResponse_InternalError(t *testing.T) {
	w := httptest.NewRecorder()
	utils.WriteErrorResponse(w, http.StatusInternalServerError, "server error")
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ---- WriteJSONResponse ------------------------------------------------------

func TestWriteJSONResponse(t *testing.T) {
	w := httptest.NewRecorder()
	payload := map[string]int{"count": 5}
	utils.WriteJSONResponse(w, http.StatusOK, payload)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var body map[string]int
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, 5, body["count"])
}

func TestWriteJSONResponse_Created(t *testing.T) {
	w := httptest.NewRecorder()
	utils.WriteJSONResponse(w, http.StatusCreated, map[string]string{"id": "1"})
	assert.Equal(t, http.StatusCreated, w.Code)
}

// ---- GetPaginationParams ----------------------------------------------------

func TestGetPaginationParams_Defaults(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	page, limit := utils.GetPaginationParams(req)
	assert.Equal(t, 1, page)
	assert.Equal(t, 10, limit)
}

func TestGetPaginationParams_CustomValues(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/?page=3&limit=25", nil)
	page, limit := utils.GetPaginationParams(req)
	assert.Equal(t, 3, page)
	assert.Equal(t, 25, limit)
}

func TestGetPaginationParams_InvalidPage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/?page=abc", nil)
	page, limit := utils.GetPaginationParams(req)
	assert.Equal(t, 1, page)
	assert.Equal(t, 10, limit)
}

func TestGetPaginationParams_ZeroPage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/?page=0&limit=0", nil)
	page, limit := utils.GetPaginationParams(req)
	assert.Equal(t, 1, page)
	assert.Equal(t, 10, limit)
}

// ---- GetRequestID -----------------------------------------------------------

func TestGetRequestID_Present(t *testing.T) {
	ctx := context.WithValue(context.Background(), middleware.RequestIDContextKey, "req-123")
	assert.Equal(t, "req-123", utils.GetRequestID(ctx))
}

func TestGetRequestID_Missing(t *testing.T) {
	assert.Empty(t, utils.GetRequestID(context.Background()))
}
