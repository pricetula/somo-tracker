package app

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/pressly/goose/v3"

	assessmentsHdl "somotracker/internal/assessments/handler"
	assessmentsSvc "somotracker/internal/assessments/service"
	assessmentsStore "somotracker/internal/assessments/store"
	assessmentsStoreGen "somotracker/internal/assessments/store/gen"
	attendanceHdl "somotracker/internal/attendance/handler"
	attendanceSvc "somotracker/internal/attendance/service"
	attendanceStore "somotracker/internal/attendance/store"
	attendanceStoreGen "somotracker/internal/attendance/store/gen"
	authHandlerPkg "somotracker/internal/auth/handler"
	"somotracker/internal/auth/service"
	"somotracker/internal/auth/store"
	authStoreGen "somotracker/internal/auth/store/gen"
	classesHdl "somotracker/internal/classes/handler"
	classesSvc "somotracker/internal/classes/service"
	classesStore "somotracker/internal/classes/store"
	classesStoreGen "somotracker/internal/classes/store/gen"
	countriesHdl "somotracker/internal/countries/handler"
	countriesSvc "somotracker/internal/countries/service"
	countriesStore "somotracker/internal/countries/store"
	countriesStoreGen "somotracker/internal/countries/store/gen"
	guardiansHdl "somotracker/internal/guardians/handler"
	guardiansSvc "somotracker/internal/guardians/service"
	guardiansStore "somotracker/internal/guardians/store"
	guardiansStoreGen "somotracker/internal/guardians/store/gen"
	"somotracker/internal/platform/backup"
	"somotracker/internal/platform/brevo"
	"somotracker/internal/platform/cleanup"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/db"
	"somotracker/internal/platform/health"
	"somotracker/internal/platform/httpserver"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/metrics"
	"somotracker/internal/platform/middleware"
	"somotracker/internal/platform/outbox"
	"somotracker/internal/platform/ratelimit"
	"somotracker/internal/platform/rbac"
	"somotracker/internal/platform/redis"
	"somotracker/internal/platform/seed"
	"somotracker/internal/platform/versioning"
	"somotracker/internal/schools"
	schoolsHdl "somotracker/internal/schools/handler"
	schoolsSvc "somotracker/internal/schools/service"
	schoolsStore "somotracker/internal/schools/store"
	schoolsStoreGen "somotracker/internal/schools/store/gen"
	studentsHdl "somotracker/internal/students/handler"
	studentsSvc "somotracker/internal/students/service"
	studentsStore "somotracker/internal/students/store"
	studentsStoreGen "somotracker/internal/students/store/gen"
	systemsHdl "somotracker/internal/systems/handler"
	systemsSvc "somotracker/internal/systems/service"
	systemsStore "somotracker/internal/systems/store"
	systemsStoreGen "somotracker/internal/systems/store/gen"
	teachersHdl "somotracker/internal/teachers/handler"
	teachersSvc "somotracker/internal/teachers/service"
	teachersStore "somotracker/internal/teachers/store"
	teachersStoreGen "somotracker/internal/teachers/store/gen"
	termsHdl "somotracker/internal/terms/handler"
	termsSvc "somotracker/internal/terms/service"
	termsStore "somotracker/internal/terms/store"
	termsStoreGen "somotracker/internal/terms/store/gen"
	subjectsHdl "somotracker/internal/subjects/handler"
	timetableHdl "somotracker/internal/timetable/handler"
	timetableSvc "somotracker/internal/timetable/service"
	viewersHdl "somotracker/internal/viewers/handler"
	viewersSvc "somotracker/internal/viewers/service"
	viewersStore "somotracker/internal/viewers/store"
	adminsHdl "somotracker/internal/admins/handler"
	adminsSvc "somotracker/internal/admins/service"
	adminsStore "somotracker/internal/admins/store"
	ownersHdl "somotracker/internal/owners/handler"
	ownersSvc "somotracker/internal/owners/service"
	ownersStore "somotracker/internal/owners/store"
	timetableStore "somotracker/internal/timetable/store"
	timetableStoreGen "somotracker/internal/timetable/store/gen"
	yearsHdl "somotracker/internal/years/handler"
	yearsSvc "somotracker/internal/years/service"
	yearsStore "somotracker/internal/years/store"
	yearsStoreGen "somotracker/internal/years/store/gen"
)

