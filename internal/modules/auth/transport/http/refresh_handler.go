package http

import (
	"encoding/json"
	"net/http"

	shared "iam-api/internal/transport/http"
)

// POST /auth/refresh — HU-02
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		shared.WriteError(w, http.StatusBadRequest, "INVALID_BODY", "Cuerpo de la petición inválido")
		return
	}
	result, err := h.refresh.Execute(r.Context(), req.RefreshToken)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	shared.WriteJSON(w, http.StatusOK, toSessionResponse(result))
}
