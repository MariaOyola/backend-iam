// Package domain contiene las entidades y reglas de negocio del módulo auth,
// sin ninguna dependencia de SQL, HTTP o frameworks (regla base de DDD:
// el dominio es el centro, todo lo demás depende de él, nunca al revés).
package domain

import "time"

// ActorType refleja el CHECK ck_user_actor_type de identity.user.
type ActorType string

const (
	ActorTypeUser       ActorType = "USER"
	ActorTypeInstructor ActorType = "INSTRUCTOR"
	ActorTypeLearner    ActorType = "LEARNER"
)

// Umbrales de bloqueo de cuenta (data-model.md, sección identity.user):
// 5 intentos fallidos -> bloqueo 15 min. 10 intentos -> bloqueo 24 h.
const (
	maxAttemptsShortLock = 5
	shortLockDuration    = 15 * time.Minute
	maxAttemptsLongLock  = 10
	longLockDuration     = 24 * time.Hour
)

// User es la entidad raíz de agregado de identidad (identity.user).
type User struct {
	ID             string
	Email          string
	PasswordHash   string
	FirstName      string
	LastName       string
	ActorType      ActorType
	ActorID        *string
	IsActive       bool
	LastLoginAt    *time.Time
	FailedAttempts int16
	LockedUntil    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}

// IsLocked indica si la cuenta está bloqueada temporalmente en este instante.
func (u *User) IsLocked(now time.Time) bool {
	return u.LockedUntil != nil && u.LockedUntil.After(now)
}

// RegisterFailedAttempt aplica la regla de bloqueo progresivo del dominio.
// Debe llamarse cada vez que la contraseña ingresada no coincide.
// Devuelve el nuevo estado (failed_attempts, locked_until) para persistir.
func (u *User) RegisterFailedAttempt(now time.Time) (failedAttempts int16, lockedUntil *time.Time) {
	u.FailedAttempts++

	switch {
	case u.FailedAttempts >= maxAttemptsLongLock:
		until := now.Add(longLockDuration)
		u.LockedUntil = &until
	case u.FailedAttempts >= maxAttemptsShortLock:
		until := now.Add(shortLockDuration)
		u.LockedUntil = &until
	}

	return u.FailedAttempts, u.LockedUntil
}

// RegisterSuccessfulLogin resetea el contador de intentos fallidos y el bloqueo,
// y marca el instante del login exitoso (DEC de negocio: reset en login exitoso).
func (u *User) RegisterSuccessfulLogin(now time.Time) {
	u.FailedAttempts = 0
	u.LockedUntil = nil
	u.LastLoginAt = &now
}
