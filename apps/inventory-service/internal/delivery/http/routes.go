package http

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(app *fiber.App, h *Handler) {
	api := app.Group("/api")
	api.Post("/inventories", h.Create)
	api.Get("/inventories/:sku", h.Get)
	api.Get("/inventories", h.List)
	api.Put("/inventories/:sku", h.Update)
	api.Delete("/inventories/:sku", h.Delete)
}
