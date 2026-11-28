package jikan

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	c := NewClient()
	assert.NotNil(t, c)
	assert.Equal(t, BaseURL, c.baseURL)
	assert.NotNil(t, c.http)
}

func TestGetTopAnime_Success(t *testing.T) {
	payload := TopAnimeResponse{
		Data: []AnimeEntry{
			{MALID: 1, Title: "Naruto", Episodes: 220, Score: 8.5},
		},
		Pagination: Pagination{LastVisiblePage: 1, HasNextPage: false},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Contains(t, r.URL.String(), "page=1")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()

	c := &Client{http: &http.Client{}, baseURL: srv.URL}
	result, err := c.GetTopAnime(context.Background(), 1)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result.Data, 1)
	assert.Equal(t, "Naruto", result.Data[0].Title)
	assert.False(t, result.Pagination.HasNextPage)
}

func TestGetTopAnime_RateLimited(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	c := &Client{http: &http.Client{}, baseURL: srv.URL}
	result, err := c.GetTopAnime(context.Background(), 1)
	assert.Nil(t, result)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "rate-limited")
}

func TestGetTopAnime_UnexpectedStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := &Client{http: &http.Client{}, baseURL: srv.URL}
	result, err := c.GetTopAnime(context.Background(), 1)
	assert.Nil(t, result)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestGetTopAnime_InvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not-json{{{"))
	}))
	defer srv.Close()

	c := &Client{http: &http.Client{}, baseURL: srv.URL}
	result, err := c.GetTopAnime(context.Background(), 1)
	assert.Nil(t, result)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "decode")
}

func TestGetTopAnime_RequestError(t *testing.T) {
	c := &Client{http: &http.Client{}, baseURL: "http://127.0.0.1:0"}
	result, err := c.GetTopAnime(context.Background(), 1)
	assert.Nil(t, result)
	require.Error(t, err)
}
