package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"somotracker/internal/auth/store"
	storegen "somotracker/internal/auth/store/gen"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/ratelimit"
	schoolsSvc "somotracker/internal/schools/service"
	schoolsSvcGen "somotracker/internal/schools/store/gen"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// mockBrevoSender implements brevo.CodeSender for testing.
type mockBrevoSender struct {
	mock.Mock
}

func (m *mockBrevoSender) SendCode(ctx context.Context, email, code string) error {
	args := m.Called(ctx, email, code)
	return args.Error(0)
}

// mockResult implements sql.Result for testing MarkChallengeUsed.
type mockResult struct {
	Rows int64
}

func (m mockResult) LastInsertId() (int64, error) { return 0, nil }
func (m mockResult) RowsAffected() (int64, error) { return m.Rows, nil }

// mockStore implements store.StoreInterface for testing.
type mockStore struct {
	mock.Mock
}

func (m *mockStore) CreateLoginChallenge(ctx context.Context, challengeID uuid.UUID, emailNormalized string, codeMac []byte, expiresAt time.Time) (storegen.LoginChallenge, error) {
	args := m.Called(ctx, challengeID, emailNormalized, codeMac, expiresAt)
	return args.Get(0).(storegen.LoginChallenge), args.Error(1)
}

func (m *mockStore) CreateEmailOutbox(ctx context.Context, challengeID uuid.UUID, encryptedPayload []byte) (storegen.EmailOutbox, error) {
	args := m.Called(ctx, challengeID, encryptedPayload)
	return args.Get(0).(storegen.EmailOutbox), args.Error(1)
}

func (m *mockStore) ClaimNextPendingOutbox(ctx context.Context) (storegen.EmailOutbox, error) {
	args := m.Called(ctx)
	return args.Get(0).(storegen.EmailOutbox), args.Error(1)
}

func (m *mockStore) MarkOutboxSent(ctx context.Context, id uuid.UUID, providerMessageID string) error {
	args := m.Called(ctx, id, providerMessageID)
	return args.Error(0)
}

func (m *mockStore) MarkOutboxFailed(ctx context.Context, id uuid.UUID, nextAttemptAt time.Time, status string) error {
	args := m.Called(ctx, id, nextAttemptAt, status)
	return args.Error(0)
}

func (m *mockStore) GetLoginChallengeByID(ctx context.Context, id uuid.UUID) (storegen.LoginChallenge, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(storegen.LoginChallenge), args.Error(1)
}

func (m *mockStore) MarkChallengeUsed(ctx context.Context, id uuid.UUID) (sql.Result, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(sql.Result), args.Error(1)
}

func (m *mockStore) IncrementChallengeAttempt(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockStore) GetUserByNormalizedEmail(ctx context.Context, email string) (storegen.User, error) {
	args := m.Called(ctx, email)
	return args.Get(0).(storegen.User), args.Error(1)
}

func (m *mockStore) CreateOrganization(ctx context.Context, name string) (storegen.Organization, error) {
	args := m.Called(ctx, name)
	return args.Get(0).(storegen.Organization), args.Error(1)
}

func (m *mockStore) CreateUser(ctx context.Context, orgID uuid.UUID, email, normalizedEmail, name string) (storegen.User, error) {
	args := m.Called(ctx, orgID, email, normalizedEmail, name)
	return args.Get(0).(storegen.User), args.Error(1)
}

func (m *mockStore) CreateSchool(ctx context.Context, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (storegen.School, error) {
	args := m.Called(ctx, orgID, name, countryID, educationSystemID)
	return args.Get(0).(storegen.School), args.Error(1)
}

func (m *mockStore) CreateUserSchool(ctx context.Context, orgID, userID, schoolID uuid.UUID, role string) (storegen.UserSchool, error) {
	args := m.Called(ctx, orgID, userID, schoolID, role)
	return args.Get(0).(storegen.UserSchool), args.Error(1)
}

func (m *mockStore) UpdateOrganization(ctx context.Context, orgID uuid.UUID, name string) error {
	args := m.Called(ctx, orgID, name)
	return args.Error(0)
}

func (m *mockStore) UpdateUser(ctx context.Context, userID uuid.UUID, name string) error {
	args := m.Called(ctx, userID, name)
	return args.Error(0)
}

func (m *mockStore) UpdateSessionType(ctx context.Context, userID uuid.UUID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *mockStore) GetSessionByTokenHash(ctx context.Context, tokenHash []byte) (storegen.Session, error) {
	args := m.Called(ctx, tokenHash)
	return args.Get(0).(storegen.Session), args.Error(1)
}

func (m *mockStore) GetSchoolsByUser(ctx context.Context, userID uuid.UUID) ([]storegen.School, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]storegen.School), args.Error(1)
}

func (m *mockStore) CreateSession(ctx context.Context, tokenHash []byte, userID, orgID uuid.UUID, activeSchoolID uuid.NullUUID, sessionType string, expiresAt time.Time) (storegen.Session, error) {
	args := m.Called(ctx, tokenHash, userID, orgID, activeSchoolID, sessionType, expiresAt)
	return args.Get(0).(storegen.Session), args.Error(1)
}

func (m *mockStore) InvalidateChallengesByEmail(ctx context.Context, emailNormalized string) error {
	args := m.Called(ctx, emailNormalized)
	return args.Error(0)
}

