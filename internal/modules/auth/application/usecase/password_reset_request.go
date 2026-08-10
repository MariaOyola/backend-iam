package usecase

import (
	"context"
	"time"

	"iam-api/internal/modules/auth/application/port"
	"iam-api/internal/security"
)

const (
	passwordResetTTL     = time.Hour
	maxActiveResetPerDay = 3 // regla anti-spam: máx 3 solicitudes activas cada 24h
)

// RequestPasswordResetUseCase implementa POST /auth/password-reset/request.
// El contrato exige responder SIEMPRE 202, exista o no el email
// (no revelar si una cuenta existe es una decisión de seguridad, no un bug).
type RequestPasswordResetUseCase struct {
	users    port.UserRepository
	resets   port.PasswordResetRepository
	email    port.EmailSender
	resetURL string // URL base del frontend donde se pega el token, ej: https://app.sena.edu.co/reset-password
}

func NewRequestPasswordResetUseCase(users port.UserRepository, resets port.PasswordResetRepository, email port.EmailSender, resetURL string) *RequestPasswordResetUseCase {
	return &RequestPasswordResetUseCase{users, resets, email, resetURL}
}

// Execute nunca devuelve error al llamador HTTP en el caso "no existe":
// el handler debe responder 202 pase lo que pase, así que este método solo
// hace best-effort y no interrumpe el flujo si el email no existe.
func (uc *RequestPasswordResetUseCase) Execute(ctx context.Context, email, ip string) {
	user, err := uc.users.FindByEmail(ctx, email)
	if err != nil || user == nil || !user.IsActive {
		return // silencioso a propósito: no revela existencia de la cuenta
	}

	now := time.Now()
	activeCount, err := uc.resets.CountActiveSince(ctx, user.ID, now.Add(-24*time.Hour))
	if err != nil || activeCount >= maxActiveResetPerDay {
		return // regla anti-spam alcanzada; no se crea una nueva solicitud
	}

	plainToken, err := security.GenerateOpaqueToken()
	if err != nil {
		return
	}

	ipCopy := ip
	req := buildPasswordResetRequest(user.ID, plainToken, now, &ipCopy)
	if err := uc.resets.Create(ctx, req); err != nil {
		return
	}

	link := uc.resetURL + "?token=" + plainToken
	_ = uc.email.SendPasswordResetLink(ctx, user.Email, link)
}
