package http

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"iam-api/internal/apperr"
	"iam-api/internal/security"
)

type ctxKey string

const claimsCtxKey ctxKey = "auth_claims"

// Logging registra método, ruta, status y latencia de cada request.
// (Observabilidad transversal: en un entorno real esto emitiría logs
// estructurados con trace_id, ver 13-operations/observability.md).
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		log.Printf("%s %s -> %d (%s)", r.Method, r.URL.Path, sw.status, time.Since(start))
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// Recover evita que un panic tumbe el servidor y lo traduce a 500 controlado.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic recovered: %v", rec)
				WriteError(w, http.StatusInternalServerError, apperr.ErrInternal.Code, apperr.ErrInternal.Message)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// RequireAuth valida el Bearer access token y coloca sus claims en el contexto.
// Cualquier módulo puede usarlo para proteger sus rutas (GET /auth/me,
// POST /auth/logout, /users, /roles, etc.).
func RequireAuth(issuer *security.TokenIssuer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				WriteError(w, http.StatusUnauthorized, apperr.ErrTokenInvalid.Code, "Falta el header Authorization: Bearer <token>")
				return
			}
			raw := strings.TrimPrefix(header, "Bearer ")

			claims, err := issuer.Verify(raw)
			if err != nil {
				if err == security.ErrTokenExpired {
					WriteError(w, http.StatusUnauthorized, apperr.ErrTokenExpired.Code, apperr.ErrTokenExpired.Message)
					return
				}
				WriteError(w, http.StatusUnauthorized, apperr.ErrTokenInvalid.Code, apperr.ErrTokenInvalid.Message)
				return
			}

			ctx := context.WithValue(r.Context(), claimsCtxKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ClaimsFromContext recupera los claims puestos por RequireAuth.
func ClaimsFromContext(ctx context.Context) (*security.AccessClaims, bool) {
	c, ok := ctx.Value(claimsCtxKey).(*security.AccessClaims)
	return c, ok
}

// RequireFeature exige que el JWT tenga el feature indicado (con cualquier
// scope) además de ser válido. Implementa la columna "Feature requerido"
// del contrato (ej: IDENTITY_USER_VIEW, IDENTITY_USER_MANAGE, IDENTITY_ROLE_ASSIGN).
// Debe montarse DESPUÉS de RequireAuth en la cadena de middlewares.
func RequireFeature(featureCode string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				WriteError(w, http.StatusUnauthorized, "TOKEN_INVALID", "Falta autenticación")
				return
			}
			for _, f := range claims.Features {
				// f viene como "CODE:SCOPE"; comparamos solo el código.
				if len(f) >= len(featureCode) && f[:len(featureCode)] == featureCode {
					next.ServeHTTP(w, r)
					return
				}
			}
			WriteError(w, http.StatusForbidden, "INSUFFICIENT_PERMISSIONS", "No tiene acceso a este recurso",
				ErrorDetail{Field: "required_feature", Issue: featureCode})
		})
	}
}