func (m *mockStore) SeedSchoolConfig(ctx context.Context, schoolID uuid.UUID, educationSystemID uuid.UUID) error {
	args := m.Called(ctx, schoolID, educationSystemID)
	return args.Error(0)
}

func (m *mockStore) SeedSchoolConfigWithTx(ctx context.Context, tx *sql.Tx, schoolID uuid.UUID, educationSystemID uuid.UUID) error {
	args := m.Called(ctx, tx, schoolID, educationSystemID)
	return args.Error(0)
}

func (m *mockStore) UpdateSession(ctx context.Context, activeSchoolID uuid.NullUUID, sessionType string, expiresAt time.Time, userID uuid.UUID) error {
	args := m.Called(ctx, activeSchoolID, sessionType, expiresAt, userID)
	return args.Error(0)
}

func (m *mockStore) RevokeSession(ctx context.Context, tokenHash []byte, reason string) error {
	args := m.Called(ctx, tokenHash, reason)
	return args.Error(0)
}

func (m *mockStore) BeginTx(ctx context.Context) (*sql.Tx, error) {
	args := m.Called(ctx)
	if arg := args.Get(0); arg != nil {
		return arg.(*sql.Tx), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockStore) WithTx(tx *sql.Tx) store.StoreInterface {
	args := m.Called(tx)
	return args.Get(0).(store.StoreInterface)
}

func (m *mockStore) GetUserByID(ctx context.Context, id uuid.UUID) (storegen.User, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(storegen.User), args.Error(1)
}

func (m *mockStore) GetOrganizationByID(ctx context.Context, id uuid.UUID) (storegen.Organization, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(storegen.Organization), args.Error(1)
}

func (m *mockStore) GetSchoolByID(ctx context.Context, id uuid.UUID) (storegen.School, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(storegen.School), args.Error(1)
}

func (m *mockStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error) {
	args := m.Called(ctx, userID, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.UserSchool), args.Error(1)
}

func (m *mockStore) FindExpiredTempSessions(ctx context.Context) ([]store.AbandonedOrgInfo, error) {
	args := m.Called(ctx)
	return args.Get(0).([]store.AbandonedOrgInfo), args.Error(1)
}

func (m *mockStore) CleanupAbandonedOrg(ctx context.Context, orgID uuid.UUID) error {
	args := m.Called(ctx, orgID)
	return args.Error(0)
}

func (m *mockStore) UpdateUserEmail(ctx context.Context, userID uuid.UUID, email, normalizedEmail string) error {
	args := m.Called(ctx, userID, email, normalizedEmail)
	return args.Error(0)
}

func (m *mockStore) RevokeAllSessionsForUser(ctx context.Context, userID uuid.UUID, reason string) error {
	args := m.Called(ctx, userID, reason)
	return args.Error(0)
}

func (m *mockStore) CreateAccountRecoveryAuditLog(ctx context.Context, userID, adminID uuid.UUID, action, reason string) error {
	args := m.Called(ctx, userID, adminID, action, reason)
	return args.Error(0)
}

func (m *mockStore) CreateSchoolInvite(ctx context.Context, orgID, schoolID, invitedBy uuid.UUID, email, role, token string, expiresAt time.Time) (storegen.SchoolInvite, error) {
	args := m.Called(ctx, orgID, schoolID, invitedBy, email, role, token, expiresAt)
	return args.Get(0).(storegen.SchoolInvite), args.Error(1)
}

func (m *mockStore) GetSchoolInviteByToken(ctx context.Context, token string) (storegen.SchoolInvite, error) {
	args := m.Called(ctx, token)
	return args.Get(0).(storegen.SchoolInvite), args.Error(1)
}

func (m *mockStore) GetPendingSchoolInviteByEmail(ctx context.Context, email string) (storegen.SchoolInvite, error) {
	args := m.Called(ctx, email)
	return args.Get(0).(storegen.SchoolInvite), args.Error(1)
}

func (m *mockStore) GetSchoolInviteByID(ctx context.Context, id uuid.UUID) (storegen.SchoolInvite, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(storegen.SchoolInvite), args.Error(1)
}

func (m *mockStore) RescindSchoolInvite(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockStore) AcceptSchoolInvite(ctx context.Context, id uuid.UUID) (sql.Result, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(sql.Result), args.Error(1)
}

func (m *mockStore) ListSchoolInvites(ctx context.Context, schoolID uuid.UUID, status, search string, cursorCreatedAt time.Time, cursorID uuid.UUID, limit int32) ([]storegen.SchoolInvite, error) {
	args := m.Called(ctx, schoolID, status, search, cursorCreatedAt, cursorID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]storegen.SchoolInvite), args.Error(1)
}

func (m *mockStore) ExpireSchoolInvites(ctx context.Context) ([]uuid.UUID, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]uuid.UUID), args.Error(1)
}

func (m *mockStore) ResendSchoolInvite(ctx context.Context, inviteID uuid.UUID, token string, expiresAt time.Time) (storegen.SchoolInvite, error) {
	args := m.Called(ctx, inviteID, token, expiresAt)
	if args.Get(0) == nil {
		return storegen.SchoolInvite{}, args.Error(1)
	}
	return args.Get(0).(storegen.SchoolInvite), args.Error(1)
}

func (m *mockStore) ListUsers(ctx context.Context, params store.ListUsersParams) ([]storegen.User, string, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, "", args.Error(1)
	}
	return args.Get(0).([]storegen.User), args.Get(1).(string), args.Error(2)
}

