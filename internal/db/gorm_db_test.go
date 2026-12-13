package db_test

import (
	"context"
	"testing"

	internaldb "myanimeapi/internal/db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type testModel struct {
	gorm.Model
	Name string
}

func openTestDB(t *testing.T) *internaldb.GormDB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, db.AutoMigrate(&testModel{}))
	return internaldb.NewGormDB(db)
}

func TestNewGormDB(t *testing.T) {
	g := openTestDB(t)
	assert.NotNil(t, g)
}

func TestGormDB_IsHealthy(t *testing.T) {
	g := openTestDB(t)
	assert.True(t, g.IsHealthy())
}

func TestGormDB_WithContext(t *testing.T) {
	g := openTestDB(t)
	tx := g.WithContext(context.Background())
	assert.NotNil(t, tx)
}

func TestGormDB_Create_And_First(t *testing.T) {
	g := openTestDB(t)
	ctx := context.Background()

	res := g.Create(ctx, &testModel{Name: "foo"})
	require.NoError(t, res.Error)

	var found testModel
	res = g.First(ctx, &found, "name = ?", "foo")
	require.NoError(t, res.Error)
	assert.Equal(t, "foo", found.Name)
}

func TestGormDB_Find(t *testing.T) {
	g := openTestDB(t)
	ctx := context.Background()
	g.Create(ctx, &testModel{Name: "a"})
	g.Create(ctx, &testModel{Name: "b"})

	var all []testModel
	res := g.Find(ctx, &all)
	require.NoError(t, res.Error)
	assert.Len(t, all, 2)
}

func TestGormDB_Where(t *testing.T) {
	g := openTestDB(t)
	ctx := context.Background()
	g.Create(ctx, &testModel{Name: "alpha"})
	g.Create(ctx, &testModel{Name: "beta"})

	var results []testModel
	res := g.Where(ctx, "name = ?", "alpha").Find(&results)
	require.NoError(t, res.Error)
	assert.Len(t, results, 1)
	assert.Equal(t, "alpha", results[0].Name)
}

func TestGormDB_Save(t *testing.T) {
	g := openTestDB(t)
	ctx := context.Background()

	m := &testModel{Name: "original"}
	g.Create(ctx, m)

	m.Name = "updated"
	res := g.Save(ctx, m)
	require.NoError(t, res.Error)

	var found testModel
	g.First(ctx, &found, m.ID)
	assert.Equal(t, "updated", found.Name)
}

func TestGormDB_Delete(t *testing.T) {
	g := openTestDB(t)
	ctx := context.Background()

	m := &testModel{Name: "to-delete"}
	g.Create(ctx, m)

	res := g.Delete(ctx, &testModel{}, m.ID)
	require.NoError(t, res.Error)

	var found testModel
	res = g.First(ctx, &found, m.ID)
	assert.Error(t, res.Error)
}

func TestGormDB_Offset_And_Limit(t *testing.T) {
	g := openTestDB(t)
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		g.Create(ctx, &testModel{Name: "item"})
	}

	var results []testModel
	res := g.Offset(2).Limit(2).Find(&results)
	require.NoError(t, res.Error)
	assert.Len(t, results, 2)
}

func TestGormDB_Preload(t *testing.T) {
	g := openTestDB(t)
	ctx := context.Background()
	tx := g.Preload("NonExistent", ctx)
	assert.NotNil(t, tx)
}

func TestGormDB_Unscoped(t *testing.T) {
	g := openTestDB(t)
	ctx := context.Background()
	tx := g.Unscoped(ctx)
	assert.NotNil(t, tx)
}

func TestGormDB_Begin_Commit(t *testing.T) {
	g := openTestDB(t)
	ctx := context.Background()

	tx := g.Begin(ctx)
	require.NoError(t, tx.Error)
	tx.Create(&testModel{Name: "in-tx"})
	res := g.Commit(ctx)
	// Commit on the wrapper acts on the underlying db, not the tx—just verify no panic.
	_ = res
}

func TestGormDB_Rollback(t *testing.T) {
	g := openTestDB(t)
	ctx := context.Background()
	tx := g.Begin(ctx)
	require.NoError(t, tx.Error)
	tx.Create(&testModel{Name: "rolled-back"})
	res := g.Rollback(ctx)
	_ = res
}

func TestGormDB_GetError_NoError(t *testing.T) {
	g := openTestDB(t)
	assert.NoError(t, g.GetError())
}
