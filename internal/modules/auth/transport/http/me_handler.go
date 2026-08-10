package http

import (
	"net/http"

	"iam-api/internal/apperr"
	shared "iam-api/internal/transport/http"
)

type meResponse struct {
	ID        string     `json:"id"`
	Email     string     `json:"email"`
	ActorType string     `json:"actor_type"`
	ActorID   *string    `json:"actor_id,omitempty"`
	Roles     []roleView `json:"roles"`
	Features  []string   `json:"features"`
	Modules   []string   `json:"modules"`
}

type roleView struct {
	Name             string  `json:"name"`
	TrainingCenterID *string `json:"training_center_id,omitempty"`
}

// GET /auth/me — HU-04. Requiere el middleware RequireAuth montado en la ruta.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := shared.ClaimsFromContext(r.Context())
	if !ok {
		shared.WriteError(w, http.StatusUnauthorized, apperr.ErrTokenInvalid.Code, apperr.ErrTokenInvalid.Message)
		return
	}

	result, err := h.me.Execute(r.Context(), claims.Subject)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}

	roles := make([]roleView, 0, len(result.Roles))
	for _, ro := range result.Roles {
		roles = append(roles, roleView{Name: ro.RoleName, TrainingCenterID: ro.TrainingCenterID})
	}

	shared.WriteJSON(w, http.StatusOK, meResponse{
		ID: result.ID, Email: result.Email, ActorType: result.ActorType, ActorID: result.ActorID,
		Roles: roles, Features: result.Features, Modules: result.Modules,
	})
}