// mockSchoolsSvc implements schoolsSvc.ServiceInterface for service tests.
type mockSchoolsSvc struct {
	mock.Mock
}

func (m *mockSchoolsSvc) CreateSchool(ctx context.Context, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (*schoolsSvcGen.School, error) {
	args := m.Called(ctx, orgID, name, countryID, educationSystemID)
	var err error
	if errVal := args.Get(1); errVal != nil {
		err = errVal.(error)
	}
	return args.Get(0).(*schoolsSvcGen.School), err
}

func (m *mockSchoolsSvc) CreateSchoolWithTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (*schoolsSvcGen.School, error) {
	args := m.Called(ctx, tx, orgID, name, countryID, educationSystemID)
	var err error
	if errVal := args.Get(1); errVal != nil {
		err = errVal.(error)
	}
	return args.Get(0).(*schoolsSvcGen.School), err
}

func (m *mockSchoolsSvc) SeedSchoolConfig(ctx context.Context, schoolID uuid.UUID, educationSystemID uuid.UUID) error {
	args := m.Called(ctx, schoolID, educationSystemID)
	return args.Error(0)
}

func (m *mockSchoolsSvc) SeedSchoolConfigWithTx(ctx context.Context, tx *sql.Tx, schoolID uuid.UUID, educationSystemID uuid.UUID) error {
	args := m.Called(ctx, tx, schoolID, educationSystemID)
	return args.Error(0)
}

// Ensure mockSchoolsSvc satisfies schoolsSvc.ServiceInterface.
var _ schoolsSvc.ServiceInterface = (*mockSchoolsSvc)(nil)

// mockLimiter implements ratelimit.Limiter for service tests.
type mockLimiter struct {
	allowFunc func(ctx context.Context, key string, limit int, window time.Duration) (ratelimit.Decision, error)
}

func (m *mockLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (ratelimit.Decision, error) {
	if m.allowFunc != nil {
		return m.allowFunc(ctx, key, limit, window)
	}
	return ratelimit.Decision{Allowed: true, Remaining: 10, Limit: 10}, nil
}

// mockKeyBuilder implements ratelimit.KeyBuilder for service tests.
type mockKeyBuilder struct {
	emailKeyFunc func(string) string
	ipKeyFunc    func(string) string
}

func (m *mockKeyBuilder) EmailKey(email string) string {
	if m.emailKeyFunc != nil {
		return m.emailKeyFunc(email)
	}
	return "rl:otp_verify:email:test"
}
func (m *mockKeyBuilder) IPKey(ip string) string {
	if m.ipKeyFunc != nil {
		return m.ipKeyFunc(ip)
	}
	return "rl:otp_verify:ip:test"
}
func (m *mockKeyBuilder) OTPVerifyEmailKey(normalizedEmail string) string {
	if m.emailKeyFunc != nil {
		return m.emailKeyFunc(normalizedEmail)
	}
	return "rl:otp_verify:email:test"
}
func (m *mockKeyBuilder) OTPVerifyIPKey(normalizedIP string) string {
	if m.ipKeyFunc != nil {
		return m.ipKeyFunc(normalizedIP)
	}
	return "rl:otp_verify:ip:test"
}
func (m *mockKeyBuilder) UserKey(userID string) string { return "rl:otp_verify:user:test" }
func (m *mockKeyBuilder) ChallengeKey(challengeID string) string {
	return "rl:otp_verify:challenge:" + challengeID
}
func (m *mockKeyBuilder) GlobalKey() string              { return "rl:otp_verify:global:test" }
func (m *mockKeyBuilder) DomainKey(domain string) string { return "rl:otp_verify:domain:" + domain }
func (m *mockKeyBuilder) TierPrefix(tier string) string  { return "rl:" + tier }
func (m *mockKeyBuilder) EmailLogID(email string) string { return "rl:otp_verify:email:log:test" }

func newTestService(s store.StoreInterface, cs *mockBrevoSender, cfg *config.Config, rl ratelimit.Limiter, kb ratelimit.KeyBuilder, schoolsSvc schoolsSvc.ServiceInterface) *Service {
	return &Service{store: s, codeSender: cs, rateLimiter: rl, keyBuilder: kb, cfg: cfg, log: logger.Default(), schoolsSvc: schoolsSvc}
}

func testConfig() *config.Config {
	return &config.Config{
		EmailHMACKey:                     "test-hmac-key-32-bytes-long!!",
		RateLimitOTPVerifyEmailPerDay:    20,
		RateLimitOTPVerifyIPPerMin:       50,
		OTPVerifyMaxAttemptsPerChallenge: 5,
	}
}

func anyUUID() interface{} {
	return mock.MatchedBy(func(id uuid.UUID) bool { return id != uuid.Nil })
}

func anyCodeMac() interface{} {
	return mock.MatchedBy(func(b []byte) bool { return len(b) == 32 })
}

func anyTime() interface{} {
	return mock.MatchedBy(func(t time.Time) bool { return !t.IsZero() })
}

func TestRequestOTP_Success(t *testing.T) {
	ctx := context.Background()
	email := "user@example.com"
	challengeID := uuid.New()

	store := &mockStore{}
	store.On("InvalidateChallengesByEmail", ctx, email).
		Return(nil).
		Once()
	store.On("BeginTx", ctx).
		Return(nil, nil).
		Once()
	store.On("WithTx", mock.Anything).
		Return(store).
		Once()
	store.On("CreateLoginChallenge", ctx, anyUUID(), email, anyCodeMac(), anyTime()).
		Return(storegen.LoginChallenge{ID: challengeID, EmailNormalized: email}, nil).
		Once()
	var capturedPayload []byte
	store.On("CreateEmailOutbox", ctx, challengeID, mock.Anything).
		Return(storegen.EmailOutbox{}, nil).
		Once().
		Run(func(args mock.Arguments) {
			capturedPayload = args.Get(2).([]byte)
		})

	sender := &mockBrevoSender{}

	svc := newTestService(store, sender, testConfig(), nil, nil, &mockSchoolsSvc{})

	resp, err := svc.RequestOTP(ctx, RequestOTPRequest{Email: email})

	require.NoError(t, err)
	assert.True(t, resp.OK)
	assert.Equal(t, challengeID.String(), resp.ChallengeID)

	// The outbox payload must be encrypted (non-empty, larger than the raw 6-digit code).
	require.NotEmpty(t, capturedPayload)
	assert.Greater(t, len(capturedPayload), 16, "outbox payload must be encrypted, not plaintext")

	// RequestOTP no longer sends Brevo directly; the outbox worker handles delivery.
	sender.AssertExpectations(t)
	store.AssertExpectations(t)
}

func TestRequestOTP_InvalidEmail(t *testing.T) {
	ctx := context.Background()

	store := &mockStore{}
	sender := &mockBrevoSender{}
	svc := newTestService(store, sender, testConfig(), nil, nil, &mockSchoolsSvc{})

	_, err := svc.RequestOTP(ctx, RequestOTPRequest{Email: "not-an-email"})

	require.Error(t, err)
	assert.Equal(t, apperr.INVALID_EMAIL, err.(*apperr.Error).Code)

	store.AssertExpectations(t)
	sender.AssertExpectations(t)
}

func TestRequestOTP_StoreError(t *testing.T) {
	ctx := context.Background()
	email := "user@example.com"

	store := &mockStore{}
	store.On("InvalidateChallengesByEmail", ctx, email).
		Return(nil).
		Once()
	store.On("BeginTx", ctx).
		Return(nil, nil).
		Once()
	store.On("WithTx", mock.Anything).
		Return(store).
		Once()
	store.On("CreateLoginChallenge", ctx, anyUUID(), email, anyCodeMac(), anyTime()).
		Return(storegen.LoginChallenge{}, errors.New("db down")).
		Once()

	sender := &mockBrevoSender{}
	svc := newTestService(store, sender, testConfig(), nil, nil, &mockSchoolsSvc{})

	_, err := svc.RequestOTP(ctx, RequestOTPRequest{Email: email})

	require.Error(t, err)
	assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)

	store.AssertExpectations(t)
	sender.AssertExpectations(t)
}

func TestVerifyOTP_Success(t *testing.T) {
	ctx := context.Background()
	challengeID := uuid.New()
	userID := uuid.New()
	orgID := uuid.New()
	code := "123456"

	cfg := testConfig()
	codeMac := computeHMAC(cfg.EmailHMACKey, challengeID, code)

	challenge := storegen.LoginChallenge{
		ID:              challengeID,
		EmailNormalized: "user@example.com",
		CodeMac:         codeMac,
		ExpiresAt:       time.Now().Add(10 * time.Minute),
		AttemptCount:    0,
		MaxAttempts:     5,
		UsedAt:          sql.NullTime{},
	}

	user := storegen.User{
		ID:              userID,
		OrganizationID:  orgID,
		Email:           "user@example.com",
		NormalizedEmail: "user@example.com",
		Status:          "ACTIVE",
	}

	schools := []storegen.School{{ID: uuid.New(), Name: "Test School"}}

	store := &mockStore{}
	store.On("GetLoginChallengeByID", ctx, challengeID).Return(challenge, nil).Once()
	store.On("MarkChallengeUsed", ctx, challengeID).Return(mockResult{Rows: 1}, nil).Once()
	store.On("IncrementChallengeAttempt", ctx, mock.MatchedBy(func(id uuid.UUID) bool { return true })).Return(nil).Maybe()
	store.On("GetUserByNormalizedEmail", ctx, "user@example.com").Return(user, nil).Once()
	store.On("GetSchoolsByUser", ctx, userID).Return(schools, nil).Once()
	store.On("CreateSession", ctx, mock.Anything, userID, orgID, mock.Anything, mock.Anything, mock.Anything).
		Return(storegen.Session{}, nil).Once()

	svc := newTestService(store, &mockBrevoSender{}, cfg, nil, nil, &mockSchoolsSvc{})

	resp, err := svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: code})

	require.NoError(t, err)
	assert.True(t, resp.OK)
	assert.NotEmpty(t, resp.SessionToken)

	store.AssertExpectations(t)
}

