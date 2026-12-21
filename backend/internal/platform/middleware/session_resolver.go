// Package middleware provides HTTP middleware for the API.
package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"somotracker/internal/auth/store"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
)

// CachedSession is the resolved session data stored in Redis cache.
type CachedSession struct {
	UserID          string    `json:"user_id"`
	OrganizationID  string    `json:"organization_id"`
	SessionType     string    `json:"session_type"`
	ActiveSchoolID  *string   `json:"active_school_id,omitempty"`
	ActiveSchoolRole *string  `json:"active_school_role,omitempty"`
	ExpiresAt       time.Time `json:"expires_at"`
}

// SessionCacheTTL is how long resolved sessions are cached in Redis.
const SessionCacheTTL = 5 * time.Minute

// SchoolLookup resolves the current status of a school by ID. It is satisfied
// by the schools domain service; middleware depends only on this narrow
// contract so it stays decoupled from the schools package internals.
type SchoolLookup interface {
	GetSchoolStatus(ctx context.Context, schoolID uuid.UUID) (string, error)
}

// SessionResolver resolves session tokens to user IDs and attaches them to context.
type SessionResolver struct {
	store      store.StoreInterface
	schools    SchoolLookup
	cfg        *config.Config
	log        *logger.Logger
	cookieName string
	redis      *redis.Client
}

// NewSessionResolver creates a new session resolver middleware.
func NewSessionResolver(store store.StoreInterface, schools SchoolLookup, cfg *config.Config, log *logger.Logger) *SessionResolver {
	return &SessionResolver{
		store:      store,
		schools:    schools,
		cfg:        cfg,
		log:        log,
		cookieName: cfg.SessionCookieName,
	}
}

// WithRedis sets the Redis client for session caching. When nil, caching is disabled
// and every request hits the database.
func (sr *SessionResolver) WithRedis(redisClient *redis.Client) *SessionResolver {
	sr.redis = redisClient
	return sr
}

// cacheKey returns the Redis key for a session token hash.
func cacheKey(tokenHash []byte) string {
	return "session:" + hex.EncodeToString(tokenHash)
}

// userSessionsKey returns the Redis key for the set of session token hashes
// belonging to a user. Used for O(1) session cache invalidation per user.
func userSessionsKey(userID string) string {
	return "user:sessions:" + userID
}

// getCachedSession looks up a resolved session in Redis. Returns nil if not found or expired.
func (sr *SessionResolver) getCachedSession(ctx context.Context, tokenHash []byte) *CachedSession {
	if sr.redis == nil {
		return nil
	}
	val, err := sr.redis.Get(ctx, cacheKey(tokenHash)).Result()
	if err == redis.Nil {
		return nil
	}
	if err != nil {
		sr.log.Error(ctx, err, "session cache lookup failed")
		return nil
	}
	var cached CachedSession
	if err := json.Unmarshal([]byte(val), &cached); err != nil {
		sr.log.Error(ctx, err, "session cache unmarshal failed")
		return nil
	}
	if time.Now().After(cached.ExpiresAt) {
		return nil
	}
	return &cached
}

// setCachedSession stores a resolved session in Redis with a TTL.
// Also adds the token hash to the user's session set for O(1) invalidation.
func (sr *SessionResolver) setCachedSession(ctx context.Context, tokenHash []byte, cached *CachedSession) {
	if sr.redis == nil {
		return
	}
	val, err := json.Marshal(cached)
	if err != nil {
		sr.log.Error(ctx, err, "session cache marshal failed")
		return
	}
	if err := sr.redis.Set(ctx, cacheKey(tokenHash), val, SessionCacheTTL).Err(); err != nil {
		sr.log.Error(ctx, err, "session cache write failed")
		return
	}
	// Add token hash to user's session set for targeted invalidation
	if err := sr.redis.SAdd(ctx, userSessionsKey(cached.UserID), hex.EncodeToString(tokenHash)).Err(); err != nil {
		sr.log.Error(ctx, err, "session cache user index write failed")
	}
	if err := sr.redis.Expire(ctx, userSessionsKey(cached.UserID), SessionCacheTTL).Err(); err != nil {
		sr.log.Error(ctx, err, "session cache user index TTL failed")
	}
}

