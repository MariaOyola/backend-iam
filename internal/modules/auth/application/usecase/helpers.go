package usecase

import (
	"time"

	"github.com/google/uuid"

	"iam-api/internal/modules/auth/domain"
	"iam-api/internal/security"
)

// buildRefreshToken construye la entidad de dominio lista para persistir,
// calculando el hash del valor en texto plano (DEC-003) y su expiración.
func buildRefreshToken(userID, plainToken string, actx AuthContext, now time.Time, ttl time.Duration) *domain.RefreshToken {
	return &domain.RefreshToken{
		ID:        uuid.NewString(),
		UserID:    userID,
		TokenHash: security.HashOpaqueToken(plainToken),
		IPAddress: actx.IPAddress,
		ExpiresAt: now.Add(ttl),
		IsRevoked: false,
		CreatedAt: now,
	}
}