func TestVerifyOTP_InvalidCode(t *testing.T) {
	ctx := context.Background()
	challengeID := uuid.New()
	code := "123456"
	wrongCode := "000000"

	cfg := testConfig()
	codeMac := computeHMAC(cfg.EmailHMACKey, challengeID, code)

	challenge := storegen.LoginChallenge{
		ID:              challengeID,
		EmailNormalized: "user@example.com",
		CodeMac:         codeMac,
		ExpiresAt:       time.Now().Add(10 * time.Minute),
		AttemptCount:    0,
		MaxAttempts:     5,
		UsedAt:          sql.NullTime{},
	}

	store := &mockStore{}
	store.On("GetLoginChallengeByID", ctx, challengeID).Return(challenge, nil).Once()
	store.On("IncrementChallengeAttempt", ctx, mock.MatchedBy(func(id uuid.UUID) bool { return true })).Return(nil).Once()

	svc := newTestService(store, &mockBrevoSender{}, cfg, nil, nil, &mockSchoolsSvc{})

	_, err := svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: wrongCode})

	require.Error(t, err)
	assert.Equal(t, apperr.INVALID_TOKEN, err.(*apperr.Error).Code)
	assert.Equal(t, "invalid code", err.(*apperr.Error).Message)

	store.AssertExpectations(t)
}

