package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/pressly/goose/v3"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/expfmt"

	"somotracker/internal/auth/handler"
	"somotracker/internal/auth/service"
	"somotracker/internal/auth/store"
	storegen "somotracker/internal/auth/store/gen"
	eduHandler "somotracker/internal/education/handler"
	eduService "somotracker/internal/education/service"
	eduStore "somotracker/internal/education/store"
	"somotracker/internal/platform/brevo"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/db"
	"somotracker/internal/platform/httpserver"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/metrics"
	"somotracker/internal/platform/middleware"
	"somotracker/internal/platform/outbox"
	"somotracker/internal/platform/ratelimit"
	"somotracker/internal/platform/redis"
	"somotracker/internal/platform/seed"
)

// App is the HTTP API composition root.
type App struct {
	cfg               *config.Config
	dbPool            *db.Pool
	redis             *redis.Client
	server            *httpserver.Server
	log               *logger.Logger
	authSvc           *service.Service
	authHdl           *handler.Handler
	eduSvc            *eduService.Service
	eduHdl            *eduHandler.Handler
	globalRateLimiter *ratelimit.GlobalLimiter
	sessionResolver   *middleware.SessionResolver
	outboxWorker      *outbox.Worker
}

// New creates the API app with manual DI.
func New(cfg *config.Config) (*App, error) {
	ctx := context.Background()

	log := logger.New(cfg.LogLevel)

	// Database pool
	dbPool, err := db.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	// Run database migrations on startup
	if err := runMigrations(ctx, dbPool.StdlibDB, log); err != nil {
		dbPool.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	// Seed global/reference tables on startup (idempotent)
	if err := seed.Run(ctx, dbPool.StdlibDB, log.Logger); err != nil {
		dbPool.Close()
		return nil, fmt.Errorf("seed global tables: %w", err)
	}

	// Redis client
	redisClient, err := redis.New(ctx, cfg.RedisURL)
	if err != nil {
		dbPool.Close()
		return nil, fmt.Errorf("connect redis: %w", err)
	}

	// HTTP server
	server := httpserver.New(cfg, log)

	// Brevo email sender
	codeSender := brevo.New(cfg.BrevoAPIKey, cfg.BrevoSenderEmail, cfg.BrevoSenderName)

	// SQL queries (sqlc uses stdlib DBTX interface)
	queries := storegen.New(dbPool.StdlibDB)

	// Auth store
	authStore := store.New(queries, dbPool)

	// Rate limiter (Redis-backed sliding window with in-memory fallback)
	rateLimitStore := ratelimit.NewRedisStore(redisClient)
	redisLimiter := ratelimit.NewRedisLimiter(rateLimitStore)
	if err := redisLimiter.LoadScript(ctx); err != nil {
		return nil, fmt.Errorf("load rate limit script: %w", err)
	}

	// In-memory fallback for when Redis is unavailable
	fallbackLimiter := ratelimit.NewFallbackLimiter(100, 10.0)

	// Resilient limiter: Redis primary, in-memory fallback
	rateLimiter := ratelimit.NewResilientLimiter(redisLimiter, fallbackLimiter, cfg, log)

	keyBuilder := ratelimit.NewKeyBuilder(cfg)

	// Auth service
	authSvc := service.New(authStore, codeSender, rateLimiter, keyBuilder, cfg, log)

	// Outbox worker: delivers pending email_outbox rows via Brevo asynchronously.
	outboxWorker := outbox.New(authStore, codeSender, cfg, log)

	// Auth handler
	authHdl := handler.New(authSvc, cfg, log, rateLimiter, keyBuilder, redisClient)

	// Education store, service, handler
	eduStoreInst := eduStore.New(queries)
	eduSvc := eduService.New(eduStoreInst, cfg, log)
	eduHdl := eduHandler.New(eduSvc, cfg, log)

	// Global rate limiter (for all /api/v1/* routes)
	globalRateLimiter := ratelimit.NewGlobalLimiter(rateLimiter, keyBuilder, cfg)

	// Session resolution middleware
	sessionResolver := middleware.NewSessionResolver(authStore, cfg)

	return &App{
		cfg:               cfg,
		dbPool:            dbPool,
		redis:             redisClient,
		server:            server,
		log:               log,
		authSvc:           authSvc,
		authHdl:           authHdl,
		eduSvc:            eduSvc,
		eduHdl:            eduHdl,
		globalRateLimiter: globalRateLimiter,
		sessionResolver:   sessionResolver,
		outboxWorker:      outboxWorker,
	}, nil
}

// Start starts the HTTP server.
func (a *App) Start(ctx context.Context) error {
	app := a.server.App()

	// ============ MIDDLEWARE CHAIN ============
	// Order matters: security first, then identification, then rate limiting

	// 0. Request ID (correlation ID) for tracing and error responses
	app.Use(func(c fiber.Ctx) error {
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		c.Locals("requestID", requestID)
		c.Set("X-Request-ID", requestID)
		return c.Next()
	})

	// 0.5. Prometheus metrics middleware (records request count, duration, errors)
	app.Use(metrics.Middleware())

	// 1. Exempt paths (health, readiness, webhooks) - no auth required
	exemptPaths := map[string]bool{
		"/healthz": true,
		"/readyz":  true,
	}
	app.Use(func(c fiber.Ctx) error {
		if exemptPaths[c.Path()] {
			return c.Next()
		}
		return c.Next() // Continue to next middleware
	})

	// 2. Verify BFF Service Secret (blocks direct public-URL access)
	app.Use(middleware.VerifyBFFServiceSecret(a.cfg))

	// 3. Verify Trusted BFF CIDR (optional, additional defense)
	app.Use(middleware.VerifyTrustedBFFCIDR(a.cfg))

	// 4. Extract and normalize Client IP from X-Client-IP header
	app.Use(middleware.ExtractClientIP(a.cfg))

	// 5. Session resolution middleware (attaches userID to context)
	app.Use(a.sessionResolver.Resolve())

	// 6. Global rate limit middleware (keys on userID > IP)
	app.Use(a.globalRateLimiter.Middleware())

	// ============ ROUTES ============
	// API v1 routes
	api := app.Group("/api/v1")

	// Public auth routes
	auth := api.Group("/auth")
	a.authHdl.RegisterRoutes(auth)

	// Education routes (public read)
	edu := api.Group("/education")
	a.eduHdl.RegisterRoutes(edu)

	// /livez reports process liveness.
	app.Get("/livez", func(c fiber.Ctx) error {
		return c.Status(http.StatusOK).JSON(fiber.Map{
			"code":    "ok",
			"message": "live",
			"errors":  map[string][]string{},
		})
	})

	// Health check (exempt from auth)
	app.Get("/healthz", func(c fiber.Ctx) error {
		return c.Status(http.StatusOK).JSON(fiber.Map{
			"code":    "ok",
			"message": "healthy",
			"errors":  map[string][]string{},
		})
	})

	app.Get("/readyz", func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := a.dbPool.Ping(ctx); err != nil {
			return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{
				"code":    "service_unavailable",
				"message": "database not ready",
				"errors":  map[string][]string{},
			})
		}
		if err := a.redis.Client.Ping(ctx).Err(); err != nil {
			return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{
				"code":    "service_unavailable",
				"message": "redis not ready",
				"errors":  map[string][]string{},
			})
		}
		return c.Status(http.StatusOK).JSON(fiber.Map{
			"code":    "ok",
			"message": "ready",
			"errors":  map[string][]string{},
		})
	})

	// Prometheus metrics endpoint
	app.Get("/metrics", func(c fiber.Ctx) error {
		c.Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		metricFamilies, err := prometheus.DefaultGatherer.Gather()
		if err != nil {
			return err
		}
		for _, mf := range metricFamilies {
			if _, err := expfmt.MetricFamilyToText(c.Response().BodyWriter(), mf); err != nil {
				return err
			}
		}
		return nil
	})

	// Start the outbox worker (delivers pending email_outbox rows via Brevo).
	go a.outboxWorker.Start(ctx)

	slog.Info("starting API", "port", a.cfg.ServerPort)

	errCh := make(chan error, 1)
	go func() {
		errCh <- a.server.Start(ctx, a.cfg.ServerPort)
	}()

	select {
	case <-ctx.Done():
		slog.Info("shutdown signal received")
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			return err
		}
	}

	return a.Shutdown(ctx)
}

