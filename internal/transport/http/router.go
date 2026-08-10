package http

import (
	"database/sql"
	"net/http"
)

// NewRouter crea el *http.ServeMux raíz con los health checks del runbook
// (GET /health y GET /health/ready) y aplica los middlewares transversales.
// Cada módulo de negocio registra sus propias rutas sobre este mismo mux.
func NewRouter(db *sql.DB) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		if err := db.PingContext(r.Context()); err != nil {
			WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready", "db": "down"})
			return
		}
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ready", "db": "ok"})
	})

	return mux
}

// WithMiddlewares envuelve el mux raíz con CORS + Recover + Logging antes de servirlo.
// CORS va primero: debe responder el preflight OPTIONS antes que cualquier otra cosa.
func WithMiddlewares(mux *http.ServeMux) http.Handler {
	return CORS(Recover(Logging(mux)))
}
