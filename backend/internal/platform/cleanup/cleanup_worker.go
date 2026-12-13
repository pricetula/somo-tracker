// Package cleanup implements a background worker that removes data left
// behind by abandoned onboarding flows.
//
// When a new user completes OTP verification for the first time, the system
// just-in-time provisions an organization (named 'org-%'), a school (named
// 'School'), a user, and a temporary 30-minute session. If the user never
// completes onboarding, these records are orphaned. The cleanup worker finds
// expired temporary sessions and removes the associated organization, user,
// school, and related data in a single transaction.
package cleanup

import (
	"context"
	"time"

	"github.com/google/uuid"

	"somotracker/internal/auth/store"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
)

const (
	// cleanupPollInterval is how often the worker checks for abandoned orgs.
	cleanupPollInterval = 15 * time.Minute
)

// CleanupStore is the subset of the auth store the cleanup worker needs.
type CleanupStore interface {
	FindExpiredTempSessions(ctx context.Context) ([]store.AbandonedOrgInfo, error)
	CleanupAbandonedOrg(ctx context.Context, orgID uuid.UUID) error
}

// Worker periodically finds and removes data from abandoned onboarding flows.
type Worker struct {
	store CleanupStore
	cfg   *config.Config
	log   *logger.Logger
	stop  chan struct{}
}

// New creates a cleanup worker.
func New(store CleanupStore, cfg *config.Config, log *logger.Logger) *Worker {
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
	items, err := w.store.FindExpiredTempSessions(ctx)
	if err != nil {
		w.log.Error(ctx, err, "find expired temp sessions failed")
		return
	}

	for _, item := range items {
		if err := w.store.CleanupAbandonedOrg(ctx, item.OrgID); err != nil {
			w.log.Error(ctx, err, "cleanup abandoned org failed",
				"org_id", item.OrgID,
				"org_name", item.OrgName,
				"user_id", item.UserID,
			)
			continue
		}
		w.log.Info(ctx, "cleaned up abandoned org",
			"org_id", item.OrgID,
			"org_name", item.OrgName,
			"user_id", item.UserID,
			"user_email", item.UserEmail,
			"school_id", item.SchoolID,
			"session_id", item.SessionID,
		)
	}
}
