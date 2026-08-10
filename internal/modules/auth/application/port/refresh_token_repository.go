package port

import (
	"context"

	"iam-api/internal/modules/auth/domain"
)

type RefreshTokenRepository interface {
	// Create persiste un nuevo refresh token (ya con su hash calculado).
	Create(ctx context.Context, token *domain.RefreshToken) error

	// FindByHash busca un refresh token por el hash del valor recibido del cliente.
	FindByHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error)

	// Revoke marca un refresh token como revocado (logout).
	Revoke(ctx context.Context, tokenID string) error

	// RevokeAllForUser revoca todas las sesiones activas de un usuario.
	// Se usa al confirmar un reset de contraseña: si alguien más tenía
	// una sesión abierta con la contraseña anterior, queda invalidada.
	RevokeAllForUser(ctx context.Context, userID string) error

	// ListActiveByUser lista las sesiones (refresh tokens) activas de un
	// usuario. Usado por GET /users/{id}/sessions.
	ListActiveByUser(ctx context.Context, userID string) ([]*domain.RefreshToken, error)
}
