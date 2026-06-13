package handler

import (
	"context"
	"math"

	"github.com/ecommerce/user-service/internal/application/query"
	"github.com/ecommerce/user-service/internal/domain/entity"
	"github.com/ecommerce/user-service/internal/domain/repository"
	"github.com/ecommerce/user-service/internal/domain/valueobject"
	"github.com/ecommerce/user-service/pkg/apperrors"
	"github.com/google/uuid"
)

type GetUserHandler struct {
	userRepo repository.UserRepository
}

func NewGetUserHandler(userRepo repository.UserRepository) *GetUserHandler {
	return &GetUserHandler{userRepo: userRepo}
}

func (h *GetUserHandler) GetByID(ctx context.Context, q query.GetUserByIDQuery) (*query.UserDTO, error) {
	id, err := uuid.Parse(q.UserID)
	if err != nil {
		return nil, apperrors.ErrBadRequest("invalid user ID format")
	}

	user, err := h.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return toUserDTO(user), nil
}

func (h *GetUserHandler) GetByEmail(ctx context.Context, q query.GetUserByEmailQuery) (*query.UserDTO, error) {
	email, err := valueobject.NewEmail(q.Email)
	if err != nil {
		return nil, apperrors.ErrValidation("invalid email")
	}

	user, err := h.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	return toUserDTO(user), nil
}

func (h *GetUserHandler) List(ctx context.Context, q query.ListUsersQuery) (*query.UserListDTO, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PerPage < 1 || q.PerPage > 100 {
		q.PerPage = 20
	}

	filter := repository.UserFilter{
		Role:   entity.UserRole(q.Role),
		Status: entity.UserStatus(q.Status),
	}

	result, err := h.userRepo.List(ctx, filter, q.Page, q.PerPage)
	if err != nil {
		return nil, err
	}

	dtos := make([]query.UserDTO, 0, len(result.Users))
	for _, u := range result.Users {
		dtos = append(dtos, *toUserDTO(u))
	}

	totalPages := int(math.Ceil(float64(result.Pagination.Total) / float64(q.PerPage)))

	return &query.UserListDTO{
		Users:      dtos,
		Total:      result.Pagination.Total,
		Page:       q.Page,
		PerPage:    q.PerPage,
		TotalPages: totalPages,
	}, nil
}

func toUserDTO(u *entity.User) *query.UserDTO {
	return &query.UserDTO{
		ID:          u.ID.String(),
		Email:       u.Email.String(),
		FirstName:   u.FirstName,
		LastName:    u.LastName,
		PhoneNumber: u.PhoneNumber,
		Role:        string(u.Role),
		Status:      string(u.Status),
		AvatarURL:   u.AvatarURL,
		CreatedAt:   u.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   u.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
