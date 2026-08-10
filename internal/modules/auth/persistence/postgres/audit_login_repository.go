package postgres

import (
	"context"
	"database/sql"

	"iam-api/internal/modules/auth/application/port"
)

type AuditLoginRepository struct {
	db *sql.DB
}

func NewAuditLoginRepository(db *sql.DB) *AuditLoginRepository {
	return &AuditLoginRepository{db: db}
}

func (r *AuditLoginRepository) Record(ctx context.Context, rec port.AuditLoginRecord) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO identity_audit.audit_login
			(user_id, email_attempted, outcome, ip_address, user_agent)
		VALUES ($1, $2, $3, $4, $5)
	`, rec.UserID, rec.EmailAttempted, rec.Outcome, rec.IPAddress, rec.UserAgent)
	return err
}