func TestVerifyOTP_ExpiredChallenge(t *testing.T) {
	ctx := context.Background()
	challengeID := uuid.New()
	code := "123456"

	cfg := testConfig()
	codeMac := computeHMAC(cfg.EmailHMACKey, challengeID, code)

	challenge := storegen.LoginChallenge{
		ID:              challengeID,
		EmailNormalized: "user@example.com",
		CodeMac:         codeMac,
		ExpiresAt:       time.Now().Add(-1 * time.Minute), // expired
		AttemptCount:    0,
		MaxAttempts:     5,
		UsedAt:          sql.NullTime{},
	}

	store := &mockStore{}
	store.On("GetLoginChallengeByID", ctx, challengeID).Return(challenge, nil).Once()

	svc := newTestService(store, &mockBrevoSender{}, cfg, nil, nil, &mockSchoolsSvc{})

	_, err := svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: code})

	require.Error(t, err)
	assert.Equal(t, apperr.INVALID_TOKEN, err.(*apperr.Error).Code)
	assert.Equal(t, "challenge expired", err.(*apperr.Error).Message)

	store.AssertExpectations(t)
}

func TestVerifyOTP_MaxAttemptsExceeded(t *testing.T) {
	ctx := context.Background()
	challengeID := uuid.New()
	code := "123456"

	cfg := testConfig()
	codeMac := computeHMAC(cfg.EmailHMACKey, challengeID, code)

	challenge := storegen.LoginChallenge{
		ID:              challengeID,
		EmailNormalized: "user@example.com",
		CodeMac:         codeMac,
		ExpiresAt:       time.Now().Add(10 * time.Minute),
		AttemptCount:    5,
		MaxAttempts:     5,
		UsedAt:          sql.NullTime{},
	}

	store := &mockStore{}
	store.On("GetLoginChallengeByID", ctx, challengeID).Return(challenge, nil).Once()

	svc := newTestService(store, &mockBrevoSender{}, cfg, nil, nil, &mockSchoolsSvc{})

	_, err := svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: code})

	require.Error(t, err)
	assert.Equal(t, apperr.INVALID_TOKEN, err.(*apperr.Error).Code)
	assert.Equal(t, "max attempts exceeded", err.(*apperr.Error).Message)

	store.AssertExpectations(t)
}

func TestVerifyOTP_AlreadyUsed(t *testing.T) {
	ctx := context.Background()
	challengeID := uuid.New()
	code := "123456"

	cfg := testConfig()
	codeMac := computeHMAC(cfg.EmailHMACKey, challengeID, code)

	challenge := storegen.LoginChallenge{
		ID:              challengeID,
		EmailNormalized: "user@example.com",
		CodeMac:         codeMac,
		ExpiresAt:       time.Now().Add(10 * time.Minute),
		AttemptCount:    0,
		MaxAttempts:     5,
		UsedAt:          sql.NullTime{Valid: true, Time: time.Now()},
	}

	store := &mockStore{}
	store.On("GetLoginChallengeByID", ctx, challengeID).Return(challenge, nil).Once()

	svc := newTestService(store, &mockBrevoSender{}, cfg, nil, nil, &mockSchoolsSvc{})

	_, err := svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: code})

	require.Error(t, err)
	assert.Equal(t, apperr.INVALID_TOKEN, err.(*apperr.Error).Code)
	assert.Equal(t, "challenge already used", err.(*apperr.Error).Message)

	store.AssertExpectations(t)
}

func TestVerifyOTP_InvalidatedChallenge(t *testing.T) {
	ctx := context.Background()
	challengeID := uuid.New()
	code := "123456"

	cfg := testConfig()
	codeMac := computeHMAC(cfg.EmailHMACKey, challengeID, code)

	now := time.Now()
	challenge := storegen.LoginChallenge{
		ID:              challengeID,
		EmailNormalized: "user@example.com",
		CodeMac:         codeMac,
		ExpiresAt:       now.Add(10 * time.Minute),
		AttemptCount:    0,
		MaxAttempts:     5,
		UsedAt:          sql.NullTime{},
		InvalidatedAt:   sql.NullTime{Valid: true, Time: now}, // superseded by resend
	}

	store := &mockStore{}
	store.On("GetLoginChallengeByID", ctx, challengeID).Return(challenge, nil).Once()

	svc := newTestService(store, &mockBrevoSender{}, cfg, nil, nil, &mockSchoolsSvc{})

	_, err := svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: code})

	require.Error(t, err)
	assert.Equal(t, apperr.INVALID_TOKEN, err.(*apperr.Error).Code)
	assert.Equal(t, "challenge invalidated", err.(*apperr.Error).Message)

	store.AssertExpectations(t)
}

