// Package apperr define un tipo de error de negocio agnóstico de HTTP.
// El dominio y los casos de uso devuelven *AppError; la capa de transporte
// HTTP es la única que sabe traducir eso a un status code + envelope.
// Así el dominio no importa "net/http" (regla de dependencia de DDD: el
// dominio no depende de infraestructura ni de transporte).
package apperr

import "net/http"

type AppError struct {
	Code       string // código de dominio, ej: INVALID_CREDENTIALS
	Message    string
	HTTPStatus int
}

func (e *AppError) Error() string { return e.Message }

func New(code, message string, status int) *AppError {
	return &AppError{Code: code, Message: message, HTTPStatus: status}
}

// Catálogo de errores de dominio del contrato iam-api (07-api/contracts).
var (
	ErrInvalidCredentials = New("INVALID_CREDENTIALS", "Email o contraseña incorrectos", http.StatusUnauthorized)
	ErrAccountLocked      = New("ACCOUNT_LOCKED", "Cuenta bloqueada temporalmente", http.StatusUnauthorized)
	ErrAccountInactive    = New("ACCOUNT_INACTIVE", "Cuenta desactivada", http.StatusUnauthorized)
	ErrTokenExpired       = New("TOKEN_EXPIRED", "Access token expirado", http.StatusUnauthorized)
	ErrTokenRevoked       = New("TOKEN_REVOKED", "Refresh token revocado", http.StatusUnauthorized)
	ErrTokenInvalid       = New("TOKEN_INVALID", "Token malformado o firma inválida", http.StatusUnauthorized)
	ErrUserNotFound       = New("USER_NOT_FOUND", "Usuario no encontrado", http.StatusNotFound)
	ErrInsufficientPerms  = New("INSUFFICIENT_PERMISSIONS", "No tiene acceso a este recurso", http.StatusForbidden)
	ErrInternal           = New("INTERNAL_ERROR", "Ocurrió un error inesperado", http.StatusInternalServerError)
)
