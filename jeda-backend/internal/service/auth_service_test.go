package service_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"jeda-backend/internal/config"
	"jeda-backend/internal/domain"
	"jeda-backend/internal/dto/request"
	repoMock "jeda-backend/internal/repository/mock"
	"jeda-backend/internal/service"
	"jeda-backend/pkg/apperror"
	"jeda-backend/pkg/jwtutil"
)

func newAuthService(mockRepo *repoMock.UserRepository) *service.AuthService {
	cfg := &config.Config{JWTSecret: "test-secret-key", JWTAccessTTL: 15 * time.Minute, JWTRefreshTTL: 24 * time.Hour}
	return service.NewAuthService(mockRepo, cfg)
}

func TestRegister_Success(t *testing.T) {
	mockRepo := new(repoMock.UserRepository)
	svc := newAuthService(mockRepo)

	req := request.RegisterRequest{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}

	mockRepo.On("FindByEmail", mock.Anything, req.Email).Return(nil, apperror.NotFound("not found"))
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil).Run(func(args mock.Arguments) {
		user := args.Get(1).(*domain.User)
		user.ID = "user-123"
	})

	res, err := svc.Register(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, res)
	assert.NotEmpty(t, res.AccessToken)
	assert.NotEmpty(t, res.RefreshToken)
	assert.Greater(t, res.ExpiresIn, int64(0))
	mockRepo.AssertExpectations(t)
}

func TestRegister_DuplicateEmail(t *testing.T) {
	mockRepo := new(repoMock.UserRepository)
	svc := newAuthService(mockRepo)

	req := request.RegisterRequest{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}

	mockRepo.On("FindByEmail", mock.Anything, req.Email).Return(&domain.User{ID: "user-123"}, nil)

	res, err := svc.Register(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, res)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 409, e.Status)
	mockRepo.AssertExpectations(t)
}

func TestRegister_FindByEmailDatabaseError(t *testing.T) {
	mockRepo := new(repoMock.UserRepository)
	svc := newAuthService(mockRepo)

	req := request.RegisterRequest{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}

	dbError := errors.New("db down")
	mockRepo.On("FindByEmail", mock.Anything, req.Email).Return(nil, dbError)

	res, err := svc.Register(context.Background(), req)

	assert.Error(t, err)
	assert.ErrorIs(t, err, dbError)
	assert.Nil(t, res)
	mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
}

func TestRegister_WeakPassword(t *testing.T) {
	mockRepo := new(repoMock.UserRepository)
	svc := newAuthService(mockRepo)

	req := request.RegisterRequest{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "short",
	}

	res, err := svc.Register(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, res)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 400, e.Status)
}

func TestRegister_InvalidEmail(t *testing.T) {
	mockRepo := new(repoMock.UserRepository)
	svc := newAuthService(mockRepo)

	req := request.RegisterRequest{
		Name:     "Test User",
		Email:    "not-an-email",
		Password: "password123",
	}

	res, err := svc.Register(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, res)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 400, e.Status)
}

func TestLogin_Success(t *testing.T) {
	mockRepo := new(repoMock.UserRepository)
	svc := newAuthService(mockRepo)

	req := request.LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	dbUser := &domain.User{
		ID:           "user-123",
		Email:        req.Email,
		PasswordHash: string(hash),
	}

	mockRepo.On("FindByEmail", mock.Anything, req.Email).Return(dbUser, nil)

	res, err := svc.Login(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, res)
	assert.NotEmpty(t, res.AccessToken)
	assert.NotEmpty(t, res.RefreshToken)
	mockRepo.AssertExpectations(t)
}

func TestLogin_WrongPassword(t *testing.T) {
	mockRepo := new(repoMock.UserRepository)
	svc := newAuthService(mockRepo)

	req := request.LoginRequest{
		Email:    "test@example.com",
		Password: "wrongpassword",
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), 12)
	dbUser := &domain.User{
		ID:           "user-123",
		Email:        req.Email,
		PasswordHash: string(hash),
	}

	mockRepo.On("FindByEmail", mock.Anything, req.Email).Return(dbUser, nil)

	res, err := svc.Login(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, res)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 401, e.Status)
}

