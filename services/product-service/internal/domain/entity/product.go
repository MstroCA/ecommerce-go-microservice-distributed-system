package entity

import (
	"time"

	"github.com/google/uuid"
)

type ProductStatus string

const (
	ProductStatusActive   ProductStatus = "active"
	ProductStatusInactive ProductStatus = "inactive"
	ProductStatusDeleted  ProductStatus = "deleted"
)

type Product struct {
	ID          uuid.UUID     `json:"id"`
	SellerID    uuid.UUID     `json:"seller_id"`
	CategoryID  uuid.UUID     `json:"category_id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Price       float64       `json:"price"`
	Currency    string        `json:"currency"`
	SKU         string        `json:"sku"`
	Stock       int           `json:"stock"`
	ImageURLs   []string      `json:"image_urls"`
	Tags        []string      `json:"tags"`
	Status      ProductStatus `json:"status"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	DeletedAt   *time.Time    `json:"deleted_at,omitempty"`
}

func NewProduct(sellerID, categoryID uuid.UUID, name, description, sku string, price float64) *Product {
	now := time.Now().UTC()
	return &Product{
		ID:          uuid.New(),
		SellerID:    sellerID,
		CategoryID:  categoryID,
		Name:        name,
		Description: description,
		SKU:         sku,
		Price:       price,
		Currency:    "USD",
		Stock:       0,
		ImageURLs:   []string{},
		Tags:        []string{},
		Status:      ProductStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func (p *Product) IsAvailable() bool { return p.Status == ProductStatusActive && p.Stock > 0 }
func (p *Product) IsActive() bool    { return p.Status == ProductStatusActive }

func (p *Product) UpdateDetails(name, description string, price float64) {
	p.Name = name
	p.Description = description
	p.Price = price
	p.UpdatedAt = time.Now().UTC()
}

func (p *Product) AddStock(qty int) {
	p.Stock += qty
	p.UpdatedAt = time.Now().UTC()
}

func (p *Product) ReserveStock(qty int) bool {
	if p.Stock < qty {
		return false
	}
	p.Stock -= qty
	p.UpdatedAt = time.Now().UTC()
	return true
}

func (p *Product) Deactivate() {
	p.Status = ProductStatusInactive
	p.UpdatedAt = time.Now().UTC()
}
