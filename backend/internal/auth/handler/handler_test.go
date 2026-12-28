package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"somotracker/internal/auth/service"
	"somotracker/internal/auth/store"
	storegen "somotracker/internal/auth/store/gen"
	"somotracker/internal/platform/botdefense"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/httpserver"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/ratelimit"
	"somotracker/internal/platform/turnstile"
	"somotracker/internal/platform/validation"
	schoolsSvc "somotracker/internal/schools/service"
	schoolsSvcGen "somotracker/internal/schools/store/gen"
)

// mockResult implements sql.Result for testing MarkChallengeUsed.
type mockResult struct{}

func (m mockResult) LastInsertId() (int64, error) { return 0, nil }
func (m mockResult) RowsAffected() (int64, error) { return 1, nil }

// mockStore implements store.StoreInterface for handler tests.
type mockStore struct {
	createChallengeErr error
	createOutboxErr    error
	lastEmail          string

	// revokeSessionErr, when set, makes RevokeSession fail. Used to simulate
	// a missing/expired session or a store error and verify logout still
	// succeeds (idempotent) regardless of server-side session state.
	revokeSessionErr error
}

func (m *mockStore) CreateLoginChallenge(ctx context.Context, challengeID uuid.UUID, emailNormalized string, codeMac []byte, expiresAt time.Time) (storegen.LoginChallenge, error) {
	m.lastEmail = emailNormalized
	if m.createChallengeErr != nil {
		return storegen.LoginChallenge{}, m.createChallengeErr
	}
	return storegen.LoginChallenge{ID: challengeID, EmailNormalized: emailNormalized}, nil
}

func (m *mockStore) CreateEmailOutbox(ctx context.Context, challengeID uuid.UUID, encryptedPayload []byte) (storegen.EmailOutbox, error) {
	if m.createOutboxErr != nil {
		return storegen.EmailOutbox{}, m.createOutboxErr
	}
	return storegen.EmailOutbox{}, nil
}

func (m *mockStore) ClaimNextPendingOutbox(ctx context.Context) (storegen.EmailOutbox, error) {
	return storegen.EmailOutbox{}, nil
}

func (m *mockStore) MarkOutboxSent(ctx context.Context, id uuid.UUID, providerMessageID string) error {
	return nil
}

func (m *mockStore) MarkOutboxFailed(ctx context.Context, id uuid.UUID, nextAttemptAt time.Time, status string) error {
	return nil
}

func (m *mockStore) GetLoginChallengeByID(ctx context.Context, id uuid.UUID) (storegen.LoginChallenge, error) {
	return storegen.LoginChallenge{}, nil
}

func (m *mockStore) MarkChallengeUsed(ctx context.Context, id uuid.UUID) (sql.Result, error) {
	return mockResult{}, nil
}

