package http

import (
	"encoding/json"
	"net/http"

	"iam-api/internal/modules/auth/application/usecase"
	shared "iam-api/internal/transport/http"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// POST /auth/login — HU-01
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		shared.WriteError(w, http.StatusBadRequest, "INVALID_BODY", "Cuerpo de la petición inválido")
		return
	}

	ip := clientIP(r)
	ua := r.UserAgent()
	result, err := h.login.Execute(r.Context(), req.Email, req.Password, usecase.AuthContext{IPAddress: &ip, UserAgent: &ua})
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	shared.WriteJSON(w, http.StatusOK, toSessionResponse(result))
}
