// Package postgres implementa los puertos de application/port usando
// database/sql + lib/pq contra el esquema real de iam_db (design-software-*).
// Todas las queries califican el esquema explícitamente (identity., rbac.,
// rbac_catalog., session., identity_audit.) para no depender de search_path.
package postgres

import (
	"context"
	"database/sql"
	"time"

	"iam-api/internal/modules/auth/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

const selectUserColumns = `
	id, email, password_hash, first_name, last_name, actor_type, actor_id,
	is_active, last_login_at, failed_attempts, locked_until, created_at, updated_at
`

func scanUser(row *sql.Row) (*domain.User, error) {
	var u domain.User
	err := row.Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName, &u.ActorType, &u.ActorID,
		&u.IsActive, &u.LastLoginAt, &u.FailedAttempts, &u.LockedUntil, &u.CreatedAt, &u.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	row := r.db.QueryRowContext(ctx, `SELECT `+selectUserColumns+` FROM identity."user" WHERE email = $1`, email)
	return scanUser(row)
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	row := r.db.QueryRowContext(ctx, `SELECT `+selectUserColumns+` FROM identity."user" WHERE id = $1`, id)
	return scanUser(row)
}

func (r *UserRepository) RegisterFailedAttempt(ctx context.Context, userID string, failedAttempts int16, lockedUntil *time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE identity."user"
		SET failed_attempts = $2, locked_until = $3, updated_at = now()
		WHERE id = $1
	`, userID, failedAttempts, lockedUntil)
	return err
}

func (r *UserRepository) RegisterSuccessfulLogin(ctx context.Context, userID string, loginAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE identity."user"
		SET failed_attempts = 0, locked_until = NULL, last_login_at = $2, updated_at = now()
		WHERE id = $1
	`, userID, loginAt)
	return err
}

func (r *UserRepository) UpdatePassword(ctx context.Context, userID, newPasswordHash string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE identity."user"
		SET password_hash = $2, updated_at = now()
		WHERE id = $1
	`, userID, newPasswordHash)
	return err
}
