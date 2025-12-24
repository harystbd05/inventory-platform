package http

import (
	"inventory-service/internal/domain"
	"time"
)

// Request DTOs
type CreateReq struct {
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

type UpdateReq struct {
	Name     *string `json:"name,omitempty"`
	Quantity *int    `json:"quantity,omitempty"`
}

// Response DTOs
type InventoryResp struct {
	ID        string    `json:"id"`
	SKU       string    `json:"sku"`
	Name      string    `json:"name"`
	Quantity  int       `json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func InventoryRespFromDomain(inv domain.Inventory) InventoryResp {
	return InventoryResp{
		ID:        inv.ID.String(),
		SKU:       inv.SKU,
		Name:      inv.Name,
		Quantity:  inv.Quantity,
		CreatedAt: inv.CreatedAt,
		UpdatedAt: inv.UpdatedAt,
	}
}
