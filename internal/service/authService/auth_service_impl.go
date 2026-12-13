package authservice

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ulvinamazow/go-backend-project/internal/auth"
	apperrors "github.com/ulvinamazow/go-backend-project/internal/errors"
	"github.com/ulvinamazow/go-backend-project/internal/model"
	refreshtokenrepository "github.com/ulvinamazow/go-backend-project/internal/repository/refreshTokenRepository"
	userrepository "github.com/ulvinamazow/go-backend-project/internal/repository/userRepository"
	"golang.org/x/crypto/bcrypt"
)

type authServiceImpl struct {
	userRepo         userrepository.UserRepository
	refreshTokenRepo refreshtokenrepository.RefreshTokenRepository
	tokenCfg         auth.TokenConfig
}

var _ AuthService = (*authServiceImpl)(nil)

func NewAuthService(
	userRepo userrepository.UserRepository,
	refreshTokenRepo refreshtokenrepository.RefreshTokenRepository,
	tokenCfg auth.TokenConfig,
) *authServiceImpl {
	return &authServiceImpl{
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
		tokenCfg:         tokenCfg,
	}
}

type TokenPair struct {
	AccessToken      string
	RefreshToken     string
	RefreshExpiresAt time.Time
}

func (s *authServiceImpl) issueTokenPair(ctx context.Context, user *model.User) (*TokenPair, error) {
	accessToken, err := auth.GenerateAccessToken(s.tokenCfg, strconv.FormatInt(user.ID, 10), user.Role)
	if err != nil {
		return nil, fmt.Errorf("create access token: %w", err)
	}

	refreshToken, err := auth.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("create refresh token: %w", err)
	}

	jti, err := auth.GenerateJTI()
	if err != nil {
		return nil, fmt.Errorf("create jti: %w", err)
	}

	now := time.Now()
	expiresAt := now.Add(s.tokenCfg.RefreshTTL)

	if err := s.refreshTokenRepo.Create(ctx, &model.RefreshToken{
		JTI:       jti,
		UserID:    user.ID,
		TokenHash: auth.HashRefreshToken(refreshToken),
		ExpiresAt: expiresAt,
		CreatedAt: now,
	}); err != nil {
		return nil, fmt.Errorf("store refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		RefreshExpiresAt: expiresAt,
	}, nil
}

func (s *authServiceImpl) Login(ctx context.Context, email, password string) (*TokenPair, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return nil, fmt.Errorf("login: %w", ErrInvalidCredentials)
		}
		return nil, fmt.Errorf("login: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return nil, fmt.Errorf("login: %w", ErrInvalidCredentials)
		}
		return nil, fmt.Errorf("login: compare password: %w", err)
	}

	return s.issueTokenPair(ctx, user)
}

func (s *authServiceImpl) Refresh(ctx context.Context, refreshToken string) (*TokenPair, error) {
	stored, err := s.refreshTokenRepo.GetByHash(ctx, auth.HashRefreshToken(refreshToken))
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return nil, fmt.Errorf("refresh: %w", ErrInvalidRefreshToken)
		}
		return nil, fmt.Errorf("refresh: %w", err)
	}

	if stored.RevokedAt != nil {
		if err := s.refreshTokenRepo.RevokeAllForUser(ctx, stored.UserID); err != nil {
			return nil, fmt.Errorf("refresh: %w", err)
		}
		return nil, fmt.Errorf("refresh: reuse detected: %w", ErrInvalidRefreshToken)
	}

	if !time.Now().Before(stored.ExpiresAt) {
		return nil, fmt.Errorf("refresh: expired: %w", ErrInvalidRefreshToken)
	}

	revoked, err := s.refreshTokenRepo.Revoke(ctx, stored.JTI)
	if err != nil {
		return nil, fmt.Errorf("refresh: %w", err)
	}
	if !revoked {
		return nil, fmt.Errorf("refresh: concurrent use: %w", ErrInvalidRefreshToken)
	}

	user, err := s.userRepo.GetByID(ctx, stored.UserID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return nil, fmt.Errorf("refresh: user gone: %w", ErrInvalidRefreshToken)
		}
		return nil, fmt.Errorf("refresh: %w", err)
	}

	return s.issueTokenPair(ctx, user)
}

func (s *authServiceImpl) Logout(ctx context.Context, refreshToken string) error {
	stored, err := s.refreshTokenRepo.GetByHash(ctx, auth.HashRefreshToken(refreshToken))
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return nil
		}
		return fmt.Errorf("logout: %w", err)
	}

	if _, err := s.refreshTokenRepo.Revoke(ctx, stored.JTI); err != nil {
		return fmt.Errorf("logout: %w", err)
	}
	return nil
}

func (s *authServiceImpl) LogoutAll(ctx context.Context, userID int64) error {
	if err := s.refreshTokenRepo.RevokeAllForUser(ctx, userID); err != nil {
		return fmt.Errorf("logout all: %w", err)
	}
	return nil
}

func (s *authServiceImpl) DeleteExpiredRefreshTokens(ctx context.Context) (int64, error) {
	deleted, err := s.refreshTokenRepo.DeleteExpired(ctx, time.Now())
	if err != nil {
		return 0, fmt.Errorf("delete expired refresh tokens: %w", err)
	}
	return deleted, nil
}
