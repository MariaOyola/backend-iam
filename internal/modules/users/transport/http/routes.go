package http

import (
	"net/http"

	"iam-api/internal/security"
	shared "iam-api/internal/transport/http"
)

// RegisterRoutes monta las rutas del módulo users. Todas requieren
// autenticación (RequireAuth) y el feature específico del contrato
// (RequireFeature), aplicando el RBAC real definido en rbac-design.md.
func RegisterRoutes(mux *http.ServeMux, h *Handler, issuer *security.TokenIssuer) {
	auth := shared.RequireAuth(issuer)

	view := func(next http.HandlerFunc) http.Handler {
		return auth(shared.RequireFeature("IDENTITY_USER_VIEW")(next))
	}
	manage := func(next http.HandlerFunc) http.Handler {
		return auth(shared.RequireFeature("IDENTITY_USER_MANAGE")(next))
	}
	assign := func(next http.HandlerFunc) http.Handler {
		return auth(shared.RequireFeature("IDENTITY_ROLE_ASSIGN")(next))
	}

	mux.Handle("GET /api/v1/users", view(h.List))
	mux.Handle("POST /api/v1/users", manage(h.Create))
	mux.Handle("GET /api/v1/users/{id}", view(h.Get))
	mux.Handle("POST /api/v1/users/{id}/deactivate", manage(h.Deactivate))
	mux.Handle("GET /api/v1/users/{id}/sessions", view(h.ListSessions))
	mux.Handle("POST /api/v1/users/{id}/roles", assign(h.AssignRole))
	mux.Handle("DELETE /api/v1/users/{id}/roles/{role_name}", assign(h.RevokeRole))
}
