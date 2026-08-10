package usecase

import (
	"context"

	"iam-api/internal/apperr"
	"iam-api/internal/modules/users/application/port"
	"iam-api/internal/modules/users/domain"
	"iam-api/internal/security"
)

type CreateUserUseCase struct {
	users  port.UserAdminRepository
	roles  port.RoleRepository
	hasher *security.PasswordHasher
}

func NewCreateUserUseCase(users port.UserAdminRepository, roles port.RoleRepository, hasher *security.PasswordHasher) *CreateUserUseCase {
	return &CreateUserUseCase{users, roles, hasher}
}

type CreateUserResult struct {
	UserID            string
	TemporaryPassword string
}

// Execute crea la cuenta con una contraseña temporal generada por el sistema
// (el contrato dice: "la contraseña temporal se envía también al email").
func (uc *CreateUserUseCase) Execute(ctx context.Context, input domain.NewUserInput) (*CreateUserResult, error) {
	exists, err := uc.users.EmailExists(ctx, input.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperr.New("EMAIL_ALREADY_EXISTS", "Ya existe un usuario con ese email", 409)
	}

	tempPassword, err := security.GenerateOpaqueToken()
	if err != nil {
		return nil, apperr.ErrInternal
	}
	tempPassword = tempPassword[:12] // contraseña temporal legible, 12 caracteres

	hash, err := uc.hasher.Hash(tempPassword)
	if err != nil {
		return nil, apperr.ErrInternal
	}

	userID, err := uc.users.Create(ctx, input, hash)
	if err != nil {
		return nil, err
	}

	if input.InitialRole != "" {
		roleID, err := uc.roles.FindRoleIDByName(ctx, input.InitialRole)
		if err != nil {
			return nil, apperr.New("INVALID_ROLE", "El rol inicial indicado no existe", 400)
		}
		_ = roleID
		if err := uc.roles.AssignRole(ctx, port.AssignRoleInput{
			UserID: userID, RoleName: input.InitialRole,
			TrainingCenterID: input.TrainingCenterID, AssignedBy: input.CreatedBy,
		}); err != nil {
			return nil, err
		}
	}

	return &CreateUserResult{UserID: userID, TemporaryPassword: tempPassword}, nil
}
