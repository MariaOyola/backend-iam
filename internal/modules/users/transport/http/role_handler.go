package http

import (
	"encoding/json"
	"net/http"
	"time"

	shared "iam-api/internal/transport/http"
)

type assignRoleRequest struct {
	RoleName         string     `json:"role_name"`
	TrainingCenterID *string    `json:"training_center_id"`
	ExpiresAt        *time.Time `json:"expires_at"`
}

// POST /users/{id}/roles — requiere feature IDENTITY_ROLE_ASSIGN.
func (h *Handler) AssignRole(w http.ResponseWriter, r *http.Request) {
	userID := pathParam(r, "id")
	var req assignRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		shared.WriteError(w, http.StatusBadRequest, "INVALID_BODY", "Cuerpo de la petición inválido")
		return
	}

	assignedBy := ""
	if claims, ok := shared.ClaimsFromContext(r.Context()); ok {
		assignedBy = claims.Subject
	}

	if err := h.assignRole.Execute(r.Context(), userID, req.RoleName, req.TrainingCenterID, req.ExpiresAt, assignedBy); err != nil {
		writeUseCaseError(w, err)
		return
	}
	shared.WriteJSON(w, http.StatusCreated, nil)
}

// DELETE /users/{id}/roles/{role_name} — requiere feature IDENTITY_ROLE_ASSIGN.
func (h *Handler) RevokeRole(w http.ResponseWriter, r *http.Request) {
	userID := pathParam(r, "id")
	roleName := pathParam(r, "role_name")
	if err := h.revokeRole.Execute(r.Context(), userID, roleName); err != nil {
		writeUseCaseError(w, err)
		return
	}
	shared.NoContent(w)
}
