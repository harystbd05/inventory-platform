package domain

import (
	"time"

	"github.com/google/uuid"
)

type Inventory struct {
	ID        uuid.UUID
	SKU       string
	Name      string
	Quantity  int
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewInventory(sku, name string, qty int, now time.Time) Inventory {
	return Inventory{
		ID:        uuid.New(),
		SKU:       sku,
		Name:      name,
		Quantity:  qty,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func (i *Inventory) Rename(name string, now time.Time) {
	i.Name = name
	i.UpdatedAt = now
}

func (i *Inventory) SetQuantity(qty int, now time.Time) {
	i.Quantity = qty
	i.UpdatedAt = now
}
