package http

import (
	"net/http"
	"strconv"

	"iam-api/internal/modules/users/application/port"
	shared "iam-api/internal/transport/http"
)

type userListItemResponse struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	IsActive bool   `json:"is_active"`
}

type listUsersResponse struct {
	Items    []userListItemResponse `json:"items"`
	Total    int                    `json:"total"`
	Page     int                    `json:"page"`
	PageSize int                    `json:"page_size"`
}

// GET /users — requiere feature IDENTITY_USER_VIEW.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := port.ListUsersFilter{
		Page:     atoiOr(q.Get("page"), 1),
		PageSize: atoiOr(q.Get("page_size"), 20),
	}
	if v := q.Get("training_center_id"); v != "" {
		filter.TrainingCenterID = &v
	}
	if v := q.Get("role"); v != "" {
		filter.RoleName = &v
	}
	if v := q.Get("is_active"); v != "" {
		b := v == "true"
		filter.IsActive = &b
	}

	items, total, err := h.list.Execute(r.Context(), filter)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}

	resp := listUsersResponse{Page: filter.Page, PageSize: filter.PageSize, Total: total}
	for _, it := range items {
		resp.Items = append(resp.Items, userListItemResponse{ID: it.ID, Email: it.Email, FullName: it.FullName, IsActive: it.IsActive})
	}
	shared.WriteJSON(w, http.StatusOK, resp)
}

func atoiOr(s string, fallback int) int {
	if s == "" {
		return fallback
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return n
}