// App is the HTTP API composition root.
type App struct {
	cfg                  *config.Config
	dbPool               *db.Pool
	redis                *redis.Client
	server               *httpserver.Server
	log                  *logger.Logger
	assessmentsSvc       *assessmentsSvc.Service
	assessmentsHdl       *assessmentsHdl.Handler
	attendanceSvc        *attendanceSvc.Service
	attendanceHdl        *attendanceHdl.Handler
	authSvc              *service.Service
	authHdl              *authHandlerPkg.Handler
	inviteSvc            *service.InviteService
	inviteHdl            *authHandlerPkg.InviteHandler
	countriesSvc         *countriesSvc.Service
	countriesHdl         *countriesHdl.Handler
	schoolsSvc           *schoolsSvc.Service
	schoolsHdl           *schoolsHdl.Handler
	systemsSvc           *systemsSvc.Service
	systemsHdl           *systemsHdl.Handler
	termsSvc             *termsSvc.Service
	termsHdl             *termsHdl.Handler
	yearsSvc             *yearsSvc.Service
	yearsHdl             *yearsHdl.Handler
	studentsSvc          *studentsSvc.Service
	studentsHdl          *studentsHdl.Handler
	classesSvc           *classesSvc.Service
	classesHdl           *classesHdl.Handler
	teachersSvc          *teachersSvc.Service
	teachersHdl          *teachersHdl.Handler
	guardiansSvc         *guardiansSvc.Service
	guardiansHdl         *guardiansHdl.Handler
	viewersSvc           *viewersSvc.Service
	viewersHdl           *viewersHdl.Handler
	adminsSvc            *adminsSvc.Service
	adminsHdl            *adminsHdl.Handler
	ownersSvc            *ownersSvc.Service
	ownersHdl            *ownersHdl.Handler
	subjectsHdl          *subjectsHdl.Handler
	timetableHdl         *timetableHdl.Handler
	globalRateLimiter    *ratelimit.GlobalLimiter
	sessionResolver      *middleware.SessionResolver
	outboxWorker         *outbox.Worker
	cleanupWorker        *cleanup.Worker
	schoolSeeder         *schools.SchoolSeeder
	healthHdl            *health.Handler
	versionRegistry      *versioning.Registry
	versioningMiddleware *versioning.DeprecationMiddleware
}

// rbacSchoolStore adapts schoolsStore.StoreInterface to rbac.UserSchoolStore
// by converting between gen types and rbac types.
type rbacSchoolStore struct {
	store schoolsStore.StoreInterface
}

func (s *rbacSchoolStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*rbac.UserSchool, error) {
	us, err := s.store.GetUserSchoolByID(ctx, userID, schoolID)
	if err != nil {
		return nil, err
	}
	return &rbac.UserSchool{
		Role:   us.Role,
		Status: us.Status,
	}, nil
}

// rbacAuthStore adapts authStore.StoreInterface to rbac.UserSchoolStore
// by converting between gen types and rbac types.
type rbacAuthStore struct {
	store store.StoreInterface
}

func (s *rbacAuthStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*rbac.UserSchool, error) {
	us, err := s.store.GetUserSchoolByID(ctx, userID, schoolID)
	if err != nil {
		return nil, err
	}
	return &rbac.UserSchool{
		Role:   us.Role,
		Status: us.Status,
	}, nil
}

// rbacStudentStore adapts studentsStore.StoreInterface to rbac.UserSchoolStore
// by converting between gen types and rbac types.
type rbacStudentStore struct {
	store studentsStore.StoreInterface
}

func (s *rbacStudentStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*rbac.UserSchool, error) {
	us, err := s.store.GetUserSchoolByID(ctx, userID, schoolID)
	if err != nil {
		return nil, err
	}
	return &rbac.UserSchool{
		Role:   us.Role,
		Status: us.Status,
	}, nil
}

// rbacClassStore adapts classesStore.StoreInterface to rbac.UserSchoolStore
// by converting between gen types and rbac types.
type rbacClassStore struct {
	store classesStore.StoreInterface
}

func (s *rbacClassStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*rbac.UserSchool, error) {
	us, err := s.store.GetUserSchoolByID(ctx, userID, schoolID)
	if err != nil {
		return nil, err
	}
	return &rbac.UserSchool{
		Role:   us.Role,
		Status: us.Status,
	}, nil
}

