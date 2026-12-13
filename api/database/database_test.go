package database_test

import (
	"testing"

	"myanimeapi/api/database"
	"myanimeapi/api/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, db.AutoMigrate(&models.User{}))
	return db
}

func TestSetupDatabase_MissingEnvVars_Skips(t *testing.T) {
	db := openTestDB(t)
	t.Setenv("ADMIN_USERNAME", "")
	t.Setenv("ADMIN_EMAIL", "")
	t.Setenv("ADMIN_PASSWORD", "")

	err := database.SetupDatabase(db)
	require.NoError(t, err)

	var count int64
	db.Model(&models.User{}).Count(&count)
	assert.Equal(t, int64(0), count)
}

func TestSetupDatabase_CreatesAdminUser(t *testing.T) {
	db := openTestDB(t)
	t.Setenv("ADMIN_USERNAME", "admin")
	t.Setenv("ADMIN_EMAIL", "admin@example.com")
	t.Setenv("ADMIN_PASSWORD", "password123")

	err := database.SetupDatabase(db)
	require.NoError(t, err)

	var user models.User
	res := db.Where("username = ?", "admin").First(&user)
	require.NoError(t, res.Error)
	assert.Equal(t, "admin@example.com", user.Email)
	assert.True(t, user.IsAdmin)
	assert.Equal(t, "admin", user.Role)
}

func TestSetupDatabase_EmailAlreadyExists_Skips(t *testing.T) {
	db := openTestDB(t)
	t.Setenv("ADMIN_USERNAME", "admin2")
	t.Setenv("ADMIN_EMAIL", "existing@example.com")
	t.Setenv("ADMIN_PASSWORD", "pass")

	// Pre-create a user with that email
	db.Create(&models.User{
		Username: "other",
		Email:    "existing@example.com",
		Password: "hashed",
		IsActive: true,
	})

	err := database.SetupDatabase(db)
	require.NoError(t, err)

	var count int64
	db.Model(&models.User{}).Count(&count)
	assert.Equal(t, int64(1), count)
}

func TestSetupDatabase_UsernameAlreadyExists_Skips(t *testing.T) {
	db := openTestDB(t)
	t.Setenv("ADMIN_USERNAME", "existinguser")
	t.Setenv("ADMIN_EMAIL", "new@example.com")
	t.Setenv("ADMIN_PASSWORD", "pass")

	db.Create(&models.User{
		Username: "existinguser",
		Email:    "other@example.com",
		Password: "hashed",
		IsActive: true,
	})

	err := database.SetupDatabase(db)
	require.NoError(t, err)

	var count int64
	db.Model(&models.User{}).Count(&count)
	assert.Equal(t, int64(1), count)
}

func TestSetupDatabase_Idempotent(t *testing.T) {
	db := openTestDB(t)
	t.Setenv("ADMIN_USERNAME", "admin3")
	t.Setenv("ADMIN_EMAIL", "admin3@example.com")
	t.Setenv("ADMIN_PASSWORD", "pass123")

	require.NoError(t, database.SetupDatabase(db))
	require.NoError(t, database.SetupDatabase(db))

	var count int64
	db.Model(&models.User{}).Count(&count)
	assert.Equal(t, int64(1), count)
}
