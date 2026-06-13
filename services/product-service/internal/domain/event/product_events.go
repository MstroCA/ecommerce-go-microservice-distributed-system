package event

import (
	"time"

	"github.com/google/uuid"
)

const (
	TopicProductCreated = "product.created"
	TopicProductUpdated = "product.updated"
	TopicProductDeleted = "product.deleted"
	TopicStockUpdated   = "product.stock_updated"
)

type BaseEvent struct {
	EventID    string    `json:"event_id"`
	EventType  string    `json:"event_type"`
	OccurredAt time.Time `json:"occurred_at"`
	Version    int       `json:"version"`
}

type ProductCreatedEvent struct {
	BaseEvent
	ProductID   string  `json:"product_id"`
	SellerID    string  `json:"seller_id"`
	CategoryID  string  `json:"category_id"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Currency    string  `json:"currency"`
	Stock       int     `json:"stock"`
}

type ProductUpdatedEvent struct {
	BaseEvent
	ProductID string  `json:"product_id"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
}

type StockUpdatedEvent struct {
	BaseEvent
	ProductID string `json:"product_id"`
	Delta     int    `json:"delta"`
	NewStock  int    `json:"new_stock"`
}

func NewProductCreatedEvent(p interface{ GetID() string; GetSellerID() string }) *ProductCreatedEvent {
	return &ProductCreatedEvent{
		BaseEvent: BaseEvent{
			EventID:    uuid.New().String(),
			EventType:  TopicProductCreated,
			OccurredAt: time.Now().UTC(),
			Version:    1,
		},
	}
}
