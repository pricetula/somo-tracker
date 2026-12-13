//go:build integration

package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	storegen "somotracker/internal/auth/store/gen"
	eduService "somotracker/internal/education/service"
	eduStore "somotracker/internal/education/store"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/db"
	"somotracker/internal/platform/httpserver"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/redis"
	"somotracker/internal/platform/seed"
	"somotracker/internal/platform/validation"
)

// recordingCodeSender implements brevo.CodeSender as a no-op.
type recordingCodeSender struct{}

func (m *recordingCodeSender) SendCode(ctx context.Context, email, code string) error {
	return nil
}

// migrationDir resolves backend/migrations relative to this test file so the
// test works regardless of the current working directory.
func migrationDir() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "./migrations"
	}
	dir := filepath.Dir(filename)
	// backend/internal/education/handler -> backend/migrations
	candidate := filepath.Join(dir, "..", "..", "..", "migrations")
	if info, err := os.Stat(candidate); err == nil && info.IsDir() {
		return candidate
	}
	return "./migrations"
}

// runIntegrationMigrations executes every migration SQL file (Up portion only)
// against the given database, sorted by name.
func runIntegrationMigrations(ctx context.Context, t *testing.T, stdlibDB *sql.DB) error {
	t.Helper()
	entries, err := os.ReadDir(migrationDir())
	require.NoError(t, err, "read migrations dir %s", migrationDir())

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	require.NotEmpty(t, files, "no migration files found in %s", migrationDir())

	for _, name := range files {
		content, err := os.ReadFile(filepath.Join(migrationDir(), name))
		require.NoError(t, err, "read migration %s", name)
		sqlContent := string(content)
		if idx := strings.Index(sqlContent, "-- +goose Down"); idx != -1 {
			sqlContent = sqlContent[:idx]
		}
		var lines []string
		for _, line := range strings.Split(sqlContent, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "-- +goose") {
				continue
			}
			lines = append(lines, line)
		}
		sqlContent = strings.TrimSpace(strings.Join(lines, "\n"))
		if sqlContent == "" {
			continue
		}
		t.Logf("Applying migration: %s", name)
		_, err = stdlibDB.ExecContext(ctx, sqlContent)
		require.NoError(t, err, "apply migration %s", name)
	}
	return nil
}

// eduSeedData holds the IDs of the seeded org, user, and school.
type eduSeedData struct {
	OrgID    uuid.UUID
	UserID   uuid.UUID
	SchoolID uuid.UUID
}

