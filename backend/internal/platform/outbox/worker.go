// Package outbox implements the transactional outbox worker described in ADR-0004.
//
// The worker polls email_outbox for pending rows whose next attempt is due,
// delivers them via Brevo, and transitions each row to sent or failed with
// exponential backoff. SELECT ... FOR UPDATE SKIP LOCKED ensures multiple
// worker instances (or goroutines) never process the same row twice.
package outbox

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/auth/store/gen"
	"somotracker/internal/platform/brevo"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/crypto"
	"somotracker/internal/platform/logger"
)

const (
	// outboxPollInterval is how often the worker checks for due outbox rows.
	outboxPollInterval = 2 * time.Second
	// outboxMaxAttempts is the maximum delivery attempts per outbox row before
	// it transitions to terminal 'failed' status.
	outboxMaxAttempts = 5
)

// OutboxStore is the subset of the auth store the outbox worker needs.
type OutboxStore interface {
	ClaimNextPendingOutbox(ctx context.Context) (store.EmailOutbox, error)
	MarkOutboxSent(ctx context.Context, id uuid.UUID, providerMessageID string) error
	MarkOutboxFailed(ctx context.Context, id uuid.UUID, nextAttemptAt time.Time, status string) error
}

// Worker polls the email outbox and delivers pending messages via Brevo.
type Worker struct {
	store  OutboxStore
	sender brevo.CodeSender
	key    []byte
	cfg    *config.Config
	log    *logger.Logger
	stop   chan struct{}
}

// New creates an outbox worker.
func New(store OutboxStore, sender brevo.CodeSender, cfg *config.Config, log *logger.Logger) *Worker {
	return &Worker{
		store:  store,
		sender: sender,
		key:    crypto.DeriveKey(cfg.EmailHMACKey),
		cfg:    cfg,
		log:    log,
		stop:   make(chan struct{}),
	}
}

// Start runs the outbox processing loop until ctx is canceled or Stop is called.
func (w *Worker) Start(ctx context.Context) {
	ticker := time.NewTicker(outboxPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stop:
			return
		case <-ticker.C:
			w.processOnce(ctx)
		}
	}
}

// Stop signals the worker to stop after the current iteration completes.
func (w *Worker) Stop() {
	close(w.stop)
}

func (w *Worker) processOnce(ctx context.Context) {
	row, err := w.store.ClaimNextPendingOutbox(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return // nothing due
		}
		w.log.Error(ctx, err, "claim next pending outbox failed")
		return
	}

	email, code, _, err := crypto.DecryptOTPPayload(row.EncryptedPayload, w.key)
	if err != nil {
		w.log.Error(ctx, err, "decrypt outbox payload failed", "outbox_id", row.ID)
		// Stop retrying an undecryptable payload.
		if markErr := w.store.MarkOutboxFailed(ctx, row.ID, time.Now().Add(time.Hour), "failed"); markErr != nil {
			w.log.Error(ctx, markErr, "mark undecryptable outbox failed", "outbox_id", row.ID)
		}
		return
	}

	if err := w.sender.SendCode(ctx, email, code); err != nil {
		nextAttempt := time.Now().Add(w.backoff(row.Attempts))
		status := "pending"
		if int(row.Attempts)+1 >= outboxMaxAttempts {
			status = "failed"
		}
		if markErr := w.store.MarkOutboxFailed(ctx, row.ID, nextAttempt, status); markErr != nil {
			w.log.Error(ctx, markErr, "mark outbox failed", "outbox_id", row.ID)
		}
		w.log.Error(ctx, err, "brevo send failed, scheduled retry",
			"outbox_id", row.ID, "attempts", row.Attempts, "next_attempt", nextAttempt, "status", status)
		return
	}

	if err := w.store.MarkOutboxSent(ctx, row.ID, ""); err != nil {
		w.log.Error(ctx, err, "mark outbox sent failed", "outbox_id", row.ID)
	}
}

// backoff returns an exponential backoff delay for the given prior attempt count.
func (w *Worker) backoff(attempts int32) time.Duration {
	d := time.Duration(1<<uint(attempts)) * 10 * time.Second
	if d > 10*time.Minute {
		d = 10 * time.Minute
	}
	if d < 10*time.Second {
		d = 10 * time.Second
	}
	return d
}
