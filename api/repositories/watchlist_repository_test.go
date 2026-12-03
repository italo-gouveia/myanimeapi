package repositories_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myanimeapi/api/models"
)

func TestWatchlistRepository_GetByID(t *testing.T) {
	repo, db := newWatchlistRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "wla", Email: "wla@example.com", Password: "pass"}
	a := &models.Anime{Title: "Vinland Saga"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	entry := &models.WatchlistEntry{UserID: u.ID, AnimeID: a.ID, Status: models.WatchlistStatusWatching}
	require.NoError(t, db.Create(entry).Error)

	got, err := repo.GetByID(ctx, entry.ID)
	require.NoError(t, err)
	assert.Equal(t, entry.ID, got.(*models.WatchlistEntry).ID)
}

func TestWatchlistRepository_GetByID_NotFound(t *testing.T) {
	repo, _ := newWatchlistRepo(t)
	_, err := repo.GetByID(context.Background(), 9999)
	assert.Error(t, err)
}

func TestWatchlistRepository_GetAll(t *testing.T) {
	repo, db := newWatchlistRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "wlb", Email: "wlb@example.com", Password: "pass"}
	a1 := &models.Anime{Title: "Golden Kamuy"}
	a2 := &models.Anime{Title: "Made in Abyss"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a1).Error)
	require.NoError(t, db.Create(a2).Error)

	db.Create(&models.WatchlistEntry{UserID: u.ID, AnimeID: a1.ID, Status: models.WatchlistStatusCompleted})
	db.Create(&models.WatchlistEntry{UserID: u.ID, AnimeID: a2.ID, Status: models.WatchlistStatusPlanToWatch})

	items, total, err := repo.GetAll(ctx, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, items, 2)
}

func TestWatchlistRepository_Create(t *testing.T) {
	repo, db := newWatchlistRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "wlc", Email: "wlc@example.com", Password: "pass"}
	a := &models.Anime{Title: "Berserk"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	entry := &models.WatchlistEntry{UserID: u.ID, AnimeID: a.ID, Status: models.WatchlistStatusDropped}
	require.NoError(t, repo.Create(ctx, entry))
	assert.NotZero(t, entry.ID)
}

func TestWatchlistRepository_Create_InvalidType(t *testing.T) {
	repo, _ := newWatchlistRepo(t)
	err := repo.Create(context.Background(), "bad")
	assert.Error(t, err)
}

func TestWatchlistRepository_Update(t *testing.T) {
	repo, db := newWatchlistRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "wld", Email: "wld@example.com", Password: "pass"}
	a := &models.Anime{Title: "Neon Genesis"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	entry := &models.WatchlistEntry{UserID: u.ID, AnimeID: a.ID, Status: models.WatchlistStatusPlanToWatch}
	require.NoError(t, db.Create(entry).Error)

	entry.Status = models.WatchlistStatusCompleted
	require.NoError(t, repo.Update(ctx, entry))

	var got models.WatchlistEntry
	db.First(&got, entry.ID)
	assert.Equal(t, models.WatchlistStatusCompleted, got.Status)
}

func TestWatchlistRepository_Update_InvalidType(t *testing.T) {
	repo, _ := newWatchlistRepo(t)
	err := repo.Update(context.Background(), 42)
	assert.Error(t, err)
}

func TestWatchlistRepository_Delete(t *testing.T) {
	repo, db := newWatchlistRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "wle", Email: "wle@example.com", Password: "pass"}
	a := &models.Anime{Title: "Trigun Stampede"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	entry := &models.WatchlistEntry{UserID: u.ID, AnimeID: a.ID, Status: models.WatchlistStatusOnHold}
	require.NoError(t, db.Create(entry).Error)

	require.NoError(t, repo.Delete(ctx, entry.ID))

	var count int64
	db.Unscoped().Model(&models.WatchlistEntry{}).Where("id = ?", entry.ID).Count(&count)
	assert.Zero(t, count)
}

func TestWatchlistRepository_GetByUserID(t *testing.T) {
	repo, db := newWatchlistRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "wlf", Email: "wlf@example.com", Password: "pass"}
	a := &models.Anime{Title: "Carole and Tuesday"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)
	db.Create(&models.WatchlistEntry{UserID: u.ID, AnimeID: a.ID, Status: models.WatchlistStatusWatching})

	entries, err := repo.GetByUserID(ctx, u.ID)
	require.NoError(t, err)
	assert.Len(t, entries, 1)
}

func TestWatchlistRepository_GetByUserID_Empty(t *testing.T) {
	repo, _ := newWatchlistRepo(t)
	entries, err := repo.GetByUserID(context.Background(), 9999)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestWatchlistRepository_GetByUserAndAnime(t *testing.T) {
	repo, db := newWatchlistRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "wlg", Email: "wlg@example.com", Password: "pass"}
	a := &models.Anime{Title: "Ergo Proxy"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)
	db.Create(&models.WatchlistEntry{UserID: u.ID, AnimeID: a.ID, Status: models.WatchlistStatusCompleted})

	entry, err := repo.GetByUserAndAnime(ctx, u.ID, a.ID)
	require.NoError(t, err)
	assert.Equal(t, models.WatchlistStatusCompleted, entry.Status)
}

func TestWatchlistRepository_GetByUserAndAnime_NotFound(t *testing.T) {
	repo, _ := newWatchlistRepo(t)
	_, err := repo.GetByUserAndAnime(context.Background(), 999, 888)
	assert.Error(t, err)
}

func TestWatchlistRepository_UpsertByUserAndAnime_Create(t *testing.T) {
	repo, db := newWatchlistRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "wlh", Email: "wlh@example.com", Password: "pass"}
	a := &models.Anime{Title: "Planetes"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)

	entry, err := repo.UpsertByUserAndAnime(ctx, u.ID, a.ID, models.WatchlistStatusPlanToWatch)
	require.NoError(t, err)
	assert.NotZero(t, entry.ID)
	assert.Equal(t, models.WatchlistStatusPlanToWatch, entry.Status)
}

func TestWatchlistRepository_UpsertByUserAndAnime_Update(t *testing.T) {
	repo, db := newWatchlistRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "wli", Email: "wli@example.com", Password: "pass"}
	a := &models.Anime{Title: "Texhnolyze"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)
	db.Create(&models.WatchlistEntry{UserID: u.ID, AnimeID: a.ID, Status: models.WatchlistStatusPlanToWatch})

	entry, err := repo.UpsertByUserAndAnime(ctx, u.ID, a.ID, models.WatchlistStatusCompleted)
	require.NoError(t, err)
	assert.Equal(t, models.WatchlistStatusCompleted, entry.Status)
}

func TestWatchlistRepository_DeleteByUserAndAnime(t *testing.T) {
	repo, db := newWatchlistRepo(t)
	ctx := context.Background()

	u := &models.User{Username: "wlj", Email: "wlj@example.com", Password: "pass"}
	a := &models.Anime{Title: "Serial Experiments Lain"}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(a).Error)
	db.Create(&models.WatchlistEntry{UserID: u.ID, AnimeID: a.ID, Status: models.WatchlistStatusDropped})

	require.NoError(t, repo.DeleteByUserAndAnime(ctx, u.ID, a.ID))

	var count int64
	db.Unscoped().Model(&models.WatchlistEntry{}).Where("user_id = ? AND anime_id = ?", u.ID, a.ID).Count(&count)
	assert.Zero(t, count)
}
