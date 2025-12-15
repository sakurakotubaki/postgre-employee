package handlers

import (
	"github.com/gofiber/fiber/v2"
)

func (h *Handler) Index(c *fiber.Ctx) error {
	return h.RenderHTML(c, "index.html", fiber.Map{})
}
