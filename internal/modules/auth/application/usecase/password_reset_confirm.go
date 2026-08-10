package usecase

import (
	"context"
	"time"

	"iam-api/internal/apperr"
	"iam-api/internal/modules/auth/application/port"
	"iam-api/internal/security"
)

// ConfirmPasswordResetUseCase implementa POST /auth/password-reset/confirm.
type ConfirmPasswordResetUseCase struct {
	users  port.UserRepository
	resets port.PasswordResetRepository
	tokens port.RefreshTokenRepository
	hasher *security.PasswordHasher
}

func NewConfirmPasswordResetUseCase(users port.UserRepository, resets port.PasswordResetRepository, tokens port.RefreshTokenRepository, hasher *security.PasswordHasher) *ConfirmPasswordResetUseCase {
	return &ConfirmPasswordResetUseCase{users, resets, tokens, hasher}
}

func (uc *ConfirmPasswordResetUseCase) Execute(ctx context.Context, plainToken, newPassword string) error {
	now := time.Now()
	hash := security.HashOpaqueToken(plainToken)

	req, err := uc.resets.FindByHash(ctx, hash)
	if err != nil {
		return err
	}
	if req == nil {
		return apperr.New("RESET_TOKEN_EXPIRED", "Token de reset expirado o ya usado", 400)
	}
	if !req.IsValid(now) {
		return apperr.New("RESET_TOKEN_EXPIRED", "Token de reset expirado o ya usado", 400)
	}

	newHash, err := uc.hasher.Hash(newPassword)
	if err != nil {
		return apperr.ErrInternal
	}

	if err := uc.users.UpdatePassword(ctx, req.UserID, newHash); err != nil {
		return err
	}
	if err := uc.resets.MarkUsed(ctx, req.ID); err != nil {
		return err
	}
	// Práctica defensiva: si la contraseña cambió, cerramos todas las
	// sesiones activas para invalidar cualquier acceso previo comprometido.
	_ = uc.tokens.RevokeAllForUser(ctx, req.UserID)

	return nil
}
