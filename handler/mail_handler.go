package handler

import (
	"go-concurrent-mail/service"
	"go-concurrent-mail/worker"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type MailHandler struct {
	svc service.MailService
	wm  *worker.WorkerManager
}

func NewMailHandler(svc service.MailService, wm *worker.WorkerManager) *MailHandler {
	return &MailHandler{svc: svc, wm: wm}
}

func (h *MailHandler) GenerateMockEmails(c *fiber.Ctx) error {
	count := 200 // Default to 200 as requested

	// Optional: allow query param to override
	if c.QueryInt("count") > 0 {
		count = c.QueryInt("count")
	}

	if err := h.svc.GenerateMockEmails(c.Context(), count); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to generate mock emails",
			"details": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"message": "Successfully queued mock emails",
		"count":   count,
	})
}

func (h *MailHandler) GetStats(c *fiber.Ctx) error {
	queueSize, err := h.wm.GetQueueSize(c.Context())
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get queue size",
		})
	}

	return c.JSON(fiber.Map{
		"queue_size":       queueSize,
		"worker_pool_size": h.wm.GetWorkerCount(),
	})
}
