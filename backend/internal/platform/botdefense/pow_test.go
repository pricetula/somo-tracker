package botdefense

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockRedisClient implements the Redis methods used by PoWProvider.
type mockRedisClient struct {
	store    map[string]string
	ttls     map[string]time.Duration
	setErr   error
	getErr   error
	setNXErr error
	delErr   error
}

func newMockRedisClient() *mockRedisClient {
	return &mockRedisClient{
		store: make(map[string]string),
		ttls:  make(map[string]time.Duration),
	}
}

func (m *mockRedisClient) SetString(ctx context.Context, key, value string, ttl time.Duration) error {
	if m.setErr != nil {
		return m.setErr
	}
	m.store[key] = value
	m.ttls[key] = ttl
	return nil
}

func (m *mockRedisClient) GetString(ctx context.Context, key string) (string, error) {
	if m.getErr != nil {
		return "", m.getErr
	}
	val, ok := m.store[key]
	if !ok {
		return "", errors.New("redis: nil")
	}
	return val, nil
}

func (m *mockRedisClient) SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	if m.setNXErr != nil {
		return false, m.setNXErr
	}
	if _, exists := m.store[key]; exists {
		return false, nil
	}
	m.store[key] = value.(string)
	m.ttls[key] = ttl
	return true, nil
}

func (m *mockRedisClient) Del(ctx context.Context, keys ...string) (int64, error) {
	if m.delErr != nil {
		return 0, m.delErr
	}
	var count int64
	for _, key := range keys {
		if _, ok := m.store[key]; ok {
			delete(m.store, key)
			delete(m.ttls, key)
			count++
		}
	}
	return count, nil
}

func (m *mockRedisClient) Get(ctx context.Context, key string) (int64, error) {
	if m.getErr != nil {
		return 0, m.getErr
	}
	val, ok := m.store[key]
	if !ok {
		return 0, nil
	}
	var n int64
	_, _ = fmt.Sscanf(val, "%d", &n)
	return n, nil
}

