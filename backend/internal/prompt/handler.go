package prompt

import (
	"context"
	"errors"

	"github.com/gofiber/fiber/v2"

	"nalar-ai/backend/internal/ai"
	"nalar-ai/backend/internal/aikeys"
	"nalar-ai/backend/internal/auth"
	"nalar-ai/backend/internal/evaluator"
	"nalar-ai/backend/internal/pipeline"
	"nalar-ai/backend/internal/skill"
	"nalar-ai/backend/internal/store"
)

// Resolver returns an Improver bound to the caller organization's own API key.
type Resolver interface {
	ImproverFor(ctx context.Context, orgID string) (pipeline.Improver, error)
}

type Handler struct {
	Keys  Resolver
	Store *store.Store // optional; nil disables history persistence
}

type promptReq struct {
	Prompt string `json:"prompt"`
}

type skillReq struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Prompt      string `json:"prompt"`
}

func (h Handler) Register(r fiber.Router) {
	r.Post("/prompts/evaluate", h.evaluate)
	r.Post("/prompts/improve", h.improve)
	r.Post("/skills/generate", h.generateSkill)
}

func bad(c *fiber.Ctx, status int, code, msg string) error {
	return c.Status(status).JSON(fiber.Map{"data": nil, "error": fiber.Map{"code": code, "message": msg}})
}

func ok(c *fiber.Ctx, data any) error { return c.JSON(fiber.Map{"data": data, "error": nil}) }

// evaluate uses the offline heuristic scorer (fast, free). The LLM evaluator runs inside /improve.
func (h Handler) evaluate(c *fiber.Ctx) error {
	var in promptReq
	if err := c.BodyParser(&in); err != nil || in.Prompt == "" {
		return bad(c, 400, "validation_failed", "prompt wajib diisi")
	}
	return ok(c, evaluator.Evaluate(in.Prompt))
}

func (h Handler) improve(c *fiber.Ctx) error {
	var in promptReq
	if err := c.BodyParser(&in); err != nil || in.Prompt == "" {
		return bad(c, 400, "validation_failed", "prompt wajib diisi")
	}
	out, err := Service{Keys: h.Keys, Store: h.Store}.Improve(c.Context(), auth.OrgID(c), auth.UserID(c), in.Prompt)
	switch {
	case errors.Is(err, aikeys.ErrNoKey):
		return bad(c, 409, "api_key_missing", "Atur Anthropic API key di Settings terlebih dahulu.")
	case errors.Is(err, ai.ErrUnauthorized):
		return bad(c, 409, "api_key_rejected", "API key ditolak oleh Anthropic. Perbarui di Settings.")
	case err != nil:
		// Log details server-side; return a generic message to the client.
		c.Context().Logger().Printf("improve failed: %v", err)
		return bad(c, 502, "improve_failed", "Gagal memproses prompt. Coba lagi.")
	}
	res := out.Result
	return ok(c, fiber.Map{
		"id": out.ID, "original": res.Original, "improved": res.Improved, "analysis": res.Analysis,
		"before": res.Before, "after": res.After, "iterations": res.Iterations, "provider": res.Provider,
		"usage": out.Usage,
	})
}

func (h Handler) generateSkill(c *fiber.Ctx) error {
	var in skillReq
	if err := c.BodyParser(&in); err != nil || in.Prompt == "" {
		return bad(c, 400, "validation_failed", "name, description, dan prompt wajib diisi")
	}
	pkg, err := skill.Generate(in.Name, in.Description, in.Prompt)
	if err != nil {
		return bad(c, 400, "validation_failed", err.Error())
	}
	return ok(c, fiber.Map{"skill": pkg, "has_scripts": skill.HasScripts(pkg)})
}
