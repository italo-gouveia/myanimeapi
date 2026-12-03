package repositories_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"myanimeapi/api/models"
	"myanimeapi/api/repositories"
	appdb "myanimeapi/internal/db"
)

// newTestDB opens an isolated SQLite in-memory database, runs AutoMigrate for all
// models, and returns the raw *gorm.DB for seeding.
// SetMaxOpenConns(1) is required so every GORM pool connection shares the same
// :memory: instance.
func newTestDB(t *testing.T, migrate ...interface{}) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	if len(migrate) == 0 {
		migrate = []interface{}{
			&models.User{},
			&models.Anime{},
			&models.Genre{},
			&models.Tag{},
			&models.Character{},
			&models.Review{},
			&models.Favorite{},
			&models.WatchlistEntry{},
		}
	}
	require.NoError(t, db.AutoMigrate(migrate...))
	return db
}

func newGormDB(t *testing.T, db *gorm.DB) appdb.DBInterface {
	t.Helper()
	return appdb.NewGormDB(db)
}

func newUserRepo(t *testing.T) (repositories.UserRepository, *gorm.DB) {
	t.Helper()
	db := newTestDB(t, &models.User{})
	return repositories.NewUserRepository(newGormDB(t, db)), db
}

func newGenreRepo(t *testing.T) (repositories.GenreRepository, *gorm.DB) {
	t.Helper()
	db := newTestDB(t, &models.Genre{})
	return repositories.NewGenreRepository(newGormDB(t, db)), db
}

func newTagRepo(t *testing.T) (repositories.TagRepository, *gorm.DB) {
	t.Helper()
	db := newTestDB(t, &models.Tag{})
	return repositories.NewTagRepository(newGormDB(t, db)), db
}

func newAnimeRepoFull(t *testing.T) (repositories.AnimeRepository, *gorm.DB) {
	t.Helper()
	db := newTestDB(t,
		&models.Anime{},
		&models.Genre{},
		&models.Tag{},
		&models.Review{},
		&models.User{},
	)
	return repositories.NewAnimeRepository(newGormDB(t, db)), db
}

func newCharacterRepo(t *testing.T) (repositories.CharacterRepository, *gorm.DB) {
	t.Helper()
	db := newTestDB(t, &models.Character{}, &models.Anime{}, &models.Genre{}, &models.Tag{}, &models.Review{}, &models.User{})
	return repositories.NewCharacterRepository(newGormDB(t, db)), db
}

func newReviewRepo(t *testing.T) (repositories.ReviewRepository, *gorm.DB) {
	t.Helper()
	db := newTestDB(t, &models.Review{}, &models.User{}, &models.Anime{}, &models.Genre{}, &models.Tag{})
	return repositories.NewReviewRepository(newGormDB(t, db)), db
}

func newFavoriteRepo(t *testing.T) (repositories.FavoriteRepository, *gorm.DB) {
	t.Helper()
	db := newTestDB(t, &models.Favorite{}, &models.User{}, &models.Anime{}, &models.Genre{}, &models.Tag{}, &models.Review{})
	return repositories.NewFavoriteRepository(newGormDB(t, db)), db
}

func newWatchlistRepo(t *testing.T) (repositories.WatchlistRepository, *gorm.DB) {
	t.Helper()
	db := newTestDB(t, &models.WatchlistEntry{}, &models.Anime{}, &models.Genre{}, &models.Tag{}, &models.Review{}, &models.User{})
	return repositories.NewWatchlistRepository(newGormDB(t, db)), db
}
