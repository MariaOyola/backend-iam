package usecase

import (
	"context"

	"iam-api/internal/modules/users/application/port"
	"iam-api/internal/modules/users/domain"
)

type ListSessionsUseCase struct {
	sessions port.SessionRepository
}

func NewListSessionsUseCase(sessions port.SessionRepository) *ListSessionsUseCase {
	return &ListSessionsUseCase{sessions}
}

func (uc *ListSessionsUseCase) Execute(ctx context.Context, userID string) ([]domain.SessionSummary, error) {
	return uc.sessions.ListActive(ctx, userID)
}
