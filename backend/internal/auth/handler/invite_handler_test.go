package handler

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"somotracker/internal/auth/service"
	"somotracker/internal/auth/store"
	storegen "somotracker/internal/auth/store/gen"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/httpserver"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/rbac"
	"somotracker/internal/platform/validation"
)

// inviteMockStore is a testify-based mock for StoreInterface used in invite handler tests.
type inviteMockStore struct {
	mock.Mock
}

func (m *inviteMockStore) GetUserByID(ctx context.Context, id uuid.UUID) (storegen.User, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(storegen.User), args.Error(1)
}

func (m *inviteMockStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error) {
	args := m.Called(ctx, userID, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.UserSchool), args.Error(1)
}

func (m *inviteMockStore) GetUserByNormalizedEmail(ctx context.Context, email string) (storegen.User, error) {
	args := m.Called(ctx, email)
	return args.Get(0).(storegen.User), args.Error(1)
}

func (m *inviteMockStore) CreateSchoolInvite(ctx context.Context, orgID, schoolID, invitedBy uuid.UUID, email, firstName, lastName, role, token string, expiresAt time.Time) (storegen.SchoolInvite, error) {
	args := m.Called(ctx, orgID, schoolID, invitedBy, email, firstName, lastName, role, token, expiresAt)
	return args.Get(0).(storegen.SchoolInvite), args.Error(1)
}

func (m *inviteMockStore) GetSchoolInviteByToken(ctx context.Context, token string) (storegen.SchoolInvite, error) {
	args := m.Called(ctx, token)
	return args.Get(0).(storegen.SchoolInvite), args.Error(1)
}

func (m *inviteMockStore) GetPendingSchoolInviteByEmail(ctx context.Context, email string) (storegen.SchoolInvite, error) {
	args := m.Called(ctx, email)
	return args.Get(0).(storegen.SchoolInvite), args.Error(1)
}

func (m *inviteMockStore) GetSchoolInviteByID(ctx context.Context, id uuid.UUID) (storegen.SchoolInvite, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(storegen.SchoolInvite), args.Error(1)
}

func (m *inviteMockStore) CreateUserSchool(ctx context.Context, orgID, userID, schoolID uuid.UUID, role string) (storegen.UserSchool, error) {
	args := m.Called(ctx, orgID, userID, schoolID, role)
	return args.Get(0).(storegen.UserSchool), args.Error(1)
}

func (m *inviteMockStore) AcceptSchoolInvite(ctx context.Context, id uuid.UUID) (sql.Result, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(sql.Result), args.Error(1)
}

func (m *inviteMockStore) ListSchoolInvites(ctx context.Context, schoolID uuid.UUID, status, search string, cursorCreatedAt time.Time, cursorID uuid.UUID, limit int32) ([]storegen.ListSchoolInvitesRow, error) {
	args := m.Called(ctx, schoolID, status, search, cursorCreatedAt, cursorID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]storegen.ListSchoolInvitesRow), args.Error(1)
}

func (m *inviteMockStore) ExpireSchoolInvites(ctx context.Context) ([]uuid.UUID, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]uuid.UUID), args.Error(1)
}

func (m *inviteMockStore) ResendSchoolInvite(ctx context.Context, inviteID uuid.UUID, token string, expiresAt time.Time) (storegen.SchoolInvite, error) {
	args := m.Called(ctx, inviteID, token, expiresAt)
	if args.Get(0) == nil {
		return storegen.SchoolInvite{}, args.Error(1)
	}
	return args.Get(0).(storegen.SchoolInvite), args.Error(1)
}

func (m *inviteMockStore) RescindSchoolInvite(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *inviteMockStore) BeginTx(ctx context.Context) (*sql.Tx, error) {
	args := m.Called(ctx)
	return nil, args.Error(0)
}

func (m *inviteMockStore) WithTx(tx *sql.Tx) store.StoreInterface {
	args := m.Called(tx)
	return args.Get(0).(store.StoreInterface)
}

func (m *inviteMockStore) CreateLoginChallenge(ctx context.Context, challengeID uuid.UUID, emailNormalized string, codeMac []byte, expiresAt time.Time) (storegen.LoginChallenge, error) {
	args := m.Called(ctx, challengeID, emailNormalized, codeMac, expiresAt)
	return args.Get(0).(storegen.LoginChallenge), args.Error(1)
}

