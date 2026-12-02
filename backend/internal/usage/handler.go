// Package usage serves token/cost reports from the metering table.
package usage

import (
	"github.com/gofiber/fiber/v2"

	"nalar-ai/backend/internal/auth"
	"nalar-ai/backend/internal/pricing"
	"nalar-ai/backend/internal/store"
)

type Handler struct{ Store *store.Store }

func (h Handler) Register(r fiber.Router) { r.Get("/usage", h.summary) }

// summary: owner/admin see the whole organization; other members see only their own usage.
func (h Handler) summary(c *fiber.Ctx) error {
	days := c.QueryInt("days", 30)
	if days < 1 || days > 365 {
		days = 30
	}
	org, uid := auth.OrgID(c), auth.UserID(c)
	role, err := h.Store.MemberRole(c.Context(), org, uid)
	if err != nil {
		return c.Status(403).JSON(fiber.Map{"data": nil, "error": fiber.Map{"code": "forbidden", "message": "Tidak punya akses."}})
	}
	scope, filter := "organization", ""
	if role != "owner" && role != "admin" {
		scope, filter = "user", uid
	}
	s, err := h.Store.Usage(c.Context(), org, filter, days)
	if err != nil {
		c.Context().Logger().Printf("usage summary failed: %v", err)
		return c.Status(500).JSON(fiber.Map{"data": nil, "error": fiber.Map{"code": "internal", "message": "Gagal memuat pemakaian."}})
	}
	avg := 0.0
	if s.Totals.Improves > 0 {
		avg = s.Totals.CostUSD / float64(s.Totals.Improves)
	}
	return c.JSON(fiber.Map{"data": fiber.Map{
		"scope": scope, "summary": s, "avg_cost_per_improve_usd": avg, "price_version": pricing.Version,
	}, "error": nil})
}