// setupEduIntegrationTest starts real PostgreSQL 18 and Redis 7 containers,
// applies all migrations, runs the seed job (countries, education systems,
// levels, bands, subjects), seeds an org/user/school with an ACTIVE
// membership, and returns the DB pool, Redis client, config, and seeded IDs.
func setupEduIntegrationTest(t *testing.T) (context.Context, *db.Pool, *config.Config, eduSeedData) {
	t.Helper()
	ctx := context.Background()

	// --- PostgreSQL 18 ---
	pgContainer, err := postgres.Run(ctx,
		"postgres:18",
		postgres.WithDatabase("somotracker"),
		postgres.WithUsername("somotracker"),
		postgres.WithPassword("somotracker"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	require.NoError(t, err, "failed to start PostgreSQL container")
	t.Cleanup(func() {
		require.NoError(t, pgContainer.Terminate(ctx))
	})

	pgDSN, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := db.New(ctx, pgDSN)
	require.NoError(t, err, "failed to connect to test database")
	t.Cleanup(func() {
		pool.Close()
	})

	require.NoError(t, runIntegrationMigrations(ctx, t, pool.StdlibDB), "failed to apply migrations")

	// Seed global/reference tables (countries, education systems, levels, bands,
	// subjects). Idempotent — safe to re-run.
	require.NoError(t, seed.Run(ctx, pool.StdlibDB, logger.Default()), "failed to seed reference data")

	// --- Redis 7 ---
	redisContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "redis:7",
			ExposedPorts: []string{"6379/tcp"},
			WaitingFor:   wait.ForLog("Ready to accept connections").WithStartupTimeout(15 * time.Second),
		},
		Started: true,
	})
	require.NoError(t, err, "failed to start Redis container")
	t.Cleanup(func() {
		require.NoError(t, redisContainer.Terminate(ctx))
	})

	redisHostPort, err := redisContainer.Endpoint(ctx, "6379/tcp")
	require.NoError(t, err, "failed to get Redis endpoint")
	if idx := strings.LastIndex(redisHostPort, "://"); idx != -1 {
		redisHostPort = redisHostPort[idx+len("://"):]
	}
	redisURL := "redis://" + redisHostPort

	redisClient, err := redis.New(ctx, redisURL)
	require.NoError(t, err, "failed to connect to Redis")
	t.Cleanup(func() {
		require.NoError(t, redisClient.Close())
	})

	// --- Config ---
	cfg := &config.Config{
		AppEnv:                        "development",
		LogLevel:                      "debug",
		ServerPort:                    "3030",
		DatabaseURL:                   pgDSN,
		RedisURL:                      redisURL,
		SessionCookieName:             "session",
		BrevoAPIKey:                   "test-brevo-key",
		BrevoSenderEmail:              "noreply@somotracker.com",
		BrevoSenderName:               "Somotracker",
		EmailHMACKey:                  "test-hmac-key-32-bytes-long!!",
		CORSOrigins:                   "*",
		BodyLimitMB:                   1,
		ReadTimeoutSeconds:            30,
		WriteTimeoutSeconds:           30,
		IdleTimeoutSeconds:            120,
		DefaultPageSize:               20,
		MaxPageSize:                   100,
		MaxBatchSize:                  100,
		RateLimitGlobalUserPerMin:     300,
		RateLimitGlobalIPPerMin:       600,
		RateLimitKeyHMACSecret:        "test-hmac-secret-32-bytes-long!!",
		BFFServiceSecret:              "test-bff-secret-32-bytes-long!!",
		TurnstileSecretKey:            "",
	}

	// --- Seed org, user, school, ACTIVE membership ---
	queries := storegen.New(pool.StdlibDB)

	org, err := queries.CreateOrganization(ctx, "Test Org")
	require.NoError(t, err)

	user, err := queries.CreateUser(ctx, storegen.CreateUserParams{
		OrganizationID:  org.ID,
		Email:           "teacher@test.org",
		NormalizedEmail: "teacher@test.org",
		Name:            sql.NullString{String: "Test Teacher", Valid: true},
	})
	require.NoError(t, err)

	school, err := queries.CreateSchool(ctx, storegen.CreateSchoolParams{
		OrganizationID:    org.ID,
		Name:              "Test School",
		CountryID:         uuid.NullUUID{},
		EducationSystemID: uuid.NullUUID{},
	})
	require.NoError(t, err)

	_, err = queries.CreateUserSchool(ctx, storegen.CreateUserSchoolParams{
		OrganizationID: org.ID,
		UserID:         user.ID,
		SchoolID:       school.ID,
	})
	require.NoError(t, err)

	seedData := eduSeedData{
		OrgID:    org.ID,
		UserID:   user.ID,
		SchoolID: school.ID,
	}

	return ctx, pool, cfg, seedData
}

// buildEduHandler constructs a real Handler wired to the real education store
// against the real DB and Redis.
func buildEduHandler(t *testing.T, ctx context.Context, pool *db.Pool, cfg *config.Config) *Handler {
	t.Helper()

	queries := storegen.New(pool.StdlibDB)
	eduS := eduStore.New(queries)

	eduSvc := eduService.New(eduS, cfg, logger.Default())
	h := &Handler{
		svc:       eduSvc,
		cfg:       cfg,
		log:       logger.Default(),
		validator: validation.New(),
	}
	return h
}

// setupEduApp mounts the education routes on a fiber app with a middleware that
// simulates the session resolver by attaching userID and activeSchoolID locals.
func setupEduApp(t *testing.T, h *Handler, userID, schoolID uuid.UUID) *fiber.App {
	t.Helper()
	app := httpserver.New(&config.Config{CORSOrigins: "*"}, logger.Default()).App()

	// Simulate session resolver: attach userID and activeSchoolID to locals.
	app.Use(func(c fiber.Ctx) error {
		c.Locals("userID", userID.String())
		c.Locals("activeSchoolID", schoolID.String())
		return c.Next()
	})

	h.RegisterRoutes(app.Group("/api/v1/education"))
	return app
}

// jsonBody sends a JSON request and returns the response.
func jsonBody(t *testing.T, app *fiber.App, method, path, body string) (*http.Response, error) {
	t.Helper()
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	return app.Test(req)
}

// parseJSONBody decodes a JSON response body into the given target.
func parseJSONBody(t *testing.T, resp *http.Response, target interface{}) {
	t.Helper()
	require.NoError(t, json.NewDecoder(resp.Body).Decode(target))
}

// requireOK asserts a 2xx response.
func requireOK(t *testing.T, resp *http.Response) {
	t.Helper()
	require.GreaterOrEqual(t, resp.StatusCode, 200)
	require.Less(t, resp.StatusCode, 300)
}