func (m *inviteMockStore) CreateEmailOutbox(ctx context.Context, challengeID uuid.UUID, encryptedPayload []byte) (storegen.EmailOutbox, error) {
	args := m.Called(ctx, challengeID, encryptedPayload)
	return args.Get(0).(storegen.EmailOutbox), args.Error(1)
}

func (m *inviteMockStore) ClaimNextPendingOutbox(ctx context.Context) (storegen.EmailOutbox, error) {
	args := m.Called(ctx)
	return args.Get(0).(storegen.EmailOutbox), args.Error(1)
}

func (m *inviteMockStore) MarkOutboxSent(ctx context.Context, id uuid.UUID, providerMessageID string) error {
	args := m.Called(ctx, id, providerMessageID)
	return args.Error(0)
}

func (m *inviteMockStore) MarkOutboxFailed(ctx context.Context, id uuid.UUID, nextAttemptAt time.Time, status string) error {
	args := m.Called(ctx, id, nextAttemptAt, status)
	return args.Error(0)
}

func (m *inviteMockStore) GetLoginChallengeByID(ctx context.Context, id uuid.UUID) (storegen.LoginChallenge, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(storegen.LoginChallenge), args.Error(1)
}

func (m *inviteMockStore) MarkChallengeUsed(ctx context.Context, id uuid.UUID) (sql.Result, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(sql.Result), args.Error(1)
}

func (m *inviteMockStore) IncrementChallengeAttempt(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *inviteMockStore) CreateOrganization(ctx context.Context, name string) (storegen.Organization, error) {
	args := m.Called(ctx, name)
	return args.Get(0).(storegen.Organization), args.Error(1)
}

func (m *inviteMockStore) CreateUser(ctx context.Context, orgID uuid.UUID, email, normalizedEmail, name string) (storegen.User, error) {
	args := m.Called(ctx, orgID, email, normalizedEmail, name)
	return args.Get(0).(storegen.User), args.Error(1)
}

func (m *inviteMockStore) UpdateOrganization(ctx context.Context, orgID uuid.UUID, name string) error {
	args := m.Called(ctx, orgID, name)
	return args.Error(0)
}

func (m *inviteMockStore) UpdateUser(ctx context.Context, userID uuid.UUID, name string) error {
	args := m.Called(ctx, userID, name)
	return args.Error(0)
}

func (m *inviteMockStore) UpdateSessionType(ctx context.Context, userID uuid.UUID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *inviteMockStore) UpdateSession(ctx context.Context, activeSchoolID uuid.NullUUID, sessionType string, expiresAt time.Time, userID uuid.UUID) error {
	args := m.Called(ctx, activeSchoolID, sessionType, expiresAt, userID)
	return args.Error(0)
}

func (m *inviteMockStore) RevokeSession(ctx context.Context, tokenHash []byte, reason string) error {
	args := m.Called(ctx, tokenHash, reason)
	return args.Error(0)
}

func (m *inviteMockStore) GetSessionByTokenHash(ctx context.Context, tokenHash []byte) (storegen.Session, error) {
	args := m.Called(ctx, tokenHash)
	return args.Get(0).(storegen.Session), args.Error(1)
}

func (m *inviteMockStore) GetSchoolsByUser(ctx context.Context, userID uuid.UUID) ([]storegen.School, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]storegen.School), args.Error(1)
}

func (m *inviteMockStore) CreateSession(ctx context.Context, tokenHash []byte, userID, orgID uuid.UUID, activeSchoolID uuid.NullUUID, sessionType string, expiresAt time.Time) (storegen.Session, error) {
	args := m.Called(ctx, tokenHash, userID, orgID, activeSchoolID, sessionType, expiresAt)
	return args.Get(0).(storegen.Session), args.Error(1)
}

func (m *inviteMockStore) InvalidateChallengesByEmail(ctx context.Context, emailNormalized string) error {
	args := m.Called(ctx, emailNormalized)
	return args.Error(0)
}

func (m *inviteMockStore) GetOrganizationByID(ctx context.Context, id uuid.UUID) (storegen.Organization, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(storegen.Organization), args.Error(1)
}

func (m *inviteMockStore) FindExpiredTempSessions(ctx context.Context) ([]store.AbandonedOrgInfo, error) {
	args := m.Called(ctx)
	return args.Get(0).([]store.AbandonedOrgInfo), args.Error(1)
}

func (m *inviteMockStore) CleanupAbandonedOrg(ctx context.Context, orgID uuid.UUID) error {
	args := m.Called(ctx, orgID)
	return args.Error(0)
}

