// Package aikeys manages per-organization Anthropic API keys: validated against
// Anthropic, encrypted at rest (AES-GCM, AAD = org id), and never returned to clients.
package aikeys

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"nalar-ai/backend/internal/ai"
	"nalar-ai/backend/internal/auth"
	"nalar-ai/backend/internal/crypto"
	"nalar-ai/backend/internal/pipeline"
	"nalar-ai/backend/internal/store"
)

const provider = "anthropic"

var ErrNoKey = errors.New("API key belum diatur")

type Service struct {
	Store       *store.Store
	Box         *crypto.Box
	Model       string
	FastModel   string // optional cheaper model for analysis/evaluation (tiering); empty = off
	BaseURL     string
	TargetScore int
	MaxRefine   int
	Mock        bool // dev only: skip Anthropic entirely
}

// ImproverFor builds a pipeline using the organization's own key.
func (s *Service) ImproverFor(ctx context.Context, orgID string) (pipeline.Improver, error) {
	if s.Mock {
		return pipeline.Mock{}, nil
	}
	key, err := s.decrypt(ctx, orgID)
	if err != nil {
		return nil, err
	}
	p := &pipeline.Pipeline{
		LLM:         ai.NewAnthropic(key, s.Model, s.BaseURL),
		TargetScore: s.TargetScore,
		MaxRefine:   s.MaxRefine,
	}
	if s.FastModel != "" && s.FastModel != s.Model {
		p.FastLLM = ai.NewAnthropic(key, s.FastModel, s.BaseURL)
	}
	return p, nil
}

// APIKey returns the organization's decrypted Anthropic key. Callers must never log or print it.
func (s *Service) APIKey(ctx context.Context, orgID string) (string, error) {
	return s.decrypt(ctx, orgID)
}

func (s *Service) decrypt(ctx context.Context, orgID string) (string, error) {
	k, err := s.Store.GetProviderKey(ctx, orgID, provider)
	if errors.Is(err, store.ErrNotFound) {
		return "", ErrNoKey
	}
	if err != nil {
		return "", err
	}
	plain, err := s.Box.Open(k.Encrypted, []byte(orgID))
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func (s *Service) Register(r fiber.Router) {
	r.Get("/settings/ai-provider", s.get)
	r.Put("/settings/ai-provider", s.put)
	r.Delete("/settings/ai-provider", s.del)
}

func fail(c *fiber.Ctx, status int, code, msg string) error {
	return c.Status(status).JSON(fiber.Map{"data": nil, "error": fiber.Map{"code": code, "message": msg}})
}

// requireManager allows only owner/admin to change org-level secrets (role read from DB, not the token).
func (s *Service) requireManager(c *fiber.Ctx) error {
	role, err := s.Store.MemberRole(c.Context(), auth.OrgID(c), auth.UserID(c))
	if err != nil || (role != "owner" && role != "admin") {
		return fail(c, 403, "forbidden", "Hanya owner/admin yang dapat mengubah API key.")
	}
	return nil
}

// get never returns the key; only whether one is configured plus a non-secret hint.
func (s *Service) get(c *fiber.Ctx) error {
	k, err := s.Store.GetProviderKey(c.Context(), auth.OrgID(c), provider)
	if errors.Is(err, store.ErrNotFound) {
		return c.JSON(fiber.Map{"data": fiber.Map{"configured": false, "model": s.Model}, "error": nil})
	}
	if err != nil {
		return fail(c, 500, "internal", "gagal membaca pengaturan")
	}
	return c.JSON(fiber.Map{"data": fiber.Map{"configured": true, "hint": k.Hint, "updated_at": k.UpdatedAt, "model": s.Model}, "error": nil})
}

type putReq struct {
	APIKey string `json:"api_key"`
}

func (s *Service) put(c *fiber.Ctx) error {
	if r := s.requireManager(c); r != nil {
		return r
	}
	var in putReq
	if err := c.BodyParser(&in); err != nil {
		return fail(c, 400, "validation_failed", "request tidak valid")
	}
	key := strings.TrimSpace(in.APIKey)
	if len(key) < 20 || len(key) > 300 || strings.ContainsAny(key, " \t\r\n") {
		return fail(c, 400, "validation_failed", "Format API key tidak valid.")
	}
	// Validate with a 1-token call before storing, so the user gets immediate feedback.
	ctx, cancel := context.WithTimeout(c.Context(), 30*time.Second)
	defer cancel()
	if _, err := ai.NewAnthropic(key, s.Model, s.BaseURL).Complete(ctx, "", "ping", 1); err != nil {
		if errors.Is(err, ai.ErrUnauthorized) {
			return fail(c, 400, "key_rejected", "API key ditolak oleh Anthropic. Periksa kembali key Anda.")
		}
		return fail(c, 502, "provider_unreachable", "Tidak dapat memverifikasi key ke Anthropic. Coba lagi.")
	}
	org := auth.OrgID(c)
	enc, err := s.Box.Seal([]byte(key), []byte(org))
	if err != nil {
		return fail(c, 500, "internal", "gagal mengamankan key")
	}
	hint := fmt.Sprintf("…%s", key[len(key)-4:])
	if err := s.Store.SaveProviderKey(c.Context(), org, auth.UserID(c), provider, enc, hint); err != nil {
		return fail(c, 500, "internal", "gagal menyimpan key")
	}
	s.Store.Audit(c.Context(), org, auth.UserID(c), "ai_provider_key.set", provider)
	return c.JSON(fiber.Map{"data": fiber.Map{"configured": true, "hint": hint}, "error": nil})
}

func (s *Service) del(c *fiber.Ctx) error {
	if r := s.requireManager(c); r != nil {
		return r
	}
	org := auth.OrgID(c)
	if err := s.Store.DeleteProviderKey(c.Context(), org, provider); err != nil {
		return fail(c, 500, "internal", "gagal menghapus key")
	}
	s.Store.Audit(c.Context(), org, auth.UserID(c), "ai_provider_key.delete", provider)
	return c.JSON(fiber.Map{"data": fiber.Map{"configured": false}, "error": nil})
}
