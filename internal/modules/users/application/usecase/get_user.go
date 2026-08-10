package usecase

import (
	"context"

	"iam-api/internal/apperr"
	"iam-api/internal/modules/users/application/port"
	"iam-api/internal/modules/users/domain"
)

type GetUserUseCase struct {
	repo port.UserAdminRepository
}

func NewGetUserUseCase(repo port.UserAdminRepository) *GetUserUseCase {
	return &GetUserUseCase{repo}
}

func (uc *GetUserUseCase) Execute(ctx context.Context, userID string) (*domain.UserDetail, error) {
	detail, err := uc.repo.GetDetail(ctx, userID)
	if err != nil {
		return nil, err
	}
	if detail == nil {
		return nil, apperr.ErrUserNotFound
	}
	return detail, nil
}
