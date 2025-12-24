package http

import "github.com/gofiber/fiber/v2"

func RegisterHealth(app *fiber.App) {
	app.Get("/healthz", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})
}
