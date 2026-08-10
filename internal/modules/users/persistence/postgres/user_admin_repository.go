package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"iam-api/internal/modules/users/application/port"
	"iam-api/internal/modules/users/domain"
)

type UserAdminRepository struct {
	db *sql.DB
}

func NewUserAdminRepository(db *sql.DB) *UserAdminRepository {
	return &UserAdminRepository{db: db}
}

func (r *UserAdminRepository) List(ctx context.Context, filter port.ListUsersFilter) ([]domain.UserListItem, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	argN := 1

	if filter.IsActive != nil {
		where = append(where, fmt.Sprintf("u.is_active = $%d", argN))
		args = append(args, *filter.IsActive)
		argN++
	}
	if filter.TrainingCenterID != nil {
		where = append(where, fmt.Sprintf("EXISTS (SELECT 1 FROM rbac.user_role ur WHERE ur.user_id = u.id AND ur.training_center_id = $%d)", argN))
		args = append(args, *filter.TrainingCenterID)
		argN++
	}
	if filter.RoleName != nil {
		where = append(where, fmt.Sprintf("EXISTS (SELECT 1 FROM rbac.user_role ur JOIN rbac.role ro ON ro.id = ur.role_id WHERE ur.user_id = u.id AND ro.name = $%d)", argN))
		args = append(args, *filter.RoleName)
		argN++
	}
	whereClause := strings.Join(where, " AND ")

	var total int
	countQuery := `SELECT COUNT(*) FROM identity."user" u WHERE ` + whereClause
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.PageSize
	args = append(args, filter.PageSize, offset)
	listQuery := fmt.Sprintf(`
		SELECT u.id, u.email, u.first_name, u.last_name, u.is_active
		FROM identity."user" u
		WHERE %s
		ORDER BY u.last_name, u.first_name
		LIMIT $%d OFFSET $%d
	`, whereClause, argN, argN+1)

	rows, err := r.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []domain.UserListItem
	for rows.Next() {
		var it domain.UserListItem
		var firstName, lastName string
		if err := rows.Scan(&it.ID, &it.Email, &firstName, &lastName, &it.IsActive); err != nil {
			return nil, 0, err
		}
		it.FullName = firstName + " " + lastName
		items = append(items, it)
	}
	return items, total, rows.Err()
}

func (r *UserAdminRepository) GetDetail(ctx context.Context, userID string) (*domain.UserDetail, error) {
	var d domain.UserDetail
	err := r.db.QueryRowContext(ctx, `
		SELECT id, email, first_name, last_name, actor_type, actor_id, is_active, last_login_at
		FROM identity."user" WHERE id = $1
	`, userID).Scan(&d.ID, &d.Email, &d.FirstName, &d.LastName, &d.ActorType, &d.ActorID, &d.IsActive, &d.LastLoginAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT ro.id, ro.name, ur.training_center_id, ur.assigned_at, ur.expires_at
		FROM rbac.user_role ur JOIN rbac.role ro ON ro.id = ur.role_id
		WHERE ur.user_id = $1
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var ra domain.RoleAssignment
		if err := rows.Scan(&ra.RoleID, &ra.RoleName, &ra.TrainingCenterID, &ra.AssignedAt, &ra.ExpiresAt); err != nil {
			return nil, err
		}
		d.Roles = append(d.Roles, ra)
	}

	_ = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM session.refresh_token
		WHERE user_id = $1 AND is_revoked = false AND expires_at > now()
	`, userID).Scan(&d.ActiveSessions)

	return &d, nil
}

func (r *UserAdminRepository) Create(ctx context.Context, input domain.NewUserInput, passwordHash string) (string, error) {
	id := uuid.NewString()
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO identity."user"
			(id, email, password_hash, first_name, last_name, actor_type, actor_id, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, true)
	`, id, input.Email, passwordHash, input.FirstName, input.LastName, input.ActorType, input.ActorID)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (r *UserAdminRepository) Update(ctx context.Context, userID, firstName, lastName string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE identity."user" SET first_name = $2, last_name = $3, updated_at = now() WHERE id = $1
	`, userID, firstName, lastName)
	return err
}

func (r *UserAdminRepository) Deactivate(ctx context.Context, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE identity."user" SET is_active = false, updated_at = now() WHERE id = $1
	`, userID)
	return err
}

func (r *UserAdminRepository) EmailExists(ctx context.Context, email string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM identity."user" WHERE email = $1)`, email).Scan(&exists)
	return exists, err
}
