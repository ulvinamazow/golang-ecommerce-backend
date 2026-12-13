package refreshtokenrepository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	apperrors "github.com/ulvinamazow/go-backend-project/internal/errors"
	"github.com/ulvinamazow/go-backend-project/internal/model"
	"github.com/ulvinamazow/go-backend-project/internal/repository"
)

type RefreshTokenRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewTokenRepository(db *pgxpool.Pool) RefreshTokenRepository {
	return &RefreshTokenRepositoryImpl{db: db}
}

func (r *RefreshTokenRepositoryImpl) Create(ctx context.Context, t *model.RefreshToken) error {
	const query = `
		INSERT INTO refresh_tokens (jti, user_id, token_hash, expires_at)
		VALUES ($1, $2, $3, $4)`

	if _, err := r.db.Exec(ctx, query, t.JTI, t.UserID, t.TokenHash, t.ExpiresAt); err != nil {
		return repository.MapPgError("create refresh token", err)
	}
	return nil
}

func (r *RefreshTokenRepositoryImpl) GetByHash(ctx context.Context, hash string) (*model.RefreshToken, error) {
	const query = `
		SELECT jti, user_id, token_hash, expires_at, created_at, revoked_at
		FROM refresh_tokens
		WHERE token_hash = $1`

	var t model.RefreshToken
	err := r.db.QueryRow(ctx, query, hash).Scan(
		&t.JTI, &t.UserID, &t.TokenHash, &t.ExpiresAt, &t.CreatedAt, &t.RevokedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("refresh token: %w: %w", apperrors.ErrNotFound, err)
		}
		return nil, fmt.Errorf("get refresh token: %w", err)
	}
	return &t, nil
}

func (r *RefreshTokenRepositoryImpl) Revoke(ctx context.Context, jti string) (bool, error) {
	const query = `
		UPDATE refresh_tokens SET revoked_at = NOW()
		WHERE jti = $1 AND revoked_at IS NULL`

	tag, err := r.db.Exec(ctx, query, jti)
	if err != nil {
		return false, fmt.Errorf("revoke refresh token: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

func (r *RefreshTokenRepositoryImpl) RevokeAllForUser(ctx context.Context, userID int64) error {
	const query = `
		UPDATE refresh_tokens SET revoked_at = NOW()
		WHERE user_id = $1 AND revoked_at IS NULL`

	if _, err := r.db.Exec(ctx, query, userID); err != nil {
		return fmt.Errorf("revoke all refresh tokens: %w", err)
	}
	return nil
}

func (r *RefreshTokenRepositoryImpl) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	tag, err := r.db.Exec(ctx, `DELETE FROM refresh_tokens WHERE expires_at < $1`, before)
	if err != nil {
		return 0, fmt.Errorf("delete expired refresh tokens: %w", err)
	}
	return tag.RowsAffected(), nil
}