func TestPoWProvider_NilRedis_DoesNotPanic(t *testing.T) {
	// PoWProvider with nil redis should return errors, not panic
	p := &PoWProvider{
		redis:        nil,
		secret:       []byte("test-secret"),
		baseDiff:     4,
		challengeTTL: 120 * time.Second,
	}

	// IssueChallenge should return error, not panic
	_, err := p.IssueChallenge(context.Background(), ChallengeRequest{
		Action:    "otp_request",
		RiskScore: 0,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "redis client not available")

	// VerifyChallenge should return error, not panic
	result, err := p.VerifyChallenge(context.Background(), VerifyRequest{
		ChallengeID:  uuid.New().String(),
		Type:         "pow",
		Solution:     PowSolution{Nonce: "test"},
		Action:       "otp_request",
		EmailHash:    "test-email-hash",
		ClientSubnet: "10.0.0.1",
	})
	require.NoError(t, err)
	assert.False(t, result.Valid)
	assert.Contains(t, result.Error, "redis client not available")
}

func TestPoWProvider_IssueAndVerifyChallenge(t *testing.T) {
	var redis ChallengeStore = newMockRedisClient()
	p := &PoWProvider{
		redis:        redis,
		secret:       []byte("test-secret-32-bytes-long!!"),
		baseDiff:     4,
		challengeTTL: 120 * time.Second,
	}

	// Issue a challenge
	resp, err := p.IssueChallenge(context.Background(), ChallengeRequest{
		Action:       "otp_request",
		EmailHash:    "test-email-hash",
		ClientSubnet: "10.0.0.1",
		RiskScore:    0,
	})
	require.NoError(t, err)
	assert.NotEmpty(t, resp.ChallengeID)
	assert.Equal(t, "pow", resp.Type)
	assert.GreaterOrEqual(t, resp.Difficulty, 4)
	assert.NotEmpty(t, resp.Seed)
	assert.NotZero(t, resp.ExpiresAt)

	// Verify the challenge - we need to find a nonce that satisfies the difficulty
	// For testing with difficulty 4, we can brute force a simple nonce
	nonce := findNonce(resp.Seed, resp.Difficulty)

	result, err := p.VerifyChallenge(context.Background(), VerifyRequest{
		ChallengeID:  resp.ChallengeID,
		Type:         "pow",
		Solution:     PowSolution{Nonce: nonce},
		Action:       "otp_request",
		EmailHash:    "test-email-hash",
		ClientSubnet: "10.0.0.1",
	})
	require.NoError(t, err)
	assert.True(t, result.Valid)
	assert.Empty(t, result.Error)
}

func TestPoWProvider_Verify_ChallengeNotFound(t *testing.T) {
	var redis ChallengeStore = newMockRedisClient()
	p := &PoWProvider{
		redis:        redis,
		secret:       []byte("test-secret-32-bytes-long!!"),
		baseDiff:     4,
		challengeTTL: 120 * time.Second,
	}

	result, err := p.VerifyChallenge(context.Background(), VerifyRequest{
		ChallengeID:  "nonexistent-challenge",
		Type:         "pow",
		Solution:     PowSolution{Nonce: "test"},
		Action:       "otp_request",
		EmailHash:    "test-email-hash",
		ClientSubnet: "10.0.0.1",
	})
	require.NoError(t, err)
	assert.False(t, result.Valid)
	assert.Contains(t, result.Error, "challenge not found or expired")
}

func TestPoWProvider_Verify_NonceAlreadyUsed(t *testing.T) {
	var redis ChallengeStore = newMockRedisClient()
	p := &PoWProvider{
		redis:        redis,
		secret:       []byte("test-secret-32-bytes-long!!"),
		baseDiff:     1, // low difficulty for fast test
		challengeTTL: 120 * time.Second,
	}

	// Issue a challenge
	resp, err := p.IssueChallenge(context.Background(), ChallengeRequest{
		Action:       "otp_request",
		EmailHash:    "test-email-hash",
		ClientSubnet: "10.0.0.1",
		RiskScore:    0,
	})
	require.NoError(t, err)

	// Find a valid nonce
	nonce := findNonce(resp.Seed, resp.Difficulty)

	// First verification should succeed
	result, err := p.VerifyChallenge(context.Background(), VerifyRequest{
		ChallengeID:  resp.ChallengeID,
		Type:         "pow",
		Solution:     PowSolution{Nonce: nonce},
		Action:       "otp_request",
		EmailHash:    "test-email-hash",
		ClientSubnet: "10.0.0.1",
	})
	require.NoError(t, err)
	assert.True(t, result.Valid)

	// Second verification with same nonce should fail (challenge consumed/deleted)
	result, err = p.VerifyChallenge(context.Background(), VerifyRequest{
		ChallengeID:  resp.ChallengeID,
		Type:         "pow",
		Solution:     PowSolution{Nonce: nonce},
		Action:       "otp_request",
		EmailHash:    "test-email-hash",
		ClientSubnet: "10.0.0.1",
	})
	require.NoError(t, err)
	assert.False(t, result.Valid)
	assert.Contains(t, result.Error, "challenge not found or expired")
}

func TestPoWProvider_Verify_InvalidWork(t *testing.T) {
	var redis ChallengeStore = newMockRedisClient()
	p := &PoWProvider{
		redis:        redis,
		secret:       []byte("test-secret-32-bytes-long!!"),
		baseDiff:     20, // very high difficulty
		challengeTTL: 120 * time.Second,
	}

	resp, err := p.IssueChallenge(context.Background(), ChallengeRequest{
		Action:       "otp_request",
		EmailHash:    "test-email-hash",
		ClientSubnet: "10.0.0.1",
		RiskScore:    0,
	})
	require.NoError(t, err)

	// Invalid nonce won't meet difficulty 20
	result, err := p.VerifyChallenge(context.Background(), VerifyRequest{
		ChallengeID:  resp.ChallengeID,
		Type:         "pow",
		Solution:     PowSolution{Nonce: "invalid-nonce"},
		Action:       "otp_request",
		EmailHash:    "test-email-hash",
		ClientSubnet: "10.0.0.1",
	})
	require.NoError(t, err)
	assert.False(t, result.Valid)
	assert.Contains(t, result.Error, "insufficient work")
}

func TestPoWProvider_Verify_BindingMismatch(t *testing.T) {
	var redis ChallengeStore = newMockRedisClient()
	p := &PoWProvider{
		redis:        redis,
		secret:       []byte("test-secret-32-bytes-long!!"),
		baseDiff:     4,
		challengeTTL: 120 * time.Second,
	}

	// Issue a challenge bound to specific action/email/subnet
	resp, err := p.IssueChallenge(context.Background(), ChallengeRequest{
		Action:       "otp_request",
		EmailHash:    "test-email-hash",
		ClientSubnet: "10.0.0.1",
		RiskScore:    0,
	})
	require.NoError(t, err)

	// Find a valid nonce
	nonce := findNonce(resp.Seed, resp.Difficulty)

	// Verification with different action should fail
	result, err := p.VerifyChallenge(context.Background(), VerifyRequest{
		ChallengeID:  resp.ChallengeID,
		Type:         "pow",
		Solution:     PowSolution{Nonce: nonce},
		Action:       "onboard", // different action
		EmailHash:    "test-email-hash",
		ClientSubnet: "10.0.0.1",
	})
	require.NoError(t, err)
	assert.False(t, result.Valid)
	assert.Contains(t, result.Error, "challenge action mismatch")

	// Verification with different email hash should fail
	result, err = p.VerifyChallenge(context.Background(), VerifyRequest{
		ChallengeID:  resp.ChallengeID,
		Type:         "pow",
		Solution:     PowSolution{Nonce: nonce},
		Action:       "otp_request",
		EmailHash:    "different-email-hash", // different email hash
		ClientSubnet: "10.0.0.1",
	})
	require.NoError(t, err)
	assert.False(t, result.Valid)
	assert.Contains(t, result.Error, "challenge email hash mismatch")

	// Verification with different client subnet should fail
	result, err = p.VerifyChallenge(context.Background(), VerifyRequest{
		ChallengeID:  resp.ChallengeID,
		Type:         "pow",
		Solution:     PowSolution{Nonce: nonce},
		Action:       "otp_request",
		EmailHash:    "test-email-hash",
		ClientSubnet: "10.0.0.2", // different client subnet
	})
	require.NoError(t, err)
	assert.False(t, result.Valid)
	assert.Contains(t, result.Error, "challenge client subnet mismatch")
}

// findNonce finds a nonce that produces a hash with at least `difficulty` leading zero bits.
func findNonce(seed string, difficulty int) string {
	for i := 0; i < 1000000; i++ {
		nonce := string(rune('a'+i%26)) + string(rune('0'+i%10))
		if VerifyPoWSolution(seed, nonce, difficulty) {
			return nonce
		}
	}
	// Fallback: just return something (test will fail on verification)
	return "fallback-nonce"
}

// mockKeyBuilderForBudget implements ratelimit.KeyBuilder for budget tests.
type mockKeyBuilderForBudget struct {
	globalKey string
}

func (m *mockKeyBuilderForBudget) UserKey(userID string) string                    { return "" }
func (m *mockKeyBuilderForBudget) ChallengeKey(challengeID string) string          { return "" }
func (m *mockKeyBuilderForBudget) EmailKey(normalizedEmail string) string          { return "" }
func (m *mockKeyBuilderForBudget) OTPVerifyEmailKey(normalizedEmail string) string { return "" }
func (m *mockKeyBuilderForBudget) IPKey(normalizedIP string) string                { return "" }
func (m *mockKeyBuilderForBudget) OTPVerifyIPKey(normalizedIP string) string       { return "" }
func (m *mockKeyBuilderForBudget) GlobalKey() string                               { return m.globalKey }
func (m *mockKeyBuilderForBudget) DomainKey(domain string) string                  { return "" }
func (m *mockKeyBuilderForBudget) TierPrefix(tier string) string                   { return "" }
func (m *mockKeyBuilderForBudget) EmailLogID(email string) string                  { return "" }

func TestBotDefenseManager_GetGlobalBudgetUsage(t *testing.T) {
	redis := newMockRedisClient()
	keyBuilder := &mockKeyBuilderForBudget{globalKey: "rl:otp_request:global:send_budget"}
	m := &BotDefenseManager{
		budgetStore:       redis,
		keyBuilder:        keyBuilder,
		otpBudgetLimit:    100,
		criticalBudgetPct: 80,
	}

	// No key set yet -> 0% usage
	usage, err := m.getGlobalBudgetUsage(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0.0, usage)

	// Set counter to 50 -> 50% usage
	require.NoError(t, redis.SetString(context.Background(), "rl:otp_request:global:send_budget", "50", time.Hour))
	usage, err = m.getGlobalBudgetUsage(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 50.0, usage)

	// Set counter to 100 -> 100% usage
	require.NoError(t, redis.SetString(context.Background(), "rl:otp_request:global:send_budget", "100", time.Hour))
	usage, err = m.getGlobalBudgetUsage(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 100.0, usage)

	// Nil keyBuilder -> 0% usage, no error
	mNilKB := &BotDefenseManager{
		budgetStore:       redis,
		keyBuilder:        nil,
		otpBudgetLimit:    100,
		criticalBudgetPct: 80,
	}
	usage, err = mNilKB.getGlobalBudgetUsage(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0.0, usage)

	// Zero budget limit -> 0% usage, no error
	mZeroLimit := &BotDefenseManager{
		budgetStore:       redis,
		keyBuilder:        keyBuilder,
		otpBudgetLimit:    0,
		criticalBudgetPct: 80,
	}
	usage, err = mZeroLimit.getGlobalBudgetUsage(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0.0, usage)
}
