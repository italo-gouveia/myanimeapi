package services

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"myanimeapi/api/models"
	appdb "myanimeapi/internal/db"
)

func TestResetTokenExpiry_Default(t *testing.T) {
	require.NoError(t, os.Unsetenv("RESET_TOKEN_EXPIRY_MINUTES"))
	d := resetTokenExpiry()
	assert.Equal(t, time.Hour, d)
}

func TestResetTokenExpiry_FromEnv(t *testing.T) {
	t.Setenv("RESET_TOKEN_EXPIRY_MINUTES", "30")
	d := resetTokenExpiry()
	assert.Equal(t, 30*time.Minute, d)
}

func TestResetTokenExpiry_InvalidEnv(t *testing.T) {
	t.Setenv("RESET_TOKEN_EXPIRY_MINUTES", "notanumber")
	d := resetTokenExpiry()
	assert.Equal(t, time.Hour, d)
}

func TestResetTokenExpiry_ZeroEnv(t *testing.T) {
	t.Setenv("RESET_TOKEN_EXPIRY_MINUTES", "0")
	d := resetTokenExpiry()
	assert.Equal(t, time.Hour, d)
}

func TestNewPasswordResetService(t *testing.T) {
	userRepo := &mockUserRepo{}
	svc := NewPasswordResetService(userRepo, nil, nil)
	require.NotNil(t, svc)
	assert.Equal(t, time.Hour, svc.tokenExpiry)
}

// newPRTestDB opens an in-memory SQLite DB with User + PasswordResetToken tables.
func newPRTestDB(t *testing.T) (*gorm.DB, appdb.DBInterface) {
	t.Helper()
	gdb, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := gdb.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, gdb.AutoMigrate(&models.User{}, &models.PasswordResetToken{}))
	return gdb, appdb.NewGormDB(gdb)
}

// newPRTestDBNoToken opens an in-memory SQLite DB with only the User table (no PasswordResetToken),
// so Create on a PasswordResetToken will fail with "no such table".
func newPRTestDBNoToken(t *testing.T) appdb.DBInterface {
	t.Helper()
	gdb, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := gdb.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, gdb.AutoMigrate(&models.User{}))
	return appdb.NewGormDB(gdb)
}

func TestRequestPasswordReset_UserNotFound(t *testing.T) {
	userRepo := &mockUserRepo{}
	userRepo.On("GetByEmail", mock.Anything, "ghost@example.com").
		Return(nil, errors.New("not found"))

	svc := NewPasswordResetService(userRepo, nil, nil)
	err := svc.RequestPasswordReset(context.Background(), "ghost@example.com")
	assert.NoError(t, err) // silent — no email disclosure
	userRepo.AssertExpectations(t)
}

func TestRequestPasswordReset_DBCreateFails(t *testing.T) {
	dbIface := newPRTestDBNoToken(t) // PasswordResetToken table does not exist

	user := &models.User{Username: "alice", Email: "alice@example.com", Password: "hash"}
	userRepo := &mockUserRepo{}
	userRepo.On("GetByEmail", mock.Anything, "alice@example.com").Return(user, nil)

	svc := NewPasswordResetService(userRepo, nil, dbIface)
	err := svc.RequestPasswordReset(context.Background(), "alice@example.com")
	assert.Error(t, err)
	userRepo.AssertExpectations(t)
}

func TestRequestPasswordReset_EmailFails(t *testing.T) {
	gdb, dbIface := newPRTestDB(t)

	user := &models.User{Username: "bob", Email: "bob@example.com", Password: "hash"}
	require.NoError(t, gdb.Create(user).Error)

	userRepo := &mockUserRepo{}
	userRepo.On("GetByEmail", mock.Anything, "bob@example.com").Return(user, nil)

	// EmailService pointing to an unreachable SMTP server
	emailSvc := &EmailService{
		from:     "noreply@test.com",
		smtpHost: "127.0.0.1",
		smtpPort: "1", // port 1 — connection refused
	}

	svc := NewPasswordResetService(userRepo, emailSvc, dbIface)
	err := svc.RequestPasswordReset(context.Background(), "bob@example.com")
	assert.Error(t, err)
	userRepo.AssertExpectations(t)
}

