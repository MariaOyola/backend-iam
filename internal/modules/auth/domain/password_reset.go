package domain

import "time"

// PasswordResetRequest representa una solicitud de recuperación de contraseña
// (session.password_reset_request). El valor en texto plano del token nunca
// se persiste, igual que el refresh token (mismo patrón, DEC-003).
type PasswordResetRequest struct {
	ID          string
	UserID      string
	TokenHash   string
	ExpiresAt   time.Time
	IsUsed      bool
	RequestedAt time.Time
	IPAddress   *string
}

// IsValid indica si la solicitud todavía puede usarse para fijar una contraseña nueva.
func (p *PasswordResetRequest) IsValid(now time.Time) bool {
	return !p.IsUsed && p.ExpiresAt.After(now)
}
