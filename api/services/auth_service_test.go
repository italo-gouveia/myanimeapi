package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"myanimeapi/api/auth"
	"myanimeapi/api/models"
)

func TestAuthService_NewAuthService(t *testing.T) {
	repo := &mockAuthRepo{}
	svc := NewAuthService(repo)
	assert.NotNil(t, svc)
}

func TestAuthService_RegisterUser_Success(t *testing.T) {
	repo := &mockAuthRepo{}
	svc := NewAuthService(repo)
	ctx := context.Background()

	user := &models.User{Username: "testuser", Email: "test@example.com", Password: "plainpass"}

	repo.On("GetUserByUsername", ctx, "testuser").Return(nil, errors.New("not found"))
	repo.On("GetUserByEmail", ctx, "test@example.com").Return(nil, errors.New("not found"))
	repo.On("CreateUser", ctx, user).Return(nil)

	err := svc.RegisterUser(ctx, user)
	require.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestAuthService_RegisterUser_UsernameConflict(t *testing.T) {
	repo := &mockAuthRepo{}
	svc := NewAuthService(repo)
	ctx := context.Background()

	existing := &models.User{Username: "testuser"}
	user := &models.User{Username: "testuser", Email: "new@example.com", Password: "pass"}

	repo.On("GetUserByUsername", ctx, "testuser").Return(existing, nil)

	err := svc.RegisterUser(ctx, user)
	assert.Error(t, err)
	repo.AssertExpectations(t)
}

func TestAuthService_RegisterUser_EmailConflict(t *testing.T) {
	repo := &mockAuthRepo{}
	svc := NewAuthService(repo)
	ctx := context.Background()

	existing := &models.User{Email: "taken@example.com"}
	user := &models.User{Username: "newuser", Email: "taken@example.com", Password: "pass"}

	repo.On("GetUserByUsername", ctx, "newuser").Return(nil, errors.New("not found"))
	repo.On("GetUserByEmail", ctx, "taken@example.com").Return(existing, nil)

	err := svc.RegisterUser(ctx, user)
	assert.Error(t, err)
	repo.AssertExpectations(t)
}

func TestAuthService_RegisterUser_CreateError(t *testing.T) {
	repo := &mockAuthRepo{}
	svc := NewAuthService(repo)
	ctx := context.Background()

	user := &models.User{Username: "newuser", Email: "new@example.com", Password: "pass"}

	repo.On("GetUserByUsername", ctx, "newuser").Return(nil, errors.New("not found"))
	repo.On("GetUserByEmail", ctx, "new@example.com").Return(nil, errors.New("not found"))
	repo.On("CreateUser", ctx, user).Return(errors.New("db error"))

	err := svc.RegisterUser(ctx, user)
	assert.Error(t, err)
	repo.AssertExpectations(t)
}

func TestAuthService_AuthenticateUser_UserNotFound(t *testing.T) {
	repo := &mockAuthRepo{}
	svc := NewAuthService(repo)
	ctx := context.Background()

	creds := &models.UserCredentials{Username: "ghost", Password: "pass"}
	repo.On("GetUserByUsername", ctx, "ghost").Return(nil, errors.New("not found"))

	token, err := svc.AuthenticateUser(ctx, creds)
	assert.Empty(t, token)
	assert.Error(t, err)
	repo.AssertExpectations(t)
}

func TestAuthService_AuthenticateUser_WrongPassword(t *testing.T) {
	repo := &mockAuthRepo{}
	svc := NewAuthService(repo)
	ctx := context.Background()

	hashed, _ := auth.HashPassword("correctpass")
	user := &models.User{Username: "alice", Password: hashed}
	user.ID = 1

	creds := &models.UserCredentials{Username: "alice", Password: "wrongpass"}
	repo.On("GetUserByUsername", ctx, "alice").Return(user, nil)

	token, err := svc.AuthenticateUser(ctx, creds)
	assert.Empty(t, token)
	assert.Error(t, err)
	repo.AssertExpectations(t)
}

func TestAuthService_AuthenticateUser_Success(t *testing.T) {
	repo := &mockAuthRepo{}
	svc := NewAuthService(repo)
	ctx := context.Background()

	hashed, _ := auth.HashPassword("correctpass")
	user := &models.User{Username: "alice", Password: hashed, IsAdmin: false, Role: "user"}
	user.ID = 1

	creds := &models.UserCredentials{Username: "alice", Password: "correctpass"}
	repo.On("GetUserByUsername", ctx, "alice").Return(user, nil)

	token, err := svc.AuthenticateUser(ctx, creds)
	require.NoError(t, err)
	assert.NotEmpty(t, token)
	repo.AssertExpectations(t)
}

func TestAuthService_AuthenticateUser_BcryptMigration(t *testing.T) {
	repo := &mockAuthRepo{}
	svc := NewAuthService(repo)
	ctx := context.Background()

	// Create a user with a bcrypt hash — MigrateHash will return an argon2 hash
	bcryptHash, err := bcrypt.GenerateFromPassword([]byte("mypassword"), bcrypt.MinCost)
	require.NoError(t, err)
	user := &models.User{Username: "migrated", Password: string(bcryptHash), Role: "user"}
	user.ID = 2

	creds := &models.UserCredentials{Username: "migrated", Password: "mypassword"}
	repo.On("GetUserByUsername", ctx, "migrated").Return(user, nil)
	repo.On("UpdateUser", ctx, user).Return(nil)

	token, err := svc.AuthenticateUser(ctx, creds)
	require.NoError(t, err)
	assert.NotEmpty(t, token)
	repo.AssertExpectations(t)
}

func TestAuthService_AuthenticateUser_MigrationUpdateFails(t *testing.T) {
	repo := &mockAuthRepo{}
	svc := NewAuthService(repo)
	ctx := context.Background()

	bcryptHash, err := bcrypt.GenerateFromPassword([]byte("mypassword"), bcrypt.MinCost)
	require.NoError(t, err)
	user := &models.User{Username: "migrated2", Password: string(bcryptHash), Role: "user"}
	user.ID = 3

	creds := &models.UserCredentials{Username: "migrated2", Password: "mypassword"}
	repo.On("GetUserByUsername", ctx, "migrated2").Return(user, nil)
	repo.On("UpdateUser", ctx, user).Return(errors.New("db error"))

	token, err := svc.AuthenticateUser(ctx, creds)
	assert.Empty(t, token)
	assert.Error(t, err)
	repo.AssertExpectations(t)
}

