package api

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App) {
	api := app.Group("/api")

	api.Post("/report", ReportHandler)
	api.Get("/machines", ListMachinesHandler)
	api.Get("/machines/:id", GetMachineHandler)

	// optional health check
	app.Get("/healthz", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
}
