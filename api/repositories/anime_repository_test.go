package repositories_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myanimeapi/api/models"
)

func TestAnimeRepository_GetByID(t *testing.T) {
	repo, db := newAnimeRepoFull(t)
	ctx := context.Background()

	a := &models.Anime{Title: "Naruto", Description: "Ninja story"}
	require.NoError(t, db.Create(a).Error)

	got, err := repo.GetByID(ctx, a.ID)
	require.NoError(t, err)
	assert.Equal(t, "Naruto", got.(*models.Anime).Title)
}

func TestAnimeRepository_GetByID_NotFound(t *testing.T) {
	repo, _ := newAnimeRepoFull(t)
	_, err := repo.GetByID(context.Background(), 9999)
	assert.Error(t, err)
}

func TestAnimeRepository_GetAll(t *testing.T) {
	repo, db := newAnimeRepoFull(t)
	ctx := context.Background()

	db.Create(&models.Anime{Title: "One Piece", Description: "Pirates"})
	db.Create(&models.Anime{Title: "Bleach", Description: "Soul reapers"})

	items, total, err := repo.GetAll(ctx, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, items, 2)
}

func TestAnimeRepository_GetAll_Pagination(t *testing.T) {
	repo, db := newAnimeRepoFull(t)
	ctx := context.Background()

	for _, t2 := range []string{"A", "B", "C", "D", "E"} {
		db.Create(&models.Anime{Title: t2})
	}

	items, total, err := repo.GetAll(ctx, 2, 2)
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Len(t, items, 2)
}

func TestAnimeRepository_Create(t *testing.T) {
	repo, _ := newAnimeRepoFull(t)
	ctx := context.Background()

	a := &models.Anime{Title: "FMA", Description: "Alchemist brothers"}
	require.NoError(t, repo.Create(ctx, a))
	assert.NotZero(t, a.ID)
}

func TestAnimeRepository_Create_InvalidType(t *testing.T) {
	repo, _ := newAnimeRepoFull(t)
	err := repo.Create(context.Background(), "not-anime")
	assert.Error(t, err)
}

func TestAnimeRepository_Update(t *testing.T) {
	repo, db := newAnimeRepoFull(t)
	ctx := context.Background()

	a := &models.Anime{Title: "Old Title", Description: "desc"}
	require.NoError(t, db.Create(a).Error)

	a.Title = "New Title"
	require.NoError(t, repo.Update(ctx, a))

	var got models.Anime
	db.First(&got, a.ID)
	assert.Equal(t, "New Title", got.Title)
}

func TestAnimeRepository_Update_InvalidType(t *testing.T) {
	repo, _ := newAnimeRepoFull(t)
	err := repo.Update(context.Background(), 42)
	assert.Error(t, err)
}

func TestAnimeRepository_Delete(t *testing.T) {
	repo, db := newAnimeRepoFull(t)
	ctx := context.Background()

	a := &models.Anime{Title: "To Delete"}
	require.NoError(t, db.Create(a).Error)

	require.NoError(t, repo.Delete(ctx, a.ID))

	var count int64
	db.Unscoped().Model(&models.Anime{}).Where("id = ?", a.ID).Count(&count)
	assert.Zero(t, count)
}

func TestAnimeRepository_GetByTitle(t *testing.T) {
	repo, db := newAnimeRepoFull(t)
	ctx := context.Background()

	db.Create(&models.Anime{Title: "Attack on Titan"})
	db.Create(&models.Anime{Title: "My Hero Academia"})

	animes, total, err := repo.GetByTitle(ctx, "titan", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, animes, 1)
}

func TestAnimeRepository_GetByTitle_Empty(t *testing.T) {
	repo, _ := newAnimeRepoFull(t)
	animes, total, err := repo.GetByTitle(context.Background(), "zzznomatch", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Empty(t, animes)
}

func TestAnimeRepository_GetByGenre(t *testing.T) {
	repo, db := newAnimeRepoFull(t)
	ctx := context.Background()

	g := &models.Genre{Name: "Action"}
	require.NoError(t, db.Create(g).Error)

	a := &models.Anime{Title: "Demon Slayer", Description: "Demons", Genres: []models.Genre{*g}}
	require.NoError(t, db.Create(a).Error)

	animes, total, err := repo.GetByGenre(ctx, "Action", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, animes, 1)
}

func TestAnimeRepository_GetByGenre_NoMatch(t *testing.T) {
	repo, _ := newAnimeRepoFull(t)
	animes, total, err := repo.GetByGenre(context.Background(), "NoSuchGenre", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Empty(t, animes)
}

func TestAnimeRepository_GetReviewsForAnime(t *testing.T) {
	repo, db := newAnimeRepoFull(t)
	ctx := context.Background()

	u := &models.User{Username: "reviewer", Email: "rev@example.com", Password: "pass"}
	require.NoError(t, db.Create(u).Error)

	a := &models.Anime{Title: "Cowboy Bebop"}
	require.NoError(t, db.Create(a).Error)

	db.Create(&models.Review{UserID: u.ID, AnimeID: a.ID, Content: "Great!", Rating: 10})

	reviews, total, err := repo.GetReviewsForAnime(ctx, a.ID, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, reviews, 1)
}
