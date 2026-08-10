package http

import (
	"net/http"

	"iam-api/internal/security"
	shared "iam-api/internal/transport/http"
)

// RegisterRoutes monta las rutas del módulo auth sobre el mux raíz del servicio.
// Es el único punto donde el módulo "sabe" cuáles de sus rutas requieren token.
//
// Nota de trazabilidad: cada línea de abajo pertenece a una HU distinta.
// Si prefieres commitear rama por rama, agrega las líneas en este orden:
//
//	HU-01 -> login | HU-02 -> refresh | HU-03 -> logout | HU-04 -> me
func RegisterRoutes(mux *http.ServeMux, h *Handler, pr *PasswordResetHandler, issuer *security.TokenIssuer) {
	mux.HandleFunc("POST /api/v1/auth/login", h.Login) // HU-01

	mux.HandleFunc("POST /api/v1/auth/refresh", h.Refresh) // HU-02

	mux.HandleFunc("POST /api/v1/auth/logout", h.Logout) // HU-03

	requireAuth := shared.RequireAuth(issuer)
	mux.Handle("GET /api/v1/auth/me", requireAuth(http.HandlerFunc(h.Me))) // HU-04

	mux.HandleFunc("POST /api/v1/auth/password-reset/request", pr.Request) // HU-05
	mux.HandleFunc("POST /api/v1/auth/password-reset/confirm", pr.Confirm) // HU-05
}