// TestEducation_ListCountries verifies GET /api/v1/education/countries returns
// a list of countries seeded by the startup seed job.
func TestEducation_ListCountries(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, cfg, seed := setupEduIntegrationTest(t)
	h := buildEduHandler(t, ctx, pool, cfg)
	app := setupEduApp(t, h, seed.UserID, seed.SchoolID)

	resp, err := jsonBody(t, app, http.MethodGet, "/api/v1/education/countries", "")
	require.NoError(t, err)
	requireOK(t, resp)

	var body struct {
		Countries []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Code string `json:"code"`
		} `json:"countries"`
	}
	parseJSONBody(t, resp, &body)
	require.NotEmpty(t, body.Countries, "countries should be seeded")
}

// TestEducation_ListEducationSystems verifies GET /api/v1/education/systems
// returns a list of education systems with country info.
func TestEducation_ListEducationSystems(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, cfg, seed := setupEduIntegrationTest(t)
	h := buildEduHandler(t, ctx, pool, cfg)
	app := setupEduApp(t, h, seed.UserID, seed.SchoolID)

	resp, err := jsonBody(t, app, http.MethodGet, "/api/v1/education/systems", "")
	require.NoError(t, err)
	requireOK(t, resp)

	var body struct {
		Systems []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"systems"`
	}
	parseJSONBody(t, resp, &body)
	require.NotEmpty(t, body.Systems, "education systems should exist")
}

// TestEducation_GetEducationSystem verifies GET /api/v1/education/systems/{id}
// returns a single system with levels, bands, and subjects.
func TestEducation_GetEducationSystem(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, cfg, seed := setupEduIntegrationTest(t)
	h := buildEduHandler(t, ctx, pool, cfg)
	app := setupEduApp(t, h, seed.UserID, seed.SchoolID)

	// Grab the first system ID from the list endpoint.
	resp, err := jsonBody(t, app, http.MethodGet, "/api/v1/education/systems", "")
	require.NoError(t, err)
	requireOK(t, resp)

	var listBody struct {
		Systems []struct {
			ID string `json:"id"`
		} `json:"systems"`
	}
	parseJSONBody(t, resp, &listBody)
	require.NotEmpty(t, listBody.Systems)

	systemID := listBody.Systems[0].ID

	resp, err = jsonBody(t, app, http.MethodGet, "/api/v1/education/systems/"+systemID, "")
	require.NoError(t, err)
	requireOK(t, resp)

	var body struct {
		ID           string        `json:"id"`
		Name         string        `json:"name"`
		CountryName  string        `json:"country_name"`
		Levels       []interface{} `json:"levels"`
		GradingBands []interface{} `json:"grading_bands"`
		Subjects     []interface{} `json:"subjects"`
	}
	parseJSONBody(t, resp, &body)
	require.Equal(t, systemID, body.ID)
	require.NotEmpty(t, body.Name)
}

// TestEducation_ListSchools verifies GET /api/v1/education/schools returns the
// schools the user is a member of.
func TestEducation_ListSchools(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, cfg, seed := setupEduIntegrationTest(t)
	h := buildEduHandler(t, ctx, pool, cfg)
	app := setupEduApp(t, h, seed.UserID, seed.SchoolID)

	resp, err := jsonBody(t, app, http.MethodGet, "/api/v1/education/schools", "")
	require.NoError(t, err)
	requireOK(t, resp)

	var body struct {
		Schools []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Status string `json:"status"`
		} `json:"schools"`
	}
	parseJSONBody(t, resp, &body)
	require.Len(t, body.Schools, 1)
	require.Equal(t, seed.SchoolID.String(), body.Schools[0].ID)
	require.Equal(t, "Test School", body.Schools[0].Name)
}

// TestEducation_GetSchoolConfig verifies GET /api/v1/education/schools/config
// returns the active school configuration using the session's activeSchoolID.
func TestEducation_GetSchoolConfig(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, cfg, seed := setupEduIntegrationTest(t)
	h := buildEduHandler(t, ctx, pool, cfg)
	app := setupEduApp(t, h, seed.UserID, seed.SchoolID)

	resp, err := jsonBody(t, app, http.MethodGet, "/api/v1/education/schools/config", "")
	require.NoError(t, err)
	requireOK(t, resp)

	var body struct {
		School struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"school"`
	}
	parseJSONBody(t, resp, &body)
	require.Equal(t, seed.SchoolID.String(), body.School.ID)
	require.Equal(t, "Test School", body.School.Name)
}

