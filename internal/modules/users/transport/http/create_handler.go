package http

import (
	"encoding/json"
	"net/http"

	"iam-api/internal/modules/users/domain"
	shared "iam-api/internal/transport/http"
)

type createUserRequest struct {
	Email            string  `json:"email"`
	FirstName        string  `json:"first_name"`
	LastName         string  `json:"last_name"`
	ActorType        string  `json:"actor_type"`
	ActorID          *string `json:"actor_id"`
	InitialRole      string  `json:"initial_role"`
	TrainingCenterID *string `json:"training_center_id"`
}

type createUserResponse struct {
	ID                string `json:"id"`
	Email             string `json:"email"`
	TemporaryPassword string `json:"temporary_password"`
}

// POST /users — requiere feature IDENTITY_USER_MANAGE.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		shared.WriteError(w, http.StatusBadRequest, "INVALID_BODY", "Cuerpo de la petición inválido")
		return
	}

	createdBy := ""
	if claims, ok := shared.ClaimsFromContext(r.Context()); ok {
		createdBy = claims.Subject
	}

	result, err := h.create.Execute(r.Context(), domain.NewUserInput{
		Email: req.Email, FirstName: req.FirstName, LastName: req.LastName,
		ActorType: req.ActorType, ActorID: req.ActorID,
		InitialRole: req.InitialRole, TrainingCenterID: req.TrainingCenterID,
		CreatedBy: createdBy,
	})
	if err != nil {
		writeUseCaseError(w, err)
		return
	}

	shared.WriteJSON(w, http.StatusCreated, createUserResponse{
		ID: result.UserID, Email: req.Email, TemporaryPassword: result.TemporaryPassword,
	})
}
