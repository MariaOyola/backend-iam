package port

import (
	"context"
	"time"

	"iam-api/internal/modules/auth/domain"
)

type PasswordResetRepository interface {
	Create(ctx context.Context, req *domain.PasswordResetRequest) error
	FindByHash(ctx context.Context, tokenHash string) (*domain.PasswordResetRequest, error)
	MarkUsed(ctx context.Context, id string) error

	// CountActiveSince cuenta solicitudes no usadas y no expiradas creadas
	// después de "since", para aplicar la regla anti-spam (máx. 3 en 24h).
	CountActiveSince(ctx context.Context, userID string, since time.Time) (int, error)
}
