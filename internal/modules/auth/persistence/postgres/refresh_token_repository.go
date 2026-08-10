package postgres

import (
	"context"
	"database/sql"
	"time"

	"iam-api/internal/modules/auth/domain"
)

type RefreshTokenRepository struct {
	db *sql.DB
}

func NewRefreshTokenRepository(db *sql.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, t *domain.RefreshToken) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO session.refresh_token
			(id, user_id, token_hash, device_hint, ip_address, expires_at, is_revoked, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, t.ID, t.UserID, t.TokenHash, t.DeviceHint, t.IPAddress, t.ExpiresAt, t.IsRevoked, t.CreatedAt)
	return err
}

func (r *RefreshTokenRepository) FindByHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	var t domain.RefreshToken
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, token_hash, device_hint, ip_address, expires_at, is_revoked, revoked_at, created_at
		FROM session.refresh_token
		WHERE token_hash = $1
	`, tokenHash).Scan(
		&t.ID, &t.UserID, &t.TokenHash, &t.DeviceHint, &t.IPAddress,
		&t.ExpiresAt, &t.IsRevoked, &t.RevokedAt, &t.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *RefreshTokenRepository) Revoke(ctx context.Context, tokenID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE session.refresh_token
		SET is_revoked = true, revoked_at = $2
		WHERE id = $1
	`, tokenID, time.Now())
	return err
}

func (r *RefreshTokenRepository) RevokeAllForUser(ctx context.Context, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE session.refresh_token
		SET is_revoked = true, revoked_at = now()
		WHERE user_id = $1 AND is_revoked = false
	`, userID)
	return err
}

func (r *RefreshTokenRepository) ListActiveByUser(ctx context.Context, userID string) ([]*domain.RefreshToken, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, token_hash, device_hint, ip_address, expires_at, is_revoked, revoked_at, created_at
		FROM session.refresh_token
		WHERE user_id = $1 AND is_revoked = false AND expires_at > now()
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.RefreshToken
	for rows.Next() {
		var t domain.RefreshToken
		if err := rows.Scan(&t.ID, &t.UserID, &t.TokenHash, &t.DeviceHint, &t.IPAddress,
			&t.ExpiresAt, &t.IsRevoked, &t.RevokedAt, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &t)
	}
	return out, rows.Err()
}