// Resolve returns middleware that resolves the session token from cookie
// and attaches userID to context if valid.
// Uses Redis read-through cache when available; falls back to database lookup.
func (sr *SessionResolver) Resolve() fiber.Handler {
	return func(c fiber.Ctx) error {
		// Try to get session token from cookie
		sessionToken := c.Cookies(sr.cookieName)
		if sessionToken == "" {
			// No session cookie, continue without userID
			return c.Next()
		}

		// Hash the token to look up the session
		tokenHash := HashToken(sessionToken)

		// Try Redis cache first
		if cached := sr.getCachedSession(c.Context(), tokenHash); cached != nil {
			c.Locals("userID", cached.UserID)
			c.Locals("organizationID", cached.OrganizationID)
			c.Locals("sessionType", cached.SessionType)
			if cached.ActiveSchoolID != nil {
				c.Locals("activeSchoolID", *cached.ActiveSchoolID)
			}
			if cached.ActiveSchoolRole != nil {
				c.Locals("activeSchoolRole", *cached.ActiveSchoolRole)
			}
			return c.Next()
		}

		// Cache miss — do full database lookup
		session, err := sr.store.GetSessionByTokenHash(c.Context(), tokenHash)
		if err != nil {
			// Invalid session, continue without userID
			return c.Next()
		}

		// Check if session is expired or revoked
		if session.RevokedAt.Valid || session.ExpiresAt.Before(time.Now()) {
			return c.Next()
		}

		// Revalidate user is still ACTIVE
		user, err := sr.store.GetUserByID(c.Context(), session.UserID)
		if err != nil {
			sr.log.Error(c.Context(), err, "failed to revalidate user", "user_id", session.UserID)
			return c.Next()
		}
		if user.Status != "ACTIVE" {
			return c.Next()
		}

		// Revalidate organization is still ACTIVE
		org, err := sr.store.GetOrganizationByID(c.Context(), session.OrganizationID)
		if err != nil {
			sr.log.Error(c.Context(), err, "failed to revalidate organization", "org_id", session.OrganizationID)
			return c.Next()
		}
		if org.Status != "ACTIVE" {
			return c.Next()
		}

		// Verify user belongs to the session's organization (defense in depth).
		// Prevents privilege escalation if a user's org changes after session creation.
		if user.OrganizationID != session.OrganizationID {
			sr.log.Info(c.Context(), "user organization mismatch with session",
				"user_id", session.UserID,
				"user_org", user.OrganizationID,
				"session_org", session.OrganizationID,
			)
			return c.Next()
		}

		// Revalidate school is still ACTIVE (if session has an active school)
		var activeSchoolRole *string
		if session.ActiveSchoolID.Valid {
			schoolStatus, err := sr.schools.GetSchoolStatus(c.Context(), session.ActiveSchoolID.UUID)
			if err != nil {
				sr.log.Error(c.Context(), err, "failed to revalidate school", "school_id", session.ActiveSchoolID.UUID)
				return c.Next()
			}
			if schoolStatus != "ACTIVE" {
				return c.Next()
			}

			// Verify user still has an active membership in the active school
			userSchool, err := sr.store.GetUserSchoolByID(c.Context(), session.UserID, session.ActiveSchoolID.UUID)
			if err != nil {
				sr.log.Error(c.Context(), err, "failed to verify school membership", "user_id", session.UserID, "school_id", session.ActiveSchoolID.UUID)
				return c.Next()
			}
			if userSchool.Status != "ACTIVE" {
				return c.Next()
			}

			// Cache the active school's role so downstream handlers (e.g. /me)
			// can surface it without another DB lookup.
			role := userSchool.Role
			activeSchoolRole = &role
			c.Locals("activeSchoolRole", role)
		}

		// Attach userID to context for rate limiting and authorization
		c.Locals("userID", session.UserID.String())
		c.Locals("organizationID", session.OrganizationID.String())
		c.Locals("sessionType", session.SessionType)
		if session.ActiveSchoolID.Valid {
			c.Locals("activeSchoolID", session.ActiveSchoolID.UUID.String())
		}

		// Populate Redis cache
		activeSchoolID := (*string)(nil)
		if session.ActiveSchoolID.Valid {
			s := session.ActiveSchoolID.UUID.String()
			activeSchoolID = &s
		}
		sr.setCachedSession(c.Context(), tokenHash, &CachedSession{
			UserID:          session.UserID.String(),
			OrganizationID:  session.OrganizationID.String(),
			SessionType:     session.SessionType,
			ActiveSchoolID:  activeSchoolID,
			ActiveSchoolRole: activeSchoolRole,
			ExpiresAt:       session.ExpiresAt,
		})

		return c.Next()
	}
}

// RequireSession returns middleware that requires a valid session.
// Returns 401 if no valid session found.
func (sr *SessionResolver) RequireSession() fiber.Handler {
	return func(c fiber.Ctx) error {
		userID := c.Locals("userID")
		if userID == nil {
			return apperr.New(apperr.UNAUTHENTICATED, "session required")
		}
		return c.Next()
	}
}

// GetUserIDFromContext retrieves the userID from context.
func GetUserIDFromContext(c fiber.Ctx) string {
	if id := c.Locals("userID"); id != nil {
		return id.(string)
	}
	return ""
}

// GetOrganizationIDFromContext retrieves the organizationID from context.
func GetOrganizationIDFromContext(c fiber.Ctx) string {
	if id := c.Locals("organizationID"); id != nil {
		return id.(string)
	}
	return ""
}

// GetActiveSchoolRoleFromContext retrieves the active school role from fiber context locals.
func GetActiveSchoolRoleFromContext(c fiber.Ctx) string {
	if role := c.Locals("activeSchoolRole"); role != nil {
		if s, ok := role.(string); ok {
			return s
		}
	}
	return ""
}

// GetSessionTypeFromContext retrieves the session type from context.
func GetSessionTypeFromContext(c fiber.Ctx) string {
	if st := c.Locals("sessionType"); st != nil {
		return st.(string)
	}
	return ""
}

// HashToken computes SHA-256 of the raw token.
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
