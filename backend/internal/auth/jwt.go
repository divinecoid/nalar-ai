package auth

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	OrgID string `json:"org"`
	jwt.RegisteredClaims
}

type Tokens struct {
	Secret []byte
	TTL    time.Duration
}

func (t Tokens) Issue(userID, orgID string) (string, error) {
	now := time.Now()
	c := Claims{OrgID: orgID, RegisteredClaims: jwt.RegisteredClaims{
		Subject: userID, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(t.TTL)), Issuer: "nalar-ai",
	}}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(t.Secret)
}

func (t Tokens) Parse(s string) (*Claims, error) {
	var c Claims
	tok, err := jwt.ParseWithClaims(s, &c, func(*jwt.Token) (any, error) { return t.Secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("nalar-ai"), jwt.WithExpirationRequired())
	if err != nil || !tok.Valid || c.Subject == "" || c.OrgID == "" {
		return nil, errors.New("token tidak valid")
	}
	return &c, nil
}

const (
	LocalUser = "uid"
	LocalOrg  = "oid"
)

// Middleware requires a valid Bearer token and stores user/org ids in Locals.
func (t Tokens) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		h := c.Get("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			return unauthorized(c)
		}
		claims, err := t.Parse(strings.TrimPrefix(h, "Bearer "))
		if err != nil {
			return unauthorized(c)
		}
		c.Locals(LocalUser, claims.Subject)
		c.Locals(LocalOrg, claims.OrgID)
		return c.Next()
	}
}

func unauthorized(c *fiber.Ctx) error {
	return c.Status(401).JSON(fiber.Map{"data": nil, "error": fiber.Map{"code": "unauthorized", "message": "Silakan login."}})
}

func UserID(c *fiber.Ctx) string { s, _ := c.Locals(LocalUser).(string); return s }
func OrgID(c *fiber.Ctx) string  { s, _ := c.Locals(LocalOrg).(string); return s }
