package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"

	"nalar-ai/backend/internal/aikeys"
	"nalar-ai/backend/internal/auth"
	"nalar-ai/backend/internal/config"
	"nalar-ai/backend/internal/crypto"
	"nalar-ai/backend/internal/history"
	"nalar-ai/backend/internal/mcp"
	"nalar-ai/backend/internal/pricing"
	"nalar-ai/backend/internal/prompt"
	"nalar-ai/backend/internal/store"
	"nalar-ai/backend/internal/usage"
	"nalar-ai/backend/migrations"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.PricingJSON != "" {
		var o map[string]struct{ In, Out float64 }
		if err := json.Unmarshal([]byte(cfg.PricingJSON), &o); err != nil {
			log.Fatalf("NALAR_PRICING_JSON tidak valid: %v", err)
		}
		m := make(map[string]pricing.Price, len(o))
		for k, v := range o {
			m[k] = pricing.Price{In: v.In, Out: v.Out}
		}
		pricing.Override(m)
	}
	box, err := crypto.New(cfg.EncryptionKey)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	db, err := store.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		log.Fatal(err)
	}

	tokens := auth.Tokens{Secret: []byte(cfg.JWTSecret), TTL: 12 * time.Hour}
	keys := &aikeys.Service{Store: db, Box: box, Model: cfg.AnthropicModel, FastModel: cfg.FastModel, BaseURL: cfg.AnthropicBaseURL,
		TargetScore: cfg.TargetScore, MaxRefine: cfg.MaxRefine, Mock: cfg.Mock}

	fcfg := fiber.Config{AppName: "NALAR AI API", BodyLimit: 1 * 1024 * 1024}
	if cfg.TrustProxy {
		// The backend is reachable only through the nginx container, which overwrites X-Forwarded-For
		// with the real client IP. Never enable this if the backend port is exposed directly.
		fcfg.ProxyHeader = fiber.HeaderXForwardedFor
	}
	app := fiber.New(fcfg)
	app.Use(recover.New(), requestid.New(), cors.New(cors.Config{AllowOrigins: cfg.AllowedOrigin, AllowHeaders: "Content-Type, Authorization"}))
	app.Get("/healthz", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })

	v1 := app.Group("/api/v1")

	// Brute-force protection on auth endpoints (per IP).
	authGroup := v1.Group("/auth", limiter.New(limiter.Config{Max: 10, Expiration: time.Minute}))
	auth.Handler{Store: db, Tokens: tokens}.Register(authGroup)

	// Read-only Skill library for the nalar CLI, authenticated by personal access token.
	// Must be registered BEFORE the session-auth group below, which matches every /api/v1 path.
	cli := v1.Group("/cli", limiter.New(limiter.Config{Max: 60, Expiration: time.Minute}), mcp.TokenAuth(db))
	history.Handler{Store: db}.RegisterSkillReads(cli)

	// Everything else requires a valid session. Each improve costs several LLM calls on the
	// user's own key, so rate-limit per user.
	api := v1.Group("", tokens.Middleware())
	api.Use("/prompts/improve", limiter.New(limiter.Config{
		Max: 20, Expiration: time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string { return auth.UserID(c) },
	}))
	keys.Register(api)
	prompt.Handler{Keys: keys, Store: db}.Register(api)
	history.Handler{Store: db}.Register(api)
	mcp.TokenHandler{Store: db}.Register(api)
	usage.Handler{Store: db}.Register(api)

	// Remote MCP (Streamable HTTP). Authenticated by personal access tokens, not the web session.
	app.Use("/mcp", limiter.New(limiter.Config{Max: 120, Expiration: time.Minute}))
	(&mcp.Server{
		Store:          db,
		Improver:       prompt.Service{Keys: keys, Store: db, Channel: "mcp"},
		AllowedOrigins: []string{cfg.AllowedOrigin},
	}).Register(app)

	log.Printf("NALAR AI API listening on :%s (mock=%v, model=%s)", cfg.Port, cfg.Mock, cfg.AnthropicModel)
	log.Fatal(app.Listen(":" + cfg.Port))
}
