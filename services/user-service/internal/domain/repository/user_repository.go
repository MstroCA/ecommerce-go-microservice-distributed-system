package repository

import (
	"context"

	"github.com/ecommerce/user-service/internal/domain/entity"
	"github.com/ecommerce/user-service/internal/domain/valueobject"
	"github.com/google/uuid"
)

type UserFilter struct {
	Role   entity.UserRole
	Status entity.UserStatus
}

type Pagination struct {
	Page    int
	PerPage int
	Total   int64
}

type UserList struct {
	Users      []*entity.User
	Pagination Pagination
}

// UserRepository is the primary port (interface) for user persistence.
type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	FindByEmail(ctx context.Context, email valueobject.Email) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter UserFilter, page, perPage int) (*UserList, error)
	ExistsByEmail(ctx context.Context, email valueobject.Email) (bool, error)
}
