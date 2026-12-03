package repositories_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myanimeapi/api/models"
)

func seedFavUser(t *testing.T, db interface {
	Create(value interface{}) interface{ Error() error }
}, username, email string) {}

func TestFavoriteRepository_GetByID(t *testing.T) {
	repo, db := newFavoriteRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "fava", Email: "fava@example.com", Password: "pass"}
	a := &models.Anime{Title: "Spirited Away"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	f := &models.Favorite{UserID: u.ID, AnimeID: a.ID}
	require.NoError(t, db.Create(f).Error)

	got, err := repo.GetByID(ctx, f.ID)
	require.NoError(t, err)
	assert.Equal(t, f.ID, got.(*models.Favorite).ID)
}

func TestFavoriteRepository_GetByID_NotFound(t *testing.T) {
	repo, _ := newFavoriteRepo(t)
	_, err := repo.GetByID(context.Background(), 9999)
	assert.Error(t, err)
}

func TestFavoriteRepository_GetAll(t *testing.T) {
	repo, db := newFavoriteRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "favb", Email: "favb@example.com", Password: "pass"}
	a1 := &models.Anime{Title: "Princess Mononoke"}
	a2 := &models.Anime{Title: "Howls Moving Castle"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a1).Error)
	require.NoError(t, db.Create(a2).Error)

	db.Create(&models.Favorite{UserID: u.ID, AnimeID: a1.ID})
	db.Create(&models.Favorite{UserID: u.ID, AnimeID: a2.ID})

	items, total, err := repo.GetAll(ctx, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, items, 2)
}

func TestFavoriteRepository_Create(t *testing.T) {
	repo, db := newFavoriteRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "favc", Email: "favc@example.com", Password: "pass"}
	a := &models.Anime{Title: "Grave of the Fireflies"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	f := &models.Favorite{UserID: u.ID, AnimeID: a.ID}
	require.NoError(t, repo.Create(ctx, f))
	assert.NotZero(t, f.ID)
}

func TestFavoriteRepository_Create_InvalidType(t *testing.T) {
	repo, _ := newFavoriteRepo(t)
	err := repo.Create(context.Background(), "bad")
	assert.Error(t, err)
}

func TestFavoriteRepository_Update(t *testing.T) {
	repo, db := newFavoriteRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "favd", Email: "favd@example.com", Password: "pass"}
	a := &models.Anime{Title: "Paprika"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	f := &models.Favorite{UserID: u.ID, AnimeID: a.ID}
	require.NoError(t, db.Create(f).Error)

	// Update is a Save — just verify it doesn't error.
	require.NoError(t, repo.Update(ctx, f))
}

func TestFavoriteRepository_Update_InvalidType(t *testing.T) {
	repo, _ := newFavoriteRepo(t)
	err := repo.Update(context.Background(), 42)
	assert.Error(t, err)
}

func TestFavoriteRepository_Delete(t *testing.T) {
	repo, db := newFavoriteRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "fave", Email: "fave@example.com", Password: "pass"}
	a := &models.Anime{Title: "Nausicaa"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	f := &models.Favorite{UserID: u.ID, AnimeID: a.ID}
	require.NoError(t, db.Create(f).Error)

	require.NoError(t, repo.Delete(ctx, f.ID))

	var count int64
	db.Unscoped().Model(&models.Favorite{}).Where("id = ?", f.ID).Count(&count)
	assert.Zero(t, count)
}

func TestFavoriteRepository_GetByUserID(t *testing.T) {
	repo, db := newFavoriteRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "favf", Email: "favf@example.com", Password: "pass"}
	a := &models.Anime{Title: "Castle in the Sky"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)
	db.Create(&models.Favorite{UserID: u.ID, AnimeID: a.ID})

	favs, err := repo.GetByUserID(ctx, u.ID)
	require.NoError(t, err)
	assert.Len(t, favs, 1)
}

func TestFavoriteRepository_GetByUserID_Empty(t *testing.T) {
	repo, _ := newFavoriteRepo(t)
	favs, err := repo.GetByUserID(context.Background(), 9999)
	require.NoError(t, err)
	assert.Empty(t, favs)
}

func TestFavoriteRepository_GetByUserAndAnime(t *testing.T) {
	repo, db := newFavoriteRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "favg", Email: "favg@example.com", Password: "pass"}
	a := &models.Anime{Title: "Kiki's Delivery Service"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)
	db.Create(&models.Favorite{UserID: u.ID, AnimeID: a.ID})

	fav, err := repo.GetByUserAndAnime(ctx, u.ID, a.ID)
	require.NoError(t, err)
	assert.Equal(t, u.ID, fav.UserID)
}

func TestFavoriteRepository_GetByUserAndAnime_NotFound(t *testing.T) {
	repo, _ := newFavoriteRepo(t)
	_, err := repo.GetByUserAndAnime(context.Background(), 999, 888)
	assert.Error(t, err)
}

func TestFavoriteRepository_DeleteByUserAndAnime(t *testing.T) {
	repo, db := newFavoriteRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "favh", Email: "favh@example.com", Password: "pass"}
	a := &models.Anime{Title: "My Neighbor Totoro"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)
	db.Create(&models.Favorite{UserID: u.ID, AnimeID: a.ID})

	require.NoError(t, repo.DeleteByUserAndAnime(ctx, u.ID, a.ID))

	var count int64
	db.Unscoped().Model(&models.Favorite{}).Where("user_id = ? AND anime_id = ?", u.ID, a.ID).Count(&count)
	assert.Zero(t, count)
}
