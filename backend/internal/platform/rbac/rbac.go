// Package rbac implements school-scoped role-based access control.
//
// Roles are stored on user_schools.role and are scoped to a school within an
// organization. A user may have different roles in different schools.
//
// Role hierarchy (lowest to highest):
//
//	guardian  - read-only access to school data
//	teacher - create assessments, enter results, mark attendance
//	admin   - school management (users, subjects, grading, terms)
//	owner   - full control over the school
//
// A user with role X can perform actions requiring role Y if X >= Y.
package rbac

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/logger"
)

// Role represents a user's role within a school.
type Role string

const (
	// RoleGuardian can only read school data.
	RoleGuardian Role = "guardian"
	// RoleTeacher can create assessments, enter results, mark attendance.
	RoleTeacher Role = "teacher"
	// RoleAdmin can manage the school (users, subjects, grading, terms).
	RoleAdmin Role = "admin"
	// RoleOwner has full control over the school.
	RoleOwner Role = "owner"
)

// UserSchool represents a user's membership in a school, used by the RBAC
// middleware for authorization checks.
type UserSchool struct {
	Role   string
	Status string
}

// roleLevel maps each role to a numeric level for comparison.
var roleLevel = map[Role]int{
	RoleGuardian:  0,
	RoleTeacher: 1,
	RoleAdmin:   2,
	RoleOwner:   3,
}

// Level returns the numeric level of the role. Unknown roles return -1.
func (r Role) Level() int {
	if lvl, ok := roleLevel[r]; ok {
		return lvl
	}
	return -1
}

// Gte returns true if the role's level is greater than or equal to the
// required role's level. Returns false if the required role is unknown.
func (r Role) Gte(required Role) bool {
	if !required.IsValid() {
		return false
	}
	return r.Level() >= required.Level()
}

// String returns the role as a string.
func (r Role) String() string {
	return string(r)
}

// ValidRoles returns all valid role values.
func ValidRoles() []Role {
	return []Role{RoleGuardian, RoleTeacher, RoleAdmin, RoleOwner}
}

// IsValid returns true if the role is a known role.
func (r Role) IsValid() bool {
	_, ok := roleLevel[r]
	return ok
}

// UserSchoolStore is the subset of the store needed by the RBAC middleware.
// It only requires GetUserSchoolByID to look up a user's role on a school.
type UserSchoolStore interface {
	GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*UserSchool, error)
}

// MiddlewareConfig holds configuration for the RBAC middleware.
type MiddlewareConfig struct {
	Store UserSchoolStore
	Log   *logger.Logger
}

// RequireRole returns middleware that checks the authenticated user's role on
// the active school against the required role. The user must have an active
// session (userID and activeSchoolID set by the session resolver) and an
// ACTIVE membership on the active school with a role >= required.
//
// Returns 401 if no session, 400 if no active school, 403 if role insufficient
// or no membership.
func RequireRole(required Role, cfg MiddlewareConfig) fiber.Handler {
	return func(c fiber.Ctx) error {
		userID := GetUserIDFromContext(c)
		if userID == "" {
			return apperr.New(apperr.UNAUTHENTICATED, "session required")
		}

		schoolID := GetActiveSchoolIDFromContext(c)
		if schoolID == "" {
			return apperr.New(apperr.INVALID_REQUEST, "no active school in session")
		}

		userIDUUID, err := uuid.Parse(userID)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid user ID")
		}
		schoolIDUUID, err := uuid.Parse(schoolID)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid school ID")
		}

		us, err := cfg.Store.GetUserSchoolByID(c.Context(), userIDUUID, schoolIDUUID)
		if err != nil {
			cfg.Log.Error(c.Context(), err, "failed to look up user school membership",
				"user_id", userID, "school_id", schoolID)
			return apperr.New(apperr.FORBIDDEN, "no access to this school")
		}
		if us.Status != "ACTIVE" {
			return apperr.New(apperr.FORBIDDEN, "school membership is not active")
		}

		userRole := Role(us.Role)
		if !userRole.IsValid() {
			cfg.Log.Error(c.Context(), nil, "invalid role stored for user school",
				"user_id", userID, "school_id", schoolID, "role", us.Role)
			return apperr.New(apperr.FORBIDDEN, "invalid school role")
		}
		if !userRole.Gte(required) {
			cfg.Log.Info(c.Context(), "insufficient role for endpoint",
				"user_id", userID, "school_id", schoolID,
				"user_role", userRole, "required_role", required,
			)
			return apperr.New(apperr.FORBIDDEN, "insufficient role")
		}

		return c.Next()
	}
}

// RequireOwner returns middleware that requires the RoleOwner role.
func RequireOwner(cfg MiddlewareConfig) fiber.Handler {
	return RequireRole(RoleOwner, cfg)
}

// RequireAdmin returns middleware that requires at least the RoleAdmin role.
func RequireAdmin(cfg MiddlewareConfig) fiber.Handler {
	return RequireRole(RoleAdmin, cfg)
}

// RequireTeacher returns middleware that requires at least the RoleTeacher role.
func RequireTeacher(cfg MiddlewareConfig) fiber.Handler {
	return RequireRole(RoleTeacher, cfg)
}

// RequireGuardian returns middleware that requires at least the RoleGuardian role.
func RequireGuardian(cfg MiddlewareConfig) fiber.Handler {
	return RequireRole(RoleGuardian, cfg)
}

// GetUserIDFromContext retrieves the userID from fiber context locals.
func GetUserIDFromContext(c fiber.Ctx) string {
	if id := c.Locals("userID"); id != nil {
		if s, ok := id.(string); ok {
			return s
		}
	}
	return ""
}

// GetActiveSchoolIDFromContext retrieves the activeSchoolID from fiber context locals.
func GetActiveSchoolIDFromContext(c fiber.Ctx) string {
	if id := c.Locals("activeSchoolID"); id != nil {
		if s, ok := id.(string); ok {
			return s
		}
	}
	return ""
}
