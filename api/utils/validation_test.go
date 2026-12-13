package utils_test

import (
	"testing"

	"myanimeapi/api/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---- ValidateID -------------------------------------------------------------

func TestValidateID_Valid(t *testing.T) {
	id, err := utils.ValidateID("1")
	require.NoError(t, err)
	assert.Equal(t, uint(1), id)
}

func TestValidateID_LargeValid(t *testing.T) {
	id, err := utils.ValidateID("999999")
	require.NoError(t, err)
	assert.Equal(t, uint(999999), id)
}

func TestValidateID_Zero(t *testing.T) {
	_, err := utils.ValidateID("0")
	assert.EqualError(t, err, "invalid ID: must be a positive number")
}

func TestValidateID_Negative(t *testing.T) {
	_, err := utils.ValidateID("-5")
	assert.EqualError(t, err, "invalid ID format")
}

func TestValidateID_NonNumeric(t *testing.T) {
	_, err := utils.ValidateID("abc")
	assert.EqualError(t, err, "invalid ID format")
}

func TestValidateID_Empty(t *testing.T) {
	_, err := utils.ValidateID("")
	assert.Error(t, err)
}

// ---- ValidatePagination -----------------------------------------------------

func TestValidatePagination_Defaults(t *testing.T) {
	page, limit, err := utils.ValidatePagination("", "", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, 1, page)
	assert.Equal(t, 10, limit)
}

func TestValidatePagination_CustomValues(t *testing.T) {
	page, limit, err := utils.ValidatePagination("2", "50", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, 2, page)
	assert.Equal(t, 50, limit)
}

func TestValidatePagination_InvalidPage(t *testing.T) {
	_, _, err := utils.ValidatePagination("abc", "", 1, 10)
	assert.Error(t, err)
}

func TestValidatePagination_ZeroPage(t *testing.T) {
	_, _, err := utils.ValidatePagination("0", "", 1, 10)
	assert.Error(t, err)
}

func TestValidatePagination_InvalidLimit(t *testing.T) {
	_, _, err := utils.ValidatePagination("1", "abc", 1, 10)
	assert.Error(t, err)
}

func TestValidatePagination_LimitTooHigh(t *testing.T) {
	_, _, err := utils.ValidatePagination("1", "101", 1, 10)
	assert.Error(t, err)
}

func TestValidatePagination_LimitZero(t *testing.T) {
	_, _, err := utils.ValidatePagination("1", "0", 1, 10)
	assert.Error(t, err)
}

func TestValidatePagination_MaxLimit(t *testing.T) {
	page, limit, err := utils.ValidatePagination("1", "100", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, 1, page)
	assert.Equal(t, 100, limit)
}
