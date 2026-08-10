package usecase

import (
	"context"
	"time"

	"iam-api/internal/apperr"
	"iam-api/internal/modules/users/application/port"
)

type AssignRoleUseCase struct {
	roles port.RoleRepository
}

func NewAssignRoleUseCase(roles port.RoleRepository) *AssignRoleUseCase {
	return &AssignRoleUseCase{roles}
}

func (uc *AssignRoleUseCase) Execute(ctx context.Context, userID, roleName string, trainingCenterID *string, expiresAt *time.Time, assignedBy string) error {
	if _, err := uc.roles.FindRoleIDByName(ctx, roleName); err != nil {
		return apperr.New("INVALID_ROLE", "El rol indicado no existe", 400)
	}
	return uc.roles.AssignRole(ctx, port.AssignRoleInput{
		UserID: userID, RoleName: roleName,
		TrainingCenterID: trainingCenterID, AssignedBy: assignedBy, ExpiresAt: expiresAt,
	})
}
