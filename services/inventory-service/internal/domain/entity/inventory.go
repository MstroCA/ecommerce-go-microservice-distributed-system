package entity

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type Inventory struct {
	ID              uuid.UUID `json:"id"`
	ProductID       uuid.UUID `json:"product_id"`
	SKU             string    `json:"sku"`
	QuantityOnHand  int       `json:"quantity_on_hand"`
	QuantityReserved int      `json:"quantity_reserved"`
	ReorderPoint    int       `json:"reorder_point"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (i *Inventory) Available() int {
	return i.QuantityOnHand - i.QuantityReserved
}

func (i *Inventory) Reserve(qty int) error {
	if i.Available() < qty {
		return errors.New("insufficient stock")
	}
	i.QuantityReserved += qty
	i.UpdatedAt = time.Now().UTC()
	return nil
}

func (i *Inventory) Release(qty int) {
	i.QuantityReserved -= qty
	if i.QuantityReserved < 0 {
		i.QuantityReserved = 0
	}
	i.UpdatedAt = time.Now().UTC()
}

func (i *Inventory) Deduct(qty int) error {
	if i.QuantityOnHand < qty {
		return errors.New("insufficient stock to deduct")
	}
	i.QuantityOnHand -= qty
	i.UpdatedAt = time.Now().UTC()
	return nil
}

func (i *Inventory) AddStock(qty int) {
	i.QuantityOnHand += qty
	i.UpdatedAt = time.Now().UTC()
}
