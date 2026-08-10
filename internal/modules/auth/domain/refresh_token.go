package domain

import "time"

// RefreshToken representa una sesión de renovación (session.refresh_token).
// El valor en texto plano nunca se persiste (DEC-003): solo TokenHash (SHA-256).
type RefreshToken struct {
	ID         string
	UserID     string
	TokenHash  string
	DeviceHint *string
	IPAddress  *string
	ExpiresAt  time.Time
	IsRevoked  bool
	RevokedAt  *time.Time
	CreatedAt  time.Time
}

// IsValid indica si el refresh token todavía puede usarse para renovar sesión.
func (t *RefreshToken) IsValid(now time.Time) bool {
	return !t.IsRevoked && t.ExpiresAt.After(now)
}
