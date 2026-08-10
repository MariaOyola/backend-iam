package postgres

import (
	"context"
	"database/sql"

	"iam-api/internal/modules/users/domain"
)

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) ListActive(ctx context.Context, userID string) ([]domain.SessionSummary, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, device_hint, ip_address, created_at, expires_at
		FROM session.refresh_token
		WHERE user_id = $1 AND is_revoked = false AND expires_at > now()
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.SessionSummary
	for rows.Next() {
		var s domain.SessionSummary
		if err := rows.Scan(&s.ID, &s.DeviceHint, &s.IPAddress, &s.CreatedAt, &s.ExpiresAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *SessionRepository) Revoke(ctx context.Context, userID, sessionID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE session.refresh_token
		SET is_revoked = true, revoked_at = now()
		WHERE id = $1 AND user_id = $2
	`, sessionID, userID)
	return err
}
