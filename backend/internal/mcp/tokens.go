package mcp

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"nalar-ai/backend/internal/auth"
	"nalar-ai/backend/internal/store"
)

const (
	tokenPrefix = "nalar_"
	tokenTTL    = 90 * 24 * time.Hour
	maxTokens   = 20
)

func hashToken(t string) string {
	sum := sha256.Sum256([]byte(t))
	return hex.EncodeToString(sum[:])
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return tokenPrefix + base64.RawURLEncoding.EncodeToString(b), nil
}

// TokenHandler manages the caller's personal MCP tokens (session-authenticated REST).
type TokenHandler struct{ Store *store.Store }

func (h TokenHandler) Register(r fiber.Router) {
	r.Get("/settings/mcp-tokens", h.list)
	r.Post("/settings/mcp-tokens", h.create)
	r.Delete("/settings/mcp-tokens/:id", h.revoke)
}

func restFail(c *fiber.Ctx, status int, code, msg string) error {
	return c.Status(status).JSON(fiber.Map{"data": nil, "error": fiber.Map{"code": code, "message": msg}})
}

func (h TokenHandler) list(c *fiber.Ctx) error {
	items, err := h.Store.ListMCPTokens(c.Context(), auth.OrgID(c), auth.UserID(c))
	if err != nil {
		return restFail(c, 500, "internal", "gagal memuat token")
	}
	return c.JSON(fiber.Map{"data": fiber.Map{"items": items}, "error": nil})
}

// create returns the secret exactly once; only its hash is stored.
func (h TokenHandler) create(c *fiber.Ctx) error {
	var in struct {
		Name string `json:"name"`
	}
	if err := c.BodyParser(&in); err != nil {
		return restFail(c, 400, "validation_failed", "request tidak valid")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 60 {
		return restFail(c, 400, "validation_failed", "nama token wajib diisi (maks 60 karakter)")
	}
	org, uid := auth.OrgID(c), auth.UserID(c)
	existing, err := h.Store.ListMCPTokens(c.Context(), org, uid)
	if err != nil {
		return restFail(c, 500, "internal", "gagal membuat token")
	}
	if len(existing) >= maxTokens {
		return restFail(c, 409, "too_many_tokens", "Batas token tercapai. Cabut token yang tidak dipakai.")
	}
	tok, err := newToken()
	if err != nil {
		return restFail(c, 500, "internal", "gagal membuat token")
	}
	rec, err := h.Store.CreateMCPToken(c.Context(), org, uid, name, hashToken(tok), "…"+tok[len(tok)-4:], tokenTTL)
	if err != nil {
		return restFail(c, 500, "internal", "gagal membuat token")
	}
	h.Store.Audit(c.Context(), org, uid, "mcp_token.create", rec.ID)
	return c.JSON(fiber.Map{"data": fiber.Map{"token": tok, "item": rec}, "error": nil})
}

func (h TokenHandler) revoke(c *fiber.Ctx) error {
	id, org, uid := c.Params("id"), auth.OrgID(c), auth.UserID(c)
	if !store.ValidID(id) {
		return restFail(c, 404, "not_found", "Token tidak ditemukan.")
	}
	err := h.Store.RevokeMCPToken(c.Context(), org, uid, id)
	if errors.Is(err, store.ErrNotFound) {
		return restFail(c, 404, "not_found", "Token tidak ditemukan.")
	}
	if err != nil {
		return restFail(c, 500, "internal", "gagal mencabut token")
	}
	h.Store.Audit(c.Context(), org, uid, "mcp_token.revoke", id)
	return c.JSON(fiber.Map{"data": fiber.Map{"revoked": true}, "error": nil})
}

// TokenAuth authenticates personal access tokens for the read-only CLI API.
// It sets the same Locals as the web-session middleware, so shared handlers work unchanged.
func TokenAuth(st *store.Store) fiber.Handler {
	return func(c *fiber.Ctx) error {
		h := c.Get("Authorization")
		if !strings.HasPrefix(h, "Bearer "+tokenPrefix) {
			return restFail(c, 401, "unauthorized", "Token tidak valid.")
		}
		org, uid, err := st.LookupMCPToken(c.Context(), hashToken(strings.TrimPrefix(h, "Bearer ")))
		if err != nil {
			return restFail(c, 401, "unauthorized", "Token tidak valid, kedaluwarsa, atau dicabut.")
		}
		c.Locals(auth.LocalUser, uid)
		c.Locals(auth.LocalOrg, org)
		return c.Next()
	}
}
