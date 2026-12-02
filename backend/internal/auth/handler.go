package auth

import (
	"errors"
	"net/mail"
	"strings"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"

	"nalar-ai/backend/internal/store"
)

type Handler struct {
	Store  *store.Store
	Tokens Tokens
}

type creds struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

// dummyHash equalizes timing between "unknown email" and "wrong password".
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("nalar-dummy-password"), bcrypt.DefaultCost)

func (h Handler) Register(r fiber.Router) {
	r.Post("/register", h.register)
	r.Post("/login", h.login)
}

func fail(c *fiber.Ctx, status int, code, msg string) error {
	return c.Status(status).JSON(fiber.Map{"data": nil, "error": fiber.Map{"code": code, "message": msg}})
}

func normalize(in creds) (creds, error) {
	addr, err := mail.ParseAddress(strings.TrimSpace(in.Email))
	if err != nil || addr.Address != strings.TrimSpace(in.Email) {
		return in, errors.New("email tidak valid")
	}
	in.Email = strings.ToLower(addr.Address)
	in.Name = strings.TrimSpace(in.Name)
	return in, nil
}

func (h Handler) register(c *fiber.Ctx) error {
	var in creds
	if err := c.BodyParser(&in); err != nil {
		return fail(c, 400, "validation_failed", "request tidak valid")
	}
	in, err := normalize(in)
	if err != nil {
		return fail(c, 400, "validation_failed", err.Error())
	}
	if n := len(in.Password); n < 8 || n > 72 { // bcrypt truncates beyond 72 bytes
		return fail(c, 400, "validation_failed", "password harus 8-72 karakter")
	}
	if len(in.Name) > 100 {
		return fail(c, 400, "validation_failed", "nama terlalu panjang")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return fail(c, 500, "internal", "gagal membuat akun")
	}
	uid, oid, err := h.Store.CreateUserWithOrg(c.Context(), in.Email, in.Name, string(hash))
	if errors.Is(err, store.ErrEmailTaken) {
		return fail(c, 409, "email_taken", err.Error())
	}
	if err != nil {
		return fail(c, 500, "internal", "gagal membuat akun")
	}
	return h.respond(c, uid, oid, in.Email, in.Name, "owner")
}

func (h Handler) login(c *fiber.Ctx) error {
	var in creds
	if err := c.BodyParser(&in); err != nil {
		return fail(c, 400, "validation_failed", "request tidak valid")
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	u, err := h.Store.UserByEmail(c.Context(), email)
	hash := dummyHash
	if err == nil {
		hash = []byte(u.PasswordHash)
	}
	if cmp := bcrypt.CompareHashAndPassword(hash, []byte(in.Password)); err != nil || cmp != nil {
		return fail(c, 401, "invalid_credentials", "email atau password salah")
	}
	return h.respond(c, u.ID, u.OrgID, u.Email, u.Name, u.Role)
}

func (h Handler) respond(c *fiber.Ctx, uid, oid, email, name, role string) error {
	tok, err := h.Tokens.Issue(uid, oid)
	if err != nil {
		return fail(c, 500, "internal", "gagal membuat sesi")
	}
	return c.JSON(fiber.Map{"data": fiber.Map{
		"token": tok,
		"user":  fiber.Map{"id": uid, "email": email, "name": name, "org_id": oid, "role": role},
	}, "error": nil})
}
