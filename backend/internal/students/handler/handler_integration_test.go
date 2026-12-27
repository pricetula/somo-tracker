//go:build integration

package handler_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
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

	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/db"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/rbac"
	"somotracker/internal/students/handler"
	"somotracker/internal/students/service"
	"somotracker/internal/students/store"
	storegen "somotracker/internal/students/store/gen"
)

// TestStudents_ListStudents_Integration tests the ListStudents handler against
// a real PostgreSQL 18 database via testcontainers. It verifies:
//   - Search filter (ILIKE on full_name / admission_number)
//   - Status multi-select filter (?status=active&status=inactive)
//   - Cursor-based (keyset) pagination with has_more / next_cursor
//   - Combined search + filters
//   - Sort by full_name / created_at
//   - Invalid cursor returns 400
func TestStudents_ListStudents_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	// --- PostgreSQL 18 via testcontainers ---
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
	require.NoError(t, err, "failed to get PostgreSQL connection string")

	pool, err := db.New(ctx, pgDSN)
	require.NoError(t, err, "failed to connect to test database")
	t.Cleanup(func() {
		pool.Close()
	})

	// --- Run all migrations ---
	require.NoError(t, runMigrations(ctx, t, pool.StdlibDB), "failed to apply migrations")

	// --- Build students handler stack ---
	cfg := &config.Config{
		AppEnv:         "test",
		LogLevel:       "debug",
		ServerPort:     "3030",
		DatabaseURL:    pgDSN,
		DefaultPageSize: 20,
		MaxPageSize:     100,
		MaxBatchSize:    100,
	}
	log := logger.Default()

	queries := storegen.New(pool.StdlibDB)
	studentsStore := store.New(queries, pool)
	studentsSvc := service.New(studentsStore, cfg, log)
	hdl := handler.New(studentsSvc, nil, cfg, log, rbac.MiddlewareConfig{})

	// --- Insert test data ---
	schoolID := insertSchool(ctx, t, pool.StdlibDB)

	// Insert students with different statuses and names.
	// created_at DESC order: Evan Wright (newest), Diana Prince, Charlie Brown,
	// Bob Smith, Alice Johnson (oldest).
	insertStudent(ctx, t, pool.StdlibDB, schoolID, "ADM-001", "Alice Johnson", "active", time.Now().Add(-10*time.Minute))
	insertStudent(ctx, t, pool.StdlibDB, schoolID, "ADM-002", "Bob Smith", "active", time.Now().Add(-5*time.Minute))
	insertStudent(ctx, t, pool.StdlibDB, schoolID, "ADM-003", "Charlie Brown", "inactive", time.Now().Add(-2*time.Minute))
	insertStudent(ctx, t, pool.StdlibDB, schoolID, "ADM-004", "Diana Prince", "graduated", time.Now().Add(-1*time.Minute))
	insertStudent(ctx, t, pool.StdlibDB, schoolID, "ADM-005", "Evan Wright", "active", time.Now())

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*apperr.Error); ok {
				code = e.Code.HTTPStatus()
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		},
	})

	// Set activeSchoolID middleware BEFORE routes so it runs first.
	app.Use(func(c fiber.Ctx) error {
		c.Locals("activeSchoolID", schoolID.String())
		return c.Next()
	})

	app.Get("/api/v1/students", func(c fiber.Ctx) error {
		return hdl.ListStudents(c)
	})

	// Helper to make a request with proper URL encoding for cursor values.
	makeRequest := func(query string) *http.Response {
		req := httptest.NewRequest("GET", "/api/v1/students"+query, nil)
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		return resp
	}

	t.Run("returns all students without filters", func(t *testing.T) {
		resp := makeRequest("?limit=10&offset=0")
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		var result struct {
			Students   []struct {
				ID               string `json:"id"`
				AdmissionNumber  string `json:"admission_number"`
				FullName         string `json:"full_name"`
				Status           string `json:"status"`
			} `json:"students"`
			Limit      int32  `json:"limit"`
			Offset     int32  `json:"offset"`
			NextCursor string `json:"next_cursor"`
			HasMore    bool   `json:"has_more"`
		}
		require.NoError(t, json.Unmarshal(body, &result))
		require.Len(t, result.Students, 5)
		require.Equal(t, int32(10), result.Limit)
		require.False(t, result.HasMore)
		require.Empty(t, result.NextCursor)

		// Default sort is created_at DESC (newest first).
		require.Equal(t, "Evan Wright", result.Students[0].FullName)
		require.Equal(t, "Diana Prince", result.Students[1].FullName)
		require.Equal(t, "Charlie Brown", result.Students[2].FullName)
		require.Equal(t, "Bob Smith", result.Students[3].FullName)
		require.Equal(t, "Alice Johnson", result.Students[4].FullName)
	})

	t.Run("search filter by full name", func(t *testing.T) {
		resp := makeRequest("?limit=10&offset=0&search=alice")
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		var result struct {
			Students []struct {
				FullName string `json:"full_name"`
				Status   string `json:"status"`
			} `json:"students"`
			HasMore bool `json:"has_more"`
		}
		require.NoError(t, json.Unmarshal(body, &result))
		require.Len(t, result.Students, 1)
		require.Equal(t, "Alice Johnson", result.Students[0].FullName)
		require.False(t, result.HasMore)
	})

	t.Run("search filter by admission number", func(t *testing.T) {
		resp := makeRequest("?limit=10&offset=0&search=ADM-003")
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		var result struct {
			Students []struct {
				FullName string `json:"full_name"`
			} `json:"students"`
		}
		require.NoError(t, json.Unmarshal(body, &result))
		require.Len(t, result.Students, 1)
		require.Equal(t, "Charlie Brown", result.Students[0].FullName)
	})

	t.Run("status multi-select filter", func(t *testing.T) {
		resp := makeRequest("?limit=10&offset=0&status=active&status=inactive")
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		var result struct {
			Students []struct {
				FullName string `json:"full_name"`
				Status   string `json:"status"`
			} `json:"students"`
			HasMore bool `json:"has_more"`
		}
		require.NoError(t, json.Unmarshal(body, &result))
		require.Len(t, result.Students, 4) // Alice, Bob, Evan (active) + Charlie (inactive)
		require.False(t, result.HasMore)

		statuses := make(map[string]bool)
		for _, s := range result.Students {
			statuses[s.Status] = true
		}
		require.True(t, statuses["active"])
		require.True(t, statuses["inactive"])
		require.False(t, statuses["graduated"])
	})

	t.Run("combined search and status filter", func(t *testing.T) {
		resp := makeRequest("?limit=10&offset=0&search=ob&status=active")
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		var result struct {
			Students []struct {
				FullName string `json:"full_name"`
			} `json:"students"`
		}
		require.NoError(t, json.Unmarshal(body, &result))
		require.Len(t, result.Students, 1)
		require.Equal(t, "Bob Smith", result.Students[0].FullName)
	})

	t.Run("cursor pagination - page 1 then page 2", func(t *testing.T) {
		// Fetch first page with limit=2
		resp1 := makeRequest("?limit=2&offset=0")
		require.Equal(t, fiber.StatusOK, resp1.StatusCode)

		body1, err := io.ReadAll(resp1.Body)
		require.NoError(t, err)
		t.Logf("Page 1 response: %s", string(body1))

		var page1 struct {
			Students   []struct {
				ID        string `json:"id"`
				FullName  string `json:"full_name"`
				CreatedAt string `json:"created_at"`
			} `json:"students"`
			Limit      int32  `json:"limit"`
			Offset     int32  `json:"offset"`
			NextCursor string `json:"next_cursor"`
			HasMore    bool   `json:"has_more"`
		}
		require.NoError(t, json.Unmarshal(body1, &page1))
		require.Len(t, page1.Students, 2)
		require.True(t, page1.HasMore)
		require.NotEmpty(t, page1.NextCursor)
		require.Equal(t, "Evan Wright", page1.Students[0].FullName)
		require.Equal(t, "Diana Prince", page1.Students[1].FullName)

		// Fetch second page using cursor (URL-encoded).
		params := url.Values{}
		params.Set("limit", "2")
		params.Set("cursor", page1.NextCursor)
		resp2 := makeRequest("?" + params.Encode())
		require.Equal(t, fiber.StatusOK, resp2.StatusCode)

		body2, err := io.ReadAll(resp2.Body)
		require.NoError(t, err)

		var page2 struct {
			Students   []struct{ FullName string `json:"full_name"` } `json:"students"`
			HasMore    bool                   `json:"has_more"`
			NextCursor string                 `json:"next_cursor"`
		}
		require.NoError(t, json.Unmarshal(body2, &page2))
		require.Len(t, page2.Students, 2)
		require.Equal(t, "Charlie Brown", page2.Students[0].FullName)
		require.Equal(t, "Bob Smith", page2.Students[1].FullName)
		require.True(t, page2.HasMore)
		require.NotEmpty(t, page2.NextCursor)

		// Fetch third page - should have just Alice Johnson.
		params = url.Values{}
		params.Set("limit", "2")
		params.Set("cursor", page2.NextCursor)
		resp3 := makeRequest("?" + params.Encode())
		require.Equal(t, fiber.StatusOK, resp3.StatusCode)

		body3, err := io.ReadAll(resp3.Body)
		require.NoError(t, err)

		var page3 struct {
			Students   []struct{ FullName string `json:"full_name"` } `json:"students"`
			HasMore    bool                   `json:"has_more"`
			NextCursor string                 `json:"next_cursor"`
		}
		require.NoError(t, json.Unmarshal(body3, &page3))
		require.Len(t, page3.Students, 1)
		require.Equal(t, "Alice Johnson", page3.Students[0].FullName)
		require.False(t, page3.HasMore)
		require.Empty(t, page3.NextCursor)
	})

	t.Run("cursor pagination - no duplicates across pages", func(t *testing.T) {
		var allNames []string
		cursor := ""
		for i := 0; i < 10; i++ {
			params := url.Values{}
			params.Set("limit", "2")
			if cursor != "" {
				params.Set("cursor", cursor)
			}
			resp := makeRequest("?" + params.Encode())
			require.Equal(t, fiber.StatusOK, resp.StatusCode)

			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)

			var page struct {
				Students   []struct{ FullName string `json:"full_name"` } `json:"students"`
				NextCursor string                 `json:"next_cursor"`
				HasMore    bool                   `json:"has_more"`
			}
			require.NoError(t, json.Unmarshal(body, &page))
			for _, s := range page.Students {
				allNames = append(allNames, s.FullName)
			}
			if !page.HasMore {
				break
			}
			cursor = page.NextCursor
		}

		// Should have all 5 students, no duplicates.
		require.Len(t, allNames, 5)

		// Check no duplicates.
		seen := make(map[string]bool)
		for _, name := range allNames {
			require.False(t, seen[name], "duplicate student name: %s", name)
			seen[name] = true
		}
	})

	t.Run("sort by full_name ascending", func(t *testing.T) {
		resp := makeRequest("?limit=10&offset=0&sort=full_name&order=asc")
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		var result struct {
			Students []struct{ FullName string `json:"full_name"` } `json:"students"`
		}
		require.NoError(t, json.Unmarshal(body, &result))
		require.Len(t, result.Students, 5)

		names := make([]string, len(result.Students))
		for i, s := range result.Students {
			names[i] = s.FullName
		}
		sorted := make([]string, len(names))
		copy(sorted, names)
		sort.Strings(sorted)
		require.Equal(t, sorted, names)
	})

	t.Run("invalid cursor returns 400", func(t *testing.T) {
		resp := makeRequest("?limit=10&cursor=not-a-valid-cursor")
		require.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
	})

	t.Run("empty result set", func(t *testing.T) {
		resp := makeRequest("?limit=10&offset=0&search=zzzznonexistent")
		require.Equal(t, fiber.StatusOK, resp.StatusCode)

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		var result struct {
			Students []struct{} `json:"students"`
			HasMore  bool       `json:"has_more"`
		}
		require.NoError(t, json.Unmarshal(body, &result))
		require.Empty(t, result.Students)
		require.False(t, result.HasMore)
	})
}

