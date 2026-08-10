// Package port define los contratos (interfaces) que la capa de aplicación
// necesita para trabajar, sin saber cómo se implementan. persistence/postgres
// es el adaptador concreto; la aplicación solo conoce esta interfaz.
package port

import (
	"context"
	"time"

	"iam-api/internal/modules/auth/domain"
)

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, id string) (*domain.User, error)

	// RegisterFailedAttempt persiste el nuevo contador de intentos y el bloqueo.
	RegisterFailedAttempt(ctx context.Context, userID string, failedAttempts int16, lockedUntil *time.Time) error

	// RegisterSuccessfulLogin resetea intentos/bloqueo y marca last_login_at.
	RegisterSuccessfulLogin(ctx context.Context, userID string, loginAt time.Time) error

	// UpdatePassword sobreescribe el password_hash (usado por password-reset/confirm).
	UpdatePassword(ctx context.Context, userID, newPasswordHash string) error
}