// rbacTeacherStore adapts teachersStore.StoreInterface to rbac.UserSchoolStore
// by converting between gen types and rbac types.
type rbacTeacherStore struct {
	store teachersStore.StoreInterface
}

func (s *rbacTeacherStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*rbac.UserSchool, error) {
	us, err := s.store.GetUserSchoolByID(ctx, userID, schoolID)
	if err != nil {
		return nil, err
	}
	return &rbac.UserSchool{
		Role:   us.Role,
		Status: us.Status,
	}, nil
}

// rbacGuardianStore adapts guardiansStore.StoreInterface to rbac.UserSchoolStore
// by converting between gen types and rbac types.
type rbacGuardianStore struct {
	store guardiansStore.StoreInterface
}

func (s *rbacGuardianStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*rbac.UserSchool, error) {
	us, err := s.store.GetUserSchoolByID(ctx, userID, schoolID)
	if err != nil {
		return nil, err
	}
	return &rbac.UserSchool{
		Role:   us.Role,
		Status: us.Status,
	}, nil
}

// rbacViewerStore adapts viewersStore.StoreInterface to rbac.UserSchoolStore.
type rbacViewerStore struct {
	store viewersStore.StoreInterface
}

func (s *rbacViewerStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*rbac.UserSchool, error) {
	us, err := s.store.GetUserSchoolByID(ctx, userID, schoolID)
	if err != nil {
		return nil, err
	}
	return &rbac.UserSchool{
		Role:   us.Role,
		Status: us.Status,
	}, nil
}

// rbacAdminStore adapts adminsStore.StoreInterface to rbac.UserSchoolStore.
type rbacAdminStore struct {
	store adminsStore.StoreInterface
}

func (s *rbacAdminStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*rbac.UserSchool, error) {
	us, err := s.store.GetUserSchoolByID(ctx, userID, schoolID)
	if err != nil {
		return nil, err
	}
	return &rbac.UserSchool{
		Role:   us.Role,
		Status: us.Status,
	}, nil
}

// rbacOwnerStore adapts ownersStore.StoreInterface to rbac.UserSchoolStore.
type rbacOwnerStore struct {
	store ownersStore.StoreInterface
}

func (s *rbacOwnerStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*rbac.UserSchool, error) {
	us, err := s.store.GetUserSchoolByID(ctx, userID, schoolID)
	if err != nil {
		return nil, err
	}
	return &rbac.UserSchool{
		Role:   us.Role,
		Status: us.Status,
	}, nil
}

// rbacAssessmentStore adapts assessmentsStore.StoreInterface to rbac.UserSchoolStore
// by converting between gen types and rbac types.
type rbacAssessmentStore struct {
	store assessmentsStore.StoreInterface
}

func (s *rbacAssessmentStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*rbac.UserSchool, error) {
	us, err := s.store.GetUserSchoolByID(ctx, userID, schoolID)
	if err != nil {
		return nil, err
	}
	return &rbac.UserSchool{
		Role:   us.Role,
		Status: us.Status,
	}, nil
}

// rbacAttendanceStore adapts attendanceStore.StoreInterface to rbac.UserSchoolStore
// by converting between gen types and rbac types.
type rbacAttendanceStore struct {
	store attendanceStore.StoreInterface
}

