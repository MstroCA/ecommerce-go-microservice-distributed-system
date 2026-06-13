package repository

import (
	"context"

	"github.com/ecommerce/product-service/internal/domain/entity"
	"github.com/google/uuid"
)

type ProductFilter struct {
	CategoryID *uuid.UUID
	SellerID   *uuid.UUID
	MinPrice   *float64
	MaxPrice   *float64
	Status     entity.ProductStatus
	Search     string
	Tags       []string
}

type Pagination struct {
	Page    int
	PerPage int
	Total   int64
}

type ProductList struct {
	Products   []*entity.Product
	Pagination Pagination
}

type ProductRepository interface {
	Create(ctx context.Context, product *entity.Product) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Product, error)
	FindBySKU(ctx context.Context, sku string) (*entity.Product, error)
	Update(ctx context.Context, product *entity.Product) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter ProductFilter, page, perPage int) (*ProductList, error)
	UpdateStock(ctx context.Context, id uuid.UUID, delta int) error
}

type CategoryRepository interface {
	Create(ctx context.Context, category *entity.Category) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Category, error)
	FindBySlug(ctx context.Context, slug string) (*entity.Category, error)
	List(ctx context.Context) ([]*entity.Category, error)
}
