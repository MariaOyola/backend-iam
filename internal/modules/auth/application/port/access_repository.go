package port

import (
	"context"

	"iam-api/internal/modules/auth/domain"
)

// AccessRepository calcula el RBAC efectivo de un usuario:
// role -> feature -> scope (rbac.role_feature) más los overrides individuales
// (rbac.user_scope_override), según rbac-design.md.
type AccessRepository interface {
	GetAccessProfile(ctx context.Context, userID string) (*domain.AccessProfile, error)
}
