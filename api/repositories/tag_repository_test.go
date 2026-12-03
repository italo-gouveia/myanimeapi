package repositories_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myanimeapi/api/models"
)

func TestTagRepository_GetByID(t *testing.T) {
	repo, db := newTagRepo(t)
	ctx := context.Background()

	tag := &models.Tag{Name: "Shounen"}
	require.NoError(t, db.Create(tag).Error)

	got, err := repo.GetByID(ctx, tag.ID)
	require.NoError(t, err)
	assert.Equal(t, "Shounen", got.(*models.Tag).Name)
}

func TestTagRepository_GetByID_NotFound(t *testing.T) {
	repo, _ := newTagRepo(t)
	_, err := repo.GetByID(context.Background(), 9999)
	assert.Error(t, err)
}

func TestTagRepository_GetAll(t *testing.T) {
	repo, db := newTagRepo(t)
	ctx := context.Background()

	db.Create(&models.Tag{Name: "Seinen"})
	db.Create(&models.Tag{Name: "Josei"})

	items, total, err := repo.GetAll(ctx, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, items, 2)
}

func TestTagRepository_GetAll_Pagination(t *testing.T) {
	repo, db := newTagRepo(t)
	ctx := context.Background()

	for _, name := range []string{"Tag1", "Tag2", "Tag3"} {
		db.Create(&models.Tag{Name: name})
	}

	items, total, err := repo.GetAll(ctx, 1, 2)
	require.NoError(t, err)
	assert.Equal(t, int64(3), total)
	assert.Len(t, items, 2)
}

func TestTagRepository_Create(t *testing.T) {
	repo, _ := newTagRepo(t)
	ctx := context.Background()

	tag := &models.Tag{Name: "Ecchi"}
	require.NoError(t, repo.Create(ctx, tag))
	assert.NotZero(t, tag.ID)
}

func TestTagRepository_Create_InvalidType(t *testing.T) {
	repo, _ := newTagRepo(t)
	err := repo.Create(context.Background(), "bad-type")
	assert.Error(t, err)
}

func TestTagRepository_Update(t *testing.T) {
	repo, db := newTagRepo(t)
	ctx := context.Background()

	tag := &models.Tag{Name: "Harem"}
	require.NoError(t, db.Create(tag).Error)

	tag.Name = "Reverse Harem"
	require.NoError(t, repo.Update(ctx, tag))

	var got models.Tag
	db.First(&got, tag.ID)
	assert.Equal(t, "Reverse Harem", got.Name)
}

func TestTagRepository_Update_InvalidType(t *testing.T) {
	repo, _ := newTagRepo(t)
	err := repo.Update(context.Background(), struct{}{})
	assert.Error(t, err)
}

func TestTagRepository_Delete(t *testing.T) {
	repo, db := newTagRepo(t)
	ctx := context.Background()

	tag := &models.Tag{Name: "Magic"}
	require.NoError(t, db.Create(tag).Error)

	require.NoError(t, repo.Delete(ctx, tag.ID))

	var count int64
	db.Unscoped().Model(&models.Tag{}).Where("id = ?", tag.ID).Count(&count)
	assert.Zero(t, count)
}

func TestTagRepository_GetByIDs(t *testing.T) {
	repo, db := newTagRepo(t)
	ctx := context.Background()

	t1 := &models.Tag{Name: "School"}
	t2 := &models.Tag{Name: "Military"}
	db.Create(t1)
	db.Create(t2)

	tags, err := repo.GetByIDs(ctx, []uint{t1.ID, t2.ID})
	require.NoError(t, err)
	assert.Len(t, tags, 2)
}

func TestTagRepository_GetByIDs_Empty(t *testing.T) {
	repo, _ := newTagRepo(t)
	tags, err := repo.GetByIDs(context.Background(), []uint{})
	require.NoError(t, err)
	assert.Empty(t, tags)
}
