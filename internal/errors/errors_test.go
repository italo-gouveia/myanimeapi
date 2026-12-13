package errors_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	apperrors "myanimeapi/internal/errors"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---- AppError ---------------------------------------------------------------

func TestAppError_Error_WithDetails(t *testing.T) {
	e := &apperrors.AppError{Message: "bad input", Details: "field X is required"}
	assert.Equal(t, "bad input: field X is required", e.Error())
}

func TestAppError_Error_NoDetails(t *testing.T) {
	e := &apperrors.AppError{Message: "not found"}
	assert.Equal(t, "not found", e.Error())
}

func TestNewError(t *testing.T) {
	inner := apperrors.NewError(apperrors.ErrInvalidInput, "msg", "details", http.StatusBadRequest, map[string]interface{}{"k": "v"}, nil)
	assert.Equal(t, apperrors.ErrInvalidInput, inner.Code)
	assert.Equal(t, "msg", inner.Message)
	assert.Equal(t, "details", inner.Details)
	assert.Equal(t, http.StatusBadRequest, inner.StatusCode)
	assert.Equal(t, "v", inner.Context["k"])
}

// ---- NewErrorResponse -------------------------------------------------------

func TestNewErrorResponse(t *testing.T) {
	r := apperrors.NewErrorResponse("code", "message", "details")
	assert.Equal(t, "code", r.Error.Code)
	assert.Equal(t, "message", r.Error.Message)
	assert.Equal(t, "details", r.Error.Details)
}

func TestNewErrorResponse_EmptyDetails(t *testing.T) {
	r := apperrors.NewErrorResponse("code", "msg", "")
	assert.Empty(t, r.Error.Details)
}

// ---- WriteErrorResponse -----------------------------------------------------

func TestWriteErrorResponse(t *testing.T) {
	w := httptest.NewRecorder()
	apperrors.WriteErrorResponse(w, http.StatusBadRequest, "ERR-001", "bad input", "details", map[string]interface{}{"field": "title"})

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var resp apperrors.ErrorResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, "ERR-001", resp.Error.Code)
	assert.Equal(t, "bad input", resp.Error.Message)
	assert.Equal(t, "details", resp.Error.Details)
	assert.Equal(t, "title", resp.Error.Context["field"])
}

func TestWriteErrorResponse_NoContext(t *testing.T) {
	w := httptest.NewRecorder()
	apperrors.WriteErrorResponse(w, http.StatusInternalServerError, apperrors.ErrInternalServer, "server error", "", nil)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ---- WriteAppErrorResponse --------------------------------------------------

func TestWriteAppErrorResponse_AppError(t *testing.T) {
	e := apperrors.NewError(apperrors.ErrInvalidInput, "bad input", "details", http.StatusBadRequest, nil, nil)
	w := httptest.NewRecorder()
	apperrors.WriteAppErrorResponse(w, e)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp apperrors.ErrorResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, apperrors.ErrInvalidInput, resp.Error.Code)
}

func TestWriteAppErrorResponse_NotFoundError(t *testing.T) {
	e := apperrors.NewNotFoundError("Anime", "42", apperrors.ErrResourceNotFound)
	w := httptest.NewRecorder()
	apperrors.WriteAppErrorResponse(w, e)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestWriteAppErrorResponse_ValidationError(t *testing.T) {
	e := apperrors.NewValidationError("title", "is required", apperrors.ErrValidationFailed)
	w := httptest.NewRecorder()
	apperrors.WriteAppErrorResponse(w, e)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestWriteAppErrorResponse_UnknownError(t *testing.T) {
	w := httptest.NewRecorder()
	apperrors.WriteAppErrorResponse(w, assert.AnError)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ---- NotFoundError ----------------------------------------------------------

func TestNotFoundError_Error_WithID(t *testing.T) {
	e := apperrors.NewNotFoundError("Anime", "123", apperrors.ErrResourceNotFound)
	assert.Equal(t, "Anime with ID '123' not found", e.Error())
}

func TestNotFoundError_Error_WithoutID(t *testing.T) {
	e := apperrors.NewNotFoundError("Genre", "", apperrors.ErrResourceNotFound)
	assert.Equal(t, "Genre not found", e.Error())
}

// ---- ValidationError --------------------------------------------------------

func TestNewValidationError(t *testing.T) {
	e := apperrors.NewValidationError("email", "is invalid", apperrors.ErrValidationFailed)
	assert.Contains(t, e.Error(), "email")
	assert.Contains(t, e.Error(), "is invalid")
	assert.Equal(t, apperrors.ErrValidationFailed, e.Code)
}

func TestNewValidationErrors(t *testing.T) {
	errs := map[string]string{"name": "required", "email": "invalid"}
	e := apperrors.NewValidationErrors(errs, apperrors.ErrValidationFailed)
	msg := e.Error()
	assert.Contains(t, msg, "name")
	assert.Contains(t, msg, "email")
}

// ---- Is* helpers ------------------------------------------------------------

func TestIsUnauthorized(t *testing.T) {
	unauth := apperrors.NewError(apperrors.ErrUnauthorized, "unauth", "", http.StatusUnauthorized, nil, nil)
	assert.True(t, apperrors.IsUnauthorized(unauth))

	other := apperrors.NewError(apperrors.ErrInvalidInput, "bad", "", http.StatusBadRequest, nil, nil)
	assert.False(t, apperrors.IsUnauthorized(other))
	assert.False(t, apperrors.IsUnauthorized(assert.AnError))
}

func TestIsForbidden(t *testing.T) {
	forbidden := apperrors.NewError(apperrors.ErrForbidden, "forbidden", "", http.StatusForbidden, nil, nil)
	assert.True(t, apperrors.IsForbidden(forbidden))
	assert.False(t, apperrors.IsForbidden(assert.AnError))
}

func TestIsNotFound(t *testing.T) {
	nfe := apperrors.NewNotFoundError("User", "1", apperrors.ErrResourceNotFound)
	assert.True(t, apperrors.IsNotFound(nfe))
	assert.False(t, apperrors.IsNotFound(assert.AnError))
}

func TestIsInvalidInput(t *testing.T) {
	inv := apperrors.NewError(apperrors.ErrInvalidInput, "invalid", "", http.StatusBadRequest, nil, nil)
	assert.True(t, apperrors.IsInvalidInput(inv))
	assert.False(t, apperrors.IsInvalidInput(assert.AnError))
}
