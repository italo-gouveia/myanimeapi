package repositories_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myanimeapi/api/models"
)

func seedReviewFixtures(t *testing.T, db interface{ Create(interface{}) interface{ Error() error } }) {}

func makeUserAndAnime(t *testing.T, db interface {
	Create(value interface{}) *interface{ Error() error }
}) {}

func TestReviewRepository_GetByID(t *testing.T) {
	repo, db := newReviewRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "reva", Email: "reva@example.com", Password: "pass"}
	a := &models.Anime{Title: "Steins;Gate"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	r := &models.Review{UserID: u.ID, AnimeID: a.ID, Content: "Masterpiece", Rating: 10}
	require.NoError(t, db.Create(r).Error)

	got, err := repo.GetByID(ctx, r.ID)
	require.NoError(t, err)
	assert.Equal(t, r.ID, got.(*models.Review).ID)
}

func TestReviewRepository_GetByID_NotFound(t *testing.T) {
	repo, _ := newReviewRepo(t)
	_, err := repo.GetByID(context.Background(), 9999)
	assert.Error(t, err)
}

func TestReviewRepository_GetAll(t *testing.T) {
	repo, db := newReviewRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "revb", Email: "revb@example.com", Password: "pass"}
	a := &models.Anime{Title: "FMAB"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	db.Create(&models.Review{UserID: u.ID, AnimeID: a.ID, Content: "Great", Rating: 9})
	db.Create(&models.Review{UserID: u.ID, AnimeID: a.ID, Content: "Amazing", Rating: 10})

	items, total, err := repo.GetAll(ctx, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, items, 2)
}

func TestReviewRepository_Create(t *testing.T) {
	repo, db := newReviewRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "revc", Email: "revc@example.com", Password: "pass"}
	a := &models.Anime{Title: "Cowboy Bebop"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	r := &models.Review{UserID: u.ID, AnimeID: a.ID, Content: "Jazz!", Rating: 10}
	require.NoError(t, repo.Create(ctx, r))
	assert.NotZero(t, r.ID)
}

func TestReviewRepository_Create_InvalidType(t *testing.T) {
	repo, _ := newReviewRepo(t)
	err := repo.Create(context.Background(), "bad")
	assert.Error(t, err)
}

func TestReviewRepository_Update(t *testing.T) {
	repo, db := newReviewRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "revd", Email: "revd@example.com", Password: "pass"}
	a := &models.Anime{Title: "Trigun"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	r := &models.Review{UserID: u.ID, AnimeID: a.ID, Content: "Good", Rating: 7}
	require.NoError(t, db.Create(r).Error)

	r.Rating = 9
	require.NoError(t, repo.Update(ctx, r))

	var got models.Review
	db.First(&got, r.ID)
	assert.Equal(t, 9, got.Rating)
}

func TestReviewRepository_Update_InvalidType(t *testing.T) {
	repo, _ := newReviewRepo(t)
	err := repo.Update(context.Background(), 42)
	assert.Error(t, err)
}

func TestReviewRepository_Delete(t *testing.T) {
	repo, db := newReviewRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "reve", Email: "reve@example.com", Password: "pass"}
	a := &models.Anime{Title: "Kill la Kill"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	r := &models.Review{UserID: u.ID, AnimeID: a.ID, Content: "Decent", Rating: 7}
	require.NoError(t, db.Create(r).Error)

	require.NoError(t, repo.Delete(ctx, r.ID))

	var count int64
	db.Unscoped().Model(&models.Review{}).Where("id = ?", r.ID).Count(&count)
	assert.Zero(t, count)
}

func TestReviewRepository_GetByUserID(t *testing.T) {
	repo, db := newReviewRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "revf", Email: "revf@example.com", Password: "pass"}
	a := &models.Anime{Title: "Soul Eater"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	db.Create(&models.Review{UserID: u.ID, AnimeID: a.ID, Content: "Fun", Rating: 8})

	reviews, total, err := repo.GetByUserID(ctx, u.ID, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, reviews, 1)
}

func TestReviewRepository_GetByAnimeID(t *testing.T) {
	repo, db := newReviewRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "revg", Email: "revg@example.com", Password: "pass"}
	a := &models.Anime{Title: "Black Clover"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	db.Create(&models.Review{UserID: u.ID, AnimeID: a.ID, Content: "Magic!", Rating: 7})

	reviews, total, err := repo.GetByAnimeID(ctx, a.ID, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, reviews, 1)
}

func TestReviewRepository_GetByUserAndAnime(t *testing.T) {
	repo, db := newReviewRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "revh", Email: "revh@example.com", Password: "pass"}
	a := &models.Anime{Title: "Toradora"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	db.Create(&models.Review{UserID: u.ID, AnimeID: a.ID, Content: "Cute", Rating: 9})

	rev, err := repo.GetByUserAndAnime(ctx, u.ID, a.ID)
	require.NoError(t, err)
	assert.Equal(t, u.ID, rev.UserID)
	assert.Equal(t, a.ID, rev.AnimeID)
}

func TestReviewRepository_GetByUserAndAnime_NotFound(t *testing.T) {
	repo, _ := newReviewRepo(t)
	_, err := repo.GetByUserAndAnime(context.Background(), 999, 888)
	assert.Error(t, err)
}
