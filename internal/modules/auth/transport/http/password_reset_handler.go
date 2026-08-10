package http

import (
	"encoding/json"
	"net/http"

	"iam-api/internal/modules/auth/application/usecase"
	shared "iam-api/internal/transport/http"
)

type PasswordResetHandler struct {
	request *usecase.RequestPasswordResetUseCase
	confirm *usecase.ConfirmPasswordResetUseCase
}

func NewPasswordResetHandler(request *usecase.RequestPasswordResetUseCase, confirm *usecase.ConfirmPasswordResetUseCase) *PasswordResetHandler {
	return &PasswordResetHandler{request, confirm}
}

type resetRequestBody struct {
	Email string `json:"email"`
}

// POST /auth/password-reset/request — HU-05.
// El contrato exige responder SIEMPRE 202, exista o no la cuenta.
func (h *PasswordResetHandler) Request(w http.ResponseWriter, r *http.Request) {
	var req resetRequestBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		shared.WriteError(w, http.StatusBadRequest, "INVALID_BODY", "Cuerpo de la petición inválido")
		return
	}
	h.request.Execute(r.Context(), req.Email, clientIP(r))
	shared.WriteJSON(w, http.StatusAccepted, nil)
}

type resetConfirmBody struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

// POST /auth/password-reset/confirm — HU-05.
func (h *PasswordResetHandler) Confirm(w http.ResponseWriter, r *http.Request) {
	var req resetConfirmBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		shared.WriteError(w, http.StatusBadRequest, "INVALID_BODY", "Cuerpo de la petición inválido")
		return
	}
	if err := h.confirm.Execute(r.Context(), req.Token, req.NewPassword); err != nil {
		writeUseCaseError(w, err)
		return
	}
	shared.NoContent(w)
}
