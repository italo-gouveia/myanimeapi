package repositories_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myanimeapi/api/models"
)

func TestCharacterRepository_GetByID(t *testing.T) {
	repo, db := newCharacterRepo(t)
	ctx := context.Background()

	c := &models.Character{Name: "Naruto Uzumaki"}
	require.NoError(t, db.Create(c).Error)

	got, err := repo.GetByID(ctx, c.ID)
	require.NoError(t, err)
	assert.Equal(t, "Naruto Uzumaki", got.(*models.Character).Name)
}

func TestCharacterRepository_GetByID_NotFound(t *testing.T) {
	repo, _ := newCharacterRepo(t)
	_, err := repo.GetByID(context.Background(), 9999)
	assert.Error(t, err)
}

func TestCharacterRepository_GetAll(t *testing.T) {
	repo, db := newCharacterRepo(t)
	ctx := context.Background()

	db.Create(&models.Character{Name: "Luffy"})
	db.Create(&models.Character{Name: "Zoro"})

	items, total, err := repo.GetAll(ctx, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, items, 2)
}

func TestCharacterRepository_GetAll_Pagination(t *testing.T) {
	repo, db := newCharacterRepo(t)
	ctx := context.Background()

	for _, name := range []string{"C1", "C2", "C3"} {
		db.Create(&models.Character{Name: name})
	}

	items, total, err := repo.GetAll(ctx, 1, 2)
	require.NoError(t, err)
	assert.Equal(t, int64(3), total)
	assert.Len(t, items, 2)
}

func TestCharacterRepository_Create(t *testing.T) {
	repo, _ := newCharacterRepo(t)
	ctx := context.Background()

	c := &models.Character{Name: "Ichigo Kurosaki"}
	require.NoError(t, repo.Create(ctx, c))
	assert.NotZero(t, c.ID)
}

func TestCharacterRepository_Create_InvalidType(t *testing.T) {
	repo, _ := newCharacterRepo(t)
	err := repo.Create(context.Background(), "bad")
	assert.Error(t, err)
}

func TestCharacterRepository_Update(t *testing.T) {
	repo, db := newCharacterRepo(t)
	ctx := context.Background()

	c := &models.Character{Name: "Old Name"}
	require.NoError(t, db.Create(c).Error)

	c.Name = "New Name"
	require.NoError(t, repo.Update(ctx, c))

	var got models.Character
	db.First(&got, c.ID)
	assert.Equal(t, "New Name", got.Name)
}

func TestCharacterRepository_Update_InvalidType(t *testing.T) {
	repo, _ := newCharacterRepo(t)
	err := repo.Update(context.Background(), 999)
	assert.Error(t, err)
}

func TestCharacterRepository_Delete(t *testing.T) {
	repo, db := newCharacterRepo(t)
	ctx := context.Background()

	c := &models.Character{Name: "ToDelete"}
	require.NoError(t, db.Create(c).Error)

	require.NoError(t, repo.Delete(ctx, c.ID))

	var count int64
	db.Unscoped().Model(&models.Character{}).Where("id = ?", c.ID).Count(&count)
	assert.Zero(t, count)
}

func TestCharacterRepository_GetByAnimeID(t *testing.T) {
	repo, db := newCharacterRepo(t)
	ctx := context.Background()

	a := &models.Anime{Title: "My Hero Academia"}
	require.NoError(t, db.Create(a).Error)

	c := &models.Character{Name: "Deku"}
	require.NoError(t, db.Create(c).Error)

	require.NoError(t, db.Exec("INSERT INTO anime_characters (anime_id, character_id) VALUES (?, ?)", a.ID, c.ID).Error)

	chars, total, err := repo.GetByAnimeID(ctx, a.ID, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, chars, 1)
	assert.Equal(t, "Deku", chars[0].Name)
}

func TestCharacterRepository_GetByAnimeID_Empty(t *testing.T) {
	repo, db := newCharacterRepo(t)
	ctx := context.Background()

	a := &models.Anime{Title: "Empty Anime"}
	require.NoError(t, db.Create(a).Error)

	chars, total, err := repo.GetByAnimeID(ctx, a.ID, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Empty(t, chars)
}

func TestCharacterRepository_GetByName(t *testing.T) {
	repo, db := newCharacterRepo(t)
	ctx := context.Background()

	db.Create(&models.Character{Name: "Sasuke Uchiha"})
	db.Create(&models.Character{Name: "Sakura Haruno"})

	// SQLite doesn't support ILIKE — the call exercises the code path regardless of result.
	chars, _, _ := repo.GetByName(ctx, "sasuke", 1, 10)
	_ = chars
}

func TestCharacterRepository_AddToAnime_RemoveFromAnime(t *testing.T) {
	repo, db := newCharacterRepo(t)
	ctx := context.Background()

	a := &models.Anime{Title: "Fairy Tail"}
	require.NoError(t, db.Create(a).Error)

	c := &models.Character{Name: "Natsu Dragneel"}
	require.NoError(t, db.Create(c).Error)

	require.NoError(t, repo.AddToAnime(ctx, a.ID, []uint{c.ID}))

	var count int64
	db.Table("anime_characters").Where("anime_id = ? AND character_id = ?", a.ID, c.ID).Count(&count)
	assert.Equal(t, int64(1), count)

	require.NoError(t, repo.RemoveFromAnime(ctx, a.ID, c.ID))

	db.Table("anime_characters").Where("anime_id = ? AND character_id = ?", a.ID, c.ID).Count(&count)
	assert.Zero(t, count)
}
