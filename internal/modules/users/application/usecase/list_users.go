package usecase

import (
	"context"

	"iam-api/internal/modules/users/application/port"
	"iam-api/internal/modules/users/domain"
)

type ListUsersUseCase struct {
	repo port.UserAdminRepository
}

func NewListUsersUseCase(repo port.UserAdminRepository) *ListUsersUseCase {
	return &ListUsersUseCase{repo}
}

func (uc *ListUsersUseCase) Execute(ctx context.Context, filter port.ListUsersFilter) ([]domain.UserListItem, int, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	if filter.PageSize > 100 {
		filter.PageSize = 100 // límite del contrato: max 100
	}
	return uc.repo.List(ctx, filter)
}
