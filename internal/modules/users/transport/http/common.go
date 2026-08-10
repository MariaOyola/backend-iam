package http

import (
	"errors"
	"net/http"

	"iam-api/internal/apperr"
	"iam-api/internal/modules/users/application/usecase"
	shared "iam-api/internal/transport/http"
)

type Handler struct {
	list       *usecase.ListUsersUseCase
	create     *usecase.CreateUserUseCase
	get        *usecase.GetUserUseCase
	deactivate *usecase.DeactivateUserUseCase
	assignRole *usecase.AssignRoleUseCase
	revokeRole *usecase.RevokeRoleUseCase
	sessions   *usecase.ListSessionsUseCase
}

func NewHandler(
	list *usecase.ListUsersUseCase,
	create *usecase.CreateUserUseCase,
	get *usecase.GetUserUseCase,
	deactivate *usecase.DeactivateUserUseCase,
	assignRole *usecase.AssignRoleUseCase,
	revokeRole *usecase.RevokeRoleUseCase,
	sessions *usecase.ListSessionsUseCase,
) *Handler {
	return &Handler{list, create, get, deactivate, assignRole, revokeRole, sessions}
}

func writeUseCaseError(w http.ResponseWriter, err error) {
	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		shared.WriteError(w, appErr.HTTPStatus, appErr.Code, appErr.Message)
		return
	}
	shared.WriteError(w, http.StatusInternalServerError, apperr.ErrInternal.Code, apperr.ErrInternal.Message)
}

func pathParam(r *http.Request, name string) string {
	return r.PathValue(name)
}
