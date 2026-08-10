// Package http (del módulo auth) traduce HTTP <-> casos de uso.
// No contiene lógica de negocio: solo parseo de request, mapeo de errores
// de dominio a códigos HTTP del contrato, y serialización de la respuesta.
//
// Este archivo es la base compartida por las 4 HU del módulo auth:
// el struct Handler y los DTOs/helpers que todas usan.
package http

import (
	"errors"
	"net/http"

	"iam-api/internal/apperr"
	"iam-api/internal/modules/auth/application/usecase"
	shared "iam-api/internal/transport/http"
)

type Handler struct {
	login   *usecase.LoginUseCase
	refresh *usecase.RefreshUseCase
	logout  *usecase.LogoutUseCase
	me      *usecase.MeUseCase
}

func NewHandler(login *usecase.LoginUseCase, refresh *usecase.RefreshUseCase, logout *usecase.LogoutUseCase, me *usecase.MeUseCase) *Handler {
	return &Handler{login, refresh, logout, me}
}

// sessionResponse es la forma común de /auth/login y /auth/refresh (HU-01 y HU-02).
type sessionResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	TokenType    string       `json:"token_type"`
	ExpiresIn    int64        `json:"expires_in"`
	User         userResponse `json:"user"`
}

type userResponse struct {
	ID               string   `json:"id"`
	Email            string   `json:"email"`
	FullName         string   `json:"full_name"`
	Roles            []string `json:"roles"`
	TrainingCenterID *string  `json:"training_center_id,omitempty"`
	Features         []string `json:"features"`
}

func toSessionResponse(r *usecase.SessionResult) sessionResponse {
	return sessionResponse{
		AccessToken:  r.AccessToken,
		RefreshToken: r.RefreshToken,
		TokenType:    r.TokenType,
		ExpiresIn:    r.ExpiresIn,
		User: userResponse{
			ID: r.User.ID, Email: r.User.Email, FullName: r.User.FullName,
			Roles: r.User.Roles, TrainingCenterID: r.User.TrainingCenterID, Features: r.User.Features,
		},
	}
}

// refreshRequest es el body de /auth/refresh (HU-02) y /auth/logout (HU-03).
type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// writeUseCaseError traduce cualquier *apperr.AppError devuelto por un caso
// de uso al envelope de error estándar del contrato. Usado por las 4 HU.
func writeUseCaseError(w http.ResponseWriter, err error) {
	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		shared.WriteError(w, appErr.HTTPStatus, appErr.Code, appErr.Message)
		return
	}
	shared.WriteError(w, http.StatusInternalServerError, apperr.ErrInternal.Code, apperr.ErrInternal.Message)
}

func clientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		return fwd
	}
	return r.RemoteAddr
}
