package http

import (
	"encoding/json"
	"net/http"

	shared "iam-api/internal/transport/http"
)

// POST /auth/logout — HU-03
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		shared.WriteError(w, http.StatusBadRequest, "INVALID_BODY", "Cuerpo de la petición inválido")
		return
	}
	if err := h.logout.Execute(r.Context(), req.RefreshToken); err != nil {
		writeUseCaseError(w, err)
		return
	}
	shared.NoContent(w)
}
