package http

import (
	"net/http"

	shared "iam-api/internal/transport/http"
)

// POST /users/{id}/deactivate — requiere feature IDENTITY_USER_MANAGE.
func (h *Handler) Deactivate(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	if err := h.deactivate.Execute(r.Context(), id); err != nil {
		writeUseCaseError(w, err)
		return
	}
	shared.NoContent(w)
}
