package repository

import (
	"context"

	"github.com/ecommerce/order-service/internal/domain/entity"
	"github.com/google/uuid"
)

type OrderFilter struct {
	UserID *uuid.UUID
	Status entity.OrderStatus
}

type Pagination struct {
	Page, PerPage int
	Total         int64
}

type OrderList struct {
	Orders     []*entity.Order
	Pagination Pagination
}

type OrderRepository interface {
	Create(ctx context.Context, order *entity.Order) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Order, error)
	FindByUserID(ctx context.Context, userID uuid.UUID, page, perPage int) (*OrderList, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status entity.OrderStatus) error
	UpdatePaymentStatus(ctx context.Context, id uuid.UUID, status entity.PaymentStatus) error
	List(ctx context.Context, filter OrderFilter, page, perPage int) (*OrderList, error)
}
