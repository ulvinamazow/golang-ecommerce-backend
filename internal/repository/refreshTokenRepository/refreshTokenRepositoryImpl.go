package refreshtokenrepository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ulvinamazow/go-backend-project/internal/model"
)

type RefreshTokenRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewTokenRepository(db *pgxpool.Pool) RefreshTokenRepository {
	return &RefreshTokenRepositoryImpl{db: db}
}

func (r *RefreshTokenRepositoryImpl) Create(ctx context.Context, token *model.RefreshToken) error {
	const query = `
        INSERT INTO refresh_tokens (jti, user_id, token_hash, expires_at)
        VALUES ($1, $2, $3, $4)
    `

	_, err := r.db.Exec(ctx, query,
		token.JTI,
		token.UserID,
		token.TokenHash,
		token.ExpiresAt,
	)
	return err
}

func (r *RefreshTokenRepositoryImpl) GetByJTI(ctx context.Context, jti string) (*model.RefreshToken, error) {
	const query = `
        SELECT jti, user_id, token_hash, expires_at, created_at, revoked_at
        FROM refresh_tokens
        WHERE jti = $1
    `
	var t model.RefreshToken
	err := r.db.QueryRow(ctx, query, jti).Scan(
		&t.JTI, &t.UserID, &t.TokenHash,
		&t.ExpiresAt, &t.CreatedAt, &t.RevokedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *RefreshTokenRepositoryImpl) Revoke(ctx context.Context, jti string) error {
	const query = `
        UPDATE refresh_tokens
        SET revoked_at = NOW()
        WHERE jti = $1 AND revoked_at IS NULL
    `

	_, err := r.db.Exec(ctx, query, jti)
	return err
}

func (r *RefreshTokenRepositoryImpl) RevokeAllForUser(ctx context.Context, userID int64) error {
	const query = `
        UPDATE refresh_tokens
        SET revoked_at = NOW()
        WHERE user_id = $1 AND revoked_at IS NULL
    `
	_, err := r.db.Exec(ctx, query, userID)
	return err
}

func (r *RefreshTokenRepositoryImpl) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	const query = `DELETE FROM refresh_tokens WHERE expires_at < $1`
	tag, err := r.db.Exec(ctx, query, before)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
