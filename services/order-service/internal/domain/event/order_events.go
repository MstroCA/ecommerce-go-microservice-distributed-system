package event

import (
	"time"

	"github.com/google/uuid"
)

const (
	TopicOrderCreated   = "order.created"
	TopicOrderConfirmed = "order.confirmed"
	TopicOrderCancelled = "order.cancelled"
	TopicOrderShipped   = "order.shipped"
	TopicOrderDelivered = "order.delivered"
)

type BaseEvent struct {
	EventID    string    `json:"event_id"`
	EventType  string    `json:"event_type"`
	OccurredAt time.Time `json:"occurred_at"`
	Version    int       `json:"version"`
}

type OrderCreatedEvent struct {
	BaseEvent
	OrderID     string  `json:"order_id"`
	UserID      string  `json:"user_id"`
	TotalAmount float64 `json:"total_amount"`
	Currency    string  `json:"currency"`
	ItemCount   int     `json:"item_count"`
}

type OrderConfirmedEvent struct {
	BaseEvent
	OrderID string `json:"order_id"`
	UserID  string `json:"user_id"`
}

type OrderCancelledEvent struct {
	BaseEvent
	OrderID string `json:"order_id"`
	UserID  string `json:"user_id"`
	Reason  string `json:"reason"`
}

func NewOrderCreatedEvent(orderID, userID string, total float64, currency string, itemCount int) *OrderCreatedEvent {
	return &OrderCreatedEvent{
		BaseEvent: BaseEvent{
			EventID:    uuid.New().String(),
			EventType:  TopicOrderCreated,
			OccurredAt: time.Now().UTC(),
			Version:    1,
		},
		OrderID:     orderID,
		UserID:      userID,
		TotalAmount: total,
		Currency:    currency,
		ItemCount:   itemCount,
	}
}