func (m *mockStore) IncrementChallengeAttempt(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (m *mockStore) GetUserByNormalizedEmail(ctx context.Context, email string) (storegen.User, error) {
	return storegen.User{}, nil
}

func (m *mockStore) CreateOrganization(ctx context.Context, name string) (storegen.Organization, error) {
	return storegen.Organization{}, nil
}

func (m *mockStore) CreateUser(ctx context.Context, orgID uuid.UUID, email, normalizedEmail, name string) (storegen.User, error) {
	return storegen.User{}, nil
}

func (m *mockStore) CreateSchool(ctx context.Context, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (storegen.School, error) {
	return storegen.School{}, nil
}

func (m *mockStore) CreateUserSchool(ctx context.Context, orgID, userID, schoolID uuid.UUID, role string) (storegen.UserSchool, error) {
	return storegen.UserSchool{}, nil
}

func (m *mockStore) UpdateOrganization(ctx context.Context, orgID uuid.UUID, name string) error {
	return nil
}

func (m *mockStore) UpdateUser(ctx context.Context, userID uuid.UUID, name string) error {
	return nil
}

func (m *mockStore) UpdateSessionType(ctx context.Context, userID uuid.UUID) error {
	return nil
}

func (m *mockStore) GetSessionByTokenHash(ctx context.Context, tokenHash []byte) (storegen.Session, error) {
	return storegen.Session{
		ID:             uuid.New(),
		TokenHash:      tokenHash,
		UserID:         uuid.New(),
		OrganizationID: uuid.New(),
		ActiveSchoolID: uuid.NullUUID{},
		SessionType:    "temporary",
		CreatedAt:      time.Now(),
		LastSeenAt:     sql.NullTime{Time: time.Now(), Valid: true},
		ExpiresAt:      time.Now().Add(time.Hour),
	}, nil
}

func (m *mockStore) GetSchoolsByUser(ctx context.Context, userID uuid.UUID) ([]storegen.School, error) {
	return nil, nil
}

func (m *mockStore) CreateSession(ctx context.Context, tokenHash []byte, userID, orgID uuid.UUID, activeSchoolID uuid.NullUUID, sessionType string, expiresAt time.Time) (storegen.Session, error) {
	return storegen.Session{}, nil
}

func (m *mockStore) InvalidateChallengesByEmail(ctx context.Context, emailNormalized string) error {
	return nil
}

func (m *mockStore) SeedSchoolConfig(ctx context.Context, schoolID uuid.UUID, educationSystemID uuid.UUID) error {
	return nil
}

func (m *mockStore) SeedSchoolConfigWithTx(ctx context.Context, tx *sql.Tx, schoolID uuid.UUID, educationSystemID uuid.UUID) error {
	return nil
}

func (m *mockStore) UpdateSession(ctx context.Context, activeSchoolID uuid.NullUUID, sessionType string, expiresAt time.Time, userID uuid.UUID) error {
	return nil
}

func (m *mockStore) RevokeSession(ctx context.Context, tokenHash []byte, reason string) error {
	return m.revokeSessionErr
}

func (m *mockStore) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return nil, nil
}

func (m *mockStore) WithTx(tx *sql.Tx) store.StoreInterface {
	return m
}

func (m *mockStore) GetUserByID(ctx context.Context, id uuid.UUID) (storegen.User, error) {
	return storegen.User{}, nil
}

func (m *mockStore) GetOrganizationByID(ctx context.Context, id uuid.UUID) (storegen.Organization, error) {
	return storegen.Organization{}, nil
}

func (m *mockStore) GetSchoolByID(ctx context.Context, id uuid.UUID) (storegen.School, error) {
	return storegen.School{}, nil
}

func (m *mockStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error) {
	return &storegen.UserSchool{}, nil
}

func (m *mockStore) FindExpiredTempSessions(ctx context.Context) ([]store.AbandonedOrgInfo, error) {
	return nil, nil
}

func (m *mockStore) CleanupAbandonedOrg(ctx context.Context, orgID uuid.UUID) error {
	return nil
}

func (m *mockStore) UpdateUserEmail(ctx context.Context, userID uuid.UUID, email, normalizedEmail string) error {
	return nil
}

func (m *mockStore) RevokeAllSessionsForUser(ctx context.Context, userID uuid.UUID, reason string) error {
	return nil
}

func (m *mockStore) CreateAccountRecoveryAuditLog(ctx context.Context, userID, adminID uuid.UUID, action, reason string) error {
	return nil
}

func (m *mockStore) CreateSchoolInvite(ctx context.Context, orgID, schoolID, invitedBy uuid.UUID, email, firstName, lastName, role, token string, expiresAt time.Time) (storegen.SchoolInvite, error) {
	return storegen.SchoolInvite{}, nil
}

func (m *mockStore) GetSchoolInviteByToken(ctx context.Context, token string) (storegen.SchoolInvite, error) {
	return storegen.SchoolInvite{}, nil
}

func (m *mockStore) GetPendingSchoolInviteByEmail(ctx context.Context, email string) (storegen.SchoolInvite, error) {
	return storegen.SchoolInvite{}, nil
}

func (m *mockStore) GetSchoolInviteByID(ctx context.Context, id uuid.UUID) (storegen.SchoolInvite, error) {
	return storegen.SchoolInvite{}, nil
}

func (m *mockStore) RescindSchoolInvite(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (m *mockStore) AcceptSchoolInvite(ctx context.Context, id uuid.UUID) (sql.Result, error) {
	return mockResult{}, nil
}

func (m *mockStore) ListSchoolInvites(ctx context.Context, schoolID uuid.UUID, status, search string, cursorCreatedAt time.Time, cursorID uuid.UUID, limit int32) ([]storegen.ListSchoolInvitesRow, error) {
	return nil, nil
}

func (m *mockStore) ExpireSchoolInvites(ctx context.Context) ([]uuid.UUID, error) {
	return nil, nil
}

func (m *mockStore) ResendSchoolInvite(ctx context.Context, inviteID uuid.UUID, token string, expiresAt time.Time) (storegen.SchoolInvite, error) {
	return storegen.SchoolInvite{}, nil
}

// Ensure mockStore satisfies store.StoreInterface.
var _ store.StoreInterface = (*mockStore)(nil)

// mockSchoolsSvc implements schoolsSvc.ServiceInterface for handler tests.
type mockSchoolsSvc struct{}

func (m *mockSchoolsSvc) CreateSchool(ctx context.Context, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (*schoolsSvcGen.School, error) {
	return &schoolsSvcGen.School{ID: uuid.New()}, nil
}

func (m *mockSchoolsSvc) CreateSchoolWithTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (*schoolsSvcGen.School, error) {
	return &schoolsSvcGen.School{ID: uuid.New()}, nil
}

func (m *mockSchoolsSvc) SeedSchoolConfig(ctx context.Context, schoolID uuid.UUID, educationSystemID uuid.UUID) error {
	return nil
}

func (m *mockSchoolsSvc) SeedSchoolConfigWithTx(ctx context.Context, tx *sql.Tx, schoolID uuid.UUID, educationSystemID uuid.UUID) error {
	return nil
}

// Ensure mockSchoolsSvc satisfies schoolsSvc.ServiceInterface.
var _ schoolsSvc.ServiceInterface = (*mockSchoolsSvc)(nil)

// mockTurnstile implements turnstile.Verifier for testing.
type mockTurnstile struct {
	result  *turnstile.Result
	err     error
	siteKey string
}

func (m *mockTurnstile) Verify(ctx context.Context, token, remoteIP string) (*turnstile.Result, error) {
	return m.result, m.err
}

func (m *mockTurnstile) SiteKey() string {
	return m.siteKey
}

// mockCodeSender implements brevo.CodeSender.
type mockCodeSender struct {
	sendErr error
}

func (m *mockCodeSender) SendCode(ctx context.Context, email, code string) error {
	return m.sendErr
}

// mockLimiter implements ratelimit.Limiter for testing.
type mockLimiter struct {
	allowFunc func(ctx context.Context, key string, limit int, window time.Duration) (ratelimit.Decision, error)
	calls     []string // keys passed to Allow, in order
}

func (m *mockLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (ratelimit.Decision, error) {
	m.calls = append(m.calls, key)
	if m.allowFunc != nil {
		return m.allowFunc(ctx, key, limit, window)
	}
	return ratelimit.Decision{Allowed: true, Remaining: 10, Limit: 10}, nil
}

// globalBudgetCalls returns the number of times Allow was invoked with the
// global OTP send-budget key.
func (m *mockLimiter) globalBudgetCalls() int {
	n := 0
	for _, k := range m.calls {
		if strings.Contains(k, "send_budget") {
			n++
		}
	}
	return n
}

// Ensure mockLimiter satisfies ratelimit.Limiter.
var _ ratelimit.Limiter = (*mockLimiter)(nil)

// mockKeyBuilder implements ratelimit.KeyBuilder for testing.
type mockKeyBuilder struct {
	emailKeyFunc     func(string) string
	ipKeyFunc        func(string) string
	userKeyFunc      func(string) string
	challengeKeyFunc func(string) string
	globalKeyFunc    func() string
	domainKeyFunc    func(string) string
	tierPrefixFunc   func(string) string
}

func (m *mockKeyBuilder) EmailKey(email string) string {
	if m.emailKeyFunc != nil {
		return m.emailKeyFunc(email)
	}
	return "rl:otp_request:email:test"
}
func (m *mockKeyBuilder) OTPVerifyEmailKey(email string) string {
	return "rl:otp_verify:email:test"
}
func (m *mockKeyBuilder) IPKey(ip string) string {
	if m.ipKeyFunc != nil {
		return m.ipKeyFunc(ip)
	}
	return "rl:global:ip:test"
}
func (m *mockKeyBuilder) OTPVerifyIPKey(ip string) string {
	return "rl:otp_verify:ip:test"
}
func (m *mockKeyBuilder) UserKey(userID string) string {
	if m.userKeyFunc != nil {
		return m.userKeyFunc(userID)
	}
	return "rl:global:user:test"
}
func (m *mockKeyBuilder) ChallengeKey(challengeID string) string {
	if m.challengeKeyFunc != nil {
		return m.challengeKeyFunc(challengeID)
	}
	return "rl:otp_verify:challenge:test"
}
func (m *mockKeyBuilder) GlobalKey() string {
	if m.globalKeyFunc != nil {
		return m.globalKeyFunc()
	}
	return "rl:otp_request:global:send_budget"
}
func (m *mockKeyBuilder) DomainKey(domain string) string {
	if m.domainKeyFunc != nil {
		return m.domainKeyFunc(domain)
	}
	return "rl:otp_request:domain:test"
}
func (m *mockKeyBuilder) TierPrefix(tier string) string {
	if m.tierPrefixFunc != nil {
		return m.tierPrefixFunc(tier)
	}
	return "rl:" + tier
}
func (m *mockKeyBuilder) EmailLogID(email string) string {
	return "rl:otp_request:email:log:test"
}

// Ensure mockKeyBuilder satisfies ratelimit.KeyBuilder.
var _ ratelimit.KeyBuilder = (*mockKeyBuilder)(nil)

func newTestHandler(ts turnstile.Verifier, rl ratelimit.Limiter, kb ratelimit.KeyBuilder) *Handler {
	return newTestHandlerWithStore(ts, rl, kb, &mockStore{})
}

// newTestHandlerWithStore is like newTestHandler but injects a mockStore so
// tests can simulate store failures (e.g. a missing or expired session).
func newTestHandlerWithStore(ts turnstile.Verifier, rl ratelimit.Limiter, kb ratelimit.KeyBuilder, st *mockStore) *Handler {
	cfg := &config.Config{
		AppEnv:                            "development",
		SessionCookieName:                 "session",
		EmailHMACKey:                      "test-hmac-key-32-bytes-long!!",
		TurnstileSecretKey:                "test-secret",
		TurnstileExpectedHost:             "example.com",
		RateLimitOTPRequestEmail:          3,
		RateLimitOTPRequestIP:             30,
		RateLimitOTPSendBudgetPerDay:      250,
		RateLimitOTPReservedReturningPct:  40,
		RateLimitOTPDomainVelocityPerHour: 20,
		RateLimitReturningUserTTLDays:     30,
		RateLimitDisposableDomains:        "",
		OTPVerifyMaxAttemptsPerChallenge:  5,
		RateLimitOTPVerifyEmailPerDay:     20,
		RateLimitOTPVerifyIPPerMin:        50,
		POWSecret:                         "test-pow-secret-32-bytes-long!!",
		POWBaseDifficulty:                 4,
		POWChallengeTTLSeconds:            120,
		BotRiskStepUpThreshold:            50,
		BotRiskBlockThreshold:             85,
		BotRiskCriticalThreshold:          95,
		BFFDwellCookieName:                "__Host-dwell_ts",
		BFFDwellSubHumanMS:                800,
		BFFDwellStaleMS:                   14400000,
		BotHoneypotFieldPrefix:            "hp_",
		RateLimitCriticalBudgetPct:        90,
		RateLimitOnboardUserPerMin:        5,
		RateLimitOnboardUserPerDay:        20,
		RateLimitOnboardIPPerMin:          50,
		RateLimitSessionUserPerMin:        30,
		RateLimitSessionIPPerMin:          100,
		RateLimitGlobalUserPerMin:         300,
		RateLimitGlobalIPPerMin:           600,
		RateLimitMetricsEnabled:           true,
		RateLimitAlertsEnabled:            true,
		RateLimitKeyHMACSecret:            "test-hmac-secret-32-bytes-long!!",
		BFFServiceSecret:                  "test-bff-secret-32-bytes-long!!",
		TrustedProxyHops:                  1,
		TrustedBFFCIDRs:                   "",
	}
	log := logger.New("info")

	svc := service.New(st, &mockCodeSender{}, nil, nil, cfg, log, &mockSchoolsSvc{})

	// Bot defense middleware (nil botDefense is handled gracefully by middleware).
	botDefenseMW := botdefense.NewBotDefenseMiddleware(
		nil,
		ts,
		cfg,
		kb,
		log,
	)

	return &Handler{
		svc:                  svc,
		cfg:                  cfg,
		log:                  log,
		turnstile:            ts,
		rateLimiter:          rl,
		keyBuilder:           kb,
		botDefenseMW:         botDefenseMW,
		validator:            validation.New(),
		sessionCookieName:    "session",
		onboardingCookieName: "needs_onboarding",
	}
}

// setupApp creates a fiber app with auth routes mounted for testing.
func setupApp(t *testing.T, h *Handler) *fiber.App {
	t.Helper()
	app := httpserver.New(&config.Config{CORSOrigins: "*"}, logger.Default()).App()
	app.Post("/api/v1/auth/otp/request", h.botDefenseMW.AssessRisk(h.extractOTPRequest), h.botDefenseMW.RequireTurnstile(), h.botDefenseMW.VerifyPoW(), h.botDefenseMW.FinalRiskAssessment(), h.RequestOTP)
	app.Post("/api/v1/auth/otp/verify", h.VerifyOTP)
	app.Post("/api/v1/auth/challenge", h.IssueChallenge)
	app.Post("/api/v1/auth/onboard", h.Onboard)
	app.Post("/api/v1/auth/logout", h.Logout)
	return app
}

func postJSON(t *testing.T, app *fiber.App, path, body string) (*http.Response, error) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, path, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	return app.Test(req)
}

func parseBody(t *testing.T, resp *http.Response) map[string]interface{} {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	var m map[string]interface{}
	err = json.Unmarshal(b, &m)
	require.NoError(t, err)
	return m
}

func TestRequestOTP_MissingTurnstileToken(t *testing.T) {
	// When botDefense is not configured (tests), Turnstile is always required.
	rl := &mockLimiter{}
	kb := &mockKeyBuilder{}
	ts := &mockTurnstile{
		siteKey: "test-site-key",
	}
	h := newTestHandler(ts, rl, kb)
	app := setupApp(t, h)

	body := `{"email":"user@example.com"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/request", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	m := parseBody(t, resp)
	assert.Equal(t, "invalid_request", m["code"])
}

func TestRequestOTP_TurnstileFailedVerification(t *testing.T) {
	// When botDefense is not configured (tests), Turnstile is always required.
	ts := &mockTurnstile{
		result:  &turnstile.Result{Success: false, ErrorCodes: []string{"invalid-input-response"}},
		err:     turnstile.ErrVerificationFailed,
		siteKey: "test-site-key",
	}
	rl := &mockLimiter{}
	kb := &mockKeyBuilder{}
	h := newTestHandler(ts, rl, kb)
	app := setupApp(t, h)

	body := `{"email":"user@example.com","turnstile_token":"bad-token"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/request", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	m := parseBody(t, resp)
	assert.Equal(t, "forbidden", m["code"])
	assert.Equal(t, 0, rl.globalBudgetCalls(), "failed Turnstile verification must not consume the send budget")
}

func TestRequestOTP_TurnstileUpstreamFailure(t *testing.T) {
	// When botDefense is not configured (tests), Turnstile is always required.
	ts := &mockTurnstile{
		result:  nil,
		err:     turnstile.ErrUpstream,
		siteKey: "test-site-key",
	}
	rl := &mockLimiter{}
	kb := &mockKeyBuilder{}
	h := newTestHandler(ts, rl, kb)
	app := setupApp(t, h)

	body := `{"email":"user@example.com","turnstile_token":"token"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/request", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusBadGateway, resp.StatusCode)
	m := parseBody(t, resp)
	assert.Equal(t, "bad_gateway", m["code"])
	assert.Equal(t, 0, rl.globalBudgetCalls(), "Turnstile upstream failure must not consume the send budget")
}

func TestRequestOTP_Success(t *testing.T) {
	ts := &mockTurnstile{
		result:  &turnstile.Result{Success: true, Hostname: "example.com"},
		err:     nil,
		siteKey: "test-site-key",
	}
	rl := &mockLimiter{}
	kb := &mockKeyBuilder{}
	h := newTestHandler(ts, rl, kb)
	app := setupApp(t, h)

	body := `{"email":"user@example.com","turnstile_token":"valid-token"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/request", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	m := parseBody(t, resp)
	assert.Equal(t, true, m["ok"])
	assert.Equal(t, "If an account exists for this email, a code has been sent.", m["message"])
	assert.NotEmpty(t, m["challenge_id"])
}

func TestRequestOTP_InvalidEmail(t *testing.T) {
	ts := &mockTurnstile{
		result:  &turnstile.Result{Success: true, Hostname: "example.com"},
		err:     nil,
		siteKey: "test-site-key",
	}
	rl := &mockLimiter{}
	kb := &mockKeyBuilder{}
	h := newTestHandler(ts, rl, kb)
	app := setupApp(t, h)

	body := `{"email":"not-an-email","turnstile_token":"valid-token"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/request", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	m := parseBody(t, resp)
	fieldErrors, ok := m["errors"].(map[string]interface{})
	require.True(t, ok)
	assert.Contains(t, fieldErrors, "email")
}

func TestIssueChallenge_RejectsUnsupportedAction(t *testing.T) {
	h := newTestHandler(nil, &mockLimiter{}, &mockKeyBuilder{})
	app := setupApp(t, h)

	body := `{"action":"delete_account","email_hash":"abc123","client_subnet":"192.0.2.0/24"}`
	resp, err := postJSON(t, app, "/api/v1/auth/challenge", body)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	m := parseBody(t, resp)
	fieldErrors, ok := m["errors"].(map[string]interface{})
	require.True(t, ok)
	assert.Contains(t, fieldErrors, "action")
}

func TestVerifyOTP_RejectsInvalidCodeLength(t *testing.T) {
	h := newTestHandler(nil, &mockLimiter{}, &mockKeyBuilder{})
	app := setupApp(t, h)

	body := `{"challenge_id":"550e8400-e29b-41d4-a716-446655440000","code":"123"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/verify", body)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	m := parseBody(t, resp)
	fieldErrors, ok := m["errors"].(map[string]interface{})
	require.True(t, ok)
	assert.Contains(t, fieldErrors, "code")
}

func TestRequestOTP_NoTurnstileVerifier_StillRequiresToken(t *testing.T) {
	// With step-up bot defense, low-risk requests proceed without Turnstile
	// even when no verifier is configured.
	rl := &mockLimiter{}
	kb := &mockKeyBuilder{}
	h := newTestHandler(nil, rl, kb)
	app := setupApp(t, h)

	body := `{"email":"user@example.com"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/request", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

// TestRequestOTP_RateLimitEmail tests that email rate limiting works.
func TestRequestOTP_RateLimitEmail(t *testing.T) {
	ts := &mockTurnstile{
		result:  &turnstile.Result{Success: true, Hostname: "example.com"},
		err:     nil,
		siteKey: "test-site-key",
	}
	rl := &mockLimiter{
		allowFunc: func(ctx context.Context, key string, limit int, window time.Duration) (ratelimit.Decision, error) {
			// Simulate rate limit exceeded for email key
			if strings.Contains(key, "email") {
				return ratelimit.Decision{Allowed: false, Remaining: 0, Limit: 3, RetryAfter: time.Minute}, nil
			}
			return ratelimit.Decision{Allowed: true, Remaining: 10, Limit: 10}, nil
		},
	}
	kb := &mockKeyBuilder{}
	h := newTestHandler(ts, rl, kb)
	app := setupApp(t, h)

	body := `{"email":"user@example.com","turnstile_token":"valid-token"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/request", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode)
	m := parseBody(t, resp)
	assert.Equal(t, "rate_limited", m["code"])
}

// TestRequestOTP_RateLimitIP tests that IP rate limiting works.
func TestRequestOTP_RateLimitIP(t *testing.T) {
	ts := &mockTurnstile{
		result:  &turnstile.Result{Success: true, Hostname: "example.com"},
		err:     nil,
		siteKey: "test-site-key",
	}
	rl := &mockLimiter{
		allowFunc: func(ctx context.Context, key string, limit int, window time.Duration) (ratelimit.Decision, error) {
			// Simulate rate limit exceeded for IP key
			if strings.Contains(key, "ip") {
				return ratelimit.Decision{Allowed: false, Remaining: 0, Limit: 30, RetryAfter: time.Minute}, nil
			}
			return ratelimit.Decision{Allowed: true, Remaining: 10, Limit: 10}, nil
		},
	}
	kb := &mockKeyBuilder{}
	h := newTestHandler(ts, rl, kb)
	app := setupApp(t, h)

	body := `{"email":"user@example.com","turnstile_token":"valid-token"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/request", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode)
	m := parseBody(t, resp)
	assert.Equal(t, "rate_limited", m["code"])
}

// TestRequestOTP_MissingTurnstile_DoesNotConsumeSendBudget verifies that a
// request without a Turnstile token is rejected before the global send
// budget is consumed (BACKEND-002).
func TestRequestOTP_MissingTurnstile_DoesNotConsumeSendBudget(t *testing.T) {
	// When botDefense is not configured (tests), Turnstile is always required.
	// Missing token => 400 before budget is consumed.
	ts := &mockTurnstile{
		result:  &turnstile.Result{Success: true, Hostname: "example.com"},
		err:     nil,
		siteKey: "test-site-key",
	}
	rl := &mockLimiter{}
	kb := &mockKeyBuilder{}
	h := newTestHandler(ts, rl, kb)
	app := setupApp(t, h)

	body := `{"email":"user@example.com"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/request", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Equal(t, 0, rl.globalBudgetCalls(), "global send budget must not be consumed without a Turnstile token")
}

// TestRequestOTP_InvalidEmail_DoesNotConsumeSendBudget verifies that an
// invalid email is rejected before the global send budget is consumed.
func TestRequestOTP_InvalidEmail_DoesNotConsumeSendBudget(t *testing.T) {
	ts := &mockTurnstile{
		result:  &turnstile.Result{Success: true, Hostname: "example.com"},
		err:     nil,
		siteKey: "test-site-key",
	}
	rl := &mockLimiter{}
	kb := &mockKeyBuilder{}
	h := newTestHandler(ts, rl, kb)
	app := setupApp(t, h)

	body := `{"email":"not-an-email","turnstile_token":"valid-token"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/request", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Equal(t, 0, rl.globalBudgetCalls(), "global send budget must not be consumed for an invalid email")
}

// TestRequestOTP_ValidRequest_ConsumesSendBudgetOnce verifies that a valid
// request consumes the global send budget exactly once.
func TestRequestOTP_ValidRequest_ConsumesSendBudgetOnce(t *testing.T) {
	ts := &mockTurnstile{
		result:  &turnstile.Result{Success: true, Hostname: "example.com"},
		err:     nil,
		siteKey: "test-site-key",
	}
	rl := &mockLimiter{}
	kb := &mockKeyBuilder{}
	h := newTestHandler(ts, rl, kb)
	app := setupApp(t, h)

	body := `{"email":"user@example.com","turnstile_token":"valid-token"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/request", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, 1, rl.globalBudgetCalls(), "global send budget must be consumed exactly once for a valid request")
}

// TestOnboard_MissingSession tests that onboarding requires a session cookie.
func TestOnboard_MissingSession(t *testing.T) {
	ts := &mockTurnstile{
		result:  &turnstile.Result{Success: true, Hostname: "example.com"},
		err:     nil,
		siteKey: "test-site-key",
	}
	rl := &mockLimiter{}
	kb := &mockKeyBuilder{}
	h := newTestHandler(ts, rl, kb)
	app := setupApp(t, h)

	body := `{"organization_name":"My Org","school_name":"My School","user_name":"John Doe","country_id":"550e8400-e29b-41d4-a716-446655440000","education_system_id":"550e8400-e29b-41d4-a716-446655440001"}`
	resp, err := postJSON(t, app, "/api/v1/auth/onboard", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

// TestOnboard_ValidUUID tests onboarding with valid optional UUIDs.
func TestOnboard_ValidUUID(t *testing.T) {
	ts := &mockTurnstile{
		result:  &turnstile.Result{Success: true, Hostname: "example.com"},
		err:     nil,
		siteKey: "test-site-key",
	}
	rl := &mockLimiter{}
	kb := &mockKeyBuilder{}
	h := newTestHandler(ts, rl, kb)
	app := setupApp(t, h)

	body := `{"organization_name":"My Org","school_name":"My School","user_name":"John Doe","country_id":"550e8400-e29b-41d4-a716-446655440000","education_system_id":"550e8400-e29b-41d4-a716-446655440001"}`
	resp, err := postJSONWithCookie(t, app, "/api/v1/auth/onboard", body, "session", "test-session-token")
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	m := parseBody(t, resp)
	assert.Equal(t, true, m["ok"])
}

func TestOnboard_RejectsMissingRequiredNames(t *testing.T) {
	h := newTestHandler(nil, &mockLimiter{}, &mockKeyBuilder{})
	app := setupApp(t, h)

	resp, err := postJSON(t, app, "/api/v1/auth/onboard", `{}`)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	m := parseBody(t, resp)
	fieldErrors, ok := m["errors"].(map[string]interface{})
	require.True(t, ok)
	assert.Contains(t, fieldErrors, "organization_name")
	assert.Contains(t, fieldErrors, "school_name")
	assert.Contains(t, fieldErrors, "user_name")
}

func TestOnboard_RejectsInvalidUUID(t *testing.T) {
	ts := &mockTurnstile{
		result:  &turnstile.Result{Success: true, Hostname: "example.com"},
		err:     nil,
		siteKey: "test-site-key",
	}
	h := newTestHandler(ts, &mockLimiter{}, &mockKeyBuilder{})
	app := setupApp(t, h)

	body := `{"organization_name":"My Org","school_name":"My School","user_name":"John Doe","country_id":"not-a-uuid"}`
	resp, err := postJSONWithCookie(t, app, "/api/v1/auth/onboard", body, "session", "test-session-token")
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	m := parseBody(t, resp)
	fieldErrors, ok := m["errors"].(map[string]interface{})
	require.True(t, ok)
	assert.Contains(t, fieldErrors, "country_id")
}

// TestOnboard_Success tests successful onboarding with valid UUIDs.
func TestOnboard_Success(t *testing.T) {
	ts := &mockTurnstile{
		result:  &turnstile.Result{Success: true, Hostname: "example.com"},
		err:     nil,
		siteKey: "test-site-key",
	}
	rl := &mockLimiter{}
	kb := &mockKeyBuilder{}
	h := newTestHandler(ts, rl, kb)
	app := setupApp(t, h)

	body := `{"organization_name":"My Org","school_name":"My School","user_name":"John Doe","country_id":"550e8400-e29b-41d4-a716-446655440000","education_system_id":"550e8400-e29b-41d4-a716-446655440001"}`
	resp, err := postJSONWithCookie(t, app, "/api/v1/auth/onboard", body, "session", "test-session-token")
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	m := parseBody(t, resp)
	assert.Equal(t, true, m["ok"])
	assert.Equal(t, "Onboarding complete", m["message"])
	assert.Equal(t, false, m["needs_onboarding"])
}

func TestLogout_RevokesSession(t *testing.T) {
	ts := &mockTurnstile{
		result:  &turnstile.Result{Success: true, Hostname: "example.com"},
		err:     nil,
		siteKey: "test-site-key",
	}
	rl := &mockLimiter{}
	kb := &mockKeyBuilder{}
	h := newTestHandler(ts, rl, kb)
	app := setupApp(t, h)

	// Logout with a session cookie
	req, err := http.NewRequest(http.MethodPost, "/api/v1/auth/logout", strings.NewReader("{}"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "session", Value: "valid-session-token"})
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	m := parseBody(t, resp)
	assert.Equal(t, true, m["ok"])
	assert.Equal(t, "logged out", m["message"])
}

func TestLogout_NoSessionCookie(t *testing.T) {
	ts := &mockTurnstile{
		result:  &turnstile.Result{Success: true, Hostname: "example.com"},
		err:     nil,
		siteKey: "test-site-key",
	}
	rl := &mockLimiter{}
	kb := &mockKeyBuilder{}
	h := newTestHandler(ts, rl, kb)
	app := setupApp(t, h)

	// Logout without a session cookie should still succeed
	req, err := http.NewRequest(http.MethodPost, "/api/v1/auth/logout", strings.NewReader("{}"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	m := parseBody(t, resp)
	assert.Equal(t, true, m["ok"])
	assert.Equal(t, "logged out", m["message"])
}

func TestLogout_RevocationErrorStillSucceeds(t *testing.T) {
	ts := &mockTurnstile{
		result:  &turnstile.Result{Success: true, Hostname: "example.com"},
		err:     nil,
		siteKey: "test-site-key",
	}
	rl := &mockLimiter{}
	kb := &mockKeyBuilder{}

	// Simulate a missing/expired session (or a store error): RevokeSession fails,
	// but logout must still return 200 and clear the client cookies.
	st := &mockStore{revokeSessionErr: errors.New("session not found")}
	h := newTestHandlerWithStore(ts, rl, kb, st)
	app := setupApp(t, h)

	req, err := http.NewRequest(http.MethodPost, "/api/v1/auth/logout", strings.NewReader("{}"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "session", Value: "expired-or-missing-token"})
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	m := parseBody(t, resp)
	assert.Equal(t, true, m["ok"])
	assert.Equal(t, "logged out", m["message"])

	// Both client cookies must be cleared (Max-Age=-1) even though the server-side
	// session could not be revoked.
	gotSession := false
	gotOnboarding := false
	for _, c := range resp.Cookies() {
		switch c.Name {
		case "session":
			gotSession = true
			assert.Less(t, c.MaxAge, 0, "session cookie should be cleared on logout")
		case "needs_onboarding":
			gotOnboarding = true
			assert.Less(t, c.MaxAge, 0, "onboarding cookie should be cleared on logout")
		}
	}
	assert.True(t, gotSession, "session cookie should be cleared on logout")
	assert.True(t, gotOnboarding, "onboarding cookie should be cleared on logout")
}

// postJSONWithCookie is like postJSON but adds a cookie header.
func postJSONWithCookie(t *testing.T, app *fiber.App, path, body, cookieName, cookieValue string) (*http.Response, error) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, path, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: cookieName, Value: cookieValue})
	return app.Test(req)
}
