package usecase

import (
	"context"

	"iam-api/internal/modules/users/application/port"
)

type RevokeRoleUseCase struct {
	roles port.RoleRepository
}

func NewRevokeRoleUseCase(roles port.RoleRepository) *RevokeRoleUseCase {
	return &RevokeRoleUseCase{roles}
}

func (uc *RevokeRoleUseCase) Execute(ctx context.Context, userID, roleName string) error {
	return uc.roles.RevokeRole(ctx, userID, roleName)
}
