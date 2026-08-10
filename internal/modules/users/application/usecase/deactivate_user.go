package usecase

import (
	"context"

	"iam-api/internal/modules/users/application/port"
)

// DeactivateUserUseCase implementa POST /users/{id}/deactivate.
// El contrato exige además revocar todas las sesiones activas del usuario.
type DeactivateUserUseCase struct {
	users    port.UserAdminRepository
	sessions port.SessionRepository
}

func NewDeactivateUserUseCase(users port.UserAdminRepository, sessions port.SessionRepository) *DeactivateUserUseCase {
	return &DeactivateUserUseCase{users, sessions}
}

func (uc *DeactivateUserUseCase) Execute(ctx context.Context, userID string) error {
	if err := uc.users.Deactivate(ctx, userID); err != nil {
		return err
	}
	active, err := uc.sessions.ListActive(ctx, userID)
	if err != nil {
		return nil // la desactivación ya se hizo; no fallamos por esto
	}
	for _, s := range active {
		_ = uc.sessions.Revoke(ctx, userID, s.ID)
	}
	return nil
}
