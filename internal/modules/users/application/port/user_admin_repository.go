package port

import (
	"context"

	"iam-api/internal/modules/users/domain"
)

type ListUsersFilter struct {
	TrainingCenterID *string
	RoleName         *string
	IsActive         *bool
	Page             int
	PageSize         int
}

type UserAdminRepository interface {
	List(ctx context.Context, filter ListUsersFilter) ([]domain.UserListItem, int, error)
	GetDetail(ctx context.Context, userID string) (*domain.UserDetail, error)

	// Create inserta el usuario y su asignación de rol inicial en UNA transacción.
	Create(ctx context.Context, input domain.NewUserInput, passwordHash string) (userID string, err error)

	Update(ctx context.Context, userID, firstName, lastName string) error
	Deactivate(ctx context.Context, userID string) error

	EmailExists(ctx context.Context, email string) (bool, error)
}
