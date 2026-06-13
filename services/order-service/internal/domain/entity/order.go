package entity

import (
	"time"

	"github.com/google/uuid"
)

type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusConfirmed  OrderStatus = "confirmed"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
	OrderStatusRefunded   OrderStatus = "refunded"
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusPaid      PaymentStatus = "paid"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
)

type OrderItem struct {
	ID        uuid.UUID `json:"id"`
	ProductID uuid.UUID `json:"product_id"`
	Name      string    `json:"name"`
	SKU       string    `json:"sku"`
	Price     float64   `json:"price"`
	Quantity  int       `json:"quantity"`
	Subtotal  float64   `json:"subtotal"`
}

type ShippingAddress struct {
	FullName   string `json:"full_name"`
	Street     string `json:"street"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
	Phone      string `json:"phone"`
}

type Order struct {
	ID              uuid.UUID       `json:"id"`
	UserID          uuid.UUID       `json:"user_id"`
	Items           []OrderItem     `json:"items"`
	ShippingAddress ShippingAddress `json:"shipping_address"`
	Status          OrderStatus     `json:"status"`
	PaymentStatus   PaymentStatus   `json:"payment_status"`
	Subtotal        float64         `json:"subtotal"`
	ShippingFee     float64         `json:"shipping_fee"`
	DiscountAmount  float64         `json:"discount_amount"`
	TotalAmount     float64         `json:"total_amount"`
	Currency        string          `json:"currency"`
	Notes           string          `json:"notes,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

func NewOrder(userID uuid.UUID, items []OrderItem, address ShippingAddress) *Order {
	now := time.Now().UTC()

	var subtotal float64
	for i := range items {
		items[i].ID = uuid.New()
		items[i].Subtotal = items[i].Price * float64(items[i].Quantity)
		subtotal += items[i].Subtotal
	}

	const shippingFee = 5.99
	return &Order{
		ID:              uuid.New(),
		UserID:          userID,
		Items:           items,
		ShippingAddress: address,
		Status:          OrderStatusPending,
		PaymentStatus:   PaymentStatusPending,
		Subtotal:        subtotal,
		ShippingFee:     shippingFee,
		TotalAmount:     subtotal + shippingFee,
		Currency:        "USD",
		CreatedAt:       now,
		UpdatedAt:       now,
	}
}

func (o *Order) Confirm() {
	o.Status = OrderStatusConfirmed
	o.UpdatedAt = time.Now().UTC()
}

func (o *Order) Cancel(reason string) {
	o.Status = OrderStatusCancelled
	o.Notes = reason
	o.UpdatedAt = time.Now().UTC()
}

func (o *Order) MarkPaid() {
	o.PaymentStatus = PaymentStatusPaid
	o.Status = OrderStatusProcessing
	o.UpdatedAt = time.Now().UTC()
}

func (o *Order) Ship() {
	o.Status = OrderStatusShipped
	o.UpdatedAt = time.Now().UTC()
}

func (o *Order) Deliver() {
	o.Status = OrderStatusDelivered
	o.UpdatedAt = time.Now().UTC()
}
