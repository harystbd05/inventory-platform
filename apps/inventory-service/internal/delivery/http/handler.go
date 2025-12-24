package http

import (
	"inventory-service/internal/domain"
	"inventory-service/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	uc *usecase.InventoryUsecase
}

func NewHandler(uc *usecase.InventoryUsecase) *Handler { return &Handler{uc: uc} }

func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateReq
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid json")
	}

	inv, err := h.uc.Create(c.Context(), usecase.CreateInput{
		SKU: req.SKU, Name: req.Name, Quantity: req.Quantity,
	})
	if err != nil {
		return mapDomainErr(err)
	}
	return c.Status(fiber.StatusCreated).JSON(InventoryRespFromDomain(inv))
}

func (h *Handler) Get(c *fiber.Ctx) error {
	sku := c.Params("sku")

	inv, err := h.uc.GetBySKU(
		c.Context(),
		usecase.GetBySKUInput{
			SKU: sku,
		},
	)
	if err != nil {
		return mapDomainErr(err)
	}

	return c.JSON(InventoryRespFromDomain(inv))
}

func (h *Handler) List(c *fiber.Ctx) error {
	// Get query parameters for pagination (optional)
	limit := c.QueryInt("limit", 100)
	offset := c.QueryInt("offset", 0)

	inventories, err := h.uc.List(
		c.Context(),
		usecase.ListInput{
			Limit:  limit,
			Offset: offset,
		},
	)
	if err != nil {
		return mapDomainErr(err)
	}

	// Convert to response format
	resp := make([]InventoryResp, len(inventories))
	for i, inv := range inventories {
		resp[i] = InventoryRespFromDomain(inv) // Pass by value, not pointer
	}

	return c.JSON(fiber.Map{
		"data":   resp,
		"limit":  limit,
		"offset": offset,
		"count":  len(resp),
	})
}

func (h *Handler) Update(c *fiber.Ctx) error {
	sku := c.Params("sku")

	var req UpdateReq
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid json")
	}

	inv, err := h.uc.Update(
		c.Context(),
		usecase.UpdateInput{
			SKU:      sku,
			Name:     *req.Name,
			Quantity: *req.Quantity,
		},
	)
	if err != nil {
		return mapDomainErr(err)
	}

	return c.JSON(InventoryRespFromDomain(inv))
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	sku := c.Params("sku")

	err := h.uc.Delete(
		c.Context(),
		usecase.DeleteInput{
			SKU: sku,
		},
	)
	if err != nil {
		return mapDomainErr(err)
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}

func mapDomainErr(err error) error {
	switch err {
	case domain.ErrInvalidInput:
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case domain.ErrDuplicateSKU:
		return fiber.NewError(fiber.StatusConflict, err.Error())
	case domain.ErrNotFound:
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	default:
		return fiber.NewError(fiber.StatusInternalServerError, "internal error")
	}
}