// insertSchool inserts a school and returns its ID.
func insertSchool(ctx context.Context, t *testing.T, stdlibDB *sql.DB) uuid.UUID {
	t.Helper()
	var orgID uuid.UUID
	err := stdlibDB.QueryRowContext(ctx, `
		INSERT INTO organizations (name, status)
		VALUES ('Test Org', 'ACTIVE') RETURNING id`).Scan(&orgID)
	require.NoError(t, err, "failed to create test organization")

	var schoolID uuid.UUID
	err = stdlibDB.QueryRowContext(ctx, `
		INSERT INTO schools (organization_id, name, status)
		VALUES ($1, $2, 'ACTIVE') RETURNING id`, orgID, "Test School").Scan(&schoolID)
	require.NoError(t, err, "failed to insert test school")
	return schoolID
}

// insertStudent inserts a student and returns its ID.
func insertStudent(ctx context.Context, t *testing.T, stdlibDB *sql.DB, schoolID uuid.UUID, admissionNumber, fullName, status string, createdAt time.Time) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := stdlibDB.QueryRowContext(ctx, `
		INSERT INTO students (school_id, admission_number, full_name, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $5)
		RETURNING id`, schoolID, admissionNumber, fullName, status, createdAt).Scan(&id)
	require.NoError(t, err, "failed to insert test student")
	return id
}