func (s *rbacAttendanceStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*rbac.UserSchool, error) {
	us, err := s.store.GetUserSchoolByID(ctx, userID, schoolID)
	if err != nil {
		return nil, err
	}
	return &rbac.UserSchool{
		Role:   us.Role,
		Status: us.Status,
	}, nil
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
	if err := seed.Run(ctx, dbPool.StdlibDB, log); err != nil {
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
	authQueries := authStoreGen.New(dbPool.StdlibDB)
	countriesQueries := countriesStoreGen.New(dbPool.StdlibDB)
	systemsQueries := systemsStoreGen.New(dbPool.StdlibDB)
	schoolsQueries := schoolsStoreGen.New(dbPool.StdlibDB)
	termsQueries := termsStoreGen.New(dbPool.StdlibDB)
	yearsQueries := yearsStoreGen.New(dbPool.StdlibDB)
	studentsQueries := studentsStoreGen.New(dbPool.StdlibDB)
	classesQueries := classesStoreGen.New(dbPool.StdlibDB)
	teachersQueries := teachersStoreGen.New(dbPool.StdlibDB)
	guardiansQueries := guardiansStoreGen.New(dbPool.StdlibDB)
	assessmentsQueries := assessmentsStoreGen.New(dbPool.StdlibDB)
	attendanceQueries := attendanceStoreGen.New(dbPool.StdlibDB)

	// Auth store
	authStore := store.New(authQueries, dbPool)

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

	// Systems store, service, handler (needed by schools service for reads)
	systemsStoreInst := systemsStore.New(systemsQueries)
	systemsSvcInst := systemsSvc.New(systemsStoreInst, cfg, log)

	// Years and terms stores/services (used by the schools service when
	// seeding a school's default academic year and terms).
	yearsStoreInst := yearsStore.New(yearsQueries)
	yearsSvcInst := yearsSvc.New(yearsStoreInst, cfg, log)
	termsStoreInst := termsStore.New(termsQueries)
	termsSvcInst := termsSvc.New(termsStoreInst, cfg, log)

	// Schools store, service, handler
	schoolsStoreInst := schoolsStore.New(schoolsQueries, dbPool)
	schoolsSvcInst := schoolsSvc.New(schoolsStoreInst, cfg, log)

	// Students store, service, handler
	studentsStoreInst := studentsStore.New(studentsQueries, dbPool)
	studentsSvcInst := studentsSvc.New(studentsStoreInst, cfg, log)
	// Classes store, service, handler
	classesStoreInst := classesStore.New(classesQueries, dbPool)
	classesSvcInst := classesSvc.New(classesStoreInst, cfg, log)

	// Teachers store, service, handler
	teachersStoreInst := teachersStore.New(teachersQueries, dbPool)
	teachersSvcInst := teachersSvc.New(teachersStoreInst, cfg, log)

	// Guardians store, service, handler
	guardiansStoreInst := guardiansStore.New(guardiansQueries, dbPool)
	guardiansSvcInst := guardiansSvc.New(guardiansStoreInst, cfg, log)

	// Viewers store, service, handler
	viewersStoreInst := viewersStore.New(dbPool)
	viewersSvcInst := viewersSvc.New(viewersStoreInst, cfg, log)

	// Admins store, service, handler
	adminsStoreInst := adminsStore.New(dbPool)
	adminsSvcInst := adminsSvc.New(adminsStoreInst, cfg, log)

	// Owners store, service, handler
	ownersStoreInst := ownersStore.New(dbPool)
	ownersSvcInst := ownersSvc.New(ownersStoreInst, cfg, log)

	// Assessments store, service, handler
	assessmentsStoreInst := assessmentsStore.New(assessmentsQueries, dbPool)
	assessmentsSvcInst := assessmentsSvc.New(assessmentsStoreInst, cfg, log)

	// Attendance store, service, handler
	attendanceStoreInst := attendanceStore.New(attendanceQueries, dbPool)
	attendanceSvcInst := attendanceSvc.New(attendanceStoreInst, cfg, log)

	// CurriculumReader adapter bridges systems service -> schools.CurriculumReader.
	curriculumReader := schools.NewSystemsCurriculumReader(systemsSvcInst)

	// SchoolSeeder processes pending school_seeding_outbox rows asynchronously.
	schoolSeeder := schools.NewSchoolSeeder(schoolsStoreInst, curriculumReader, log)

	// Auth service
	authSvc := service.New(authStore, codeSender, rateLimiter, keyBuilder, cfg, log, schoolsSvcInst)

	// Outbox worker: delivers pending email_outbox rows via Brevo asynchronously.
	outboxWorker := outbox.New(authStore, codeSender, cfg, log)

	// Cleanup worker: removes data from abandoned onboarding flows.
	cleanupWorker := cleanup.New(authStore, cfg, log)

	// Version registry: tracks API version lifecycle status.
	versionRegistry := versioning.NewRegistry()
	versionRegistry.Register("v1", versioning.StatusActive, nil, nil)

	// Versioning middleware: adds Deprecation/Sunset headers for deprecated versions.
	versioningMiddleware := versioning.NewDeprecationMiddleware(versionRegistry)

	// Wire Redis client into auth service for session cache invalidation
	authSvc.WithRedis(redisClient.Client)

	// Auth handler
	authHdl := authHandlerPkg.New(authSvc, cfg, log, rateLimiter, keyBuilder, redisClient, rbac.MiddlewareConfig{
		Store: &rbacAuthStore{store: authStore},
		Log:   log,
	})

	// Invite service and handler
	sessionResolver := middleware.NewSessionResolver(authStore, schoolsSvcInst, cfg, log).WithRedis(redisClient.Client)
	inviteSvc := service.NewInviteService(authStore, cfg, log).
		WithSchoolStatusLookup(func(ctx context.Context, schoolID uuid.UUID) (string, error) {
			return schoolsSvcInst.GetSchoolStatus(ctx, schoolID)
		}).
		WithRedis(redisClient.Client).
		WithInviteEmailSender(codeSender)
	inviteHdl := authHandlerPkg.NewInviteHandler(inviteSvc, cfg, log, rbac.MiddlewareConfig{
		Store: &rbacAuthStore{store: authStore},
		Log:   log,
	}, sessionResolver)

	// Countries store, service, handler
	countriesStoreInst := countriesStore.New(countriesQueries)
	countriesSvcInst := countriesSvc.New(countriesStoreInst, cfg, log)
	countriesHdlInst := countriesHdl.New(countriesSvcInst, cfg, log)

	// Schools handler
	schoolsHdlInst := schoolsHdl.New(schoolsSvcInst, authStore, cfg, log, rbac.MiddlewareConfig{
		Store: &rbacSchoolStore{store: schoolsStoreInst},
		Log:   log,
	})

	// Systems handler
	systemsHdlInst := systemsHdl.New(systemsSvcInst, cfg, log)

	// Terms handler (depends on schools service for access checks)
	termsHdlInst := termsHdl.New(termsSvcInst, schoolsSvcInst, cfg, log, rbac.MiddlewareConfig{
		Store: &rbacSchoolStore{store: schoolsStoreInst},
		Log:   log,
	})

	// Years handler (depends on schools service for access checks)
	yearsHdlInst := yearsHdl.New(yearsSvcInst, schoolsSvcInst, cfg, log, rbac.MiddlewareConfig{
		Store: &rbacSchoolStore{store: schoolsStoreInst},
		Log:   log,
	})

	// Students handler
	studentsHdlInst := studentsHdl.New(studentsSvcInst, authStore, cfg, log, rbac.MiddlewareConfig{
		Store: &rbacStudentStore{store: studentsStoreInst},
		Log:   log,
	})

	// Classes handler
	classesHdlInst := classesHdl.New(classesSvcInst, authStore, cfg, log, rbac.MiddlewareConfig{
		Store: &rbacClassStore{store: classesStoreInst},
		Log:   log,
	})

	// Teachers handler
	teachersHdlInst := teachersHdl.New(teachersSvcInst, authStore, cfg, log, rbac.MiddlewareConfig{
		Store: &rbacTeacherStore{store: teachersStoreInst},
		Log:   log,
	})

	// Guardians handler
	guardiansHdlInst := guardiansHdl.New(guardiansSvcInst, authStore, cfg, log, rbac.MiddlewareConfig{
		Store: &rbacGuardianStore{store: guardiansStoreInst},
		Log:   log,
	})

	// Viewers handler
	viewersHdlInst := viewersHdl.New(viewersSvcInst, authStore, cfg, log, rbac.MiddlewareConfig{
		Store: &rbacViewerStore{store: viewersStoreInst},
		Log:   log,
	})

	// Admins handler
	adminsHdlInst := adminsHdl.New(adminsSvcInst, authStore, cfg, log, rbac.MiddlewareConfig{
		Store: &rbacAdminStore{store: adminsStoreInst},
		Log:   log,
	})

	// Owners handler
	ownersHdlInst := ownersHdl.New(ownersSvcInst, authStore, cfg, log, rbac.MiddlewareConfig{
		Store: &rbacOwnerStore{store: ownersStoreInst},
		Log:   log,
	})

	// Subjects handler (for school subjects and system subjects catalog)
	subjectsHdlInst := subjectsHdl.New(schoolsSvcInst, systemsQueries, cfg, log, rbac.MiddlewareConfig{
		Store: &rbacSchoolStore{store: schoolsStoreInst},
		Log:   log,
	})

	// Timetable handler
	timetableQueries := timetableStoreGen.New(dbPool.StdlibDB)
	timetableStoreInst := timetableStore.New(timetableQueries, dbPool)
	timetableSvcInst := timetableSvc.New(timetableStoreInst, cfg, log)
	timetableHdlInst := timetableHdl.New(timetableSvcInst, cfg, log, rbac.MiddlewareConfig{
		Store: &rbacSchoolStore{store: schoolsStoreInst},
		Log:   log,
	})

	// Assessments handler
	assessmentsHdlInst := assessmentsHdl.New(assessmentsSvcInst, cfg, log, rbac.MiddlewareConfig{
		Store: &rbacAssessmentStore{store: assessmentsStoreInst},
		Log:   log,
	})

	// Attendance handler
	attendanceHdlInst := attendanceHdl.New(attendanceSvcInst, cfg, log, rbac.MiddlewareConfig{
		Store: &rbacAttendanceStore{store: attendanceStoreInst},
		Log:   log,
	})

	// Global rate limiter (for all /api/v1/* routes)
	globalRateLimiter := ratelimit.NewGlobalLimiter(rateLimiter, keyBuilder, cfg)

	// Health, readiness, and metrics endpoints
	healthHdl := health.New(dbPool, redisPinger{client: redisClient})

	return &App{
		cfg:                  cfg,
		dbPool:               dbPool,
		redis:                redisClient,
		server:               server,
		log:                  log,
		assessmentsSvc:       assessmentsSvcInst,
		assessmentsHdl:       assessmentsHdlInst,
		attendanceSvc:        attendanceSvcInst,
		attendanceHdl:        attendanceHdlInst,
		authSvc:              authSvc,
		authHdl:              authHdl,
		inviteSvc:            inviteSvc,
		inviteHdl:            inviteHdl,
		countriesSvc:         countriesSvcInst,
		countriesHdl:         countriesHdlInst,
		schoolsSvc:           schoolsSvcInst,
		schoolsHdl:           schoolsHdlInst,
		systemsSvc:           systemsSvcInst,
		systemsHdl:           systemsHdlInst,
		termsSvc:             termsSvcInst,
		termsHdl:             termsHdlInst,
		yearsSvc:             yearsSvcInst,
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
		globalRateLimiter:    globalRateLimiter,
		sessionResolver:      sessionResolver,
		outboxWorker:         outboxWorker,
		cleanupWorker:        cleanupWorker,
		schoolSeeder:         schoolSeeder,
		healthHdl:            healthHdl,
		versionRegistry:      versionRegistry,
		versioningMiddleware: versioningMiddleware,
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
		// Store a logger with request_id in context for structured logging
		c.Locals("logger", a.log.WithRequestID(c))
		return c.Next()
	})

	// 0.5. Prometheus metrics middleware (records request count, duration, errors)
	app.Use(metrics.Middleware())

	// 1. Exempt paths (health, readiness, metrics) - no auth required
	exemptPaths := map[string]bool{
		"/livez":   true,
		"/healthz": true,
		"/readyz":  true,
		"/metrics": true,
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
	a.registerRoutes(app)

	// Start the outbox worker (delivers pending email_outbox rows via Brevo).
	go a.outboxWorker.Start(ctx)

	// Start the school seeder (processes pending school_seeding_outbox rows).
	go a.schoolSeeder.Start(ctx)

	// Start the cleanup worker (removes data from abandoned onboarding flows).
	go a.cleanupWorker.Start(ctx)

	// Periodically expire pending invites whose expires_at has passed.
	// Runs every 5 minutes; errors are logged but do not stop the ticker.
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := a.inviteSvc.ExpireInvites(ctx); err != nil {
					a.log.Error(ctx, err, "expire invites failed")
				}
			}
		}
	}()

	a.log.Info(ctx, "starting API", "port", a.cfg.ServerPort)

	errCh := make(chan error, 1)
	go func() {
		errCh <- a.server.Start(ctx, a.cfg.ServerPort)
	}()

	select {
	case <-ctx.Done():
		a.log.Info(ctx, "shutdown signal received")
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			return err
		}
	}

	return a.Shutdown(ctx)
}

