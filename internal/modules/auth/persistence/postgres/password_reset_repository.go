package postgres

import (
	"context"
	"database/sql"
	"time"

	"iam-api/internal/modules/auth/domain"
)

type PasswordResetRepository struct {
	db *sql.DB
}

func NewPasswordResetRepository(db *sql.DB) *PasswordResetRepository {
	return &PasswordResetRepository{db: db}
}

func (r *PasswordResetRepository) Create(ctx context.Context, req *domain.PasswordResetRequest) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO session.password_reset_request
			(id, user_id, token_hash, expires_at, is_used, requested_at, ip_address)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, req.ID, req.UserID, req.TokenHash, req.ExpiresAt, req.IsUsed, req.RequestedAt, req.IPAddress)
	return err
}

func (r *PasswordResetRepository) FindByHash(ctx context.Context, tokenHash string) (*domain.PasswordResetRequest, error) {
	var p domain.PasswordResetRequest
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, token_hash, expires_at, is_used, requested_at, ip_address
		FROM session.password_reset_request
		WHERE token_hash = $1
	`, tokenHash).Scan(&p.ID, &p.UserID, &p.TokenHash, &p.ExpiresAt, &p.IsUsed, &p.RequestedAt, &p.IPAddress)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PasswordResetRepository) MarkUsed(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE session.password_reset_request SET is_used = true WHERE id = $1
	`, id)
	return err
}

func (r *PasswordResetRepository) CountActiveSince(ctx context.Context, userID string, since time.Time) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM session.password_reset_request
		WHERE user_id = $1 AND is_used = false AND requested_at > $2
	`, userID, since).Scan(&count)
	return count, err
}