func (m *inviteMockStore) UpdateUserEmail(ctx context.Context, userID uuid.UUID, email, normalizedEmail string) error {
	args := m.Called(ctx, userID, email, normalizedEmail)
	return args.Error(0)
}

func (m *inviteMockStore) RevokeAllSessionsForUser(ctx context.Context, userID uuid.UUID, reason string) error {
	args := m.Called(ctx, userID, reason)
	return args.Error(0)
}

func (m *inviteMockStore) CreateAccountRecoveryAuditLog(ctx context.Context, userID, adminID uuid.UUID, action, reason string) error {
	args := m.Called(ctx, userID, adminID, action, reason)
	return args.Error(0)
}

// compile-time check
var _ interface {
	GetUserByID(context.Context, uuid.UUID) (storegen.User, error)
	GetUserSchoolByID(context.Context, uuid.UUID, uuid.UUID) (*storegen.UserSchool, error)
	GetUserByNormalizedEmail(context.Context, string) (storegen.User, error)
	CreateSchoolInvite(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, string, string, string, string, string, time.Time) (storegen.SchoolInvite, error)
	GetSchoolInviteByToken(context.Context, string) (storegen.SchoolInvite, error)
	GetSchoolInviteByID(context.Context, uuid.UUID) (storegen.SchoolInvite, error)
	CreateUserSchool(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, string) (storegen.UserSchool, error)
	AcceptSchoolInvite(context.Context, uuid.UUID) (sql.Result, error)
	ListSchoolInvites(context.Context, uuid.UUID, string, string, time.Time, uuid.UUID, int32) ([]storegen.ListSchoolInvitesRow, error)
	ExpireSchoolInvites(context.Context) ([]uuid.UUID, error)
	ResendSchoolInvite(context.Context, uuid.UUID, string, time.Time) (storegen.SchoolInvite, error)
	RescindSchoolInvite(context.Context, uuid.UUID) error
	BeginTx(context.Context) (*sql.Tx, error)
	WithTx(*sql.Tx) store.StoreInterface
} = (*inviteMockStore)(nil)

func testHandlerConfig() *config.Config {
	return &config.Config{
		EmailHMACKey: "test-hmac-key-32-bytes-long!!",
	}
}

func setupInviteHandlerApp(t *testing.T, inviteSvc *service.InviteService, setSession bool) *fiber.App {
	t.Helper()
	app := httpserver.New(&config.Config{CORSOrigins: "*"}, logger.Default()).App()

	if setSession {
		app.Use(func(c fiber.Ctx) error {
			c.Locals("userID", "11111111-1111-1111-1111-111111111111")
			c.Locals("activeSchoolID", "22222222-2222-2222-2222-222222222222")
			return c.Next()
		})
	}

	app.Get("/api/v1/school-invites", func(c fiber.Ctx) error {
		hdl := &InviteHandler{
			inviteSvc: inviteSvc,
			validator: validation.New(),
			log:       logger.Default(),
			rbacCfg:   rbac.MiddlewareConfig{},
		}
		return hdl.ListInvites(c)
	})
	app.Post("/api/v1/school-invites", func(c fiber.Ctx) error {
		hdl := &InviteHandler{
			inviteSvc: inviteSvc,
			validator: validation.New(),
			log:       logger.Default(),
			rbacCfg:   rbac.MiddlewareConfig{},
		}
		return hdl.CreateInvite(c)
	})
	app.Post("/api/v1/school-invites/accept", func(c fiber.Ctx) error {
		hdl := &InviteHandler{
			inviteSvc: inviteSvc,
			validator: validation.New(),
			log:       logger.Default(),
			rbacCfg:   rbac.MiddlewareConfig{},
		}
		return hdl.AcceptInvite(c)
	})
	app.Delete("/api/v1/school-invites/:id", func(c fiber.Ctx) error {
		hdl := &InviteHandler{
			inviteSvc: inviteSvc,
			validator: validation.New(),
			log:       logger.Default(),
			rbacCfg:   rbac.MiddlewareConfig{},
		}
		return hdl.RescindInvite(c)
	})
	app.Post("/api/v1/school-invites/:id/resend", func(c fiber.Ctx) error {
		hdl := &InviteHandler{
			inviteSvc: inviteSvc,
			validator: validation.New(),
			log:       logger.Default(),
			rbacCfg:   rbac.MiddlewareConfig{},
		}
		return hdl.ResendInvite(c)
	})

	return app
}