// Shutdown gracefully stops the app.
func (a *App) Shutdown(ctx context.Context) error {
	a.log.Info(ctx, "shutting down API")
	a.outboxWorker.Stop()
	a.schoolSeeder.Stop()
	a.cleanupWorker.Stop()
	if err := a.server.Shutdown(ctx); err != nil {
		a.log.Error(ctx, err, "server shutdown failed")
	}
	if err := a.redis.Close(); err != nil {
		a.log.Error(ctx, err, "redis close failed")
	}
	a.dbPool.Close()
	a.log.Info(ctx, "shutdown complete")
	return nil
}

// registerRoutes mounts every HTTP route exposed by the API.
//
// Route registration is kept separate from Start so the registered route table
// can be compared against the generated OpenAPI spec in tests (BACKEND-018).
func (a *App) registerRoutes(app *fiber.App) {
	// API v1 routes
	api := app.Group("/api/v1")
	if a.versioningMiddleware != nil {
		api.Use(a.versioningMiddleware.Handler())
	}

	// Backup status routes (read-only, no auth required)
	var backupHdl *backup.Handler
	if a.dbPool != nil {
		backupHdl = backup.NewHandler(backup.NewService(backup.NewStore(a.dbPool.StdlibDB)))
	}
	if backupHdl != nil {
		backup := api.Group("/backup")
		backupHdl.RegisterRoutes(backup)
	}

	// Public auth routes
	auth := api.Group("/auth")
	a.authHdl.RegisterRoutes(auth)

	// School invite routes
	invites := api.Group("/school-invites")
	a.inviteHdl.RegisterRoutes(invites)

	// Education routes (flat resource paths under /api/v1)
	countries := api.Group("/countries")
	a.countriesHdl.RegisterRoutes(countries)
	schools := api.Group("/schools")
	a.schoolsHdl.RegisterRoutes(schools)
	systems := api.Group("/systems")
	a.systemsHdl.RegisterRoutes(systems)
	terms := api.Group("/terms")
	a.termsHdl.RegisterRoutes(terms)
	years := api.Group("/academic-years")
	a.yearsHdl.RegisterRoutes(years)

	// Student routes (flat resource paths under /api/v1/students).
	students := api.Group("/students")
	a.studentsHdl.RegisterRoutes(students)

	// Class routes (flat resource paths under /api/v1/grade-years, /api/v1/streams, /api/v1/classes).
	a.classesHdl.RegisterRoutes(api)

	// Teacher routes (flat resource paths under /api/v1/teachers).
	teachers := api.Group("/teachers")
	a.teachersHdl.RegisterRoutes(teachers)

	// Guardian routes (flat resource paths under /api/v1/guardians).
	a.guardiansHdl.RegisterRoutes(api)

	// Viewer routes (flat resource paths under /api/v1/viewers).
	viewers := api.Group("/viewers")
	a.viewersHdl.RegisterRoutes(viewers)

	// Admin routes (flat resource paths under /api/v1/admins).
	admins := api.Group("/admins")
	a.adminsHdl.RegisterRoutes(admins)

	// Owner routes (flat resource paths under /api/v1/owners).
	owners := api.Group("/owners")
	a.ownersHdl.RegisterRoutes(owners)

	// Subjects routes (flat resource paths under /api/v1/subjects, /api/v1/school-subjects).
	a.subjectsHdl.RegisterRoutes(api)

	// Timetable routes (flat resource paths under /api/v1/timetable).
	a.timetableHdl.RegisterRoutes(api)

	// Assessment routes (flat resource paths under /api/v1/assessments, /api/v1/assessment-results).
	assessments := api.Group("/assessments")
	results := api.Group("/assessment-results")
	a.assessmentsHdl.RegisterRoutes(assessments, results)

	// Attendance routes (flat resource paths under /api/v1/attendance).
	attendance := api.Group("/attendance")
	a.attendanceHdl.RegisterRoutes(attendance)

	// Health, readiness, and metrics endpoints (exempt from auth).
	a.healthHdl.RegisterRoutes(app)
}

// redisPinger adapts the Redis client to the health.Pinger interface.
// go-redis exposes Ping as a command builder, so the error is unwrapped here.
type redisPinger struct {
	client *redis.Client
}

// Ping verifies the Redis connection is reachable.
func (p redisPinger) Ping(ctx context.Context) error {
	return p.client.Client.Ping(ctx).Err()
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
