// Package session_cleanup implements a background worker that removes expired
// and revoked sessions from the database.
//
// ADR-0025 specifies that expired temporary sessions and revoked sessions
// accumulate in the sessions table and must be periodically cleaned up to
// prevent unbounded table growth. This worker runs on a poll interval and
// deletes all sessions where expires_at < NOW() or revoked_at IS NOT NULL.
package session_cleanup

import (
	"context"
	"time"

	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
)

const (
	// cleanupPollInterval is how often the worker checks for expired sessions.
	cleanupPollInterval = 15 * time.Minute
)

// SessionStore is the subset of the auth store the cleanup worker needs.
type SessionStore interface {
	CleanupExpiredSessions(ctx context.Context) (int64, error)
}

// Worker periodically deletes expired and revoked sessions.
type Worker struct {
	store SessionStore
	cfg   *config.Config
	log   *logger.Logger
	stop  chan struct{}
}

// New creates a session cleanup worker.
func New(store SessionStore, cfg *config.Config, log *logger.Logger) *Worker {
	return &Worker{
		store: store,
		cfg:   cfg,
		log:   log,
		stop:  make(chan struct{}),
	}
}

// Start runs the cleanup loop until ctx is canceled or Stop is called.
func (w *Worker) Start(ctx context.Context) {
	ticker := time.NewTicker(cleanupPollInterval)
	defer ticker.Stop()

	// Run once immediately on startup so cleanup happens without waiting
	// for the first tick.
	w.processOnce(ctx)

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
	deleted, err := w.store.CleanupExpiredSessions(ctx)
	if err != nil {
		w.log.Error(ctx, err, "cleanup expired sessions failed")
		return
	}
	if deleted > 0 {
		w.log.Info(ctx, "cleaned up expired sessions", "deleted", deleted)
	}
}