func TestVerifyOTP_ConcurrentClaimSafety(t *testing.T) {
	ctx := context.Background()
	challengeID := uuid.New()
	code := "123456"

	cfg := testConfig()
	codeMac := computeHMAC(cfg.EmailHMACKey, challengeID, code)

	challenge := storegen.LoginChallenge{
		ID:              challengeID,
		EmailNormalized: "user@example.com",
		CodeMac:         codeMac,
		ExpiresAt:       time.Now().Add(10 * time.Minute),
		AttemptCount:    0,
		MaxAttempts:     5,
		UsedAt:          sql.NullTime{},
	}

	store := &mockStore{}
	store.On("GetLoginChallengeByID", ctx, challengeID).Return(challenge, nil).Once()
	// MarkChallengeUsed returns sql.Result with RowsAffected == 0,
	// simulating a concurrent request that already claimed the challenge.
	zeroResult := mockResult{Rows: 0}
	store.On("MarkChallengeUsed", ctx, challengeID).Return(zeroResult, nil).Once()

	svc := newTestService(store, &mockBrevoSender{}, cfg, nil, nil, &mockSchoolsSvc{})

	_, err := svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: code})

	require.Error(t, err)
	assert.Equal(t, apperr.INVALID_TOKEN, err.(*apperr.Error).Code)
	assert.Equal(t, "challenge already claimed", err.(*apperr.Error).Message)

	store.AssertExpectations(t)
}

func TestVerifyOTP_EmailRateLimitExceeded(t *testing.T) {
	ctx := context.Background()
	challengeID := uuid.New()
	code := "123456"

	cfg := testConfig()
	codeMac := computeHMAC(cfg.EmailHMACKey, challengeID, code)

	challenge := storegen.LoginChallenge{
		ID:              challengeID,
		EmailNormalized: "user@example.com",
		CodeMac:         codeMac,
		ExpiresAt:       time.Now().Add(10 * time.Minute),
		AttemptCount:    0,
		MaxAttempts:     5,
		UsedAt:          sql.NullTime{},
	}

	rateLimitDenied := ratelimit.Decision{Allowed: false, Remaining: 0, Limit: 20, RetryAfter: time.Hour}
	rl := &mockLimiter{
		allowFunc: func(ctx context.Context, key string, limit int, window time.Duration) (ratelimit.Decision, error) {
			return rateLimitDenied, nil
		},
	}
	kb := &mockKeyBuilder{
		emailKeyFunc: func(email string) string { return "rl:otp_verify:email:user@example.com" },
	}

	store := &mockStore{}
	store.On("GetLoginChallengeByID", ctx, challengeID).Return(challenge, nil).Once()

	svc := newTestService(store, &mockBrevoSender{}, cfg, rl, kb, &mockSchoolsSvc{})

	_, err := svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: code, ClientIP: "1.2.3.4"})

	require.Error(t, err)
	assert.Equal(t, apperr.RATE_LIMITED, err.(*apperr.Error).Code)
	assert.Equal(t, "too many verification attempts for this email", err.(*apperr.Error).Message)

	store.AssertExpectations(t)
}

func TestVerifyOTP_IPRateLimitExceeded(t *testing.T) {
	ctx := context.Background()
	challengeID := uuid.New()
	code := "123456"

	cfg := testConfig()
	codeMac := computeHMAC(cfg.EmailHMACKey, challengeID, code)

	challenge := storegen.LoginChallenge{
		ID:              challengeID,
		EmailNormalized: "user@example.com",
		CodeMac:         codeMac,
		ExpiresAt:       time.Now().Add(10 * time.Minute),
		AttemptCount:    0,
		MaxAttempts:     5,
		UsedAt:          sql.NullTime{},
	}

	rateLimitDenied := ratelimit.Decision{Allowed: false, Remaining: 0, Limit: 50, RetryAfter: time.Minute}
	rl := &mockLimiter{
		allowFunc: func(ctx context.Context, key string, limit int, window time.Duration) (ratelimit.Decision, error) {
			if strings.Contains(key, "email") {
				return ratelimit.Decision{Allowed: true, Remaining: 10, Limit: 20}, nil
			}
			return rateLimitDenied, nil
		},
	}
	kb := &mockKeyBuilder{
		emailKeyFunc: func(email string) string { return "rl:otp_verify:email:user@example.com" },
		ipKeyFunc:    func(ip string) string { return "rl:otp_verify:ip:1.2.3.4" },
	}

	store := &mockStore{}
	store.On("GetLoginChallengeByID", ctx, challengeID).Return(challenge, nil).Once()

	svc := newTestService(store, &mockBrevoSender{}, cfg, rl, kb, &mockSchoolsSvc{})

	_, err := svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: code, ClientIP: "1.2.3.4"})

	require.Error(t, err)
	assert.Equal(t, apperr.RATE_LIMITED, err.(*apperr.Error).Code)
	assert.Equal(t, "too many verification attempts from this IP", err.(*apperr.Error).Message)

	store.AssertExpectations(t)
}

