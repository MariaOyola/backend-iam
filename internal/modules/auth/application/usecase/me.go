package usecase

import (
	"context"

	"iam-api/internal/apperr"
	"iam-api/internal/modules/auth/application/port"
)

// MeUseCase implementa GET /auth/me. Se resuelve consultando la BD (no solo
// leyendo el JWT) para reflejar cambios de rol/estado en tiempo real, tal
// como exige el caso de uso de administración de accesos.
type MeUseCase struct {
	users  port.UserRepository
	access port.AccessRepository
}

func NewMeUseCase(users port.UserRepository, access port.AccessRepository) *MeUseCase {
	return &MeUseCase{users, access}
}

func (uc *MeUseCase) Execute(ctx context.Context, userID string) (*MeResult, error) {
	user, err := uc.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil || !user.IsActive {
		return nil, apperr.ErrUserNotFound
	}

	profile, err := uc.access.GetAccessProfile(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	return &MeResult{
		ID:        user.ID,
		Email:     user.Email,
		ActorType: string(user.ActorType),
		ActorID:   user.ActorID,
		Roles:     profile.Roles,
		Features:  profile.FeatureCodes(),
		Modules:   profile.Modules,
	}, nil
}