func TestLogin_UserNotFound(t *testing.T) {
	mockRepo := new(repoMock.UserRepository)
	svc := newAuthService(mockRepo)

	req := request.LoginRequest{
		Email:    "nonexistent@example.com",
		Password: "password123",
	}

	mockRepo.On("FindByEmail", mock.Anything, req.Email).Return(nil, apperror.NotFound("user not found"))

	res, err := svc.Login(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, res)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 401, e.Status)
	mockRepo.AssertExpectations(t)
}

func TestRefreshToken_Success(t *testing.T) {
	mockRepo := new(repoMock.UserRepository)
	svc := newAuthService(mockRepo)

	// First register a user to get valid tokens
	mockRepo.On("FindByEmail", mock.Anything, "test@example.com").
		Return((*domain.User)(nil), apperror.NotFound("user not found"))
	mockRepo.On("FindByID", mock.Anything, "user-123").
		Return(&domain.User{ID: "user-123", Role: "user"}, nil)
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil).Run(func(args mock.Arguments) {
		user := args.Get(1).(*domain.User)
		user.ID = "user-123"
	})

	regReq := request.RegisterRequest{Name: "Test", Email: "test@example.com", Password: "password123"}
	tokens, err := svc.Register(context.Background(), regReq)
	assert.NoError(t, err)

	// Now refresh
	newTokens, err := svc.RefreshToken(context.Background(), tokens.RefreshToken)

	assert.NoError(t, err)
	assert.NotNil(t, newTokens)
	assert.NotEmpty(t, newTokens.AccessToken)
}

func TestRefreshToken_KeepsAdminRole(t *testing.T) {
	mockRepo := new(repoMock.UserRepository)
	svc := newAuthService(mockRepo)

	secret := "test-secret-key"
	refreshTTL := 24 * time.Hour

	// 1. make a real refresh token for "user-1"
	//    use jwtutil.GenerateRefreshToken(...)
	//    the secret and TTL must be the same as in newAuthService
	refreshToken, err := jwtutil.GenerateRefreshToken("user-1", secret, refreshTTL)
	require.NoError(t, err)

	// 2. tell the mock: FindByID returns a user with Role "admin"
	mockRepo.On("FindByID", mock.Anything, "user-1").
		Return(&domain.User{ID: "user-1", Role: "admin"}, nil)

	// 3. call RefreshToken with the token from step 1
	res, err := svc.RefreshToken(context.Background(), refreshToken)
	require.NoError(t, err)

	// 4. decode the new access token with
	//    jwtutil.ValidateToken(newToken, secret, jwtutil.TypeAccess)
	claims, err := jwtutil.ValidateToken(res.AccessToken, secret, jwtutil.TypeAccess)
	require.NoError(t, err)

	// 5. assert claims.Role equals "admin"
	assert.Equal(t, "admin", claims.Role)
	mockRepo.AssertExpectations(t)

}

func TestRefreshToken_Invalid(t *testing.T) {
	mockRepo := new(repoMock.UserRepository)
	svc := newAuthService(mockRepo)

	res, err := svc.RefreshToken(context.Background(), "invalid-token")

	assert.Error(t, err)
	assert.Nil(t, res)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 401, e.Status)
}

func TestRefreshToken_DeletedUser(t *testing.T) {
	mockRepo := new(repoMock.UserRepository)
	svc := newAuthService(mockRepo)

	secret := "test-secret-key"

	refreshToken, err := jwtutil.GenerateRefreshToken("user-1", secret, 7*24*time.Hour)
	require.NoError(t, err)

	_, verr := jwtutil.ValidateToken(refreshToken, secret, jwtutil.TypeRefresh)
	t.Logf("validate error: %v", verr)

	// the database says: this user does not exist
	mockRepo.On("FindByID", mock.Anything, "user-1").
		Return((*domain.User)(nil), apperror.NotFound("user not found"))

	res, err := svc.RefreshToken(context.Background(), refreshToken)

	require.Error(t, err)
	assert.Nil(t, res)

	// the error must be an AppError with status 401
	var appErr *apperror.AppError
	require.True(t, errors.As(err, &appErr))
	// assert that appErr.Status equals http.StatusUnauthorized
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, http.StatusUnauthorized, appErr.Status)
	mockRepo.AssertExpectations(t)
}
