// Package domain del módulo users reutiliza el agregado User de auth/domain
// (ambos módulos leen/escriben identity.user; es el mismo agregado de
// identidad visto desde dos casos de uso distintos: autenticarse vs
// administrar). No se duplica la entidad para no duplicar sus reglas
// de negocio (bloqueo, actor_type, etc.), ya validadas en el módulo auth.
package domain

import "time"

// UserListItem es la proyección resumida que se muestra en GET /users.
type UserListItem struct {
	ID       string
	Email    string
	FullName string
	IsActive bool
	Roles    []string
}

// UserDetail es la proyección completa de GET /users/{id}: incluye
// roles con su centro de formación y las sesiones activas.
type UserDetail struct {
	ID             string
	Email          string
	FirstName      string
	LastName       string
	ActorType      string
	ActorID        *string
	IsActive       bool
	LastLoginAt    *time.Time
	Roles          []RoleAssignment
	ActiveSessions int
}

type RoleAssignment struct {
	RoleID           string
	RoleName         string
	TrainingCenterID *string
	AssignedAt       time.Time
	ExpiresAt        *time.Time
}

// NewUserInput son los datos necesarios para crear un usuario (POST /users).
type NewUserInput struct {
	Email            string
	FirstName        string
	LastName         string
	ActorType        string
	ActorID          *string
	InitialRole      string
	TrainingCenterID *string
	CreatedBy        string
}

// SessionSummary es una sesión activa de un usuario (GET /users/{id}/sessions).
type SessionSummary struct {
	ID         string
	DeviceHint *string
	IPAddress  *string
	CreatedAt  time.Time
	ExpiresAt  time.Time
}
