package http

import (
	"net/http"

	shared "iam-api/internal/transport/http"
)

type userDetailResponse struct {
	ID             string           `json:"id"`
	Email          string           `json:"email"`
	FirstName      string           `json:"first_name"`
	LastName       string           `json:"last_name"`
	ActorType      string           `json:"actor_type"`
	ActorID        *string          `json:"actor_id,omitempty"`
	IsActive       bool             `json:"is_active"`
	ActiveSessions int              `json:"active_sessions"`
	Roles          []roleAssignment `json:"roles"`
}

type roleAssignment struct {
	RoleName         string  `json:"role_name"`
	TrainingCenterID *string `json:"training_center_id,omitempty"`
}

// GET /users/{id} — requiere feature IDENTITY_USER_VIEW.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	detail, err := h.get.Execute(r.Context(), id)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}

	roles := make([]roleAssignment, 0, len(detail.Roles))
	for _, ra := range detail.Roles {
		roles = append(roles, roleAssignment{RoleName: ra.RoleName, TrainingCenterID: ra.TrainingCenterID})
	}

	shared.WriteJSON(w, http.StatusOK, userDetailResponse{
		ID: detail.ID, Email: detail.Email, FirstName: detail.FirstName, LastName: detail.LastName,
		ActorType: detail.ActorType, ActorID: detail.ActorID, IsActive: detail.IsActive,
		ActiveSessions: detail.ActiveSessions, Roles: roles,
	})
}
