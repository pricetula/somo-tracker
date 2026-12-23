package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	assessmentsHdl "somotracker/internal/assessments/handler"
	assessmentsSvc "somotracker/internal/assessments/service"
	attendanceHdl "somotracker/internal/attendance/handler"
	attendanceSvc "somotracker/internal/attendance/service"
	authHandler "somotracker/internal/auth/handler"
	classesHdl "somotracker/internal/classes/handler"
	classesSvc "somotracker/internal/classes/service"
	countriesHdl "somotracker/internal/countries/handler"
	guardiansHdl "somotracker/internal/guardians/handler"
	guardiansSvc "somotracker/internal/guardians/service"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/health"
	"somotracker/internal/platform/httpserver"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/rbac"
	"somotracker/internal/platform/versioning"
	schoolsHdl "somotracker/internal/schools/handler"
	subjectsHdl "somotracker/internal/subjects/handler"
	studentsHdl "somotracker/internal/students/handler"
	studentsSvc "somotracker/internal/students/service"
	systemsHdl "somotracker/internal/systems/handler"
	teachersHdl "somotracker/internal/teachers/handler"
	teachersSvc "somotracker/internal/teachers/service"
	termsHdl "somotracker/internal/terms/handler"
	termsSvc "somotracker/internal/terms/service"
	timetableHdl "somotracker/internal/timetable/handler"
	timetableSvc "somotracker/internal/timetable/service"
	viewersHdl "somotracker/internal/viewers/handler"
	viewersSvc "somotracker/internal/viewers/service"
	adminsHdl "somotracker/internal/admins/handler"
	adminsSvc "somotracker/internal/admins/service"
	ownersHdl "somotracker/internal/owners/handler"
	ownersSvc "somotracker/internal/owners/service"
	yearsHdl "somotracker/internal/years/handler"
	yearsSvc "somotracker/internal/years/service"
)

// swaggerDoc is the subset of the generated OpenAPI document needed to compare
// documented paths against registered routes.
type swaggerDoc struct {
	Paths map[string]map[string]json.RawMessage `json:"paths"`
}

// swaggerPathParams matches OpenAPI path parameters such as {id}.
var swaggerPathParams = regexp.MustCompile(`\{[^}]+\}`)

// fiberPathParams matches Fiber path parameters such as :id.
var fiberPathParams = regexp.MustCompile(`:[^/]+`)

// TestRegisteredRoutes_MatchOpenAPISpec asserts that every route registered on
// the application is documented in the generated OpenAPI spec, and that the
// spec does not advertise paths that are not registered.
//
// This guards BACKEND-018: the runtime route table and the OpenAPI paths must
// describe the same API surface.
func TestRegisteredRoutes_MatchOpenAPISpec(t *testing.T) {
	registered := registeredRoutes(t)
	documented := documentedRoutes(t)

	var missingFromSpec []string
	for route := range registered {
		if _, ok := documented[route]; !ok {
			missingFromSpec = append(missingFromSpec, route)
		}
	}

	var missingFromRuntime []string
	for route := range documented {
		if _, ok := registered[route]; !ok {
			missingFromRuntime = append(missingFromRuntime, route)
		}
	}

	sort.Strings(missingFromSpec)
	sort.Strings(missingFromRuntime)

	assert.Empty(t, missingFromSpec, "registered routes are missing from the OpenAPI spec")
	assert.Empty(t, missingFromRuntime, "OpenAPI spec documents routes that are not registered")
}

// TestOpenAPISpec_EducationSchoolRoutesUseEducationPrefix asserts that the
// education school routes are documented under the prefix that is actually
// registered at runtime.
func TestOpenAPISpec_EducationSchoolRoutesUseEducationPrefix(t *testing.T) {
	doc := loadSwaggerDoc(t)

	for path := range doc.Paths {
		if strings.Contains(path, "/schools") {
			assert.True(t, strings.HasPrefix(path, "/api/v1/schools"),
				"school route %q must be documented under /api/v1/schools", path)
		}
	}
}

// TestOpenAPISpec_IncludesOperationalEndpoints asserts that the health,
// readiness, and metrics endpoints are part of the API inventory even though
// they are not public frontend endpoints.
func TestOpenAPISpec_IncludesOperationalEndpoints(t *testing.T) {
	doc := loadSwaggerDoc(t)

	for _, path := range []string{"/livez", "/healthz", "/readyz", "/metrics"} {
		assert.Contains(t, doc.Paths, path, "operational endpoint %q must be in the API inventory", path)
	}
}