func TestVerifyOTP_NoUserFound_CreatesAccount(t *testing.T) {
	ctx := context.Background()
	challengeID := uuid.New()
	code := "123456"

	cfg := testConfig()
	codeMac := computeHMAC(cfg.EmailHMACKey, challengeID, code)

	challenge := storegen.LoginChallenge{
		ID:              challengeID,
		EmailNormalized: "newuser@example.com",
		CodeMac:         codeMac,
		ExpiresAt:       time.Now().Add(10 * time.Minute),
		AttemptCount:    0,
		MaxAttempts:     5,
		UsedAt:          sql.NullTime{},
	}

	newOrgID := uuid.New()
	newUserID := uuid.New()

	org := storegen.Organization{
		ID:     newOrgID,
		Name:   fmt.Sprintf("org-%s", challengeID.String()[:8]),
		Status: "ACTIVE",
	}
	user := storegen.User{
		ID:              newUserID,
		OrganizationID:  newOrgID,
		Email:           "newuser@example.com",
		NormalizedEmail: "newuser@example.com",
		Name:            sql.NullString{},
		Status:          "ACTIVE",
	}

	store := &mockStore{}
	store.On("GetLoginChallengeByID", ctx, challengeID).Return(challenge, nil).Once()
	store.On("MarkChallengeUsed", ctx, challengeID).Return(mockResult{Rows: 1}, nil).Once()
	store.On("IncrementChallengeAttempt", ctx, mock.MatchedBy(func(id uuid.UUID) bool { return true })).Return(nil).Maybe()
	store.On("GetUserByNormalizedEmail", ctx, "newuser@example.com").
		Return(storegen.User{}, errNoRows).Once()
	store.On("GetPendingSchoolInviteByEmail", ctx, "newuser@example.com").
		Return(storegen.SchoolInvite{}, errNoRows).Once()
	store.On("CreateOrganization", ctx, fmt.Sprintf("org-%s", challengeID.String()[:8])).
		Return(org, nil).Once()
	store.On("CreateUser", ctx, newOrgID, "newuser@example.com", "newuser@example.com", "").
		Return(user, nil).Once()
	store.On("GetSchoolsByUser", ctx, newUserID).Return([]storegen.School{}, nil).Once()
	store.On("CreateSession", ctx, mock.Anything, newUserID, newOrgID, mock.Anything, mock.Anything, mock.Anything).
		Return(storegen.Session{}, nil).Once()

	sender := &mockBrevoSender{}
	svc := newTestService(store, sender, cfg, nil, nil, &mockSchoolsSvc{})

	resp, err := svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: code})

	require.NoError(t, err)
	assert.True(t, resp.OK)
	assert.NotEmpty(t, resp.SessionToken)
	assert.True(t, resp.NeedsOnboarding)

	store.AssertExpectations(t)
	sender.AssertExpectations(t)
}

func TestVerifyOTP_StoreError(t *testing.T) {
	ctx := context.Background()
	challengeID := uuid.New()
	code := "123456"

	store := &mockStore{}
	store.On("GetLoginChallengeByID", ctx, challengeID).
		Return(storegen.LoginChallenge{}, errors.New("db down")).Once()

	mockSchoolsSvcVal := &mockSchoolsSvc{}
	svc := newTestService(store, &mockBrevoSender{}, testConfig(), nil, nil, mockSchoolsSvcVal)

	_, err := svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: code})

	require.Error(t, err)
	assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)

	store.AssertExpectations(t)
}

func TestVerifyOTP_CreatesNewUser(t *testing.T) {
	ctx := context.Background()
	challengeID := uuid.New()
	code := "123456"

	cfg := testConfig()
	codeMac := computeHMAC(cfg.EmailHMACKey, challengeID, code)

	challenge := storegen.LoginChallenge{
		ID:              challengeID,
		EmailNormalized: "newuser@example.com",
		CodeMac:         codeMac,
		ExpiresAt:       time.Now().Add(10 * time.Minute),
		AttemptCount:    0,
		MaxAttempts:     5,
		UsedAt:          sql.NullTime{},
	}

	newOrgID := uuid.New()
	newUserID := uuid.New()

	org := storegen.Organization{
		ID:     newOrgID,
		Name:   "newuser",
		Status: "ACTIVE",
	}
	user := storegen.User{
		ID:              newUserID,
		OrganizationID:  newOrgID,
		Email:           "newuser@example.com",
		NormalizedEmail: "newuser@example.com",
		Name:            sql.NullString{},
		Status:          "ACTIVE",
	}

	store := &mockStore{}
	store.On("GetLoginChallengeByID", ctx, challengeID).Return(challenge, nil).Once()
	store.On("MarkChallengeUsed", ctx, challengeID).Return(mockResult{Rows: 1}, nil).Once()
	store.On("IncrementChallengeAttempt", ctx, mock.MatchedBy(func(id uuid.UUID) bool { return true })).Return(nil).Maybe()
	store.On("GetUserByNormalizedEmail", ctx, "newuser@example.com").
		Return(storegen.User{}, errNoRows).Once()
	store.On("GetPendingSchoolInviteByEmail", ctx, "newuser@example.com").
		Return(storegen.SchoolInvite{}, errNoRows).Once()
	store.On("CreateOrganization", ctx, mock.Anything).
		Return(org, nil).Once()
	store.On("CreateUser", ctx, newOrgID, "newuser@example.com", "newuser@example.com", "").
		Return(user, nil).Once()
	store.On("GetSchoolsByUser", ctx, newUserID).Return([]storegen.School{}, nil).Once()
	store.On("CreateSession", ctx, mock.Anything, newUserID, newOrgID, mock.Anything, mock.Anything, mock.Anything).
		Return(storegen.Session{}, nil).Once()

	sender := &mockBrevoSender{}
	svc := newTestService(store, sender, cfg, nil, nil, &mockSchoolsSvc{})

	resp, err := svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: code})

	require.NoError(t, err)
	assert.True(t, resp.OK)
	assert.NotEmpty(t, resp.SessionToken)

	store.AssertExpectations(t)
	sender.AssertExpectations(t)
}

