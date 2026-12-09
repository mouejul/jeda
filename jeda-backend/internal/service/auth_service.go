package service

import (
	"context"
	"errors"
	"net/mail"

	"jeda-backend/internal/config"
	"jeda-backend/internal/domain"
	"jeda-backend/internal/dto/request"
	"jeda-backend/internal/dto/response"
	"jeda-backend/internal/repository"
	"jeda-backend/pkg/apperror"
	"jeda-backend/pkg/jwtutil"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo repository.UserRepository
	cfg      *config.Config
}

func NewAuthService(userRepo repository.UserRepository, cfg *config.Config) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		cfg:      cfg,
	}
}

func (s *AuthService) Register(ctx context.Context, req request.RegisterRequest) (*response.TokenPairResponse, error) {
	if _, err := mail.ParseAddress(req.Email); err != nil {
		return nil, apperror.Validation("invalid email format")
	}
	if len(req.Password) < 8 {
		return nil, apperror.Validation("password must be at least 8 characters")
	}

	_, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err == nil {
		return nil, apperror.Conflict("email already registered")
	}

	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.Code != apperror.CodeNotFound {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return nil, apperror.Internal("failed to hash password")
	}

	user := &domain.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hash),
		Role:         "user",
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return s.generateTokens(user.ID, user.Role)
}

func (s *AuthService) Login(ctx context.Context, req request.LoginRequest) (*response.TokenPairResponse, error) {
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, apperror.Unauthorized("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, apperror.Unauthorized("invalid email or password")
	}

	return s.generateTokens(user.ID, user.Role)
}

func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*response.TokenPairResponse, error) {
	claims, err := jwtutil.ValidateToken(refreshToken, s.cfg.JWTSecret, jwtutil.TypeRefresh)
	if err != nil {
		return nil, apperror.Unauthorized("invalid refresh token")
	}

	user, err := s.userRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		var appErr *apperror.AppError
		if errors.As(err, &appErr) && appErr.Code == apperror.CodeNotFound {
			return nil, apperror.Unauthorized("invalid refresh token")
		}
		return nil, err
	}

	return s.generateTokens(user.ID, user.Role)
}

func (s *AuthService) generateTokens(userID string, role string) (*response.TokenPairResponse, error) {
	if role == "" {
		role = "user"
	}
	accessToken, err := jwtutil.GenerateAccessToken(userID, role, s.cfg.JWTSecret, s.cfg.JWTAccessTTL)
	if err != nil {
		return nil, apperror.Internal("failed to generate access token")
	}

	refreshToken, err := jwtutil.GenerateRefreshToken(userID, s.cfg.JWTSecret, s.cfg.JWTRefreshTTL)
	if err != nil {
		return nil, apperror.Internal("failed to generate refresh token")
	}

	return &response.TokenPairResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.cfg.JWTAccessTTL.Seconds()),
	}, nil
}
