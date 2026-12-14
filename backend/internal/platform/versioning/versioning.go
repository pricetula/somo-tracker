// Package versioning implements API versioning support for the Somotracker
// backend, following ADR-0024.
//
// API versions are embedded in the URL path (e.g., /api/v1/*). This package
// provides a registry to track version lifecycle status and middleware to
// emit deprecation headers for deprecated versions.
package versioning

import (
	"time"
)

// VersionStatus represents the lifecycle status of an API version.
type VersionStatus string

const (
	// StatusActive means the version is fully supported.
	StatusActive VersionStatus = "active"

	// StatusDeprecated means the version is deprecated and will be removed
	// after the sunset date. Clients should migrate to a newer version.
	StatusDeprecated VersionStatus = "deprecated"

	// StatusSunset means the version has been removed and is no longer
	// available.
	StatusSunset VersionStatus = "sunset"
)

// VersionInfo describes a single API version and its lifecycle state.
type VersionInfo struct {
	// Version is the version identifier (e.g., "v1").
	Version string

	// Status is the lifecycle status (active, deprecated, sunset).
	Status VersionStatus

	// DeprecatedAt is when the version was deprecated (zero value if not
	// deprecated).
	DeprecatedAt *time.Time

	// SunsetAt is when the version will be or was removed (zero value if
	// not set).
	SunsetAt *time.Time
}

// Registry tracks API versions and their lifecycle status.
type Registry struct {
	versions map[string]*VersionInfo
}

// NewRegistry creates a new empty registry.
func NewRegistry() *Registry {
	return &Registry{
		versions: make(map[string]*VersionInfo),
	}
}

// Register adds or updates a version in the registry.
func (r *Registry) Register(version string, status VersionStatus, deprecatedAt, sunsetAt *time.Time) {
	r.versions[version] = &VersionInfo{
		Version:       version,
		Status:        status,
		DeprecatedAt:  deprecatedAt,
		SunsetAt:      sunsetAt,
	}
}

// IsDeprecated returns true if the version is deprecated or sunset.
func (r *Registry) IsDeprecated(version string) bool {
	v, ok := r.versions[version]
	if !ok {
		return false
	}
	return v.Status == StatusDeprecated || v.Status == StatusSunset
}

// Get returns version info for the given version, or false if not found.
func (r *Registry) Get(version string) (*VersionInfo, bool) {
	v, ok := r.versions[version]
	return v, ok
}

// MustGet returns version info for the given version, panicking if not found.
func (r *Registry) MustGet(version string) *VersionInfo {
	v, ok := r.versions[version]
	if !ok {
		panic("versioning: version not registered: " + version)
	}
	return v
}

// DeprecationHeader is the HTTP header name for API deprecation (RFC 8594).
const DeprecationHeader = "Deprecation"

// SunsetHeader is the HTTP header name for API sunset date (RFC 8594).
const SunsetHeader = "Sunset"