func TestResetPassword_TokenNotFound(t *testing.T) {
	_, dbIface := newPRTestDB(t) // empty DB, no tokens

	userRepo := &mockUserRepo{}
	svc := NewPasswordResetService(userRepo, nil, dbIface)

	err := svc.ResetPassword(context.Background(), "nonexistent-token", "newpassword123")
	assert.Error(t, err)
}

func TestResetPassword_Success(t *testing.T) {
	gdb, dbIface := newPRTestDB(t)

	user := &models.User{Username: "carol", Email: "carol@example.com", Password: "oldhash"}
	require.NoError(t, gdb.Create(user).Error)

	token := &models.PasswordResetToken{
		UserID:    user.ID,
		Token:     "valid-reset-token-xyz",
		ExpiresAt: time.Now().Add(time.Hour),
	}
	require.NoError(t, gdb.Create(token).Error)

	userRepo := &mockUserRepo{}
	userRepo.On("GetByID", mock.Anything, user.ID).Return(user, nil)
	userRepo.On("Update", mock.Anything, user).Return(nil)

	svc := NewPasswordResetService(userRepo, nil, dbIface)
	err := svc.ResetPassword(context.Background(), "valid-reset-token-xyz", "newpassword123!")
	assert.NoError(t, err)
	userRepo.AssertExpectations(t)
}

func TestResetPassword_UserNotFound(t *testing.T) {
	gdb, dbIface := newPRTestDB(t)

	user := &models.User{Username: "dave", Email: "dave@example.com", Password: "hash"}
	require.NoError(t, gdb.Create(user).Error)

	token := &models.PasswordResetToken{
		UserID:    user.ID,
		Token:     "token-no-user",
		ExpiresAt: time.Now().Add(time.Hour),
	}
	require.NoError(t, gdb.Create(token).Error)

	userRepo := &mockUserRepo{}
	userRepo.On("GetByID", mock.Anything, user.ID).Return(nil, errors.New("user not found"))

	svc := NewPasswordResetService(userRepo, nil, dbIface)
	err := svc.ResetPassword(context.Background(), "token-no-user", "newpassword123!")
	assert.Error(t, err)
	userRepo.AssertExpectations(t)
}

func TestResetPassword_InvalidUserType(t *testing.T) {
	gdb, dbIface := newPRTestDB(t)

	user := &models.User{Username: "frank", Email: "frank@example.com", Password: "hash"}
	require.NoError(t, gdb.Create(user).Error)

	token := &models.PasswordResetToken{
		UserID:    user.ID,
		Token:     "token-bad-type",
		ExpiresAt: time.Now().Add(time.Hour),
	}
	require.NoError(t, gdb.Create(token).Error)

	userRepo := &mockUserRepo{}
	// Return a non-*models.User value to trigger the type assertion failure branch
	userRepo.On("GetByID", mock.Anything, user.ID).Return("not-a-user-struct", nil)

	svc := NewPasswordResetService(userRepo, nil, dbIface)
	err := svc.ResetPassword(context.Background(), "token-bad-type", "newpassword123!")
	assert.Error(t, err)
	userRepo.AssertExpectations(t)
}

func TestResetPassword_UpdateFails(t *testing.T) {
	gdb, dbIface := newPRTestDB(t)

	user := &models.User{Username: "eve", Email: "eve@example.com", Password: "hash"}
	require.NoError(t, gdb.Create(user).Error)

	token := &models.PasswordResetToken{
		UserID:    user.ID,
		Token:     "token-update-fail",
		ExpiresAt: time.Now().Add(time.Hour),
	}
	require.NoError(t, gdb.Create(token).Error)

	userRepo := &mockUserRepo{}
	userRepo.On("GetByID", mock.Anything, user.ID).Return(user, nil)
	userRepo.On("Update", mock.Anything, user).Return(errors.New("update failed"))

	svc := NewPasswordResetService(userRepo, nil, dbIface)
	err := svc.ResetPassword(context.Background(), "token-update-fail", "newpassword123!")
	assert.Error(t, err)
	userRepo.AssertExpectations(t)
}
