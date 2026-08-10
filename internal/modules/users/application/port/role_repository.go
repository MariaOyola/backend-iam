package port

import (
	"context"
	"time"

	"iam-api/internal/modules/users/domain"
)

type AssignRoleInput struct {
	UserID           string
	RoleName         string
	TrainingCenterID *string
	AssignedBy       string
	ExpiresAt        *time.Time
}

type RoleRepository interface {
	// FindRoleIDByName resuelve el UUID de un rol a partir de su nombre (ej "COORDINATOR").
	FindRoleIDByName(ctx context.Context, roleName string) (string, error)

	AssignRole(ctx context.Context, in AssignRoleInput) error
	RevokeRole(ctx context.Context, userID, roleName string) error
}

// SessionRepository (del módulo users) consulta sesiones activas para
// GET /users/{id}/sessions. Es una vista distinta del mismo dato que
// auth/persistence/postgres ya administra para login/logout.
type SessionRepository interface {
	ListActive(ctx context.Context, userID string) ([]domain.SessionSummary, error)
	Revoke(ctx context.Context, userID, sessionID string) error
}