// runMigrations reads every *.sql file in the migrations directory and applies
// the "-- +goose Up" portion against the database.
func runMigrations(ctx context.Context, t *testing.T, stdlibDB *sql.DB) error {
	t.Helper()

	// Resolve the backend/migrations directory relative to this test file.
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return fmt.Errorf("failed to get caller info")
	}
	dir := filepath.Dir(filename)
	// internal/students/handler -> backend/migrations
	candidate := filepath.Join(dir, "..", "..", "..", "migrations")
	if info, err := os.Stat(candidate); err == nil && info.IsDir() {
		dir = candidate
	} else {
		return fmt.Errorf("migrations directory not found at %s", candidate)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read migrations dir %s: %w", dir, err)
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	require.NotEmpty(t, files, "no migration files found in %s", dir)

	for _, name := range files {
		path := filepath.Join(dir, name)
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}

		sqlContent := string(content)
		// Keep only the "Up" portion (everything before "-- +goose Down").
		if idx := strings.Index(sqlContent, "-- +goose Down"); idx != -1 {
			sqlContent = sqlContent[:idx]
		}
		// Strip goose directive lines.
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
		if _, err := stdlibDB.ExecContext(ctx, sqlContent); err != nil {
			return fmt.Errorf("apply migration %s: %w", name, err)
		}
	}
	return nil
}
