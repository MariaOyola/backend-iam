package usecase

import (
	"context"

	"iam-api/internal/apperr"
	"iam-api/internal/modules/auth/application/port"
	"iam-api/internal/security"
)

// LogoutUseCase implementa POST /auth/logout: revoca el refresh token activo.
type LogoutUseCase struct {
	tokens port.RefreshTokenRepository
}

func NewLogoutUseCase(tokens port.RefreshTokenRepository) *LogoutUseCase {
	return &LogoutUseCase{tokens}
}

func (uc *LogoutUseCase) Execute(ctx context.Context, plainRefreshToken string) error {
	hash := security.HashOpaqueToken(plainRefreshToken)

	token, err := uc.tokens.FindByHash(ctx, hash)
	if err != nil {
		return err
	}
	if token == nil {
		return apperr.ErrTokenInvalid
	}
	return uc.tokens.Revoke(ctx, token.ID)
}