func TestInviteHandler_CreateInvite_Success(t *testing.T) {
	ctx := context.Background()
	inviterID, _ := uuid.Parse("11111111-1111-1111-1111-111111111111")
	schoolID, _ := uuid.Parse("22222222-2222-2222-2222-222222222222")
	orgID := uuid.New()
	inviteID := uuid.New()

	inviter := storegen.User{ID: inviterID, OrganizationID: orgID, Email: "owner@example.com"}
	inviterSchool := storegen.UserSchool{Role: "owner", Status: "ACTIVE"}
	createdInvite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "teacher@example.com",
		FirstName:      sql.NullString{String: "Jane", Valid: true},
		LastName:       sql.NullString{String: "Teacher", Valid: true},
		InvitedBy:      inviterID,
		Role:           "teacher",
		Token:          "invite-token-123",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(service.InviteTTL),
	}

	store := &inviteMockStore{}
	store.On("GetUserByID", ctx, inviterID).Return(inviter, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&inviterSchool, nil).Once()
	store.On("GetUserByNormalizedEmail", ctx, "teacher@example.com").Return(storegen.User{}, sql.ErrNoRows).Once()
	store.On("CreateSchoolInvite", ctx, orgID, schoolID, inviterID, "teacher@example.com", mock.Anything, mock.Anything, "teacher", mock.Anything, mock.Anything).
		Return(createdInvite, nil).Once()

	svc := service.NewInviteService(store, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, true)

	body := `{"email":"teacher@example.com","first_name":"Jane","last_name":"Teacher","role":"teacher"}`
	resp, err := postJSON(t, app, "/api/v1/school-invites", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	m := parseBody(t, resp)
	assert.Equal(t, "teacher@example.com", m["email"])
	assert.Equal(t, "Jane", m["first_name"])
	assert.Equal(t, "Teacher", m["last_name"])
	assert.Equal(t, "teacher", m["role"])
	assert.Equal(t, "pending", m["status"])
	assert.NotEmpty(t, m["token"])
}

