// Package usecase contiene la lógica de aplicación del módulo auth:
// orquesta el dominio y los puertos, sin saber si detrás hay Postgres o HTTP.
package usecase

import "iam-api/internal/modules/auth/domain"

// AuthContext son metadatos de la petición HTTP que el dominio necesita
// para auditoría (IP, user agent), sin acoplar el dominio a net/http.
type AuthContext struct {
	IPAddress *string
	UserAgent *string
}

// SessionResult es la respuesta común de /auth/login y /auth/refresh
// (el contrato dice: "response de /refresh es igual a /login pero sin
// cambiar el refresh_token").
type SessionResult struct {
	AccessToken  string
	RefreshToken string
	TokenType    string
	ExpiresIn    int64 // segundos
	User         UserSummary
}

type UserSummary struct {
	ID               string
	Email            string
	FullName         string
	Roles            []string
	TrainingCenterID *string
	Features         []string
}

// MeResult es la respuesta de GET /auth/me.
type MeResult struct {
	ID        string
	Email     string
	ActorType string
	ActorID   *string
	Roles     []domain.RoleAssignment
	Features  []string
	Modules   []string
}
