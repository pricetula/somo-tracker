package outbox

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	gen "somotracker/internal/auth/store/gen"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/crypto"
	"somotracker/internal/platform/logger"
)

// mockOutboxStore implements OutboxStore for testing.
type mockOutboxStore struct {
	mock.Mock
}

func (m *mockOutboxStore) ClaimNextPendingOutbox(ctx context.Context) (gen.EmailOutbox, error) {
	args := m.Called(ctx)
	if arg := args.Get(0); arg != nil {
		return arg.(gen.EmailOutbox), args.Error(1)
	}
	return gen.EmailOutbox{}, args.Error(1)
}

func (m *mockOutboxStore) MarkOutboxSent(ctx context.Context, id uuid.UUID, providerMessageID string) error {
	args := m.Called(ctx, id, providerMessageID)
	return args.Error(0)
}

func (m *mockOutboxStore) MarkOutboxFailed(ctx context.Context, id uuid.UUID, nextAttemptAt time.Time, status string) error {
	args := m.Called(ctx, id, nextAttemptAt, status)
	return args.Error(0)
}

// mockSender implements brevo.CodeSender for testing.
type mockSender struct {
	mock.Mock
	sendErr error
}

func (m *mockSender) SendCode(ctx context.Context, email, code string) error {
	args := m.Called(ctx, email, code)
	if m.sendErr != nil {
		return m.sendErr
	}
	return args.Error(0)
}

func newTestWorker(store *mockOutboxStore, sender *mockSender) *Worker {
	return &Worker{
		store:  store,
		sender: sender,
		key:    crypto.DeriveKey("test-hmac-key-32-bytes-long!!"),
		cfg:    &config.Config{},
		log:    logger.Default(),
	}
}

func encryptPayload(t *testing.T, email, code string, expiresAt time.Time) []byte {
	t.Helper()
	ciphertext, err := crypto.EncryptOTPPayload(email, code, expiresAt, crypto.DeriveKey("test-hmac-key-32-bytes-long!!"))
	require.NoError(t, err)
	return ciphertext
}

func TestWorker_SuccessfulSendTransitionsToSent(t *testing.T) {
	ctx := context.Background()
	challengeID := uuid.New()
	outboxID := uuid.New()
	expiresAt := time.Now().Add(10 * time.Minute)

	store := &mockOutboxStore{}
	store.On("ClaimNextPendingOutbox", ctx).Return(gen.EmailOutbox{
		ID:               outboxID,
		ChallengeID:      challengeID,
		MessageType:      "otp",
		Status:           "pending",
		EncryptedPayload: encryptPayload(t, "user@example.com", "123456", expiresAt),
	}, nil).Once()
	store.On("MarkOutboxSent", ctx, outboxID, mock.Anything).Return(nil).Once()

	sender := &mockSender{}
	sender.On("SendCode", ctx, "user@example.com", "123456").Return(nil).Once()

	w := newTestWorker(store, sender)
	w.processOnce(ctx)

	store.AssertExpectations(t)
	sender.AssertExpectations(t)
}

func TestWorker_TransientFailureRetriesWithBackoff(t *testing.T) {
	ctx := context.Background()
	outboxID := uuid.New()
	expiresAt := time.Now().Add(10 * time.Minute)

	store := &mockOutboxStore{}
	store.On("ClaimNextPendingOutbox", ctx).Return(gen.EmailOutbox{
		ID:               outboxID,
		MessageType:      "otp",
		Status:           "pending",
		Attempts:         0,
		EncryptedPayload: encryptPayload(t, "user@example.com", "123456", expiresAt),
	}, nil).Once()
	// First failure: attempts 0 -> 1, status stays 'pending', future next_attempt_at.
	store.On("MarkOutboxFailed", ctx, outboxID, mock.Anything, "pending").Return(nil).Once()

	sender := &mockSender{}
	sendErr := errors.New("brevo temporarily unavailable")
	sender.On("SendCode", ctx, "user@example.com", "123456").Return(sendErr).Once()

	w := newTestWorker(store, sender)
	w.processOnce(ctx)

	store.AssertExpectations(t)
	sender.AssertExpectations(t)
}

func TestWorker_MaxAttemptsExceededTransitionsToFailed(t *testing.T) {
	ctx := context.Background()
	outboxID := uuid.New()
	expiresAt := time.Now().Add(10 * time.Minute)

	store := &mockOutboxStore{}
	store.On("ClaimNextPendingOutbox", ctx).Return(gen.EmailOutbox{
		ID:               outboxID,
		MessageType:      "otp",
		Status:           "pending",
		Attempts:         outboxMaxAttempts - 1, // one attempt left
		EncryptedPayload: encryptPayload(t, "user@example.com", "123456", expiresAt),
	}, nil).Once()
	// Max attempts reached: status transitions to 'failed'.
	store.On("MarkOutboxFailed", ctx, outboxID, mock.Anything, "failed").Return(nil).Once()

	sender := &mockSender{}
	sender.On("SendCode", ctx, "user@example.com", "123456").Return(errors.New("brevo down")).Once()

	w := newTestWorker(store, sender)
	w.processOnce(ctx)

	store.AssertExpectations(t)
	sender.AssertExpectations(t)
}

func TestWorker_UndecryptablePayloadMarkedFailed(t *testing.T) {
	ctx := context.Background()
	outboxID := uuid.New()

	store := &mockOutboxStore{}
	store.On("ClaimNextPendingOutbox", ctx).Return(gen.EmailOutbox{
		ID:               outboxID,
		MessageType:      "otp",
		Status:           "pending",
		EncryptedPayload: []byte("not-valid-ciphertext"),
	}, nil).Once()
	store.On("MarkOutboxFailed", ctx, outboxID, mock.Anything, "failed").Return(nil).Once()

	sender := &mockSender{}
	// SendCode must never be called for an undecryptable payload; any unexpected
	// call will panic the mock and fail the test.

	w := newTestWorker(store, sender)
	w.processOnce(ctx)

	store.AssertExpectations(t)
	sender.AssertExpectations(t)
}

func TestWorker_NoPendingRowsIsNoop(t *testing.T) {
	ctx := context.Background()

	store := &mockOutboxStore{}
	store.On("ClaimNextPendingOutbox", ctx).Return(gen.EmailOutbox{}, sql.ErrNoRows).Once()

	sender := &mockSender{}

	w := newTestWorker(store, sender)
	w.processOnce(ctx)

	store.AssertExpectations(t)
	sender.AssertExpectations(t)
}
