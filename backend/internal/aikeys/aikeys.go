// Package aikeys manages encrypted per-organization AI provider keys.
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

const anthropic = "anthropic"
const openai = "openai"

var ErrNoKey = errors.New("API key belum diatur")

type Service struct {
	Store       *store.Store
	Box         *crypto.Box
	Model       string
	FastModel   string // optional cheaper model for analysis/evaluation (tiering); empty = off
	BaseURL     string
	TargetScore int
	MaxRefine   int
	Mock        bool // dev only: skip provider calls
}

// ImproverFor builds a pipeline using the organization's own key.
func (s *Service) ImproverFor(ctx context.Context, orgID string) (pipeline.Improver, error) {
	if s.Mock {
		return pipeline.Mock{}, nil
	}
	saved, key, err := s.decrypt(ctx, orgID, "")
	if err != nil {
		return nil, err
	}
	p := &pipeline.Pipeline{
		LLM:         s.client(saved.Provider, key),
		TargetScore: s.TargetScore,
		MaxRefine:   s.MaxRefine,
	}
	if saved.Provider == anthropic && s.FastModel != "" && s.FastModel != s.Model {
		p.FastLLM = ai.NewAnthropic(key, s.FastModel, s.BaseURL)
	}
	return p, nil
}

// APIKey returns the organization's decrypted Anthropic key. Callers must never log or print it.
func (s *Service) APIKey(ctx context.Context, orgID string) (string, error) {
	_, key, err := s.decrypt(ctx, orgID, anthropic)
	return key, err
}

func (s *Service) client(provider, key string) ai.LLM {
	if provider == openai {
		return ai.NewOpenAI(key, "", "")
	}
	return ai.NewAnthropic(key, s.Model, s.BaseURL)
}

func (s *Service) decrypt(ctx context.Context, orgID, provider string) (*store.ProviderKey, string, error) {
	k, err := s.Store.GetProviderKey(ctx, orgID, provider)
	if errors.Is(err, store.ErrNotFound) {
		return nil, "", ErrNoKey
	}
	if err != nil {
		return nil, "", err
	}
	plain, err := s.Box.Open(k.Encrypted, []byte(orgID))
	if err != nil {
		return nil, "", err
	}
	return k, string(plain), nil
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
func (s *Service) requireManager(c *fiber.Ctx) bool {
	role, err := s.Store.MemberRole(c.Context(), auth.OrgID(c), auth.UserID(c))
	return err == nil && (role == "owner" || role == "admin")
}

// get never returns the key; only whether one is configured plus a non-secret hint.
func (s *Service) get(c *fiber.Ctx) error {
	k, err := s.Store.GetProviderKey(c.Context(), auth.OrgID(c), "")
	if errors.Is(err, store.ErrNotFound) {
		return c.JSON(fiber.Map{"data": fiber.Map{"configured": false, "model": s.Model}, "error": nil})
	}
	if err != nil {
		return fail(c, 500, "internal", "gagal membaca pengaturan")
	}
	return c.JSON(fiber.Map{"data": fiber.Map{"configured": true, "provider": k.Provider, "hint": k.Hint, "updated_at": k.UpdatedAt, "model": s.model(k.Provider)}, "error": nil})
}

func (s *Service) model(provider string) string {
	if provider == openai {
		return ai.DefaultOpenAIModel
	}
	return s.Model
}

type putReq struct {
	Provider string `json:"provider"`
	APIKey   string `json:"api_key"`
}

func (s *Service) put(c *fiber.Ctx) error {
	if !s.requireManager(c) {
		return fail(c, 403, "forbidden", "Hanya owner/admin yang dapat mengubah API key.")
	}
	var in putReq
	if err := c.BodyParser(&in); err != nil {
		return fail(c, 400, "validation_failed", "request tidak valid")
	}
	provider := in.Provider
	if provider == "" {
		provider = anthropic
	}
	if provider != anthropic && provider != openai {
		return fail(c, 400, "validation_failed", "Penyedia AI tidak didukung.")
	}
	key := strings.TrimSpace(in.APIKey)
	if len(key) < 20 || len(key) > 300 || strings.ContainsAny(key, " \t\r\n") {
		return fail(c, 400, "validation_failed", "Format API key tidak valid.")
	}
	// Validate model access with a short completion before storing the key.
	ctx, cancel := context.WithTimeout(c.Context(), 30*time.Second)
	defer cancel()
	if _, err := s.client(provider, key).Complete(ctx, "", "Balas OK.", 8); err != nil {
		if errors.Is(err, ai.ErrUnauthorized) {
			return fail(c, 400, "key_rejected", "API key ditolak penyedia AI. Periksa kembali key Anda.")
		}
		return fail(c, 502, "provider_unreachable", "Tidak dapat memverifikasi key. Periksa akses model dan saldo API penyedia Anda.")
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
	return c.JSON(fiber.Map{"data": fiber.Map{"configured": true, "provider": provider, "hint": hint, "model": s.model(provider)}, "error": nil})
}

func (s *Service) del(c *fiber.Ctx) error {
	if !s.requireManager(c) {
		return fail(c, 403, "forbidden", "Hanya owner/admin yang dapat mengubah API key.")
	}
	org := auth.OrgID(c)
	provider := c.Query("provider", anthropic)
	if provider != anthropic && provider != openai {
		return fail(c, 400, "validation_failed", "Penyedia AI tidak didukung.")
	}
	if err := s.Store.DeleteProviderKey(c.Context(), org, provider); err != nil {
		return fail(c, 500, "internal", "gagal menghapus key")
	}
	s.Store.Audit(c.Context(), org, auth.UserID(c), "ai_provider_key.delete", provider)
	return s.get(c)
}
