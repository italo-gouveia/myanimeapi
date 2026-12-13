package utils_test

import (
	"testing"

	"myanimeapi/internal/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRandomString_ValidLength(t *testing.T) {
	s, err := utils.GenerateRandomString(16)
	require.NoError(t, err)
	assert.Len(t, s, 16)
}

func TestGenerateRandomString_DifferentEachCall(t *testing.T) {
	a, err1 := utils.GenerateRandomString(32)
	b, err2 := utils.GenerateRandomString(32)
	require.NoError(t, err1)
	require.NoError(t, err2)
	assert.NotEqual(t, a, b)
}

func TestGenerateRandomString_ZeroLength(t *testing.T) {
	_, err := utils.GenerateRandomString(0)
	assert.EqualError(t, err, "length must be greater than 0")
}

func TestGenerateRandomString_NegativeLength(t *testing.T) {
	_, err := utils.GenerateRandomString(-1)
	assert.Error(t, err)
}

func TestGenerateRandomString_SmallLength(t *testing.T) {
	s, err := utils.GenerateRandomString(8)
	require.NoError(t, err)
	assert.Len(t, s, 8)
}