func TestInviteHandler_CreateInvite_NoSession(t *testing.T) {
	svc := service.NewInviteService(&inviteMockStore{}, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, false)

	body := `{"email":"teacher@example.com","role":"teacher"}`
	resp, err := postJSON(t, app, "/api/v1/school-invites", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestInviteHandler_CreateInvite_InvalidBody(t *testing.T) {
	svc := service.NewInviteService(&inviteMockStore{}, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, true)

	resp, err := postJSON(t, app, "/api/v1/school-invites", `{"email":"not-an-email","role":"teacher"}`)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestInviteHandler_AcceptInvite_Success(t *testing.T) {
	ctx := context.Background()
	userID, _ := uuid.Parse("11111111-1111-1111-1111-111111111111")

	invite := storegen.SchoolInvite{
		ID:             uuid.New(),
		OrganizationID: uuid.New(),
		SchoolID:       uuid.New(),
		Email:          "newuser@example.com",
		Role:           "teacher",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(time.Hour),
	}
	user := storegen.User{ID: userID, Email: "NewUser@Example.com"}

	store := &inviteMockStore{}
	store.On("GetSchoolInviteByToken", ctx, "valid-token").Return(invite, nil).Once()
	store.On("GetUserByID", ctx, userID).Return(user, nil).Once()
	// No existing membership
	store.On("GetUserSchoolByID", ctx, userID, invite.SchoolID).Return(nil, sql.ErrNoRows).Once()
	store.On("BeginTx", ctx).Return(nil, nil).Once()
	store.On("WithTx", mock.Anything).Return(store).Once()
	store.On("CreateUserSchool", ctx, invite.OrganizationID, userID, invite.SchoolID, "teacher").Return(storegen.UserSchool{}, nil).Once()
	store.On("AcceptSchoolInvite", ctx, invite.ID).Return(mockResult{}, nil).Once()

	svc := service.NewInviteService(store, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, true)

	body := `{"token":"valid-token"}`
	resp, err := postJSON(t, app, "/api/v1/school-invites/accept", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	m := parseBody(t, resp)
	assert.Equal(t, true, m["ok"])
	assert.Equal(t, invite.SchoolID.String(), m["school_id"])
	assert.Equal(t, "teacher", m["role"])
}

func TestInviteHandler_AcceptInvite_NoSession(t *testing.T) {
	svc := service.NewInviteService(&inviteMockStore{}, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, false)

	body := `{"token":"valid-token"}`
	resp, err := postJSON(t, app, "/api/v1/school-invites/accept", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestInviteHandler_RescindInvite_Success(t *testing.T) {
	ctx := context.Background()
	inviterID, _ := uuid.Parse("11111111-1111-1111-1111-111111111111")
	inviteID := uuid.New()

	invite := storegen.SchoolInvite{
		ID:        inviteID,
		InvitedBy: inviterID,
		Email:     "someone@example.com",
		Role:      "teacher",
		Status:    "pending",
	}

	store := &inviteMockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(invite, nil).Once()
	store.On("RescindSchoolInvite", ctx, inviteID).Return(nil).Once()

	svc := service.NewInviteService(store, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, true)

	req, err := http.NewRequest(http.MethodDelete, "/api/v1/school-invites/"+inviteID.String(), strings.NewReader("{}"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	m := parseBody(t, resp)
	assert.Equal(t, true, m["ok"])
}

func TestInviteHandler_RescindInvite_NoSession(t *testing.T) {
	svc := service.NewInviteService(&inviteMockStore{}, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, false)

	inviteID := uuid.New()
	req, err := http.NewRequest(http.MethodDelete, "/api/v1/school-invites/"+inviteID.String(), strings.NewReader("{}"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestInviteHandler_CreateInvite_ServiceError(t *testing.T) {
	ctx := context.Background()
	inviterID, _ := uuid.Parse("11111111-1111-1111-1111-111111111111")
	_, _ = uuid.Parse("22222222-2222-2222-2222-222222222222")

	store := &inviteMockStore{}
	store.On("GetUserByID", ctx, inviterID).Return(storegen.User{}, errors.New("db connection error")).Once()

	svc := service.NewInviteService(store, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, true)

	body := `{"email":"teacher@example.com","role":"teacher"}`
	resp, err := postJSON(t, app, "/api/v1/school-invites", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestInviteHandler_AcceptInvite_ServiceError(t *testing.T) {
	ctx := context.Background()
	_, _ = uuid.Parse("11111111-1111-1111-1111-111111111111")

	store := &inviteMockStore{}
	store.On("GetSchoolInviteByToken", ctx, "valid-token").Return(storegen.SchoolInvite{}, errors.New("db connection error")).Once()

	svc := service.NewInviteService(store, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, true)

	body := `{"token":"valid-token"}`
	resp, err := postJSON(t, app, "/api/v1/school-invites/accept", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestInviteHandler_RescindInvite_ServiceError(t *testing.T) {
	ctx := context.Background()
	_, _ = uuid.Parse("11111111-1111-1111-1111-111111111111")
	inviteID := uuid.New()

	store := &inviteMockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(storegen.SchoolInvite{}, errors.New("db connection error")).Once()

	svc := service.NewInviteService(store, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, true)

	req, err := http.NewRequest(http.MethodDelete, "/api/v1/school-invites/"+inviteID.String(), strings.NewReader("{}"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestInviteHandler_RescindInvite_InvalidID(t *testing.T) {
	_, _ = uuid.Parse("11111111-1111-1111-1111-111111111111")

	svc := service.NewInviteService(&inviteMockStore{}, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, true)

	req, err := http.NewRequest(http.MethodDelete, "/api/v1/school-invites/not-a-uuid", strings.NewReader("{}"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestInviteHandler_AcceptInvite_InvalidBody(t *testing.T) {
	_, _ = uuid.Parse("11111111-1111-1111-1111-111111111111")

	svc := service.NewInviteService(&inviteMockStore{}, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, true)

	resp, err := postJSON(t, app, "/api/v1/school-invites/accept", `{}`)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestInviteHandler_ListInvites_Success(t *testing.T) {
	ctx := context.Background()
	schoolID, _ := uuid.Parse("22222222-2222-2222-2222-222222222222")

	invite := storegen.ListSchoolInvitesRow{
		ID:         mustUUIDHandler(t),
		SchoolID:   schoolID,
		Email:      "teacher@example.com",
		Role:       "teacher",
		Status:     "pending",
		ExpiresAt:  time.Now().Add(time.Hour),
		CreatedAt:  time.Now(),
		AcceptedAt: sql.NullTime{},
	}

	store := &inviteMockStore{}
	store.On("ListSchoolInvites", ctx, schoolID, "", "", mock.Anything, mock.Anything, int32(21)).
		Return([]storegen.ListSchoolInvitesRow{invite}, nil).Once()

	svc := service.NewInviteService(store, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, true)

	req, err := http.NewRequest(http.MethodGet, "/api/v1/school-invites?limit=20", nil)
	require.NoError(t, err)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestInviteHandler_ListInvites_NoSession(t *testing.T) {
	svc := service.NewInviteService(&inviteMockStore{}, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, false)

	req, err := http.NewRequest(http.MethodGet, "/api/v1/school-invites", nil)
	require.NoError(t, err)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestInviteHandler_ListInvites_InvalidLimit(t *testing.T) {
	_, _ = uuid.Parse("11111111-1111-1111-1111-111111111111")

	svc := service.NewInviteService(&inviteMockStore{}, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, true)

	req, err := http.NewRequest(http.MethodGet, "/api/v1/school-invites?limit=0", nil)
	require.NoError(t, err)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestInviteHandler_ListInvites_ServiceError(t *testing.T) {
	schoolID, _ := uuid.Parse("22222222-2222-2222-2222-222222222222")

	store := &inviteMockStore{}
	store.On("ListSchoolInvites", mock.Anything, schoolID, "", "", mock.Anything, mock.Anything, int32(51)).
		Return(nil, errors.New("db connection error")).Once()

	svc := service.NewInviteService(store, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, true)

	req, err := http.NewRequest(http.MethodGet, "/api/v1/school-invites?limit=50", nil)
	require.NoError(t, err)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func mustUUIDHandler(t *testing.T) uuid.UUID {
	t.Helper()
	id, err := uuid.NewRandom()
	require.NoError(t, err)
	return id
}

func TestInviteHandler_ListInvites_InvalidCursor(t *testing.T) {
	_, _ = uuid.Parse("11111111-1111-1111-1111-111111111111")

	svc := service.NewInviteService(&inviteMockStore{}, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, true)

	req, err := http.NewRequest(http.MethodGet, "/api/v1/school-invites?cursor=not-valid-base64!!!", nil)
	require.NoError(t, err)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestInviteHandler_ResendInvite_Success(t *testing.T) {
	ctx := context.Background()
	inviterID, _ := uuid.Parse("11111111-1111-1111-1111-111111111111")
	schoolID, _ := uuid.Parse("22222222-2222-2222-2222-222222222222")
	inviteID := mustUUIDHandler(t)

	invite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: mustUUIDHandler(t),
		SchoolID:       schoolID,
		Email:          "teacher@example.com",
		InvitedBy:      inviterID,
		Role:           "teacher",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(-time.Hour),
	}

	store := &inviteMockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(invite, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).
		Return(&storegen.UserSchool{Role: "owner", Status: "ACTIVE"}, nil).Once()
	store.On("ResendSchoolInvite", ctx, inviteID, mock.Anything, mock.Anything).
		Return(storegen.SchoolInvite{
			ID:        inviteID,
			Email:     "teacher@example.com",
			Role:      "teacher",
			Status:    "pending",
			ExpiresAt: time.Now().Add(time.Hour * 24 * 7),
		}, nil).Once()
	store.On("GetUserByID", ctx, inviterID).Return(storegen.User{ID: inviterID, Email: "owner@example.com"}, nil).Once()

	svc := service.NewInviteService(store, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, true)

	req, err := http.NewRequest(http.MethodPost, "/api/v1/school-invites/"+inviteID.String()+"/resend", nil)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestInviteHandler_ResendInvite_NoSession(t *testing.T) {
	svc := service.NewInviteService(&inviteMockStore{}, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, false)

	inviteID := mustUUIDHandler(t)
	req, err := http.NewRequest(http.MethodPost, "/api/v1/school-invites/"+inviteID.String()+"/resend", nil)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestInviteHandler_ResendInvite_InvalidID(t *testing.T) {
	_, _ = uuid.Parse("11111111-1111-1111-1111-111111111111")

	svc := service.NewInviteService(&inviteMockStore{}, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, true)

	req, err := http.NewRequest(http.MethodPost, "/api/v1/school-invites/not-a-uuid/resend", nil)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestInviteHandler_ResendInvite_ServiceError(t *testing.T) {
	ctx := context.Background()
	inviteID := mustUUIDHandler(t)

	store := &inviteMockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(storegen.SchoolInvite{}, errors.New("db connection error")).Once()

	svc := service.NewInviteService(store, testHandlerConfig(), logger.Default())
	app := setupInviteHandlerApp(t, svc, true)

	req, err := http.NewRequest(http.MethodPost, "/api/v1/school-invites/"+inviteID.String()+"/resend", nil)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}
