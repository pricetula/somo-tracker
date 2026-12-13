package versioning

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersionStatus(t *testing.T) {
	assert.Equal(t, VersionStatus("active"), StatusActive)
	assert.Equal(t, VersionStatus("deprecated"), StatusDeprecated)
	assert.Equal(t, VersionStatus("sunset"), StatusSunset)
}

func TestRegistryRegisterAndGet(t *testing.T) {
	r := NewRegistry()

	// Initially empty
	_, ok := r.Get("v1")
	assert.False(t, ok)
	assert.False(t, r.IsDeprecated("v1"))

	// Register v1 as active
	now := time.Now()
	r.Register("v1", StatusActive, nil, nil)

	v, ok := r.Get("v1")
	require.True(t, ok)
	assert.Equal(t, "v1", v.Version)
	assert.Equal(t, StatusActive, v.Status)
	assert.False(t, r.IsDeprecated("v1"))

	// Register v2 as deprecated with sunset
	sunset := now.Add(180 * 24 * time.Hour) // 6 months
	deprecated := now
	r.Register("v2", StatusDeprecated, &deprecated, &sunset)

	v, ok = r.Get("v2")
	require.True(t, ok)
	assert.Equal(t, "v2", v.Version)
	assert.Equal(t, StatusDeprecated, v.Status)
	assert.True(t, r.IsDeprecated("v2"))
	assert.NotNil(t, v.DeprecatedAt)
	assert.NotNil(t, v.SunsetAt)
	assert.Equal(t, deprecated, *v.DeprecatedAt)
	assert.Equal(t, sunset, *v.SunsetAt)
}

func TestRegistryMustGet(t *testing.T) {
	r := NewRegistry()
	r.Register("v1", StatusActive, nil, nil)

	v := r.MustGet("v1")
	assert.Equal(t, "v1", v.Version)

	assert.Panics(t, func() {
		r.MustGet("v99")
	})
}

func TestRegistryIsDeprecated(t *testing.T) {
	r := NewRegistry()
	r.Register("v1", StatusActive, nil, nil)
	r.Register("v2", StatusDeprecated, nil, nil)
	r.Register("v3", StatusSunset, nil, nil)

	assert.False(t, r.IsDeprecated("v1"))
	assert.True(t, r.IsDeprecated("v2"))
	assert.True(t, r.IsDeprecated("v3"))
	assert.False(t, r.IsDeprecated("v99")) // unknown version
}
