package command

type OrderItemInput struct {
	ProductID string  `json:"product_id" validate:"required,uuid4"`
	Name      string  `json:"name"       validate:"required"`
	SKU       string  `json:"sku"        validate:"required"`
	Price     float64 `json:"price"      validate:"required,gt=0"`
	Quantity  int     `json:"quantity"   validate:"required,min=1"`
}

type ShippingAddressInput struct {
	FullName   string `json:"full_name"   validate:"required"`
	Street     string `json:"street"      validate:"required"`
	City       string `json:"city"        validate:"required"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code" validate:"required"`
	Country    string `json:"country"     validate:"required,len=2"`
	Phone      string `json:"phone"       validate:"required"`
}

type CreateOrderCommand struct {
	UserID          string               `json:"user_id"          validate:"required,uuid4"`
	Items           []OrderItemInput     `json:"items"            validate:"required,min=1,dive"`
	ShippingAddress ShippingAddressInput `json:"shipping_address" validate:"required"`
	Notes           string               `json:"notes"`
}

type CreateOrderResult struct {
	OrderID     string  `json:"order_id"`
	TotalAmount float64 `json:"total_amount"`
	Currency    string  `json:"currency"`
	Status      string  `json:"status"`
}

type CancelOrderCommand struct {
	OrderID string `json:"order_id" validate:"required,uuid4"`
	UserID  string `json:"user_id"  validate:"required,uuid4"`
	Reason  string `json:"reason"   validate:"required"`
}