// Shutdown gracefully stops the app.
func (a *App) Shutdown(ctx context.Context) error {
	slog.Info("shutting down API")
	a.outboxWorker.Stop()
	if err := a.server.Shutdown(ctx); err != nil {
		slog.Error("server shutdown failed", "err", err)
	}
	if err := a.redis.Close(); err != nil {
		slog.Error("redis close failed", "err", err)
	}
	a.dbPool.Close()
	slog.Info("shutdown complete")
	return nil
}

// LoadConfig loads configuration from environment.
func LoadConfig() (*config.Config, error) {
	return config.Load()
}

// migrationsDir resolves the backend/migrations directory from the source file's
// location. It lives in the repo and never changes at runtime, so it is not
// configuration. In the production image, migrations are copied to /migrations;
// in development they live at backend/migrations relative to the repo root.
func migrationsDir() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "./migrations"
	}
	dir := filepath.Dir(filename)
	// backend/internal/app -> backend/migrations
	candidate := filepath.Join(dir, "..", "..", "migrations")
	if info, err := os.Stat(candidate); err == nil && info.IsDir() {
		return candidate
	}
	// Production image: migrations are copied to /migrations.
	if info, err := os.Stat("/migrations"); err == nil && info.IsDir() {
		return "/migrations"
	}
	return "./migrations"
}

// runMigrations applies all pending database migrations and logs the version.
func runMigrations(ctx context.Context, db *sql.DB, log *logger.Logger) error {
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}

	if err := goose.Up(db, migrationsDir()); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}

	version, err := goose.GetDBVersion(db)
	if err != nil {
		return fmt.Errorf("get migration version: %w", err)
	}

	log.Info(ctx, "migrations applied", "version", version, "dir", migrationsDir())
	return nil
}
