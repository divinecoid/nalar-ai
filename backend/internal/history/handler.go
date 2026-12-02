// Package history exposes prompt history and the Skill library (all scoped to the caller's organization).
package history

import (
	"archive/zip"
	"bytes"
	"errors"

	"github.com/gofiber/fiber/v2"

	"nalar-ai/backend/internal/auth"
	"nalar-ai/backend/internal/skill"
	"nalar-ai/backend/internal/store"
)

type Handler struct{ Store *store.Store }

func (h Handler) Register(r fiber.Router) {
	r.Get("/prompts", h.listPrompts)
	r.Get("/prompts/:id", h.getPrompt)
	r.Delete("/prompts/:id", h.deletePrompt)

	r.Post("/skills", h.saveSkill)
	r.Get("/skills", h.listSkills)
	r.Get("/skills/:id", h.getSkill)
	r.Get("/skills/:id/export", h.exportSkill)
}

func fail(c *fiber.Ctx, status int, code, msg string) error {
	return c.Status(status).JSON(fiber.Map{"data": nil, "error": fiber.Map{"code": code, "message": msg}})
}

func ok(c *fiber.Ctx, data any) error { return c.JSON(fiber.Map{"data": data, "error": nil}) }

func internal(c *fiber.Ctx, err error) error {
	c.Context().Logger().Printf("history error: %v", err)
	return fail(c, 500, "internal", "Terjadi kesalahan server.")
}

func notFound(c *fiber.Ctx) error { return fail(c, 404, "not_found", "Data tidak ditemukan.") }

func (h Handler) listPrompts(c *fiber.Ctx) error {
	limit := clamp(c.QueryInt("limit", 20), 1, 100)
	offset := max(c.QueryInt("offset", 0), 0)
	items, err := h.Store.ListPrompts(c.Context(), auth.OrgID(c), limit, offset)
	if err != nil {
		return internal(c, err)
	}
	return ok(c, fiber.Map{"items": items, "limit": limit, "offset": offset})
}

func (h Handler) getPrompt(c *fiber.Ctx) error {
	id := c.Params("id")
	if !store.ValidID(id) {
		return notFound(c)
	}
	d, err := h.Store.GetPrompt(c.Context(), auth.OrgID(c), id)
	if errors.Is(err, store.ErrNotFound) {
		return notFound(c)
	}
	if err != nil {
		return internal(c, err)
	}
	return ok(c, d)
}

// deletePrompt: the creator or an owner/admin may delete.
func (h Handler) deletePrompt(c *fiber.Ctx) error {
	id, org, uid := c.Params("id"), auth.OrgID(c), auth.UserID(c)
	if !store.ValidID(id) {
		return notFound(c)
	}
	d, err := h.Store.GetPrompt(c.Context(), org, id)
	if errors.Is(err, store.ErrNotFound) {
		return notFound(c)
	}
	if err != nil {
		return internal(c, err)
	}
	if d.CreatorID() != uid {
		role, err := h.Store.MemberRole(c.Context(), org, uid)
		if err != nil || (role != "owner" && role != "admin") {
			return fail(c, 403, "forbidden", "Hanya pembuat atau owner/admin yang dapat menghapus.")
		}
	}
	if err := h.Store.DeletePrompt(c.Context(), org, id); err != nil {
		return internal(c, err)
	}
	h.Store.Audit(c.Context(), org, uid, "prompt.delete", id)
	return ok(c, fiber.Map{"deleted": true})
}

type saveSkillReq struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	PromptID    string `json:"prompt_id"` // use the improved prompt stored in history, or...
	Prompt      string `json:"prompt"`    // ...supply the text directly
}

func (h Handler) saveSkill(c *fiber.Ctx) error {
	var in saveSkillReq
	if err := c.BodyParser(&in); err != nil {
		return fail(c, 400, "validation_failed", "request tidak valid")
	}
	org, uid := auth.OrgID(c), auth.UserID(c)
	content := in.Prompt
	var promptID *string
	if in.PromptID != "" {
		if !store.ValidID(in.PromptID) {
			return notFound(c)
		}
		d, err := h.Store.GetPrompt(c.Context(), org, in.PromptID)
		if errors.Is(err, store.ErrNotFound) {
			return notFound(c)
		}
		if err != nil {
			return internal(c, err)
		}
		content, promptID = d.Improved, &in.PromptID
	}
	if content == "" {
		return fail(c, 400, "validation_failed", "prompt_id atau prompt wajib diisi")
	}
	pkg, err := skill.Generate(in.Name, in.Description, content)
	if err != nil {
		return fail(c, 400, "validation_failed", err.Error())
	}
	ws, err := h.Store.DefaultWorkspace(c.Context(), org)
	if err != nil {
		return internal(c, err)
	}
	id, version, err := h.Store.SaveSkill(c.Context(), org, uid, ws, promptID, pkg)
	if err != nil {
		return internal(c, err)
	}
	h.Store.Audit(c.Context(), org, uid, "skill.save", pkg.Name+"@"+version)
	return ok(c, fiber.Map{"id": id, "name": pkg.Name, "version": version})
}

func (h Handler) listSkills(c *fiber.Ctx) error {
	items, err := h.Store.ListSkills(c.Context(), auth.OrgID(c))
	if err != nil {
		return internal(c, err)
	}
	return ok(c, fiber.Map{"items": items})
}

func (h Handler) getSkill(c *fiber.Ctx) error {
	id := c.Params("id")
	if !store.ValidID(id) {
		return notFound(c)
	}
	d, err := h.Store.GetSkill(c.Context(), auth.OrgID(c), id)
	if errors.Is(err, store.ErrNotFound) {
		return notFound(c)
	}
	if err != nil {
		return internal(c, err)
	}
	return ok(c, d)
}

func (h Handler) exportSkill(c *fiber.Ctx) error {
	id := c.Params("id")
	if !store.ValidID(id) {
		return notFound(c)
	}
	d, err := h.Store.GetSkill(c.Context(), auth.OrgID(c), id)
	if errors.Is(err, store.ErrNotFound) {
		return notFound(c)
	}
	if err != nil {
		return internal(c, err)
	}
	// Re-validate before handing a package to a user (defense in depth vs. bad stored data).
	if errs := skill.Validate(skill.Package{Name: d.Name, Description: d.Description, Files: d.Files}); len(errs) > 0 {
		return internal(c, errors.New("stored skill invalid"))
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range d.Files {
		w, err := zw.Create(d.Name + "/" + f.Path)
		if err != nil {
			return internal(c, err)
		}
		if _, err := w.Write([]byte(f.Content)); err != nil {
			return internal(c, err)
		}
	}
	if err := zw.Close(); err != nil {
		return internal(c, err)
	}
	c.Set("Content-Type", "application/zip")
	c.Set("Content-Disposition", `attachment; filename="`+d.Name+"-"+d.LatestVersion+`.zip"`)
	return c.Send(buf.Bytes())
}

func clamp(v, lo, hi int) int { return max(lo, min(hi, v)) }

// RegisterSkillReads exposes ONLY read access to the Skill library (used by the CLI with a personal token).
func (h Handler) RegisterSkillReads(r fiber.Router) {
	r.Get("/skills", h.listSkills)
	r.Get("/skills/:id", h.getSkill)
}