// TestEducation_CreateListUpdateAcademicYear verifies full CRUD for academic
// years, all scoped to the active school.
func TestEducation_CreateListUpdateAcademicYear(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, cfg, seed := setupEduIntegrationTest(t)
	h := buildEduHandler(t, ctx, pool, cfg)
	app := setupEduApp(t, h, seed.UserID, seed.SchoolID)

	// Create
	createBody := `{"year_label":"2024-2025","start_date":"2024-08-01","end_date":"2025-06-30","is_active":true}`
	resp, err := jsonBody(t, app, http.MethodPost, "/api/v1/education/schools/academic-years", createBody)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var created struct {
		ID        string `json:"ID"`
		YearLabel string `json:"YearLabel"`
	}
	parseJSONBody(t, resp, &created)
	require.NotEmpty(t, created.ID)
	require.Equal(t, "2024-2025", created.YearLabel)

	// List
	resp, err = jsonBody(t, app, http.MethodGet, "/api/v1/education/schools/academic-years", "")
	require.NoError(t, err)
	requireOK(t, resp)

	var years []struct {
		ID        string `json:"ID"`
		YearLabel string `json:"YearLabel"`
	}
	parseJSONBody(t, resp, &years)
	require.GreaterOrEqual(t, len(years), 1)
	found := false
	for _, y := range years {
		if y.ID == created.ID {
			found = true
		}
	}
	require.True(t, found, "created academic year should appear in list")

	// Update
	updateBody := `{"year_label":"2024-2025-updated","start_date":"2024-08-01","end_date":"2025-06-30","is_active":false}`
	resp, err = jsonBody(t, app, http.MethodPut, "/api/v1/education/schools/academic-years/"+created.ID, updateBody)
	require.NoError(t, err)
	requireOK(t, resp)

	// Verify update persisted
	resp, err = jsonBody(t, app, http.MethodGet, "/api/v1/education/schools/academic-years", "")
	require.NoError(t, err)
	requireOK(t, resp)
	parseJSONBody(t, resp, &years)
	var updated bool
	for _, y := range years {
		if y.ID == created.ID && y.YearLabel == "2024-2025-updated" {
			updated = true
		}
	}
	require.True(t, updated, "academic year update should persist")
}

// TestEducation_CreateListUpdateAcademicTerm verifies term CRUD scoped to an
// academic year and school.
func TestEducation_CreateListUpdateAcademicTerm(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, cfg, seed := setupEduIntegrationTest(t)
	h := buildEduHandler(t, ctx, pool, cfg)
	app := setupEduApp(t, h, seed.UserID, seed.SchoolID)

	// Create an academic year first
	createYear := `{"year_label":"2024-2025","start_date":"2024-08-01","end_date":"2025-06-30","is_active":true}`
	resp, err := jsonBody(t, app, http.MethodPost, "/api/v1/education/schools/academic-years", createYear)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var yearRes struct {
		ID string `json:"id"`
	}
	parseJSONBody(t, resp, &yearRes)
	require.NotEmpty(t, yearRes.ID)

	// Create a term
	createTerm := `{"term_name":"Fall Term","start_date":"2024-08-01","end_date":"2024-12-20","sort_order":1}`
	resp, err = jsonBody(t, app, http.MethodPost, "/api/v1/education/schools/academic-years/"+yearRes.ID+"/terms", createTerm)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var termRes struct {
		ID       string `json:"ID"`
		TermName string `json:"TermName"`
	}
	parseJSONBody(t, resp, &termRes)
	require.NotEmpty(t, termRes.ID)
	require.Equal(t, "Fall Term", termRes.TermName)

	// List terms
	resp, err = jsonBody(t, app, http.MethodGet, "/api/v1/education/schools/academic-years/"+yearRes.ID+"/terms", "")
	require.NoError(t, err)
	requireOK(t, resp)

	var terms []struct {
		ID       string `json:"ID"`
		TermName string `json:"TermName"`
	}
	parseJSONBody(t, resp, &terms)
	require.GreaterOrEqual(t, len(terms), 1)

	// Update term
	updateTerm := `{"term_name":"Fall Term Updated","start_date":"2024-08-01","end_date":"2024-12-20","sort_order":2}`
	resp, err = jsonBody(t, app, http.MethodPut, "/api/v1/education/schools/academic-years/"+yearRes.ID+"/terms/"+termRes.ID, updateTerm)
	require.NoError(t, err)
	requireOK(t, resp)
}

// TestEducation_SchoolScopedNotFound verifies that a school-scoped mutation on
// a non-existent academic year returns 404.
func TestEducation_SchoolScopedNotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, cfg, seed := setupEduIntegrationTest(t)
	h := buildEduHandler(t, ctx, pool, cfg)
	app := setupEduApp(t, h, seed.UserID, seed.SchoolID)

	// Use a random UUID that does not correspond to any academic year.
	fakeID := uuid.New()
	updateBody := `{"year_label":"hacked","start_date":"2024-08-01","end_date":"2025-06-30","is_active":true}`
	resp, err := jsonBody(t, app, http.MethodPut, "/api/v1/education/schools/academic-years/"+fakeID.String(), updateBody)
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, resp.StatusCode, "updating a non-existent year should return 404")
}
