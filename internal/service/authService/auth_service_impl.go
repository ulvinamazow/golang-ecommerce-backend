package authservice

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/ulvinamazow/go-backend-project/internal/auth"
	apperrors "github.com/ulvinamazow/go-backend-project/internal/errors"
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

func (authserviceImpl *authServiceImpl) Login(ctx context.Context, email, password string) (string, error) {
	user, err := authserviceImpl.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return "", fmt.Errorf("login user: %w: %w", ErrInvalidCredentials, err)
		}
		return "", fmt.Errorf("login user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	); err != nil {
		return "", fmt.Errorf("login user: %w: %w", ErrInvalidCredentials, err)
	}

	userID := strconv.Itoa(int(user.ID))

	token, err := auth.GenerateAccessToken(authserviceImpl.tokenCfg, userID, user.Role)

	if err != nil {
		return "", fmt.Errorf("create access token: %w", err)
	}

	return token, nil
}
