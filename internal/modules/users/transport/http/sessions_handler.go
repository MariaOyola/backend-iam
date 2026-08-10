package http

import (
	"net/http"

	shared "iam-api/internal/transport/http"
)

type sessionResponse struct {
	ID         string  `json:"id"`
	DeviceHint *string `json:"device_hint,omitempty"`
	IPAddress  *string `json:"ip_address,omitempty"`
	CreatedAt  string  `json:"created_at"`
	ExpiresAt  string  `json:"expires_at"`
}

// GET /users/{id}/sessions — requiere feature IDENTITY_USER_VIEW.
func (h *Handler) ListSessions(w http.ResponseWriter, r *http.Request) {
	userID := pathParam(r, "id")
	sessions, err := h.sessions.Execute(r.Context(), userID)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}

	resp := make([]sessionResponse, 0, len(sessions))
	for _, s := range sessions {
		resp = append(resp, sessionResponse{
			ID: s.ID, DeviceHint: s.DeviceHint, IPAddress: s.IPAddress,
			CreatedAt: s.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			ExpiresAt: s.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}
	shared.WriteJSON(w, http.StatusOK, resp)
}