func TestOnboard_Success(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	orgID := uuid.New()
	countryID := uuid.New()
	eduSystemID := uuid.New()
	schoolID := uuid.New()
	oldTokenHash := []byte("old-token-hash")

	store := &mockStore{}
	store.On("BeginTx", ctx).Return(nil, nil).Once()
	store.On("WithTx", mock.Anything).Return(store).Once()
	store.On("UpdateOrganization", ctx, orgID, "My Org").Return(nil).Once()
	store.On("UpdateUser", ctx, userID, "John Doe").Return(nil).Once()
	store.On("CreateUserSchool", ctx, orgID, userID, schoolID, "owner").Return(storegen.UserSchool{}, nil).Once()
	store.On("RevokeSession", ctx, oldTokenHash, "onboarded").Return(nil).Once()
	store.On("CreateSession", ctx, mock.Anything, userID, orgID, uuid.NullUUID{UUID: schoolID, Valid: true}, "full", mock.Anything).Return(storegen.Session{}, nil).Once()
	mockSchoolsSvcVal := &mockSchoolsSvc{}
	mockSchoolsSvcVal.On("CreateSchoolWithTx", ctx, mock.MatchedBy(func(*sql.Tx) bool { return true }), orgID, "My School", uuid.NullUUID{UUID: countryID, Valid: true}, uuid.NullUUID{UUID: eduSystemID, Valid: true}).Return(&schoolsSvcGen.School{ID: schoolID}, nil).Once()

	svc := newTestService(store, &mockBrevoSender{}, testConfig(), nil, nil, mockSchoolsSvcVal)

	countryNullUUID := uuid.NullUUID{UUID: countryID, Valid: true}
	eduSystemNullUUID := uuid.NullUUID{UUID: eduSystemID, Valid: true}

	_, err := svc.Onboard(ctx, userID, orgID, oldTokenHash, "My Org", "My School", "John Doe", countryNullUUID, eduSystemNullUUID)

	require.NoError(t, err)
	store.AssertExpectations(t)
	mockSchoolsSvcVal.AssertExpectations(t)
}

func TestOnboard_WithCountryAndEducationSystem(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	orgID := uuid.New()
	countryID := uuid.New()
	eduSystemID := uuid.New()
	schoolID := uuid.New()
	oldTokenHash := []byte("old-token-hash")

	store := &mockStore{}
	store.On("BeginTx", ctx).Return(nil, nil).Once()
	store.On("WithTx", mock.Anything).Return(store).Once()
	store.On("UpdateOrganization", ctx, orgID, "My Org").Return(nil).Once()
	store.On("UpdateUser", ctx, userID, "John Doe").Return(nil).Once()
	store.On("CreateUserSchool", ctx, orgID, userID, schoolID, "owner").Return(storegen.UserSchool{}, nil).Once()
	store.On("RevokeSession", ctx, oldTokenHash, "onboarded").Return(nil).Once()
	store.On("CreateSession", ctx, mock.Anything, userID, orgID, uuid.NullUUID{UUID: schoolID, Valid: true}, "full", mock.Anything).Return(storegen.Session{}, nil).Once()
	mockSchoolsSvcVal := &mockSchoolsSvc{}
	mockSchoolsSvcVal.On("CreateSchoolWithTx", ctx, mock.Anything, orgID, "My School", uuid.NullUUID{UUID: countryID, Valid: true}, uuid.NullUUID{UUID: eduSystemID, Valid: true}).Return(&schoolsSvcGen.School{ID: schoolID}, nil).Once()

	svc := newTestService(store, &mockBrevoSender{}, testConfig(), nil, nil, mockSchoolsSvcVal)

	countryNullUUID := uuid.NullUUID{UUID: countryID, Valid: true}
	eduSystemNullUUID := uuid.NullUUID{UUID: eduSystemID, Valid: true}

	_, err := svc.Onboard(ctx, userID, orgID, oldTokenHash, "My Org", "My School", "John Doe", countryNullUUID, eduSystemNullUUID)

	require.NoError(t, err)
	store.AssertExpectations(t)
	mockSchoolsSvcVal.AssertExpectations(t)
}

func TestOnboard_StoreError(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	orgID := uuid.New()
	oldTokenHash := []byte("old-token-hash")

	store := &mockStore{}
	store.On("BeginTx", ctx).Return(nil, nil).Once()
	store.On("WithTx", mock.Anything).Return(store).Once()
	store.On("UpdateOrganization", ctx, orgID, "My Org").Return(errors.New("db down")).Once()

	mockSchoolsSvcVal := &mockSchoolsSvc{}
	svc := newTestService(store, &mockBrevoSender{}, testConfig(), nil, nil, mockSchoolsSvcVal)

	_, err := svc.Onboard(ctx, userID, orgID, oldTokenHash, "My Org", "My School", "John Doe", uuid.NullUUID{}, uuid.NullUUID{})

	require.Error(t, err)
	assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)

	store.AssertExpectations(t)
}