// registeredRoutes returns the "METHOD path" keys registered on the
// application, with path parameters normalized to the OpenAPI form.
//
// It exercises the same registerRoutes method used by App.Start so the
// comparison reflects the real runtime route table.
func registeredRoutes(t *testing.T) map[string]struct{} {
	t.Helper()

	cfg := &config.Config{CORSOrigins: "*"}
	log := logger.Default()

	// The handlers are only used to bind route paths; no request is served.
	authHdl := authHandler.New(nil, cfg, log, nil, nil, nil, rbac.MiddlewareConfig{})
	inviteHdl := authHandler.NewInviteHandler(nil, cfg, log, rbac.MiddlewareConfig{}, nil)
	countriesHdlInst := countriesHdl.New(nil, cfg, log)
	schoolsHdlInst := schoolsHdl.New(nil, nil, cfg, log, rbac.MiddlewareConfig{})
	systemsHdlInst := systemsHdl.New(nil, cfg, log)
	termsSvcInst := termsSvc.New(nil, cfg, log) // terms needs its own service
	termsHdlInst := termsHdl.New(termsSvcInst, nil, cfg, log, rbac.MiddlewareConfig{})
	yearsSvcInst := yearsSvc.New(nil, cfg, log)
	yearsHdlInst := yearsHdl.New(yearsSvcInst, nil, cfg, log, rbac.MiddlewareConfig{})
	studentsSvcInst := studentsSvc.New(nil, cfg, log)
	studentsHdlInst := studentsHdl.New(studentsSvcInst, nil, cfg, log, rbac.MiddlewareConfig{})
	classesSvcInst := classesSvc.New(nil, cfg, log)
	classesHdlInst := classesHdl.New(classesSvcInst, nil, cfg, log, rbac.MiddlewareConfig{})
	teachersSvcInst := teachersSvc.New(nil, cfg, log)
	teachersHdlInst := teachersHdl.New(teachersSvcInst, nil, cfg, log, rbac.MiddlewareConfig{})
	guardiansSvcInst := guardiansSvc.New(nil, cfg, log)
	guardiansHdlInst := guardiansHdl.New(guardiansSvcInst, nil, cfg, log, rbac.MiddlewareConfig{})
	viewersSvcInst := viewersSvc.New(nil, cfg, log)
	viewersHdlInst := viewersHdl.New(viewersSvcInst, nil, cfg, log, rbac.MiddlewareConfig{})
	adminsSvcInst := adminsSvc.New(nil, cfg, log)
	adminsHdlInst := adminsHdl.New(adminsSvcInst, nil, cfg, log, rbac.MiddlewareConfig{})
	ownersSvcInst := ownersSvc.New(nil, cfg, log)
	ownersHdlInst := ownersHdl.New(ownersSvcInst, nil, cfg, log, rbac.MiddlewareConfig{})
	subjectsHdlInst := subjectsHdl.New(nil, nil, cfg, log, rbac.MiddlewareConfig{})
	timetableSvcInst := timetableSvc.New(nil, cfg, log)
	timetableHdlInst := timetableHdl.New(timetableSvcInst, cfg, log, rbac.MiddlewareConfig{})
	assessmentsSvcInst := assessmentsSvc.New(nil, cfg, log)
	assessmentsHdlInst := assessmentsHdl.New(assessmentsSvcInst, cfg, log, rbac.MiddlewareConfig{})
	attendanceSvcInst := attendanceSvc.New(nil, cfg, log)
	attendanceHdlInst := attendanceHdl.New(attendanceSvcInst, cfg, log, rbac.MiddlewareConfig{})
	healthHdl := health.New(nil, nil)

	app := httpserver.New(cfg, log).App()
	(&App{
		cfg:                  cfg,
		log:                  log,
		assessmentsSvc:       assessmentsSvcInst,
		assessmentsHdl:       assessmentsHdlInst,
		attendanceSvc:        attendanceSvcInst,
		attendanceHdl:        attendanceHdlInst,
		authHdl:              authHdl,
		inviteHdl:            inviteHdl,
		countriesHdl:         countriesHdlInst,
		schoolsHdl:           schoolsHdlInst,
		systemsHdl:           systemsHdlInst,
		termsHdl:             termsHdlInst,
		yearsHdl:             yearsHdlInst,
		studentsSvc:          studentsSvcInst,
		studentsHdl:          studentsHdlInst,
		classesSvc:           classesSvcInst,
		classesHdl:           classesHdlInst,
		teachersSvc:          teachersSvcInst,
		teachersHdl:          teachersHdlInst,
		guardiansSvc:         guardiansSvcInst,
		guardiansHdl:         guardiansHdlInst,
		viewersSvc:           viewersSvcInst,
		viewersHdl:           viewersHdlInst,
		adminsSvc:            adminsSvcInst,
		adminsHdl:            adminsHdlInst,
		ownersSvc:            ownersSvcInst,
		ownersHdl:            ownersHdlInst,
	subjectsHdl:          subjectsHdlInst,
	timetableHdl:         timetableHdlInst,
		healthHdl:            healthHdl,
		versioningMiddleware: versioning.NewDeprecationMiddleware(versioning.NewRegistry()),
	}).registerRoutes(app)

	routes := make(map[string]struct{})
	for _, route := range app.GetRoutes(true) {
		if route.Method == "" || route.Path == "" {
			continue
		}
		routes[route.Method+" "+normalizePath(route.Path)] = struct{}{}
	}
	return routes
}

// documentedRoutes returns the "METHOD path" keys documented in the generated
// OpenAPI spec, with path parameters normalized to the OpenAPI form.
func documentedRoutes(t *testing.T) map[string]struct{} {
	t.Helper()

	doc := loadSwaggerDoc(t)

	routes := make(map[string]struct{})
	for path, operations := range doc.Paths {
		for method := range operations {
			switch method {
			case "get", "post", "put", "delete", "patch", "head", "options":
				routes[strings.ToUpper(method)+" "+normalizePath(path)] = struct{}{}
			}
		}
	}
	return routes
}

// loadSwaggerDoc reads the generated OpenAPI document.
func loadSwaggerDoc(t *testing.T) swaggerDoc {
	t.Helper()

	path := filepath.Join("..", "..", "docs", "swagger.json")
	raw, err := os.ReadFile(path)
	require.NoError(t, err, "generated OpenAPI spec must exist; run make generate-swag")

	var doc swaggerDoc
	require.NoError(t, json.Unmarshal(raw, &doc))
	require.NotEmpty(t, doc.Paths, "generated OpenAPI spec must document paths")
	return doc
}

// normalizePath rewrites a route path into the canonical OpenAPI form:
// Fiber parameters become {param} and trailing slashes are removed.
func normalizePath(path string) string {
	path = fiberPathParams.ReplaceAllString(path, "{param}")
	path = swaggerPathParams.ReplaceAllString(path, "{param}")
	if len(path) > 1 {
		path = strings.TrimRight(path, "/")
	}
	return path
}
