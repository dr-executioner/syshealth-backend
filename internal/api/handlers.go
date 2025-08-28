package api

import (
	"net/http"
	"syshealth-backend/internal/model"
	"syshealth-backend/internal/store"
	"time"

	"github.com/gofiber/fiber/v2"
)

// DTOs for request/response
type ReportRequest struct {
	MachineID string              `json:"machine_id"`
	OS        string              `json:"os"`
	Timestamp time.Time           `json:"timestamp"`
	Checks    []model.CheckResult `json:"checks"`
}

// POST /api/report
func ReportHandler(c *fiber.Ctx) error {
	var req ReportRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid JSON payload",
		})
	}

	if req.MachineID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "machine_id is required",
		})
	}

	// default timestamp to now if missing
	if req.Timestamp.IsZero() {
		req.Timestamp = time.Now().UTC()
	}

	// Upsert into DB
	err := store.UpsertReport(req.MachineID, req.OS, req.Timestamp, req.Checks)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{"status": "ok"})
}

// GET /api/machines
func ListMachinesHandler(c *fiber.Ctx) error {
	reports, err := store.ListMachines()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(reports)
}

// GET /api/machines/:id
func GetMachineHandler(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "missing machine ID",
		})
	}

	report, err := store.GetMachine(id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "machine not found",
		})
	}

	return c.JSON(report)
}
