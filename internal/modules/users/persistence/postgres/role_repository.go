package postgres

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	"iam-api/internal/modules/users/application/port"
)

type RoleRepository struct {
	db *sql.DB
}

func NewRoleRepository(db *sql.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

func (r *RoleRepository) FindRoleIDByName(ctx context.Context, roleName string) (string, error) {
	var id string
	err := r.db.QueryRowContext(ctx, `SELECT id FROM rbac.role WHERE name = $1`, roleName).Scan(&id)
	return id, err
}

func (r *RoleRepository) AssignRole(ctx context.Context, in port.AssignRoleInput) error {
	roleID, err := r.FindRoleIDByName(ctx, in.RoleName)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO rbac.user_role (id, user_id, role_id, training_center_id, assigned_by, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT ON CONSTRAINT uq_user_role_user_id_role_id_training_center_id
		DO UPDATE SET expires_at = EXCLUDED.expires_at, assigned_at = now()
	`, uuid.NewString(), in.UserID, roleID, in.TrainingCenterID, in.AssignedBy, in.ExpiresAt)
	return err
}

func (r *RoleRepository) RevokeRole(ctx context.Context, userID, roleName string) error {
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM rbac.user_role
		WHERE user_id = $1
		  AND role_id = (SELECT id FROM rbac.role WHERE name = $2)
	`, userID, roleName)
	return err
}
